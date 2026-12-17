package pullrequest

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"

	"github.com/flanksource/gavel/commit"
	"github.com/flanksource/gavel/internal/safefs"
	"github.com/flanksource/gavel/pr/provider"
	"github.com/flanksource/gavel/pr/readiness"
	"github.com/flanksource/gavel/verify"
)

type committed struct {
	Git     readiness.Revision `json:"git"`
	Commits []string           `json:"commits"`
}

func commitFiles(ctx context.Context, dir string, cfg config) (result committed, err error) {
	root, err := gitText(ctx, dir, "rev-parse", "--show-toplevel")
	if err != nil {
		return result, err
	}
	branch, err := gitText(ctx, root, "symbolic-ref", "--short", "HEAD")
	if err != nil {
		return result, err
	}
	gitdir, err := gitText(ctx, root, "rev-parse", "--absolute-git-dir")
	if err != nil {
		return result, err
	}
	for _, state := range []string{"MERGE_HEAD", "CHERRY_PICK_HEAD", "REVERT_HEAD", "rebase-apply", "rebase-merge"} {
		if _, err := os.Stat(filepath.Join(gitdir, state)); !os.IsNotExist(err) {
			return result, fmt.Errorf("cannot commit scoped files during %s", state)
		}
	}
	for _, path := range cfg.Files {
		if !filepath.IsLocal(path) || filepath.Clean(path) != path || path == "." || strings.ContainsAny(path, "\n\r\t") {
			return result, fmt.Errorf("expected literal repository-relative file, got %q", path)
		}
	}
	tmp, err := os.MkdirTemp(gitdir, "pr-index-")
	if err != nil {
		return result, err
	}
	defer func() { err = errors.Join(err, safefs.SafeRemove(tmp, safefs.RemoveContext{AllowedRoot: gitdir})) }()
	patch, err := snapshotFiles(ctx, root, tmp, cfg.Files)
	if err != nil {
		return result, err
	}
	result.Commits = []string{}
	if patch != "" {
		changes, err := runCommit(ctx, root, patch, cfg.Message)
		if err != nil {
			return result, err
		}
		for _, change := range changes.Commits {
			result.Commits = append(result.Commits, change.Hash)
		}
	}
	sha, err := provider.Revision(ctx, root, "HEAD")
	result.Git = readiness.Revision{SHA: sha, Branch: branch}
	return result, err
}

func runCommit(ctx context.Context, root, patch, message string) (*commit.Result, error) {
	cfg, err := verify.LoadGavelConfig(root)
	if err != nil {
		return nil, err
	}
	return commit.Run(ctx, commit.Options{WorkDir: root, IndexPatch: patch, Message: message, AddMetadata: true,
		Config: cfg.Commit, AI: cfg.AI, PR: cfg.PR, Status: cfg.Status, PrecommitMode: commit.CheckModeFail})
}

// Stage into a scratch index so unrelated staging never enters the patch.
// commit.Run applies this patch to its own index and syncs only committed paths.
func snapshotFiles(ctx context.Context, root, tmp string, files []string) (string, error) {
	git := func(args ...string) ([]byte, error) {
		cmd := exec.CommandContext(ctx, "git", args...)
		cmd.Dir = root
		cmd.Env = append(os.Environ(), "GIT_INDEX_FILE="+filepath.Join(tmp, "index"), "GIT_LITERAL_PATHSPECS=1")
		var stderr strings.Builder
		cmd.Stderr = &stderr
		data, err := cmd.Output()
		if err != nil {
			return nil, fmt.Errorf("git %s: %w: %s", args[0], err, stderr.String())
		}
		return data, nil
	}
	if _, err := git("read-tree", "HEAD"); err != nil {
		return "", err
	}
	for _, path := range files {
		fi, err := os.Lstat(filepath.Join(root, path))
		if err == nil && fi.IsDir() {
			return "", fmt.Errorf("expected file, got directory %q", path)
		}
		if err != nil && !os.IsNotExist(err) {
			return "", err
		}
	}
	if _, err := git(append([]string{"add", "--"}, files...)...); err != nil {
		return "", err
	}
	names, err := git("diff", "--cached", "--name-only", "--no-renames", "-z")
	if err != nil {
		return "", err
	}
	for path := range strings.SplitSeq(string(names), "\x00") {
		if path != "" && !slices.Contains(files, path) {
			return "", fmt.Errorf("refusing path outside selected files: %q", path)
		}
	}
	data, err := git("diff", "--cached", "--binary", "--full-index", "--no-renames", "--no-color", "--no-ext-diff", "--no-textconv")
	if err != nil || len(data) == 0 {
		return "", err
	}
	patch := filepath.Join(tmp, "changes.patch")
	return patch, os.WriteFile(patch, data, 0600)
}
