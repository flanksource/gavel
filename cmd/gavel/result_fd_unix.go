//go:build unix

package main

import (
	"fmt"
	"os"

	"golang.org/x/sys/unix"
)

// openResultFD adopts the --result-fd pipe a `gavel ssh serve` runner passed
// down; nil when fd is 0. It is marked close-on-exec at once, so the
// subprocesses the run starts cannot hold the pipe open after the result.
func openResultFD(fd int) (*os.File, error) {
	if fd == 0 {
		return nil, nil
	}
	if _, err := unix.FcntlInt(uintptr(fd), unix.F_GETFD, 0); err != nil {
		return nil, fmt.Errorf("--result-fd %d is not an open file: %w", fd, err)
	}
	unix.CloseOnExec(fd)
	return os.NewFile(uintptr(fd), "gavel-result-fd"), nil
}
