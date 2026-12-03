//go:build !unix

package serve

import (
	"errors"
	"os/exec"
	"syscall"
)

// childProcessGroup: a gavel-run child inherits its UI listener and result
// pipe as fds and runs in its own process group, both of which need Unix.
func childProcessGroup(*exec.Cmd) error {
	return errors.New("gavel-run needs a Unix runner")
}

func signalChildGroup(int, syscall.Signal) error {
	return errors.New("gavel-run needs a Unix runner")
}
