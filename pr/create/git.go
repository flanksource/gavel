package prcreate

import (
	"errors"
	"fmt"
	"os/exec"
	"strings"
)

func runGitQuiet(workDir string, args ...string) error {
	return exec.Command("git", append([]string{"-C", workDir}, args...)...).Run()
}

// captureGit returns git's trimmed stdout, or an error carrying its stderr.
func captureGit(workDir string, args ...string) (string, error) {
	out, err := exec.Command("git", append([]string{"-C", workDir}, args...)...).Output()
	if err != nil {
		var exitErr *exec.ExitError
		if errors.As(err, &exitErr) {
			return "", fmt.Errorf("git %s: %s", strings.Join(args, " "), strings.TrimSpace(string(exitErr.Stderr)))
		}
		return "", err
	}
	return strings.TrimSpace(string(out)), nil
}
