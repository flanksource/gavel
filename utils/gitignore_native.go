package utils

import (
	"bytes"
	"fmt"
	"os/exec"
	"strings"
)

// GitTopLevel resolves the native Git worktree root. Directories outside a
// worktree return an empty root because linting non-Git source trees is valid.
func GitTopLevel(workDir string) (string, error) {
	cmd := exec.Command("git", "rev-parse", "--show-toplevel")
	cmd.Dir = workDir
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	output, err := cmd.Output()
	if err != nil {
		if exit, ok := err.(*exec.ExitError); ok && exit.ExitCode() == 128 && strings.Contains(stderr.String(), "not a git repository") {
			return "", nil
		}
		return "", fmt.Errorf("resolve git root for %q: %w: %s", workDir, err, strings.TrimSpace(stderr.String()))
	}
	root := strings.TrimSpace(string(output))
	if root == "" {
		return "", fmt.Errorf("resolve git root for %q: empty output", workDir)
	}
	return root, nil
}
