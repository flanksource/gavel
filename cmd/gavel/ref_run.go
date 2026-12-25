package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"strings"

	"github.com/flanksource/clicky/entity"
	"github.com/flanksource/commons/logger"
	gavelgit "github.com/flanksource/gavel/git"
	gitentity "github.com/flanksource/gavel/git/entity"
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
	// Run is the command, in dir of the ref's checkout.
	Run func(dir string) (any, error)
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
	checkout, err := gavelgit.CheckoutRef(ctx, dirs.GitRoot, run.Ref)
	if err != nil {
		return nil, fmt.Errorf("--ref: %w", err)
	}
	defer func() { err = errors.Join(err, checkout.Close()) }()
	dir, err := checkout.Path(dirs.Invocation)
	if err != nil {
		return nil, fmt.Errorf("--ref %s: %w", run.Ref, err)
	}
	if surface := os.Getenv(operationSurfaceEnv); surface != "" {
		ctx = entity.ContextWithOperationSurface(ctx, surface)
	}
	// What the caller's own checkout holds it can run without --ref, so only other commits are checked.
	if !checkout.InHead(ctx) {
		if err := gitentity.RequireHumanForHostConfig(ctx, dir, run.Command); err != nil {
			return nil, err
		}
	}
	logger.Infof("Running %s on %s (%s)", run.Command, run.Ref, checkout.SHA)
	value, err = run.Run(dir)
	// The checkout is gone once this returns, so the results point into the caller's.
	switch snapshot := value.(type) {
	case testui.Snapshot:
		rebaseRemotePaths(&snapshot, dirs.GitRoot)
		value = snapshot
	case *testui.Snapshot:
		if snapshot != nil {
			rebaseRemotePaths(snapshot, dirs.GitRoot)
		}
	}
	return value, err
}

// refConflicts are the flags --ref can't be combined with: what they compare with, change or leave
// running is the caller's checkout.
var refConflicts = []string{"changed", "since", "changed-files", "failed", "pr", "ui", "detach", "uir-export", "fix", "ai-fix", "triage", "remote"}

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
