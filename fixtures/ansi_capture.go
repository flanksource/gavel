package fixtures

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	osExec "os/exec"
	"strings"
	"sync"
	"time"

	"github.com/creack/pty"
	cexec "github.com/flanksource/clicky/exec"

	"github.com/flanksource/gavel/processruntime"
	"github.com/flanksource/gavel/slots"
)

// defaultCastBytes and maxCastEvents bound a capture. A command in a redraw
// loop emits megabytes a second, and the artifact is diagnostic evidence rather
// than an archive: past these the events stop accumulating and Truncated says
// so. Screen tracking continues, so the final state stays true.
const (
	defaultCastBytes = 4 << 20
	maxCastEvents    = 20000
)

const captureCancelGrace = 5 * time.Second

// CaptureOptions configures an ANSI/PTY capture. Width and Height are both the
// pseudo-terminal dimensions the command sees and the viewport dimensions used
// by settled snapshots. SnapshotInterval controls how often the live viewport
// is appended to the snapshot timeline.
type CaptureOptions struct {
	Runtime          processruntime.Options
	Context          context.Context
	Width, Height    int
	SnapshotInterval time.Duration
	Command          []string
	// BaseEnv is the command's exact environment, before the runtime's env
	// and Env are set over it; nil inherits gavel's own.
	BaseEnv map[string]string
	Env     []string // extra env, set over BaseEnv and the runtime's env
	// Output, when set, receives every byte the command writes to the PTY as
	// it is read, such as a terminal trace's writer.
	Output io.Writer
	// Dir is the working directory of the command. Empty inherits gavel's,
	// which is almost never what a fixture wants.
	Dir string
	// Snapshots turns on settled-screen tracking: the snapshot timeline, the
	// final screen, its duplicate lines and MaxLineWidth. It is off by default
	// because settling the screen on every chunk and every tick is the expensive
	// half of a capture, and a fixture that only asked for `terminal: pty` wants
	// the output stream, not an analysis of it.
	Snapshots bool
	// MaxBytes caps the recorded event stream. Zero uses defaultCastBytes.
	MaxBytes int64
	// Input scripts the session: each item waits for its expectation and then
	// types into the terminal. With a script the capture also answers the
	// terminal queries a TUI sends, as a real terminal would.
	Input []PTYInput
}

// Event is a single asciinema-v2 output event. It marshals to the canonical
// [time_seconds, "o", data] triple so captures replay in asciinema players.
type Event struct {
	Time float64
	Data string
}

func (e Event) MarshalJSON() ([]byte, error) {
	return json.Marshal([]any{e.Time, "o", e.Data})
}

// Snapshot is the width- and height-bounded settled screen at a point in time.
type Snapshot struct {
	TMs    int64  `json:"t_ms"`
	Screen string `json:"screen"`
}

// FinalState is the visible viewport at end of stream plus the duplicate-line
// report — duplicates are the tell-tale of a redraw that left stale content.
type FinalState struct {
	Screen     string    `json:"screen"`
	Duplicates []DupLine `json:"duplicates"`
}

// Capture is the full record of a PTY run: asciinema-compatible timed events
// plus a timeline of settled-screen snapshots.
type Capture struct {
	Version      int        `json:"version"`
	Width        int        `json:"width"`
	Height       int        `json:"height"`
	Command      []string   `json:"command"`
	ExitCode     int        `json:"exit_code"`
	DurationMs   int64      `json:"duration_ms"`
	Events       []Event    `json:"events"`
	Snapshots    []Snapshot `json:"snapshots"`
	Final        FinalState `json:"final"`
	Truncated    bool       `json:"truncated,omitempty"`
	raw          string
	maxLineWidth int
	timeout      error
}

// TimeoutError is set when the runtime timeout stopped the command, which may
// still have exited 0.
func (c *Capture) TimeoutError() error { return c.timeout }

// MaxLineWidth returns the widest unwrapped line in the final terminal state.
func (c *Capture) MaxLineWidth() int { return c.maxLineWidth }

// Raw is the output stream as the child wrote it, escape sequences and all —
// the merged stdout+stderr a PTY presents. Unlike Events it is never truncated,
// because it is what a fixture's assertions run against.
func (c *Capture) Raw() string { return c.raw }

