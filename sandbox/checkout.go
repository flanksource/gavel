// Workspace checkouts: serve's read-only working tree of a repository's default branch, which
// hosted todos read their configuration, lifecycle and prompts from. Serve never runs code in it.
package sandbox

import (
	"context"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

// checkoutFetchInterval is how long after a GitHub repository's mirror was last fetched a
// checkout reads it as it is, so browsing an organization's todos asks GitHub about each
// repository at most once in that time rather than on every request.
const checkoutFetchInterval = time.Minute

// Checkout is a working tree of a repository's default branch at one commit.
type Checkout struct {
	Dir string
	SHA string
}

// Checkout brings the working tree at <DataDir>/workspaces/<org>/<repo id> up to date with repo's
// default branch, cloning it on first use. A GitHub repository's default branch is as its mirror
// was last fetched, when that was within checkoutFetchInterval. Symlinks are checked out as plain
// files holding their target, so nothing in the tree reads outside it.
func (s *Sources) Checkout(ctx context.Context, repo Repo) (Checkout, error) {
	source, err := s.checkoutSource(ctx, repo)
	if err != nil {
		return Checkout{}, err
	}
	if _, err := runGit(ctx, nil, "-C", source, "rev-parse", "--verify", "--quiet", "HEAD^{commit}"); err != nil {
		return Checkout{}, fmt.Errorf("repository %s has no default branch yet: push a branch to it first", repo.label())
	}
	dir := filepath.Join(s.DataDir, "workspaces", repo.Org.String(), repo.ID.String())
	lock, _ := s.checkouts.LoadOrStore(dir, &sync.Mutex{})
	lock.(*sync.Mutex).Lock()
	defer lock.(*sync.Mutex).Unlock()

	if _, err := os.Stat(dir); os.IsNotExist(err) {
		if err := os.MkdirAll(filepath.Dir(dir), 0o755); err != nil {
			return Checkout{}, fmt.Errorf("create the workspace directory for %s: %w", repo.label(), err)
		}
		if err := cloneWhole(ctx, dir, "clone", "--quiet", "--no-checkout", "--config", "core.symlinks=false", source); err != nil {
			return Checkout{}, fmt.Errorf("clone the workspace of %s: %w", repo.label(), err)
		}
	} else {
		if err := removeGitLocks(filepath.Join(dir, ".git")); err != nil {
			return Checkout{}, fmt.Errorf("unlock the workspace of %s: %w", repo.label(), err)
		}
		if _, err := runGit(ctx, nil, "-C", dir, "fetch", "--quiet", "--prune", "origin", "+refs/heads/*:refs/remotes/origin/*"); err != nil {
			return Checkout{}, fmt.Errorf("refresh the workspace of %s: %w", repo.label(), err)
		}
	}
	head, err := runGit(ctx, nil, "-C", source, "rev-parse", "HEAD^{commit}")
	if err != nil {
		return Checkout{}, fmt.Errorf("resolve the default branch of %s: %w", repo.label(), err)
	}
	sha := strings.TrimSpace(head)
	if _, err := runGit(ctx, nil, "-C", dir, "checkout", "--quiet", "--force", "--detach", sha); err != nil {
		return Checkout{}, fmt.Errorf("check out the default branch of %s: %w", repo.label(), err)
	}
	return Checkout{Dir: dir, SHA: sha}, nil
}

// removeGitLocks deletes the lock files in gitDir that a git killed mid-command left behind, as
// one is when serve's pod is replaced or a request is cancelled. Only Checkout runs git in a
// workspace, holding the workspace's mutex, so no git holds a lock found while it is held. Among
// the objects git locks only the commit-graph (objects/info) and the multi-pack-index
// (objects/pack); the loose objects' folders hold no locks and are skipped.
func removeGitLocks(gitDir string) error {
	objects := filepath.Join(gitDir, "objects")
	return filepath.WalkDir(gitDir, func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if entry.IsDir() && filepath.Dir(path) == objects && entry.Name() != "info" && entry.Name() != "pack" {
			return filepath.SkipDir
		}
		if !entry.IsDir() && strings.HasSuffix(entry.Name(), ".lock") {
			return os.Remove(path)
		}
		return nil
	})
}

// checkoutSource is the repository a checkout of repo reads: sourceDir's, except that a GitHub
// mirror fetched within checkoutFetchInterval isn't fetched again.
func (s *Sources) checkoutSource(ctx context.Context, repo Repo) (string, error) {
	if repo.Source == "github" {
		dir := s.mirrorDir(repo)
		if last, ok := s.fetched.Load(dir); ok && s.clock().Sub(last.(time.Time)) < checkoutFetchInterval {
			return dir, nil
		}
	}
	return s.sourceDir(ctx, repo)
}

// RemoveStaleLocks deletes the lock files in every repository serve keeps (pushed repositories,
// GitHub mirrors and workspaces) that gits killed with serve's previous process left behind. It
// must run before serve runs any git: serve is the only process using its data directory, so
// no git holds a lock found then.
func (s *Sources) RemoveStaleLocks() error {
	for _, pattern := range []string{
		filepath.Join(s.DataDir, "repos", "*", "*.git"),
		filepath.Join(s.DataDir, "mirrors", "*", "*.git"),
		filepath.Join(s.DataDir, "workspaces", "*", "*", ".git"),
	} {
		dirs, err := filepath.Glob(pattern)
		if err != nil {
			return fmt.Errorf("find the repositories %s: %w", pattern, err)
		}
		for _, dir := range dirs {
			if err := removeGitLocks(dir); err != nil {
				return fmt.Errorf("remove the stale locks in %s: %w", dir, err)
			}
		}
	}
	return nil
}

// sourceDir is the repository Sources reads repo from: its pushed bare repository, or its GitHub
// mirror, fetched first.
// GitDir is repo's git directory on serve: a pushed repository's bare repository, or a GitHub
// repository's mirror, brought up to date. A run's uploaded commits are there.
func (s *Sources) GitDir(ctx context.Context, repo Repo) (string, error) {
	return s.sourceDir(ctx, repo)
}

func (s *Sources) sourceDir(ctx context.Context, repo Repo) (string, error) {
	switch repo.Source {
	case "push":
		return s.LocalGitDir(repo), nil
	case "github":
		return s.updateMirror(ctx, repo)
	default:
		return "", fmt.Errorf("repository %s has source %q, not push or github", repo.ID, repo.Source)
	}
}

// LocalGitDir is repo's git directory on serve as it was last brought up to date, without
// fetching: a pushed repository's bare repository, or a GitHub repository's mirror.
func (s *Sources) LocalGitDir(repo Repo) string {
	if repo.Source == "github" {
		return s.mirrorDir(repo)
	}
	return filepath.Join(s.DataDir, "repos", repo.Org.String(), repo.ID.String()+".git")
}

// label names repo in messages: its name, or its ID when it has none.
func (r Repo) label() string {
	if r.Name != "" {
		return r.Name
	}
	return r.ID.String()
}
