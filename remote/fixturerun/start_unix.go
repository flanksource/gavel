//go:build unix

package fixturerun

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"syscall"
	"time"
)

// pollInterval is how often start and stop re-read a run's record.
const pollInterval = 200 * time.Millisecond

// StartOptions starts one detached run: SuperviseOptions, and how long to
// wait for its UI to announce its port.
type StartOptions struct {
	SuperviseOptions
	Timeout time.Duration
}

// Start launches the run's supervisor (SuperviseArgv) in a new session, its
// stdin /dev/null and its output appended to the run's log, so neither the
// exec session ending nor the host going away reaches it; it returns the run
// record once the UI announced its port.
func Start(ctx context.Context, o StartOptions) (Record, error) {
	if err := validID(o.ID); err != nil {
		return Record{}, err
	}
	if _, err := os.Stat(recordPath(o.Dir, o.ID)); !errors.Is(err, fs.ErrNotExist) {
		return Record{}, fmt.Errorf("detached fixture run %s already exists in %s", o.ID, o.Dir)
	}
	if err := os.MkdirAll(o.Dir, 0o700); err != nil {
		return Record{}, fmt.Errorf("create run records dir: %w", err)
	}
	exited, err := spawnSupervisor(o.SuperviseOptions)
	if err != nil {
		return Record{}, err
	}
	return awaitUI(ctx, awaitOptions{dir: o.Dir, id: o.ID, timeout: o.Timeout, exited: exited})
}

// spawnSupervisor starts the supervisor detached; exited receives its exit
// while this process lives, so one that dies before its record is not waited
// on for the whole timeout.
func spawnSupervisor(o SuperviseOptions) (<-chan error, error) {
	logFile, err := os.OpenFile(filepath.Join(o.Dir, o.ID+".log"), os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o600)
	if err != nil {
		return nil, fmt.Errorf("open run log: %w", err)
	}
	defer logFile.Close()
	argv := SuperviseArgv(o)
	cmd := exec.Command(argv[0], argv[1:]...)
	cmd.Stdout, cmd.Stderr = logFile, logFile
	cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
	if err := cmd.Start(); err != nil {
		return nil, fmt.Errorf("start the run supervisor: %w", err)
	}
	exited := make(chan error, 1)
	go func() { exited <- cmd.Wait() }()
	return exited, nil
}

type awaitOptions struct {
	dir, id string
	timeout time.Duration
	exited  <-chan error
}

// awaitUI polls the run's record until its UI serves, or fails with the
// log's tail once the run exited, its supervisor died or timeout passed. A
// failure returns the last record read, zero when the supervisor wrote none,
// so the caller knows whether a supervisor owns the run's private dir.
func awaitUI(ctx context.Context, o awaitOptions) (Record, error) {
	deadline := time.NewTimer(o.timeout)
	defer deadline.Stop()
	tick := time.NewTicker(pollInterval)
	defer tick.Stop()
	logPath := filepath.Join(o.dir, o.id+".log")
	var last Record
	for {
		if record, err := ReadRecord(o.dir, o.id, Alive); err == nil {
			last = record
		}
		switch last.State {
		case StateRunning:
			return last, nil
		case StateExited, StateLost:
			return last, fmt.Errorf("detached fixture run %s %s before serving its UI:\n%s", o.id, last.State, LogTail(logPath, 30))
		}
		select {
		case err := <-o.exited:
			if last.PID == 0 {
				return last, fmt.Errorf("the run supervisor exited before recording run %s (%v):\n%s", o.id, err, LogTail(logPath, 30))
			}
		case <-deadline.C:
			return last, fmt.Errorf("detached fixture run %s did not serve its UI within %s; it may still be starting (gavel fixtures --remote <runner> --attach=%s):\n%s", o.id, o.timeout, o.id, LogTail(logPath, 30))
		case <-ctx.Done():
			return last, context.Cause(ctx)
		case <-tick.C:
		}
	}
}

// Stop sends the run's supervisor SIGTERM, which stops the fixture
// gracefully, and returns its record once it exited or wait passed; a run
// that is no longer live is returned as is.
func Stop(ctx context.Context, dir, id string, wait time.Duration) (Record, error) {
	record, err := ReadRecord(dir, id, Alive)
	if err != nil || (record.State != StateRunning && record.State != StateStarting) {
		return record, err
	}
	if err := syscall.Kill(record.PID, syscall.SIGTERM); err != nil {
		return record, fmt.Errorf("stop detached fixture run %s (pid %d): %w", id, record.PID, err)
	}
	deadline := time.Now().Add(wait)
	for time.Now().Before(deadline) {
		select {
		case <-ctx.Done():
			return record, context.Cause(ctx)
		case <-time.After(pollInterval):
		}
		if record, err = ReadRecord(dir, id, Alive); err != nil || record.State == StateExited || record.State == StateLost {
			return record, err
		}
	}
	return record, nil
}
