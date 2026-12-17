package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"runtime"
	"syscall"
	"time"

	"github.com/flanksource/commons/logger"
)

const menuBarBinary = "gavel-menu-bar"

// Prefer the companion installed alongside Gavel, including unpacked releases.
func menuBarPath() (string, error) {
	if runtime.GOOS != "darwin" {
		return "", fmt.Errorf("%s requires macOS", menuBarBinary)
	}
	self, err := os.Executable()
	if err != nil {
		return "", err
	}
	return lookupMenuBar(filepath.Dir(self))
}

func lookupMenuBar(dir string) (string, error) {
	sibling := filepath.Join(dir, menuBarBinary)
	if path, err := exec.LookPath(sibling); err == nil {
		return path, nil
	}
	return exec.LookPath(menuBarBinary)
}

func serveWithMenuBar(ctx context.Context, dashboardURL string) error {
	path, err := menuBarPath()
	if err != nil {
		if runtime.GOOS == "darwin" && !errors.Is(err, exec.ErrNotFound) {
			return fmt.Errorf("locate %s: %w", menuBarBinary, err)
		}
		logger.Warnf("--menu-bar ignored: %v", err)
		<-ctx.Done()
		return nil
	}

	ctx, stop := signal.NotifyContext(ctx, os.Interrupt, syscall.SIGTERM, syscall.SIGHUP)
	defer stop()
	cmd := exec.CommandContext(ctx, path, "--url", dashboardURL)
	cmd.Stdout, cmd.Stderr = os.Stdout, os.Stderr
	cmd.Cancel = func() error { return cmd.Process.Signal(syscall.SIGTERM) }
	cmd.WaitDelay = 5 * time.Second
	if err := cmd.Run(); err != nil && ctx.Err() == nil {
		return fmt.Errorf("run %s: %w", menuBarBinary, err)
	}
	return nil
}
