package fixtures

import (
	"fmt"
	"os"

	"golang.org/x/sys/unix"
)

// WorkerStdioFlag runs WorkerCommand over stdio (WorkerStdIO) rather than
// fds 3 and 4, which cannot cross a docker or kubernetes exec.
const WorkerStdioFlag = "--stdio"

// WorkerStdIO is the worker protocol of a process started as WorkerCommand
// WorkerStdioFlag: the request and then the parent's answers on stdin, events
// on stdout. Once it holds stdout, fd 1 is pointed at stderr, so output a step
// writes to fd 1 cannot corrupt the event stream.
func WorkerStdIO() (WorkerIO, error) {
	protocol, err := unix.Dup(int(os.Stdout.Fd()))
	if err != nil {
		return WorkerIO{}, fmt.Errorf("fixture worker: duplicate stdout: %w", err)
	}
	if err := unix.Dup2(int(os.Stderr.Fd()), int(os.Stdout.Fd())); err != nil {
		_ = unix.Close(protocol)
		return WorkerIO{}, fmt.Errorf("fixture worker: point stdout at stderr: %w", err)
	}
	return WorkerIO{Input: os.Stdin, Output: os.NewFile(uintptr(protocol), "fixture-worker-protocol"), Stdio: true}, nil
}
