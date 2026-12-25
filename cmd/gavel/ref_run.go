package main

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"strings"

	"github.com/flanksource/clicky/entity"
	"github.com/flanksource/commons/logger"
	gavelgit "github.com/flanksource/gavel/git"
	gitentity "github.com/flanksource/gavel/git/entity"
	"github.com/flanksource/gavel/linters"
	testui "github.com/flanksource/gavel/testrunner/ui"
)

// refRun is a command that runs on a git ref (--ref) in place of the working tree.
type refRun struct {
	// Command names the run in messages: test, lint or verify.
	Command string
	Ref     string
	// WorkDir is the directory the command was asked to run in; "" is the invocation's.
	WorkDir string
	// Conflicts are the flags set that make no sense on a checkout deleted after the run.
	Conflicts []string
	// Paths are the files, directories and package patterns the command was asked for.
	Paths []string
	// Run is the command, in dir of the ref's checkout and for paths there.
	Run func(ctx context.Context, dir string, paths []string) (any, error)
}

// runOnRef checks the ref out beside the repository, runs the command there and removes the
// checkout. It prepares nothing itself: the command must run with Prepare on, since a fresh
// checkout has no installed dependencies.
func runOnRef(ctx context.Context, run refRun) (value any, err error) {
	if len(run.Conflicts) > 0 {
		return nil, fmt.Errorf("--ref runs in a temporary checkout, so it can't be combined with %s", strings.Join(run.Conflicts, ", "))
	}
	dirs, err := commandDirs(ctx, run.WorkDir)
	if err != nil {
		return nil, err
	}
	if dirs.GitRoot == "" {
		return nil, fmt.Errorf("--ref %s: %s is not in a git repository", run.Ref, dirs.Invocation)
	}
	// The checkout must be removed when the command is stopped, and nothing in it may read the
	// caller's index, which a git hook names in the environment.
	ctx, stopSignals := notifyStopSignals(ctx)
	defer stopSignals()
	for _, name := range gavelgit.RepositoryEnv {
		if err := os.Unsetenv(name); err != nil {
			return nil, err
		}
	}
	checkout, err := gavelgit.CheckoutRef(ctx, dirs.GitRoot, run.Ref)
	if err != nil {
		return nil, fmt.Errorf("--ref: %w", err)
	}
	defer func() { err = errors.Join(err, checkout.Close()) }()
	dir, err := checkout.Path(dirs.Invocation)
	if err != nil {
		return nil, fmt.Errorf("--ref %s: %w", run.Ref, err)
	}
	paths, err := refPaths(checkout, dir, run.Paths)
	if err != nil {
		return nil, fmt.Errorf("--ref %s: %w", run.Ref, err)
	}
	if surface := os.Getenv(operationSurfaceEnv); surface != "" {
		ctx = entity.ContextWithOperationSurface(ctx, surface)
	}
	// The caller can run the commit it has checked out without --ref, so only others are checked.
	if !checkout.IsHead() {
		if err := gitentity.RequireHumanForHostConfig(ctx, dir, run.Command); err != nil {
			return nil, err
		}
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	logger.Infof("Running %s on %s (%s)", run.Command, run.Ref, checkout.SHA)
	value, err = run.Run(ctx, dir, paths)
	// The checkout is gone once this returns, so the results point into the caller's.
	rebaseLint := func(results []*linters.LinterResult) {
		rebaseRemotePaths(&testui.Snapshot{Git: &testui.SnapshotGit{Root: checkout.Dir}, Lint: results}, dirs.GitRoot)
	}
	switch result := value.(type) {
	case testui.Snapshot:
		rebaseRemotePaths(&result, dirs.GitRoot)
		value = result
	case *testui.Snapshot:
		if result != nil {
			rebaseRemotePaths(result, dirs.GitRoot)
		}
	case []*linters.LinterResult:
		rebaseLint(result)
	case *linters.SummaryView:
		rebaseLint(result.Results)
	}
	return value, err
}

// refPaths are paths, given for the caller's checkout, in dir of the ref's. A path outside the
// repository is refused, since what it names isn't the ref's.
func refPaths(checkout *gavelgit.RefCheckout, dir string, paths []string) ([]string, error) {
	mapped := make([]string, len(paths))
	for i, path := range paths {
		if !filepath.IsAbs(path) {
			relative, err := filepath.Rel(checkout.Dir, filepath.Join(dir, path))
			if err != nil || !filepath.IsLocal(relative) {
				return nil, fmt.Errorf("%s is outside the repository %s", path, checkout.Repo)
			}
			mapped[i] = path
			continue
		}
		path, pattern := strings.CutSuffix(path, "/...")
		inside, err := checkout.Path(path)
		if err != nil {
			return nil, err
		}
		if pattern {
			inside += "/..."
		}
		mapped[i] = inside
	}
	return mapped, nil
}

// refConflicts are the flags --ref can't be combined with: what they compare with, change or leave
// running is the caller's checkout.
var refConflicts = []string{"changed", "since", "changed-files", "failed", "pr", "ui", "detach", "uir-export", "fix", "ai-fix", "triage", "remote"}

// withoutRefConflicts marks the options --ref can't be combined with as chosen, all of them off, so
// that a ref's .gavel.yaml can't turn one on: a run would then test only what changed, or report
// fixes that are deleted with the checkout.
func withoutRefConflicts(fields map[string]bool) map[string]bool {
	chosen := maps.Clone(fields)
	if chosen == nil {
		chosen = map[string]bool{}
	}
	for _, name := range append([]string{"yes"}, refConflicts...) {
		chosen[name] = true
	}
	return chosen
}

// conflictsWithRef are the flags of a command that are on and conflict with --ref.
func conflictsWithRef(on map[string]bool) []string {
	var set []string
	for _, name := range refConflicts {
		if on[name] {
			set = append(set, "--"+name)
		}
	}
	return set
}
