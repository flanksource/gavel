//go:build unix

package fixturerun

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"syscall"
	"time"

	"github.com/flanksource/gavel/internal/safefs"
)

// waitDelay bounds how long the supervisor waits for the fixture's output
// once it exited: a process it left behind may still hold the pipe.
const waitDelay = 10 * time.Second

// Alive reports whether the run's supervisor is still running. Where /proc
// is mounted it also checks the pid runs this run's supervisor, so a pid a
// restarted container reused is never taken for (or signalled as) the run.
func Alive(r Record) bool {
	if r.PID <= 0 {
		return false
	}
	if err := syscall.Kill(r.PID, 0); err != nil && !errors.Is(err, syscall.EPERM) {
		return false
	}
	cmdline, err := os.ReadFile(fmt.Sprintf("/proc/%d/cmdline", r.PID))
	if errors.Is(err, os.ErrNotExist) {
		_, procErr := os.Stat("/proc/self")
		return procErr != nil
	}
	return err == nil && bytes.Contains(cmdline, []byte("\x00--id\x00"+r.ID+"\x00"))
}

// Supervise runs o.Argv with its combined output in the run's log, keeping
// the run record current: its own pid, the UI port the output announces and
// the fixture's exit. ctx ending (the supervisor told to stop) sends the
// fixture SIGTERM, which gavel answers with a graceful stop that runs the
// fixture's teardown. Once the fixture exited the private dir is removed.
func Supervise(ctx context.Context, o SuperviseOptions) error {
	if len(o.Argv) == 0 {
		return fmt.Errorf("%s supervise: no fixture command after --", Command)
	}
	logPath := filepath.Join(o.Dir, o.ID+".log")
	record := &recordFile{dir: o.Dir}
	wd, err := os.Getwd()
	if err != nil {
		return err
	}
	record.update(func(r *Record) {
		*r = Record{ID: o.ID, Fixture: o.Argv[len(o.Argv)-1], Dir: wd, PID: os.Getpid(), Log: logPath, Private: o.Private, Started: time.Now().UTC()}
	})
	if err := record.failure(); err != nil {
		return err
	}
	code, runErr := superviseCommand(ctx, o.Argv, logPath, record)
	cleanupErr := removePrivate(o.Private)
	record.update(func(r *Record) {
		exited := time.Now().UTC()
		r.Exited = &exited
		if runErr != nil {
			r.Error = runErr.Error()
			return
		}
		r.ExitCode = &code
	})
	return errors.Join(runErr, cleanupErr, record.failure())
}

// superviseCommand runs argv to its exit and returns its exit code; err is a
// failure to run it at all.
func superviseCommand(ctx context.Context, argv []string, logPath string, record *recordFile) (int, error) {
	logFile, err := os.OpenFile(logPath, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o600)
	if err != nil {
		return 0, fmt.Errorf("open run log: %w", err)
	}
	defer logFile.Close()
	output := &runLog{file: logFile, onPort: func(port int) { record.update(func(r *Record) { r.Port = port }) }}
	cmd := exec.Command(argv[0], argv[1:]...)
	cmd.Stdout, cmd.Stderr, cmd.WaitDelay = output, output, waitDelay
	if err := cmd.Start(); err != nil {
		return 0, fmt.Errorf("start %s: %w", argv[0], err)
	}
	stopForward := context.AfterFunc(ctx, func() { _ = cmd.Process.Signal(syscall.SIGTERM) })
	defer stopForward()
	err = cmd.Wait()
	var exit *exec.ExitError
	if errors.As(err, &exit) {
		return exitCode(exit), nil
	}
	if errors.Is(err, exec.ErrWaitDelay) {
		return cmd.ProcessState.ExitCode(), nil
	}
	return 0, err
}

// exitCode is the fixture's exit code, 128+signal when a signal ended it.
func exitCode(exit *exec.ExitError) int {
	if status, ok := exit.Sys().(syscall.WaitStatus); ok && status.Signaled() {
		return 128 + int(status.Signal())
	}
	return exit.ExitCode()
}

func removePrivate(dir string) error {
	if dir == "" {
		return nil
	}
	// A run given no params and no connections never had its private dir created.
	if _, err := os.Lstat(dir); errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err := safefs.SafeRemove(dir, safefs.RemoveContext{AllowedRoot: filepath.Dir(dir)}); err != nil {
		return fmt.Errorf("remove the run's private dir %s: %w", dir, err)
	}
	return nil
}
