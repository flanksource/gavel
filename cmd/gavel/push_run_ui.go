package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/flanksource/gavel/remote"
	"github.com/flanksource/gavel/workspace"
)

func pushRunDirs(dirs *workspace.Dirs, listenerFD, resultFD int) error {
	if listenerFD == 0 || resultFD == 0 {
		return nil
	}
	base, state := os.Getenv(remote.PushRunBaseEnv), os.Getenv(remote.PushRunStateEnv)
	if base == "" && state == "" {
		return nil
	}
	if !filepath.IsAbs(state) || !strings.HasPrefix(base, remote.HTTPRunPrefix) {
		return fmt.Errorf("invalid HTTPS push run directory or UI base")
	}
	dirs.StateRoot = state
	return nil
}
