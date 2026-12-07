package lint

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"time"

	"github.com/flanksource/commons/logger"
	deps "github.com/flanksource/deps"
	"github.com/flanksource/gavel/internal/safefs"
	"github.com/flanksource/gavel/sdk/status"
	"github.com/flanksource/gavel/workspace"
	"github.com/gofrs/flock"
)

const golangciLintVersion = "v2.15.0"

var installGolangciLint = deps.InstallWithContext

func resolveGolangciLint(ctx context.Context, gitRoot string, hasDirectConfig, dryRun bool) (string, string, error) {
	if ctx == nil {
		ctx = context.Background()
	}
	name := executableFileName("golangci-lint")
	projectBinary := filepath.Join(gitRoot, workspace.StateDirName, name)
	if info, err := os.Stat(projectBinary); err == nil && !info.IsDir() {
		if dryRun || validateExecutable(ctx, projectBinary) == nil {
			return projectBinary, "", nil
		}
		logger.Warnf("Ignoring stale golangci-lint binary at %s; it could not be executed", projectBinary)
	}
	if !hasDirectConfig {
		return "", "not found on PATH", nil
	}
	cache, err := status.CacheDir()
	if err != nil {
		return "", "", err
	}
	root := filepath.Join(cache, "deps")
	path := filepath.Join(root, "bin", "golangci-lint", golangciLintVersion, runtime.GOOS+"-"+runtime.GOARCH, name)
	if dryRun {
		return path, "", nil
	}
	if err := ensureGolangciLint(ctx, path, filepath.Join(root, "cache")); err != nil {
		return "", "", fmt.Errorf("prepare golangci-lint %s: %w", golangciLintVersion, err)
	}
	return path, "", nil
}

func ensureGolangciLint(ctx context.Context, path, downloadCache string) error {
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	lock := flock.New(path + ".lock")
	defer lock.Close()
	if acquired, err := lock.TryLockContext(ctx, 100*time.Millisecond); err != nil {
		return err
	} else if !acquired {
		return fmt.Errorf("unable to acquire tool cache lock %s", path)
	}
	if _, err := os.Stat(path); err == nil {
		if err := validateExecutable(ctx, path); err == nil {
			return nil
		}
		logger.Warnf("Replacing invalid golangci-lint binary at %s", path)
	} else if !errors.Is(err, os.ErrNotExist) {
		return err
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	return installCachedGolangciLint(ctx, path, downloadCache)
}

func installCachedGolangciLint(ctx context.Context, path, downloadCache string) (err error) {
	dir := filepath.Dir(path)
	stage, err := os.MkdirTemp(dir, ".install-")
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, safefs.SafeRemove(stage, safefs.RemoveContext{AllowedRoot: dir})) }()
	if _, err := installGolangciLint(ctx, "golangci-lint", golangciLintVersion, deps.WithBinDir(stage), deps.WithCacheDir(downloadCache)); err != nil {
		return err
	}
	binary := filepath.Join(stage, filepath.Base(path))
	if err := validateExecutable(ctx, binary); err != nil {
		return fmt.Errorf("validate installed binary %s: %w", binary, err)
	}
	return os.Rename(binary, path)
}

func validateExecutable(ctx context.Context, path string) error {
	checkCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	return exec.CommandContext(checkCtx, path, "--version").Run()
}
