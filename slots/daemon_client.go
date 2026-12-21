//go:build !windows

package slots

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/gofrs/flock"
	"github.com/shirou/gopsutil/v4/process"
)

const (
	daemonStartTimeout = 10 * time.Second
	daemonStopTimeout  = 5 * time.Second
)

type daemonClient struct {
	cache   string
	command func() (*exec.Cmd, error)
}

func selfCommand() (*exec.Cmd, error) {
	exe, err := os.Executable()
	if err != nil {
		return nil, fmt.Errorf("locate gavel binary for the slots daemon: %w", err)
	}
	return exec.Command(exe), nil
}

// DaemonStatus identifies the daemon from its lock, so a caller whose sandbox
// denies the socket still learns which process runs; then it asks the daemon
// for a sample when the socket is reachable.
func DaemonStatus(ctx context.Context, cache string) (DaemonState, error) {
	state := DaemonState{Socket: DaemonSocket(cache), Log: daemonLog(cache)}
	backoff, err := readDaemonBackoff(cache)
	if err != nil {
		return state, err
	}
	if backoff.Failures > 0 {
		state.Backoff = &backoff
	}
	pressure, err := readPressureState(filepath.Join(cache, "slots", "global"))
	if err != nil {
		return state, err
	}
	if !pressure.Checked.IsZero() {
		state.Pressure = pressure.status(time.Now())
	}
	if state.Running, state.PID, err = daemonOwner(cache); err != nil {
		return state, err
	}
	if state.Running {
		state.Command, state.ProcessError = processCommand(ctx, state.PID)
	}
	conn, err := daemonClient{cache: cache}.dial(ctx)
	if err != nil {
		if state.Running || !daemonAbsent(err) {
			state.ConnectError = err.Error()
		}
		return state, nil
	}
	state.Reachable = true
	response, err := request(ctx, conn)
	state.Started, state.Requests = response.Started, response.Requests
	if err != nil {
		state.ProbeError = err.Error()
	} else {
		state.Host = response.Sample.host()
	}
	return state, conn.Close()
}

// StartDaemon starts the daemon unless it already listens, and clears any
// backoff so Go tools retry adaptation on their next compile.
func StartDaemon(ctx context.Context, cache string) (DaemonState, error) {
	conn, err := daemonClient{cache: cache, command: selfCommand}.connect(ctx)
	if err != nil {
		return DaemonState{}, err
	}
	if err := errors.Join(conn.Close(), clearDaemonBackoff(cache)); err != nil {
		return DaemonState{}, err
	}
	return DaemonStatus(ctx, cache)
}

func StopDaemon(ctx context.Context, cache string) (DaemonState, error) {
	state, err := DaemonStatus(ctx, cache)
	if err != nil || !state.Running {
		return state, err
	}
	if err := syscall.Kill(state.PID, syscall.SIGTERM); err != nil {
		return state, fmt.Errorf("stop slots daemon %d: %w", state.PID, err)
	}
	stopCtx, cancel := context.WithTimeout(ctx, daemonStopTimeout)
	defer cancel()
	for {
		running, _, err := daemonOwner(cache)
		if err != nil {
			return state, err
		}
		if !running {
			return DaemonStatus(ctx, cache)
		}
		select {
		case <-stopCtx.Done():
			return state, fmt.Errorf("slots daemon %d still holds %s %s after SIGTERM", state.PID, DaemonLock(cache), daemonStopTimeout)
		case <-time.After(20 * time.Millisecond):
		}
	}
}

func daemonLog(cache string) string { return filepath.Join(cache, "slots", "daemon.log") }

// daemonOwner reports whether a daemon holds the lock and the PID it wrote.
// The lock is authoritative: a PID file outlives a crashed daemon.
func daemonOwner(cache string) (bool, int, error) {
	path := DaemonLock(cache)
	if _, err := os.Stat(path); errors.Is(err, os.ErrNotExist) {
		return false, 0, nil
	} else if err != nil {
		return false, 0, err
	}
	lock := flock.New(path)
	free, err := lock.TryLock()
	if err != nil {
		return false, 0, fmt.Errorf("probe slots daemon lock: %w", err)
	}
	if free {
		return false, 0, lock.Close()
	}
	pid, err := daemonPID(cache)
	return true, pid, err
}

func processCommand(ctx context.Context, pid int) (command, problem string) {
	p, err := process.NewProcessWithContext(ctx, int32(pid))
	if err == nil {
		command, err = p.CmdlineWithContext(ctx)
	}
	if err != nil {
		return "", fmt.Sprintf("inspect daemon process %d: %v", pid, err)
	}
	return command, ""
}

