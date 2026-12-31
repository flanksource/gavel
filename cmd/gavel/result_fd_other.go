//go:build !unix

package main

import (
	"fmt"
	"os"
)

// openInheritedFD: only `gavel ssh serve` sets such a flag, which passes
// inherited fds on Unix alone.
func openInheritedFD(flag string, fd int) (*os.File, error) {
	if fd == 0 {
		return nil, nil
	}
	return nil, fmt.Errorf("--%s is not supported on this platform", flag)
}
