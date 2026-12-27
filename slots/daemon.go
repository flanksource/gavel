package slots

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net"
	"os"
	"os/signal"
	"path/filepath"
	"strconv"
	"sync/atomic"
	"syscall"
	"time"

	"github.com/flanksource/commons/logger"
	"github.com/gofrs/flock"
)

// DaemonEnv names the cache directory a gavel binary started as the slots
// daemon serves. Any gavel binary can become the daemon, so a sandboxed
// client never has to locate a particular executable.
const DaemonEnv = "GAVEL_SLOTS_DAEMON"

// daemonProtocol changes whenever pressureSample does; a client replaces a
// daemon speaking another protocol, since it was started from an older binary.
const daemonProtocol = 2

var errDaemonProtocol = errors.New("slots daemon protocol mismatch")

// maxSocketPath is the smallest sun_path across supported platforms (darwin).
const maxSocketPath = 104

var ErrDaemonRunning = errors.New("slots daemon already running")

type daemonRequest struct {
	Protocol int    `json:"protocol"`
	Op       string `json:"op"`
}

type daemonResponse struct {
	Protocol int             `json:"protocol"`
	Sample   *pressureSample `json:"sample,omitempty"`
	Error    string          `json:"error,omitempty"`
	Started  time.Time       `json:"started,omitzero"`
	// Requests counts every request this daemon answered, this one included.
	Requests uint64 `json:"requests,omitempty"`
}

type DaemonState struct {
	// Running means a daemon holds daemon.lock, whether or not this process
	// can reach its socket.
	Running bool `json:"running"`
	PID     int  `json:"pid,omitempty"`
	// Command is the daemon's command line; ProcessError explains a lookup
	// the caller's sandbox or permissions refused.
	Command      string `json:"command,omitempty"`
	ProcessError string `json:"process_error,omitempty"`
	// Reachable is whether this process could connect to the socket;
	// ConnectError is why not, typically a sandbox denying AF_UNIX connect.
	Reachable    bool      `json:"reachable"`
	ConnectError string    `json:"connect_error,omitempty"`
	Started      time.Time `json:"started,omitzero"`
	Requests     uint64    `json:"requests,omitempty"`
	Socket       string    `json:"socket"`
	Log          string    `json:"log"`
	// Host is the reading the daemon took for this status request.
	Host *HostSample `json:"host,omitempty"`
	// ProbeError is set when the daemon listens but cannot read host
	// pressure, as when it was started inside a sandbox.
	ProbeError string `json:"probe_error,omitempty"`
	// Pressure is the adaptive admission every gavel process shares, as of
	// its last sample; SampleAge says how stale it is.
	Pressure *PressureStatus `json:"pressure,omitempty"`
	Backoff  *DaemonBackoff  `json:"backoff,omitempty"`
}

type HostSample struct {
	// CPULoad is the one-minute load average per logical CPU.
	CPULoad float64 `json:"cpu_load"`
	// MemoryLevel is the kernel's memory-pressure level on macOS: normal,
	// warning or critical.
	MemoryLevel string `json:"memory_level,omitempty"`
	// MemoryHeadroom is the available fraction of memory, read on Linux.
	MemoryHeadroom *float64 `json:"memory_headroom,omitempty"`
}

func (s pressureSample) host() *HostSample {
	return &HostSample{CPULoad: s.CPULoad, MemoryLevel: s.MemoryLevel, MemoryHeadroom: s.Headroom}
}

type daemonServer struct {
	probe    func(context.Context) (pressureSample, error)
	started  time.Time
	requests atomic.Uint64
}

func newDaemonServer() *daemonServer {
	return &daemonServer{probe: timedProbe, started: time.Now().UTC()}
}

type DaemonOptions struct {
	Cache string
	// Stdio serves one session over stdin and stdout instead of the socket.
	Stdio bool
	// CheckSocket is how often the daemon looks whether its socket is still there,
	// or 0 for every 30 seconds.
	CheckSocket time.Duration
}

// DaemonSocket is where the machine's slots daemon for cache listens.
func DaemonSocket(cache string) string { return filepath.Join(cache, "slots", "daemon.sock") }

// DaemonLock is locked by the running daemon and holds its PID.
func DaemonLock(cache string) string { return filepath.Join(cache, "slots", "daemon.lock") }

