// Workspace checkouts: serve's read-only working tree of a repository's default branch, which
// hosted todos read their configuration, lifecycle and prompts from. Serve never runs code in it.
package sandbox

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"time"

	commonsgit "github.com/flanksource/commons-db/git"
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
	sha, err := (&commonsgit.Bare{Dir: source}).Resolve(ctx, "HEAD")
	if errors.Is(err, commonsgit.ErrRevisionNotFound) {
		return Checkout{}, fmt.Errorf("repository %s has no default branch yet: push a branch to it first", repo.label())
	}
	if err != nil {
		return Checkout{}, fmt.Errorf("resolve the default branch of %s: %w", repo.label(), err)
	}
	dir := s.checkoutDir(repo)
	lock, _ := s.checkouts.LoadOrStore(dir, &sync.Mutex{})
	lock.(*sync.Mutex).Lock()
	defer lock.(*sync.Mutex).Unlock()

	// Only Checkout runs git in a workspace, holding its mutex, so SyncDetached may clear the
	// locks a killed git left there.
	if err := os.MkdirAll(filepath.Dir(dir), 0o755); err != nil {
		return Checkout{}, fmt.Errorf("create the workspace directory for %s: %w", repo.label(), err)
	}
	if err := commonsgit.SyncDetached(ctx, dir, source, sha); err != nil {
		return Checkout{}, fmt.Errorf("check out the default branch of %s: %w", repo.label(), err)
	}
	return Checkout{Dir: dir, SHA: sha}, nil
}

// ErrCheckoutMoved is HoldCheckout's error when the checkout already moved to another commit.
var ErrCheckoutMoved = errors.New("the repository's checkout moved to a newer commit")

// HoldCheckout keeps repo's checkout at sha until release is called, so several reads from it
// see one commit: Checkout waits until then. It fails with ErrCheckoutMoved when the checkout is
// no longer at sha.
func (s *Sources) HoldCheckout(ctx context.Context, repo Repo, sha string) (release func(), err error) {
	dir := s.checkoutDir(repo)
	lock, _ := s.checkouts.LoadOrStore(dir, &sync.Mutex{})
	mu := lock.(*sync.Mutex)
	mu.Lock()
	out, err := exec.CommandContext(ctx, "git", "-C", dir, "rev-parse", "HEAD").Output()
	if err != nil {
		mu.Unlock()
		return nil, fmt.Errorf("read the checkout of %s: %w", repo.label(), err)
	}
	if strings.TrimSpace(string(out)) != sha {
		mu.Unlock()
		return nil, ErrCheckoutMoved
	}
	return mu.Unlock, nil
}

// checkoutDir is the working tree of repo's checkout.
func (s *Sources) checkoutDir(repo Repo) string {
	return filepath.Join(s.DataDir, "workspaces", repo.Org.String(), repo.ID.String())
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
			if err := commonsgit.RemoveLocks(dir); err != nil {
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
	case "github", "gitlab", "azure_devops", "git":
		return s.updateMirror(ctx, repo)
	default:
		return "", fmt.Errorf("repository %s has source %q, not push, github, gitlab, azure_devops or git", repo.ID, repo.Source)
	}
}

// LocalGitDir is repo's git directory on serve as it was last brought up to date, without
// fetching: a pushed repository's bare repository, or the mirror of one from GitHub or a git
// connection.
func (s *Sources) LocalGitDir(repo Repo) string {
	if repo.Source != "push" {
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
