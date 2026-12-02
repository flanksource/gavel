package testui

import (
	"fmt"
	"path/filepath"
	"strings"

	"github.com/flanksource/gavel/testrunner/parsers"
)

// authorizeRerunWorkDir validates the work_dir of a rerun request, which is
// untrusted input that the rerun hands to lint and test discovery (config
// files, linter binaries, test runners all read under it).
//
// An empty work_dir keeps the run's own. Otherwise it has to be absolute and
// either name the work dir of a current lint result or test exactly, or sit
// inside the git root the server is showing; anything else is refused instead
// of reaching the filesystem. The returned directory is always built from the
// server's own state (a result's work dir, or the git root joined with a
// relative path free of ".."), never the request's string itself.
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
			return filepath.Clean(result.WorkDir), nil
		}
	}
	if known := testWorkDir(s.tests, requested); known != "" {
		return known, nil
	}
	for _, root := range []string{s.gitRoot, snapshotGitRoot(s.git)} {
		if root == "" {
			continue
		}
		root = filepath.Clean(root)
		rel, err := filepath.Rel(root, requested)
		if err != nil || filepath.IsAbs(rel) || strings.Contains(rel, "..") {
			continue
		}
		return filepath.Join(root, rel), nil
	}
	return "", fmt.Errorf("work_dir %q is not part of the current lint or test results or inside the git root", workDir)
}

// testWorkDir returns the work dir of the test (at any depth) that ran in
// workDir, or "" when none did.
func testWorkDir(tests []parsers.Test, workDir string) string {
	for _, test := range tests {
		if test.WorkDir != "" && filepath.Clean(test.WorkDir) == workDir {
			return filepath.Clean(test.WorkDir)
		}
		if known := testWorkDir(test.Children, workDir); known != "" {
			return known
		}
	}
	return ""
}
