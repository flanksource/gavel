package remote

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"

	"github.com/flanksource/gavel/internal/safefs"
	"github.com/flanksource/gavel/remote/job"
)

// snapshotIdentity is who the throwaway offload commit is authored by, so a
// snapshot works on a host without a git identity configured.
var snapshotIdentity = []string{
	"GIT_AUTHOR_NAME=gavel", "GIT_AUTHOR_EMAIL=gavel@gavel.invalid",
	"GIT_COMMITTER_NAME=gavel", "GIT_COMMITTER_EMAIL=gavel@gavel.invalid",
}

// WorkingTreeSnapshot is a snapshot commit and the committed history it builds on.
type WorkingTreeSnapshot struct {
	SHA  string
	Base job.SourceBase
}

// SnapshotOptions select the working tree a snapshot commits.
type SnapshotOptions struct {
	GitRoot string
	// Include are GitRoot-relative files committed even though ignored, such
	// as the go.work that wires linked checkouts (linkeddeps.Links.Include).
	Include []string
	// Rewrite commits this content, in place of the working tree's, for each
	// GitRoot-relative slash path (linkeddeps.Links.Rewrite).
	Rewrite map[string][]byte
	// Orphan commits the tree with no parent and no Base: for a linked
	// checkout, whose history a runner never needs, from a shallow clone,
	// whose history a runner refuses to receive.
	Orphan bool
}

// SnapshotCommit returns a commit, parented on HEAD, whose tree is the
// working tree as it stands: tracked edits, staged and unstaged, untracked
// files that are not ignored, opts.Include, and deletions. It stages into a
// temporary index so the real index and working tree are untouched; a tree
// equal to HEAD's returns HEAD itself.
func SnapshotCommit(ctx context.Context, opts SnapshotOptions) (snapshot WorkingTreeSnapshot, err error) {
	gitRoot := opts.GitRoot
	head, err := snapshotGit(ctx, gitRoot, nil, "rev-parse", "--verify", "HEAD^{commit}")
	if err != nil {
		return snapshot, fmt.Errorf("snapshot %s needs a commit on HEAD: %w", gitRoot, err)
	}
	main, err := snapshotMain(ctx, gitRoot, head)
	if err != nil {
		return snapshot, err
	}
	snapshot = WorkingTreeSnapshot{SHA: head, Base: job.SourceBase{SHA: head, Main: main}}
	gitDir, err := snapshotGit(ctx, gitRoot, nil, "rev-parse", "--path-format=absolute", "--git-dir")
	if err != nil {
		return snapshot, err
	}
	tmp, err := os.MkdirTemp(gitDir, "gavel-snapshot-")
	if err != nil {
		return snapshot, fmt.Errorf("snapshot: make a temporary index: %w", err)
	}
	defer func() {
		if rmErr := safefs.SafeRemove(tmp, safefs.RemoveContext{AllowedRoot: gitDir}); rmErr != nil {
			err = errors.Join(err, fmt.Errorf("snapshot: remove the temporary index: %w", rmErr))
		}
	}()
	tree, err := snapshotTree(ctx, opts, tmp)
	if err != nil {
		return snapshot, err
	}
	if opts.Orphan {
		// commit-tree with fixed dates names one commit per tree, so an
		// unchanged checkout pushes nothing new.
		sha, err := snapshotGit(ctx, gitRoot, append(slices.Clone(snapshotIdentity), "GIT_AUTHOR_DATE=@0 +0000", "GIT_COMMITTER_DATE=@0 +0000"),
			"commit-tree", tree, "-m", "gavel offload snapshot")
		return WorkingTreeSnapshot{SHA: sha}, err
	}
	headTree, err := snapshotGit(ctx, gitRoot, nil, "rev-parse", head+"^{tree}")
	if err != nil {
		return snapshot, err
	}
	if tree != headTree {
		snapshot.SHA, err = snapshotGit(ctx, gitRoot, snapshotIdentity, "commit-tree", tree, "-p", head, "-m", "gavel offload snapshot")
	}
	return snapshot, err
}

func snapshotMain(ctx context.Context, gitRoot, head string) (string, error) {
	candidates := []string{"refs/heads/main", "refs/remotes/origin/main", "refs/heads/master", "refs/remotes/origin/master"}
	args := append([]string{"for-each-ref", "--merged=" + head, "--format=%(refname) %(objectname)"}, candidates...)
	out, err := snapshotGit(ctx, gitRoot, nil, args...)
	if err != nil {
		return "", err
	}
	commits := make(map[string]string)
	for _, line := range strings.Split(out, "\n") {
		if ref, sha, ok := strings.Cut(line, " "); ok {
			commits[ref] = sha
		}
	}
	for _, ref := range candidates {
		if sha := commits[ref]; sha != "" {
			return sha, nil
		}
	}
	return "", nil
}

// snapshotTree writes the tree of the working tree through a temporary index
// in tmp seeded from HEAD, force-adding opts.Include and committing
// opts.Rewrite's content over the working tree's.
func snapshotTree(ctx context.Context, opts SnapshotOptions, tmp string) (string, error) {
	gitRoot, env := opts.GitRoot, []string{"GIT_INDEX_FILE=" + filepath.Join(tmp, "index")}
	steps := [][]string{{"read-tree", "HEAD"}, {"add", "-A"}}
	if len(opts.Include) > 0 {
		steps = append(steps, append([]string{"add", "-f", "--"}, opts.Include...))
	}
	for _, args := range steps {
		if _, err := snapshotGit(ctx, gitRoot, env, args...); err != nil {
			return "", err
		}
	}
	for _, rel := range slices.Sorted(maps.Keys(opts.Rewrite)) {
		blob := filepath.Join(tmp, "rewrite")
		if err := os.WriteFile(blob, opts.Rewrite[rel], 0o600); err != nil {
			return "", fmt.Errorf("snapshot: rewrite %s: %w", rel, err)
		}
		sha, err := snapshotGit(ctx, gitRoot, nil, "hash-object", "-w", "--", blob)
		if err != nil {
			return "", err
		}
		if _, err := snapshotGit(ctx, gitRoot, env, "update-index", "--add", "--cacheinfo", "100644,"+sha+","+rel); err != nil {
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