func daemonPID(cache string) (int, error) {
	data, err := os.ReadFile(DaemonLock(cache))
	if err != nil {
		return 0, err
	}
	pid, err := strconv.Atoi(strings.TrimSpace(string(data)))
	if err != nil || pid <= 0 {
		return 0, fmt.Errorf("%s holds no daemon PID: %q", DaemonLock(cache), data)
	}
	return pid, nil
}

func daemonAbsent(err error) bool {
	return errors.Is(err, syscall.ENOENT) || errors.Is(err, syscall.ECONNREFUSED)
}

func (c daemonClient) dial(ctx context.Context) (net.Conn, error) {
	var dialer net.Dialer
	conn, err := dialer.DialContext(ctx, "unix", DaemonSocket(c.cache))
	if err != nil {
		return nil, fmt.Errorf("connect to slots daemon %s: %w", DaemonSocket(c.cache), err)
	}
	return conn, nil
}

func (c daemonClient) sample(ctx context.Context) (pressureSample, error) {
	sample, err := c.ask(ctx)
	if errors.Is(err, errDaemonProtocol) {
		if _, err := StopDaemon(ctx, c.cache); err != nil {
			return pressureSample{}, fmt.Errorf("replace slots daemon: %w", err)
		}
		sample, err = c.ask(ctx)
	}
	return sample, err
}

func (c daemonClient) ask(ctx context.Context) (pressureSample, error) {
	conn, err := c.connect(ctx)
	if err != nil {
		return pressureSample{}, err
	}
	response, err := request(ctx, conn)
	if err = errors.Join(err, conn.Close()); err != nil {
		return pressureSample{}, err
	}
	return *response.Sample, nil
}

// request returns the response even when the daemon reports a probe error, so
// status can still show the daemon's own stats.
func request(ctx context.Context, conn net.Conn) (response daemonResponse, err error) {
	if err := conn.SetDeadline(time.Now().Add(2 * sampleInterval)); err != nil {
		return response, err
	}
	stop := context.AfterFunc(ctx, func() { _ = conn.SetDeadline(time.Now()) })
	defer stop()
	if err := json.NewEncoder(conn).Encode(daemonRequest{Protocol: daemonProtocol, Op: "sample"}); err != nil {
		return response, fmt.Errorf("send slots daemon request: %w", err)
	}
	if err := json.NewDecoder(conn).Decode(&response); err != nil {
		return response, fmt.Errorf("read slots daemon response: %w", errors.Join(err, ctx.Err()))
	}
	if response.Protocol != daemonProtocol {
		return response, fmt.Errorf("%w: the daemon speaks protocol %d, this client %d", errDaemonProtocol, response.Protocol, daemonProtocol)
	}
	if response.Error != "" {
		return response, fmt.Errorf("slots daemon: %s", response.Error)
	}
	if response.Sample == nil {
		return response, fmt.Errorf("slots daemon returned neither a sample nor an error")
	}
	return response, nil
}

func (c daemonClient) connect(ctx context.Context) (net.Conn, error) {
	conn, err := c.dial(ctx)
	if !daemonAbsent(err) {
		return conn, err
	}
	if err := c.start(); err != nil {
		return nil, err
	}
	startCtx, cancel := context.WithTimeout(ctx, daemonStartTimeout)
	defer cancel()
	for {
		conn, err = c.dial(startCtx)
		if err == nil {
			return conn, nil
		}
		select {
		case <-startCtx.Done():
			return nil, fmt.Errorf("slots daemon did not listen within %s, see %s: %w", daemonStartTimeout, daemonLog(c.cache), err)
		case <-time.After(20 * time.Millisecond):
		}
	}
}

func (c daemonClient) start() error {
	cmd, err := c.command()
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Join(c.cache, "slots"), 0o700); err != nil {
		return err
	}
	log, err := os.OpenFile(daemonLog(c.cache), os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o600)
	if err != nil {
		return err
	}
	defer func() { _ = log.Close() }()
	cmd.Stdout, cmd.Stderr = log, log
	cmd.Env = append(os.Environ(), DaemonEnv+"="+c.cache)
	cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
	if err := cmd.Start(); err != nil {
		return fmt.Errorf("start slots daemon %s: %w", cmd.Path, err)
	}
	go func() { _ = cmd.Wait() }()
	return nil
}
