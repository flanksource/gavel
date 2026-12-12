package serve

import (
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/flanksource/commons/logger"
)

// defaultWorkRoot is the absolute work root; empty is ~/.gavel/work. The
// first gavel-exec session creates it.
func defaultWorkRoot(root string) (string, error) {
	if root == "" {
		home, err := os.UserHomeDir()
		if err != nil {
			return "", fmt.Errorf("resolve the work root: %w", err)
		}
		root = filepath.Join(home, ".gavel", "work")
	}
	abs, err := filepath.Abs(root)
	if err != nil {
		return "", fmt.Errorf("resolve the work root: %w", err)
	}
	return abs, nil
}

// verifyOffloadRef checks the bare repository exists and ref points at sha.
func verifyOffloadRef(bareRepo, ref, sha string) error {
	out, err := exec.Command("git", "--git-dir", bareRepo, "rev-parse", "--verify", "--quiet", ref).Output()
	if err != nil {
		return fmt.Errorf("ref %s not found in %s: push it first", ref, filepath.Base(bareRepo))
	}
	if got := strings.TrimSpace(string(out)); got != sha {
		return fmt.Errorf("ref %s points at %s, not the job's sha %s", ref, got, sha)
	}
	return nil
}

// checkoutJob fetches the offload ref into the repository at src, creating
// it when missing, and detaches it at sha, removing untracked files but
// keeping ignored ones. A plain clone would not fetch refs/gavel/*.
func checkoutJob(bareRepo, src, ref, sha string) error {
	var steps [][]string
	if _, err := os.Stat(filepath.Join(src, ".git")); errors.Is(err, fs.ErrNotExist) {
		steps = append(steps, []string{"init", "--quiet", src})
	}
	steps = append(steps,
		[]string{"-C", src, "fetch", "--quiet", "--no-tags", bareRepo, ref},
		[]string{"-C", src, "checkout", "--quiet", "--detach", "--force", sha},
		[]string{"-C", src, "clean", "-fdq"},
	)
	for _, args := range steps {
		cmd := exec.Command("git", args...)
		cmd.Env = withoutGitEnv(os.Environ())
		if out, err := cmd.CombinedOutput(); err != nil {
			return fmt.Errorf("git %s: %w: %s", strings.Join(args, " "), err, strings.TrimSpace(string(out)))
		}
	}
	return nil
}

func deleteOffloadRef(stderr io.Writer, bareRepo, ref string) {
	if out, err := exec.Command("git", "--git-dir", bareRepo, "update-ref", "-d", ref).CombinedOutput(); err != nil {
		logger.Infof("checkout: delete %s in %s: %v: %s", ref, bareRepo, err, out)
		fmt.Fprintf(stderr, "failed to delete %s: %v: %s\n", ref, err, out)
		return
	}
	logger.Infof("checkout: deleted %s", ref)
}
