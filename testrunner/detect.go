package testrunner

import (
	"errors"
	"path/filepath"
	"slices"

	"github.com/flanksource/gavel/testrunner/parsers"
)

// DetectFrameworks returns the frameworks a run of opts would execute, in
// AllFrameworks order: every framework the registry detects under each
// execution root, narrowed to opts.Frameworks when set, as TestOrchestrator.Run
// does. opts.RemoteFrameworks are not subtracted.
func DetectFrameworks(opts RunOptions) ([]Framework, error) {
	if opts.WorkDir == "" {
		return nil, errors.New("detect frameworks: WorkDir is required")
	}
	groups, err := groupPathsByGitRoot(opts.WorkDir, opts.StartingPaths)
	if err != nil {
		return nil, err
	}
	found := map[Framework]bool{}
	for _, g := range groups {
		o := &TestOrchestrator{RunOptions: opts}
		o.WorkDir, o.StartingPaths = g.workDir, g.paths
		cwd, err := filepath.Abs(g.workDir)
		if err != nil {
			return nil, err
		}
		detected, err := DefaultRegistry(g.workDir).DetectAll(cwd, o.testArgv())
		if err != nil {
			return nil, err
		}
		if len(opts.Frameworks) > 0 {
			if detected, err = filterFrameworks(detected, opts.Frameworks); err != nil {
				return nil, err
			}
		}
		for fw := range detected {
			found[fw] = true
		}
	}
	return slices.DeleteFunc(slices.Clone(parsers.AllFrameworks), func(fw Framework) bool { return !found[fw] }), nil
}