// CaptureANSI runs opts.Command under a PTY of the given size, recording every
// output chunk as a timed asciinema event and settling the screen on a fixed
// interval. Stdout and stderr are merged onto the single PTY exactly as a real
// terminal presents them.
func CaptureANSI(opts CaptureOptions) (*Capture, error) {
	if len(opts.Command) == 0 {
		return nil, fmt.Errorf("ansi capture: command is required")
	}
	if opts.Width <= 0 || opts.Height <= 0 {
		return nil, fmt.Errorf("ansi capture: width and height must be > 0 (got %dx%d)", opts.Width, opts.Height)
	}
	if err := ValidatePTYInput(opts.Input); err != nil {
		return nil, fmt.Errorf("ansi capture: %w", err)
	}
	if opts.SnapshotInterval <= 0 {
		opts.SnapshotInterval = 100 * time.Millisecond
	}

	ctx := opts.Context
	if ctx == nil {
		ctx = context.Background()
	}
	if err := ctx.Err(); err != nil {
		return nil, fmt.Errorf("ansi capture: %w", err)
	}
	process := cexec.NewExec(opts.Command[0], opts.Command[1:]...)
	if opts.BaseEnv != nil {
		process.WithExactEnv(opts.BaseEnv)
	}
	if err := opts.Runtime.Apply(process); err != nil {
		return nil, err
	}
	errTimeout := fmt.Errorf("command timed out after %v", process.Timeout)
	if opts.Runtime.Slots.Enabled() && process.Timeout > 0 {
		var cancel context.CancelFunc
		ctx, cancel = slots.Timeout(ctx, slots.TimeoutOptions{Limits: opts.Runtime.Slots, Duration: process.Timeout, Cause: errTimeout})
		defer cancel()
	}
	cmd, err := process.PrepareCommand()
	if err != nil {
		return nil, err
	}
	cmd.Dir = opts.Dir
	cmd.Env = append(cmd.Env, opts.Env...)
	cmd.Env = ensureEnv(cmd.Env, "CLICKY_FORCE_INTERACTIVE", "1")
	cmd.Env = ensureEnv(cmd.Env, "TERM", "xterm-256color")

	ptmx, err := pty.StartWithSize(cmd, &pty.Winsize{Rows: uint16(opts.Height), Cols: uint16(opts.Width)})
	if err != nil {
		return nil, fmt.Errorf("ansi capture: start pty: %w", err)
	}
	defer ptmx.Close()
	// Keep the watcher alive through cmd.Wait(), not just PTY EOF. A child can
	// close its terminal then sleep; read returns while the process is still
	// running, and the fixture timeout must still be able to kill it.
	waitDone := make(chan struct{})
	go watchCapture(ctx, cmd, ptmx, waitDone)
	opts.Context = ctx
	return collectANSI(opts, ptmx, func() (int, error) {
		exitCode := 0
		werr := cmd.Wait()
		close(waitDone)
		if werr != nil {
			ee, ok := werr.(*osExec.ExitError)
			if !ok {
				return 0, fmt.Errorf("ansi capture: wait for %q: %w", opts.Command[0], werr)
			}
			exitCode = ee.ExitCode()
		}
		return exitCode, nil
	}, errTimeout)
}

func watchCapture(ctx context.Context, cmd *osExec.Cmd, ptmx *os.File, waitDone <-chan struct{}) {
	select {
	case <-ctx.Done():
		_ = cmd.Process.Signal(os.Interrupt)
		// Closing the PTY releases the read loop so its sole cmd.Wait call can
		// observe graceful exit or the force-kill below.
		_ = ptmx.Close()
	case <-waitDone:
		return
	}

	timer := time.NewTimer(captureCancelGrace)
	defer timer.Stop()
	select {
	case <-waitDone:
	case <-timer.C:
		_ = cmd.Process.Kill()
		<-waitDone
	}
}

