package commit

import (
	"fmt"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/flanksource/commons-db/git"
)

// visibilityPaths wraps repo-relative file paths for git.CheckVisibility.
func visibilityPaths(paths []string) []git.VisibilityPath {
	wrapped := make([]git.VisibilityPath, len(paths))
	for i, path := range paths {
		wrapped[i] = git.VisibilityPath{Path: filepath.ToSlash(path)}
	}
	return wrapped
}

// resolveGitRoot returns the absolute top-level directory of the git working
// tree containing workDir, via `git rev-parse --show-toplevel`. It is
// worktree- and submodule-aware (unlike a hand-rolled `.git` walk). The commit
// flow normalizes WorkDir to this root so that staged paths (which git reports
// relative to the repository root) line up with the pathspecs handed to
// `git reset`/`git add` and with where `.gitignore` / `.gavel.yaml` are written.
func resolveGitRoot(workDir string) (string, error) {
	cmd := exec.Command("git", "rev-parse", "--show-toplevel")
	cmd.Dir = workDir
	var stderr strings.Builder
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		return "", fmt.Errorf("resolve git root for %q: %w: %s", workDir, err, strings.TrimSpace(stderr.String()))
	}
	root := strings.TrimSpace(string(out))
	if root == "" {
		return "", fmt.Errorf("resolve git root for %q: empty toplevel", workDir)
	}
	return root, nil
}
