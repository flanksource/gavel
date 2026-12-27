package main

import (
	"fmt"

	"github.com/flanksource/commons/logger"
	"github.com/flanksource/gavel/baseline"
	"github.com/flanksource/gavel/github"
	"github.com/flanksource/gavel/pr/provider"
	"github.com/flanksource/gavel/prwatch"
	"github.com/flanksource/gavel/snapshots"
	testui "github.com/flanksource/gavel/testrunner/ui"
	"github.com/flanksource/gavel/workspace"
)

// prNarrowTarget selects which half of a downloaded PR snapshot must be
// non-empty for the run to have anything to do.
type prNarrowTarget string

const (
	prNarrowTests prNarrowTarget = "tests"
	prNarrowLint  prNarrowTarget = "lint"
)

// resolvePRFailed turns --pr into the --failed snapshot path the runner and
// the linter already know how to narrow with. It fails loudly rather than
// running everything when the PR has nothing to re-run, and rejects the
// combination with the other narrowing flags instead of silently picking one.
func resolvePRFailed(ref string, dirs workspace.Dirs, failedPath, baselinePath string, target prNarrowTarget) (string, error) {
	if failedPath != "" {
		return "", fmt.Errorf("--pr and --failed both narrow the run; pass only one")
	}
	if baselinePath != "" {
		return "", fmt.Errorf("--pr and --baseline both read a previous run; pass only one")
	}

	path, snap, err := resolvePRSnapshot(ref, dirs)
	if err != nil {
		return "", fmt.Errorf("--pr %s: %w", ref, err)
	}

	switch target {
	case prNarrowTests:
		if len(baseline.ExtractFailedTestPackages(snap.Tests)) == 0 {
			return "", fmt.Errorf("--pr %s: no failing tests in the PR's gavel results (%s)", ref, path)
		}
	case prNarrowLint:
		if names, _ := baseline.ExtractFailedLintTargets(snap.Lint); len(names) == 0 {
			return "", fmt.Errorf("--pr %s: no lint violations in the PR's gavel results (%s)", ref, path)
		}
	}
	return path, nil
}

// resolvePRSnapshot downloads every gavel artifact published on the referenced
// PR, then caches the merged snapshot for the same narrowing a local re-run uses.
func resolvePRSnapshot(ref string, dirs workspace.Dirs) (path string, snap *testui.Snapshot, err error) {
	repo, number, err := provider.ParseRef(ref)
	if err != nil {
		return "", nil, err
	}

	ghOpts := github.Options{Repo: repo}
	if repo == "" {
		ghOpts.WorkDir = dirs.Invocation
		ghOpts.Repo, err = github.ResolveRepoFromDir(dirs.Invocation)
		if err != nil {
			return "", nil, err
		}
	}

	snap, err = prwatch.DownloadPRSnapshot(ghOpts, number, hostedResults)
	if err != nil {
		return "", nil, err
	}

	path, err = snapshots.SavePullRequest(dirs.StateRoot, number, snap)
	if err != nil {
		return "", nil, err
	}
	logger.Infof("--pr %d: downloaded gavel results to %s", number, path)
	return path, snap, nil
}
