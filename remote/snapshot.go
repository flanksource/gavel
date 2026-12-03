package remote

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/flanksource/gavel/internal/safefs"
)

// snapshotIdentity is who the throwaway offload commit is authored by, so a
// snapshot works on a host without a git identity configured.
var snapshotIdentity = []string{
	"GIT_AUTHOR_NAME=gavel", "GIT_AUTHOR_EMAIL=gavel@gavel.invalid",
	"GIT_COMMITTER_NAME=gavel", "GIT_COMMITTER_EMAIL=gavel@gavel.invalid",
}

// SnapshotCommit returns a commit, parented on HEAD, whose tree is gitRoot's
// working tree as it stands: tracked edits, staged and unstaged, untracked
// files that are not ignored, and deletions. It stages into a temporary index
// so the real index and working tree are untouched; a tree equal to HEAD's
// returns HEAD itself.
func SnapshotCommit(ctx context.Context, gitRoot string) (sha string, err error) {
	head, err := snapshotGit(ctx, gitRoot, nil, "rev-parse", "--verify", "HEAD^{commit}")
	if err != nil {
		return "", fmt.Errorf("snapshot %s needs a commit on HEAD: %w", gitRoot, err)
	}
	gitDir, err := snapshotGit(ctx, gitRoot, nil, "rev-parse", "--path-format=absolute", "--git-dir")
	if err != nil {
		return "", err
	}
	tmp, err := os.MkdirTemp(gitDir, "gavel-snapshot-")
	if err != nil {
		return "", fmt.Errorf("snapshot: make a temporary index: %w", err)
	}
	defer func() {
		if rmErr := safefs.SafeRemove(tmp, safefs.RemoveContext{AllowedRoot: gitDir}); rmErr != nil {
			err = errors.Join(err, fmt.Errorf("snapshot: remove the temporary index: %w", rmErr))
		}
	}()
	tree, err := snapshotTree(ctx, gitRoot, filepath.Join(tmp, "index"))
	if err != nil {
		return "", err
	}
	headTree, err := snapshotGit(ctx, gitRoot, nil, "rev-parse", head+"^{tree}")
	if err != nil {
		return "", err
	}
	if tree == headTree {
		return head, nil
	}
	return snapshotGit(ctx, gitRoot, snapshotIdentity, "commit-tree", tree, "-p", head, "-m", "gavel offload snapshot")
}

// snapshotTree writes the tree of gitRoot's working tree through index, a
// temporary index file seeded from HEAD.
func snapshotTree(ctx context.Context, gitRoot, index string) (string, error) {
	env := []string{"GIT_INDEX_FILE=" + index}
	for _, args := range [][]string{{"read-tree", "HEAD"}, {"add", "-A"}} {
		if _, err := snapshotGit(ctx, gitRoot, env, args...); err != nil {
			return "", err
		}
	}
	return snapshotGit(ctx, gitRoot, env, "write-tree")
}

// snapshotGit runs git in dir with env added, returning its trimmed stdout
// or an error carrying its stderr.
func snapshotGit(ctx context.Context, dir string, env []string, args ...string) (string, error) {
	cmd := exec.CommandContext(ctx, "git", args...)
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), env...)
	var stdout, stderr bytes.Buffer
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	if err := cmd.Run(); err != nil {
		return "", fmt.Errorf("git %s in %s: %w: %s", strings.Join(args, " "), dir, err, strings.TrimSpace(stderr.String()))
	}
	return strings.TrimSpace(stdout.String()), nil
}