// ServeDaemon samples host pressure on behalf of clients that cannot, such as
// processes in a sandbox that denies the macOS memory-pressure sysctls.
func ServeDaemon(ctx context.Context, opts DaemonOptions) error {
	server := newDaemonServer()
	if opts.Stdio {
		return server.serve(ctx, os.Stdin, os.Stdout)
	}
	socket := DaemonSocket(opts.Cache)
	if len(socket) >= maxSocketPath {
		return fmt.Errorf("slots daemon socket path %s is %d bytes, the limit is %d", socket, len(socket), maxSocketPath-1)
	}
	if err := os.MkdirAll(filepath.Dir(socket), 0o700); err != nil {
		return err
	}
	lock := flock.New(DaemonLock(opts.Cache))
	locked, err := lock.TryLock()
	if err != nil {
		return fmt.Errorf("lock slots daemon: %w", err)
	}
	if !locked {
		return fmt.Errorf("%w for %s", ErrDaemonRunning, opts.Cache)
	}
	defer func() { _ = lock.Close() }()
	if err := os.WriteFile(lock.Path(), []byte(strconv.Itoa(os.Getpid())+"\n"), 0o600); err != nil {
		return err
	}
	if err := os.Remove(socket); err != nil && !errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("remove stale slots daemon socket: %w", err)
	}
	listener, err := net.ListenUnix("unix", &net.UnixAddr{Name: socket, Net: "unix"})
	if err != nil {
		return fmt.Errorf("listen on slots daemon socket: %w", err)
	}
	own, err := os.Lstat(socket)
	if err != nil {
		return errors.Join(fmt.Errorf("read slots daemon socket: %w", err), listener.Close())
	}
	ctx, unreachable := context.WithCancel(ctx)
	defer unreachable()
	go watchSocket(ctx, socket, own, cmp.Or(opts.CheckSocket, 30*time.Second), func() {
		logger.Infof("Slots daemon %d exits: %s is gone", os.Getpid(), socket)
		// Another daemon may have a socket there now.
		listener.SetUnlinkOnClose(false)
		unreachable()
	})
	stop := context.AfterFunc(ctx, func() { _ = listener.Close() })
	defer stop()
	defer func() { _ = listener.Close() }()
	logger.Infof("Slots daemon %d listening on %s", os.Getpid(), socket)
	for {
		conn, err := listener.Accept()
		if err != nil {
			if ctx.Err() != nil {
				return nil
			}
			return fmt.Errorf("accept slots daemon client: %w", err)
		}
		go func() {
			defer func() { _ = conn.Close() }()
			if err := server.serve(ctx, conn, conn); err != nil {
				logger.Warnf("Slots daemon client: %v", err)
			}
		}()
	}
}

// watchSocket calls gone once path is no longer the socket that a daemon listens
// on. Nobody can reach the daemon then, so it has no reason to run: its directory
// was a temporary one, or another daemon has taken its place.
func watchSocket(ctx context.Context, path string, own os.FileInfo, every time.Duration, gone func()) {
	tick := time.NewTicker(every)
	defer tick.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-tick.C:
		}
		now, err := os.Lstat(path)
		if errors.Is(err, fs.ErrNotExist) || err == nil && !os.SameFile(own, now) {
			gone()
			return
		}
	}
}

// ServeDaemonFromEnv runs the daemon when this process was started as one,
// reporting whether it did. A daemon that loses the startup race exits cleanly.
func ServeDaemonFromEnv() (bool, error) {
	cache := os.Getenv(DaemonEnv)
	if cache == "" {
		return false, nil
	}
	if err := os.Unsetenv(DaemonEnv); err != nil {
		return true, err
	}
	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancel()
	err := ServeDaemon(ctx, DaemonOptions{Cache: cache})
	if errors.Is(err, ErrDaemonRunning) {
		return true, nil
	}
	return true, err
}

func (s *daemonServer) serve(ctx context.Context, in io.Reader, out io.Writer) error {
	decoder, encoder := json.NewDecoder(in), json.NewEncoder(out)
	for {
		var request daemonRequest
		if err := decoder.Decode(&request); err != nil {
			if errors.Is(err, io.EOF) {
				return nil
			}
			return fmt.Errorf("decode slots daemon request: %w", err)
		}
		response := daemonResponse{Protocol: daemonProtocol, Started: s.started, Requests: s.requests.Add(1)}
		switch {
		case request.Protocol != daemonProtocol:
			response.Error = fmt.Sprintf("slots daemon speaks protocol %d, the request uses %d", daemonProtocol, request.Protocol)
		case request.Op != "sample":
			response.Error = fmt.Sprintf("unknown slots daemon op %q", request.Op)
		default:
			sample, err := s.probe(ctx)
			if err != nil {
				response.Error = err.Error()
			} else {
				response.Sample = &sample
			}
		}
		if err := encoder.Encode(response); err != nil {
			return fmt.Errorf("write slots daemon response: %w", err)
		}
	}
}
