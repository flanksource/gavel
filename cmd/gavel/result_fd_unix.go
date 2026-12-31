//go:build unix

package main

import (
	"fmt"
	"os"

	"golang.org/x/sys/unix"
)

// openInheritedFD adopts a pipe that a `gavel ssh serve` runner passed down with
// flag; nil when fd is 0. It is marked close-on-exec at once, so the subprocesses
// the run starts cannot hold it open after the run closed it.
func openInheritedFD(flag string, fd int) (*os.File, error) {
	if fd == 0 {
		return nil, nil
	}
	if _, err := unix.FcntlInt(uintptr(fd), unix.F_GETFD, 0); err != nil {
		return nil, fmt.Errorf("--%s %d is not an open file: %w", flag, fd, err)
	}
	unix.CloseOnExec(fd)
	return os.NewFile(uintptr(fd), "gavel-"+flag), nil
}
