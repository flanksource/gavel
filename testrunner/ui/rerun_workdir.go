package testui

import (
	"fmt"
	"path/filepath"

	"github.com/flanksource/gavel/testrunner/parsers"
	"github.com/flanksource/gavel/utils"
)

// authorizeRerunWorkDir validates the work_dir of a rerun request, which is
// untrusted input that the rerun hands to lint and test discovery (config
// files, linter binaries, test runners all read under it).
//
// An empty work_dir keeps the run's own. Otherwise it has to be absolute and
// either name the work dir of a current lint result or test exactly, or sit
// inside the git root the server is showing; anything else is refused instead of reaching
// the filesystem.
func testsRunIn(tests []parsers.Test, workDir string) bool {
	for _, test := range tests {
		if (test.WorkDir != "" && filepath.Clean(test.WorkDir) == workDir) || testsRunIn(test.Children, workDir) {
			return true
		}
	}
	return false
}

func (s *Server) authorizeRerunWorkDir(workDir string) (string, error) {
	if workDir == "" {
		return "", nil
	}
	if !filepath.IsAbs(workDir) {
		return "", fmt.Errorf("work_dir %q must be an absolute path", workDir)
	}
	requested := filepath.Clean(workDir)

	s.mu.Lock()
	defer s.mu.Unlock()
	for _, result := range s.lint {
		if result != nil && result.WorkDir != "" && filepath.Clean(result.WorkDir) == requested {
			return requested, nil
		}
	}
	if testsRunIn(s.tests, requested) {
		return requested, nil
	}
	for _, root := range []string{s.gitRoot, snapshotGitRoot(s.git)} {
		if root == "" {
			continue
		}
		if resolved, err := utils.ResolveWithin(root, requested); err == nil {
			return resolved, nil
		}
	}
	return "", fmt.Errorf("work_dir %q is not part of the current lint or test results or inside the git root", workDir)
}
