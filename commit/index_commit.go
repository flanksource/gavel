package commit

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/flanksource/commons/logger"
)

// A normal git commit can change its index inside a native hook. Run the hooks
// once, then validate and publish the same immutable tree.
func (p *privateIndex) commit(ctx context.Context, message string) (string, error) {
	f, err := os.CreateTemp(filepath.Dir(p.file), "COMMIT_EDITMSG-*")
	if err != nil {
		return "", err
	}
	file := f.Name()
	defer os.Remove(file)
	_, writeErr := f.WriteString(strings.TrimRight(message, "\n") + "\n")
	if err := f.Close(); err != nil {
		return "", err
	}
	if writeErr != nil {
		return "", writeErr
	}
	for _, hook := range [][]string{{"pre-commit"}, {"prepare-commit-msg", "--", file, "message"}, {"commit-msg", "--", file}} {
		if _, err := p.git(ctx, append([]string{"hook", "run", "--ignore-missing"}, hook...)...); err != nil {
			return "", err
		}
	}
	data, err := os.ReadFile(file)
	if err != nil {
		return "", err
	}
	if strings.TrimSpace(string(data)) == "" {
		return "", fmt.Errorf("empty commit message after Git hooks")
	}
	tree, err := p.git(ctx, "write-tree")
	if err != nil {
		return "", err
	}
	names, err := p.git(ctx, "diff-tree", "--no-commit-id", "--name-only", "--no-renames", "-r", "-z", p.head, tree)
	if err != nil {
		return "", err
	}
	paths := splitPaths(names)
	if len(paths) == 0 {
		return "", ErrNothingStaged
	}
	if err := p.checkPaths(paths); err != nil {
		return "", err
	}
	return p.publishTree(ctx, indexCommit{tree: tree, message: string(data), paths: paths})
}

type indexCommit struct {
	tree, message string
	paths         []string
}

func (p *privateIndex) publishTree(ctx context.Context, change indexCommit) (string, error) {
	sign, err := p.git(ctx, "config", "--type=bool", "--default=false", "--get", "commit.gpgSign")
	if err != nil {
		return "", err
	}
	args := []string{"commit-tree", change.tree, "-p", p.head, "-m", change.message}
	if sign == "true" {
		args = append(args, "-S")
	}
	hash, err := p.git(ctx, args...)
	if err != nil {
		return "", err
	}
	if out, err := runGitRetryingLocks(ctx, p.root, "update-ref", "-m", "commit: "+firstLine(change.message), "HEAD", hash, p.head); err != nil {
		return "", fmt.Errorf("update HEAD: %w: %s", err, out)
	}
	p.head = hash
	p.committed = append(p.committed, change.paths...)
	if _, err := p.git(ctx, "hook", "run", "--ignore-missing", "post-commit"); err != nil {
		logger.Warnf("post-commit hook after %s: %v", hash, err)
	}
	return hash, nil
}

func (p *privateIndex) git(ctx context.Context, args ...string) (string, error) {
	cmd := exec.CommandContext(ctx, "git", args...)
	cmd.Dir, cmd.Env = p.root, append(gitIndexEnv(p.root), "GIT_EDITOR=:")
	var stderr strings.Builder
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		return "", fmt.Errorf("git %s: %w: %s%s", args[0], err, stderr.String(), out)
	}
	return strings.TrimSuffix(string(out), "\n"), nil
}
