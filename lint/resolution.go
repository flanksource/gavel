package lint

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"

	"github.com/flanksource/gavel/lint/shims"
	"github.com/flanksource/gavel/linters"
	"github.com/flanksource/gavel/linters/tsc"
	"github.com/flanksource/gavel/utils"
	"github.com/flanksource/gavel/verify"
)

func resolveLintPath(workDir, value string) string {
	if value == "" || filepath.IsAbs(value) {
		return filepath.Clean(value)
	}

	candidates := make([]string, 0, 2)
	if workDir != "" {
		candidates = append(candidates, filepath.Join(workDir, value))
	}
	if gitRoot := utils.FindGitRoot(workDir); gitRoot != "" && gitRoot != workDir {
		candidates = append(candidates, filepath.Join(gitRoot, value))
	}

	for _, candidate := range candidates {
		if _, err := os.Stat(candidate); err == nil {
			return candidate
		}
	}
	if len(candidates) > 0 {
		return candidates[0]
	}
	return filepath.Clean(value)
}

// NormalizeRootArg promotes a single bare-directory positional arg to
// opts.WorkDir, but ONLY when the arg is outside any git repository. Inside a
// repo, project-root discovery is per-linter and is handled downstream by
// GroupFilesByGitRoot + resolveLinterInvocations (which walk up using each
// linter's ProjectRootMarkers), and post-run scope filtering is handled by
// FilterViolationsByUserScope. Promoting WorkDir + clearing Files would
// destroy both signals, so we leave them alone in the in-repo case.
func NormalizeRootArg(opts Options) (Options, error) {
	if err := opts.captureConfigDir(); err != nil {
		return opts, err
	}
	if opts.WorkDir != "" || len(opts.Files) != 1 {
		return opts, nil
	}

	candidate, err := filepath.Abs(opts.Files[0])
	if err != nil {
		return opts, err
	}
	info, err := os.Stat(candidate)
	if err != nil || !info.IsDir() {
		return opts, nil
	}

	if utils.FindGitRoot(candidate) != "" {
		return opts, nil
	}

	workDir := candidate
	if goModRoot := utils.FindNearestGoModRoot(candidate); goModRoot != "" {
		workDir = goModRoot
	}

	opts.WorkDir = workDir
	opts.Files = nil
	return opts, nil
}

func lintGitRoot(workDir string) string {
	if gitRoot := utils.FindGitRoot(workDir); gitRoot != "" {
		return gitRoot
	}
	return workDir
}

func executableFileName(name string) string {
	if runtime.GOOS == "windows" && filepath.Ext(name) != ".exe" {
		return name + ".exe"
	}
	return name
}

func (inv linterInvocation) resolveExecutable(ctx context.Context, gitRoot string, cfg verify.GavelConfig, dryRun bool) (string, string, error) {
	if adapter, ok := inv.linter.(*tsc.TSC); ok {
		if engine := cfg.Lint.Linters[adapter.Name()].Engine; engine != "" {
			inv.linter = &tsc.TSC{Engine: engine}
		}
	}
	return resolveLinterExecutable(ctx, inv.linter, gitRoot, inv.projectRoot, linterHasDirectConfig(inv.projectRoot, inv.linter), dryRun, inv.environment.Variables()["PATH"])
}

func resolveLinterExecutable(ctx context.Context, linter linters.Linter, gitRoot, projectRoot string, hasDirectConfig bool, dryRun bool, paths ...string) (string, string, error) {
	if linters.IsInProcess(linter) {
		return "", "", nil
	}
	if required, ok := linter.(linters.ExecutableRequired); ok && !required.RequiresExecutable() {
		return "", "", nil
	}
	candidates := []string{linter.Name()}
	if provider, ok := linter.(linters.ExecutableCandidateProvider); ok {
		if provided := provider.ExecutableCandidates(projectRoot); len(provided) > 0 {
			candidates = provided
		}
	}

	for _, candidate := range candidates {
		if path, err := shims.LookPath(candidate, paths...); err == nil {
			return path, "", nil
		}
	}

	if linter.Name() == "golangci-lint" {
		return resolveGolangciLint(ctx, gitRoot, hasDirectConfig, dryRun)
	}

	if len(candidates) == 1 {
		if required, ok := linter.(linters.ExecutableRequired); ok && required.RequiresExecutable() {
			if dryRun {
				return candidates[0], "", nil
			}
			return "", "", fmt.Errorf("%s executable not found on PATH; install it before running this linter", linter.Name())
		}
		return "", "not found on PATH", nil
	}
	return "", fmt.Sprintf("none of %s found on PATH", strings.Join(candidates, ", ")), nil
}