func collectANSI(opts CaptureOptions, ptmx *os.File, wait func() (int, error), errTimeout error) (*Capture, error) {
	var (
		mu        sync.Mutex
		viewport  = newANSIScreen(opts.Width, opts.Height)
		unwrapped = newANSIScreen(0, 0)
		raw       strings.Builder
		events    []Event
		snaps     []Snapshot
	)
	start := time.Now()

	done := make(chan struct{})
	var wg sync.WaitGroup
	if opts.Snapshots {
		wg.Add(1)
		go func() {
			defer wg.Done()
			ticker := time.NewTicker(opts.SnapshotInterval)
			defer ticker.Stop()
			for {
				select {
				case <-done:
					return
				case <-ticker.C:
					mu.Lock()
					snaps = append(snaps, Snapshot{
						TMs:    time.Since(start).Milliseconds(),
						Screen: viewport.String(),
					})
					mu.Unlock()
				}
			}
		}()
	}

	maxBytes := opts.MaxBytes
	if maxBytes <= 0 {
		maxBytes = defaultCastBytes
	}
	var truncated bool
	outputErr, inputDone, queryErr := readCapture(opts, ptmx, func(data []byte) {
		mu.Lock()
		// raw is never capped: it is the fixture's stdout, and silently
		// dropping bytes an assertion is written against would be worse than
		// a large artifact. The caps below bound only the timed event stream,
		// and screen tracking sees every byte either way.
		raw.Write(data)
		if opts.Snapshots {
			viewport.Write(data)
			unwrapped.Write(data)
		}
		if int64(raw.Len()) > maxBytes || len(events) >= maxCastEvents {
			truncated = true
		} else {
			events = append(events, Event{Time: time.Since(start).Seconds(), Data: string(data)})
		}
		mu.Unlock()
	})
	close(done)
	wg.Wait()
	exitCode, err := wait()
	if err != nil {
		return nil, err
	}
	if outputErr != nil {
		return nil, fmt.Errorf("ansi capture: output: %w", outputErr)
	}
	if err := errors.Join(<-inputDone, queryErr); err != nil {
		return nil, fmt.Errorf("ansi capture: %w", err)
	}

	elapsedMs := time.Since(start).Milliseconds()
	capture := &Capture{
		Version:    2,
		Width:      opts.Width,
		Height:     opts.Height,
		Command:    opts.Command,
		ExitCode:   exitCode,
		DurationMs: elapsedMs,
		Events:     events,
		Truncated:  truncated,
		raw:        raw.String(),
	}
	if cause := context.Cause(opts.Context); errors.Is(cause, errTimeout) {
		capture.timeout = cause
	}
	if opts.Snapshots {
		final := viewport.String()
		capture.Snapshots = append(snaps, Snapshot{TMs: elapsedMs, Screen: final})
		capture.maxLineWidth = unwrapped.MaxLineWidth()
		capture.Final = FinalState{Screen: final, Duplicates: duplicateSettledLines(final)}
	}
	return capture, nil
}

func readCapture(opts CaptureOptions, ptmx *os.File, record func([]byte)) (error, <-chan error, error) {
	// outputErr is the first write Output refused; the read loop goes on, so
	// the command is never stalled, and the capture then fails.
	var outputErr error

	var script *ptyScript
	inputDone := make(chan error, 1)
	if len(opts.Input) > 0 {
		script = newPTYScript(opts.Input, ptmx)
		go func() { inputDone <- script.Run() }()
	} else {
		inputDone <- nil
	}
	var queryErr error

	buf := make([]byte, 4096)
	for {
		n, rerr := ptmx.Read(buf)
		if n > 0 {
			if opts.Output != nil && outputErr == nil {
				_, outputErr = opts.Output.Write(buf[:n])
			}
			if script != nil && queryErr == nil {
				queryErr = script.feed(buf[:n])
			}
			record(buf[:n])
		}
		if rerr != nil {
			// EOF/EIO on the master once the child exits is expected.
			break
		}
	}
	if script != nil {
		script.close()
	}
	return outputErr, inputDone, queryErr
}

func ensureEnv(env []string, key, val string) []string {
	prefix := key + "="
	for _, e := range env {
		if strings.HasPrefix(e, prefix) {
			return env
		}
	}
	return append(env, prefix+val)
}
