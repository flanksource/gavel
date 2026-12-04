//go:build !unix

package main

import (
	"fmt"
	"os"
)

// openResultFD: --result-fd is set only by `gavel ssh serve`, which passes
// inherited fds on Unix alone.
func openResultFD(fd int) (*os.File, error) {
	if fd == 0 {
		return nil, nil
	}
	return nil, fmt.Errorf("--result-fd is not supported on this platform")
}
