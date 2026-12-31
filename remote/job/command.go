package job

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net"
	"os"
	"os/exec"
	"slices"
	"syscall"
	"time"

	"github.com/flanksource/commons/logger"
)

// The child's inherited file descriptors: exec.Cmd.ExtraFiles start at 3.
const (
	UIListenerFD = 3 // the pre-bound UI listener
	ResultFD     = 4 // the write end of the result pipe
	UsageFD      = 5 // the write end of the usage pipe, for a job with ReportUsage
)

// ChildStopGrace is how long a cancelled child gets after SIGTERM before it is killed.
const ChildStopGrace = 30 * time.Second

// CommandSpec is one gavel child a runner starts. RunCommand closes
// ExtraFiles once the child has started (or failed to), so a result pipe
// reaches EOF when the child closes its end.
type CommandSpec struct {
	Dir        string
	Args       []string // Args[0] is the gavel binary
	Env        []string
	ExtraFiles []*os.File
	Stdout     io.Writer
	Stderr     io.Writer
}

// RunCommand runs the child in its own process group, returning its exit
// code. A cancelled ctx stops the group (stopChildGroup); a child that then
// exits normally reports its own code. A child that did not exit normally
// (killed by a signal, failed to start) is an error. The child's output
// reaches Stdout and Stderr through pipes that outlive it (childOutput).
func RunCommand(ctx context.Context, spec CommandSpec) (int, error) {
	cmd := exec.Command(spec.Args[0], spec.Args[1:]...)
	cmd.Dir, cmd.Env, cmd.ExtraFiles = spec.Dir, spec.Env, spec.ExtraFiles
	startErr := childProcessGroup(cmd)
	var stdoutDrained, stderrDrained <-chan struct{}
	if startErr == nil {
		cmd.Stdout, stdoutDrained, startErr = pipeOutput(spec.Stdout)
	}
	if startErr == nil {
		cmd.Stderr, stderrDrained, startErr = pipeOutput(spec.Stderr)
	}
	if startErr == nil {
		startErr = cmd.Start()
	}
	// The child holds its own copies now: closing ours lets the output drain.
	closeErr := CloseFiles(append(slices.Clone(spec.ExtraFiles), outputFiles(cmd)...))
	if startErr != nil {
		return 0, errors.Join(fmt.Errorf("start %s %s: %w", spec.Args[0], spec.Args[1], startErr), closeErr)
	}
	childExited := stopChildGroup(ctx, cmd.Process.Pid)
	waitErr := cmd.Wait()
	stopErr := childExited()
	awaitDrained(ChildStopGrace, stdoutDrained, stderrDrained)
	if state := cmd.ProcessState; state != nil && state.Exited() {
		return state.ExitCode(), errors.Join(closeErr, stopErr)
	}
	return 0, errors.Join(fmt.Errorf("%s %s: %w", spec.Args[0], spec.Args[1], waitErr), closeErr, stopErr)
}

// outputFiles are the pipe write ends RunCommand gave the child as stdout and stderr.
func outputFiles(cmd *exec.Cmd) []*os.File {
	var files []*os.File
	for _, w := range []io.Writer{cmd.Stdout, cmd.Stderr} {
		if f, ok := w.(*os.File); ok && f != nil {
			files = append(files, f)
		}
	}
	return files
}

// CloseFiles closes every file, joining their errors.
func CloseFiles(files []*os.File) error {
	var errs []error
	for _, f := range files {
		errs = append(errs, f.Close())
	}
	return errors.Join(errs...)
}

// childOutput copies a child's output on. Once the destination stops taking
// it (the client went away) the rest is read and discarded: the child never
// writes to a closed pipe, so it lives on to handle SIGTERM and stop its own
// subprocesses instead of dying of SIGPIPE.
type childOutput struct {
	to     io.Writer
	closed bool
}

func (o *childOutput) Write(p []byte) (int, error) {
	if !o.closed {
		if _, err := o.to.Write(p); err != nil {
			o.closed = true
			logger.Infof("gavel job: child output no longer reaches the client (%v); discarding the rest", err)
		}
	}
	return len(p), nil
}

// pipeOutput returns the write end of a pipe for the child's stdout or stderr,
// copied to w until every holder of the write end has closed it; drained is
// closed then.
func pipeOutput(w io.Writer) (writeEnd *os.File, drained <-chan struct{}, err error) {
	r, writeEnd, err := os.Pipe()
	if err != nil {
		return nil, nil, fmt.Errorf("child output pipe: %w", err)
	}
	done := make(chan struct{})
	go func() {
		defer close(done)
		if _, err := io.Copy(&childOutput{to: w}, r); err != nil {
			logger.Infof("gavel job: read child output: %v", err)
		}
		if err := r.Close(); err != nil {
			logger.Infof("gavel job: close child output: %v", err)
		}
	}()
	return writeEnd, done, nil
}

// awaitDrained waits for the child's output to drain. A process outside the
// child's group that still holds the output is not waited on past grace.
func awaitDrained(grace time.Duration, drained ...<-chan struct{}) {
	deadline := time.After(grace)
	for _, done := range drained {
		select {
		case <-done:
		case <-deadline:
			logger.Infof("gavel job: child output still open %s after the child exited; no longer waiting for it", grace)
			return
		}
	}
}

// stopChildGroup stops the process group the child leads once ctx ends:
// SIGTERM, then SIGKILL after ChildStopGrace if the child is still running.
// The returned func is called once the child has exited; for a stopped child
// it SIGKILLs whatever is left of the group, so no grandchild outlives the run.
func stopChildGroup(ctx context.Context, pid int) (childExited func() error) {
	exited := make(chan struct{})
	result := make(chan error, 1)
	go func() {
		select {
		case <-exited:
			result <- nil
			return
		case <-ctx.Done():
		}
		termErr := signalChildGroup(pid, syscall.SIGTERM)
		select {
		case <-exited:
		case <-time.After(ChildStopGrace):
			logger.Infof("gavel job: child %d still running %s after SIGTERM; killing its process group", pid, ChildStopGrace)
		}
		result <- errors.Join(termErr, signalChildGroup(pid, syscall.SIGKILL))
	}()
	return func() error {
		close(exited)
		return <-result
	}
}

// ListenUI pre-binds a child's UI listener on host and returns it as a file
// to pass down, with its port.
func ListenUI(host string) (*os.File, int, error) {
	ln, err := net.Listen("tcp", net.JoinHostPort(host, "0"))
	if err != nil {
		return nil, 0, fmt.Errorf("bind UI listener: %w", err)
	}
	defer ln.Close()
	file, err := ln.(*net.TCPListener).File()
	if err != nil {
		return nil, 0, fmt.Errorf("UI listener file: %w", err)
	}
	return file, ln.Addr().(*net.TCPAddr).Port, nil
}

// MintToken is a fresh 256-bit bearer token, hex-encoded.
func MintToken() (string, error) {
	buf := make([]byte, 32)
	if _, err := rand.Read(buf); err != nil {
		return "", fmt.Errorf("mint UI token: %w", err)
	}
	return hex.EncodeToString(buf), nil
}
