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
	mode, err := p.git(ctx, "config", "--default=default", "--get", "commit.cleanup")
	if err != nil {
		return "", err
	}
	message, err = p.cleanMessage(ctx, message, mode, false)
	if err != nil {
		return "", err
	}
	f, err := os.CreateTemp(filepath.Dir(p.file), "COMMIT_EDITMSG-*")
	if err != nil {
		return "", err
	}
	file := f.Name()
	defer os.Remove(file)
	_, writeErr := f.WriteString(message)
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
	message, err = p.cleanMessage(ctx, string(data), mode, true)
	if err != nil {
		return "", err
	}
	if strings.TrimSpace(message) == "" {
		return "", fmt.Errorf("empty commit message after Git hooks")
	}
	tree, err := p.git(ctx, "write-tree")
	if err != nil {
		return "", err
	}
	paths, err := p.checkedPaths(ctx, p.head, tree)
	if err != nil {
		return "", err
	}
	if len(paths) == 0 {
		return "", ErrNothingStaged
	}
	return p.publishTree(ctx, indexCommit{tree: tree, message: message, paths: paths})
}

func (p *privateIndex) checkedPaths(ctx context.Context, base, tree string) ([]string, error) {
	names, err := p.git(ctx, "diff-tree", "--no-commit-id", "--name-only", "--no-renames", "-r", "-z", base, tree)
	if err != nil {
		return nil, err
	}
	paths := splitPaths(names)
	return paths, p.checkPaths(paths)
}

func (p *privateIndex) cleanMessage(ctx context.Context, message, mode string, afterHooks bool) (string, error) {
	args := []string{"stripspace"}
	switch mode {
	case "verbatim":
		if !afterHooks && !strings.HasSuffix(message, "\n") {
			message += "\n"
		}
		return message, nil
	case "strip":
		if afterHooks {
			args = append(args, "--strip-comments")
		}
	case "whitespace", "default", "scissors":
		// Without an editor, default and scissors both use whitespace cleanup.
	default:
		return "", fmt.Errorf("invalid commit.cleanup %q", mode)
	}
	cmd := exec.CommandContext(ctx, "git", args...)
	cmd.Dir, cmd.Env, cmd.Stdin = p.root, gitIndexEnv(p.root), strings.NewReader(message)
	var stderr strings.Builder
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		return "", fmt.Errorf("git stripspace: %w: %s", err, stderr.String())
	}
	return string(out), nil
}

type indexCommit struct {
	tree, message string
	paths         []string
}

func (p *privateIndex) publishTree(ctx context.Context, change indexCommit) (string, error) {
	mergeHead, err := p.git(ctx, "rev-parse", "--path-format=absolute", "--git-path", "MERGE_HEAD")
	if err != nil {
		return "", err
	}
	if _, err := os.Stat(mergeHead); err == nil {
		return "", fmt.Errorf("cannot commit an index patch during an active merge")
	} else if !os.IsNotExist(err) {
		return "", err
	}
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
	parent := p.head
	p.head = hash
	p.committed = append(p.committed, change.paths...)
	if _, err := p.git(ctx, "hook", "run", "--ignore-missing", "post-commit"); err != nil {
		logger.Warnf("post-commit hook after %s: %v", hash, err)
	}
	return p.reconcileHead(ctx, parent)
}

func (p *privateIndex) reconcileHead(ctx context.Context, parent string) (string, error) {
	hash := p.head
	final, err := p.git(ctx, "rev-parse", "--verify", "HEAD")
	if err != nil {
		return "", fmt.Errorf("read HEAD after publishing %s: %w", hash, err)
	}
	if final == hash {
		return hash, nil
	}
	p.head = final
	parents, err := p.git(ctx, "show", "-s", "--format=%P", final)
	if err != nil {
		return "", err
	}
	if parents != parent {
		return "", fmt.Errorf("post-commit moved HEAD from %s to %s with unexpected parents %q", hash, final, parents)
	}
	paths, err := p.checkedPaths(ctx, hash, final)
	if err != nil {
		return "", fmt.Errorf("post-commit changed HEAD to %s: %w", final, err)
	}
	p.committed = append(p.committed, paths...)
	return final, nil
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
