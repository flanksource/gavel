//go:build unix

package serve

import (
	"errors"
	"fmt"
	"os/exec"
	"syscall"
)

// childProcessGroup makes the child lead its own process group, so stopping a
// run reaches every process it started in that group.
func childProcessGroup(cmd *exec.Cmd) error {
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	return nil
}

// signalChildGroup sends sig to the whole process group the child leads. A
// group that is already gone is not an error.
func signalChildGroup(pid int, sig syscall.Signal) error {
	if err := syscall.Kill(-pid, sig); err != nil && !errors.Is(err, syscall.ESRCH) {
		return fmt.Errorf("send %v to process group %d: %w", sig, pid, err)
	}
	return nil
}
