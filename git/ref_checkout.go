package git

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

// RefCheckout is a temporary detached worktree of one commit, so tests and linters can run on a ref
// without touching the caller's checkout.
type RefCheckout struct {
	// Repo is the root of the checkout the ref was resolved in, and Dir the worktree's.
	Repo, Dir string
	SHA       string
	// fetched is the private ref that holds a commit fetched for this checkout; "" for a local one.
	fetched string
}

// CheckoutRef checks ref out from the repository holding dir. A ref the repository doesn't have,
// such as a branch nobody fetched or pull/12/head, is fetched from origin.
//
// The worktree is a sibling of the repository, so go.mod replaces and package.json links to
// neighbouring checkouts, and the .gavel.yaml siblings share, resolve as they do in the original.
func CheckoutRef(ctx context.Context, dir, ref string) (_ *RefCheckout, err error) {
	if ref, err = CheckedRevision(ref); err != nil {
		return nil, err
	}
	out, err := gitOutput(dir, "rev-parse", "--show-toplevel")
	if err != nil {
		return nil, err
	}
	checkout := &RefCheckout{Repo: strings.TrimSpace(string(out))}
	suffix := strings.ToLower(rand.Text()[:8])
	if checkout.SHA, err = RevParse(checkout.Repo, ref); err != nil {
		fetched := "refs/gavel/checkouts/" + suffix
		if fetchErr := gitRun(ctx, checkout.Repo, "fetch", "--quiet", "--no-tags", "--no-write-fetch-head", "--refmap=", "origin", "+"+ref+":"+fetched); fetchErr != nil {
			return nil, fmt.Errorf("%w; fetching it from origin failed too: %w", err, fetchErr)
		}
		checkout.fetched = fetched
		if checkout.SHA, err = RevParse(checkout.Repo, fetched); err != nil {
			return nil, errors.Join(err, checkout.Close())
		}
	}
	checkout.Dir = filepath.Join(filepath.Dir(checkout.Repo), fmt.Sprintf(".%s-%s-%s", filepath.Base(checkout.Repo), checkout.SHA[:12], suffix))
	if err := gitRun(ctx, checkout.Repo, "worktree", "add", "--quiet", "--detach", checkout.Dir, checkout.SHA); err != nil {
		return nil, errors.Join(fmt.Errorf("check out %s: %w", ref, err), checkout.Close())
	}
	return checkout, nil
}

// InHead reports whether the commit is part of what the original checkout has checked out.
func (c *RefCheckout) InHead(ctx context.Context) bool {
	return gitRun(ctx, c.Repo, "merge-base", "--is-ancestor", c.SHA, "HEAD") == nil
}

// Path is dir, a directory of the original checkout, in the worktree.
func (c *RefCheckout) Path(dir string) (string, error) {
	dir, err := filepath.EvalSymlinks(dir)
	if err != nil {
		return "", err
	}
	repo, err := filepath.EvalSymlinks(c.Repo)
	if err != nil {
		return "", err
	}
	relative, err := filepath.Rel(repo, dir)
	if err != nil || !filepath.IsLocal(relative) {
		return "", fmt.Errorf("%s is outside the repository %s", dir, c.Repo)
	}
	path := filepath.Join(c.Dir, relative)
	if _, err := os.Stat(path); err != nil {
		return "", fmt.Errorf("%s doesn't exist at %s", relative, c.SHA)
	}
	return path, nil
}

// Close removes the worktree and what was fetched for it. It outlives the run's context, which may
// be cancelled by then.
func (c *RefCheckout) Close() error {
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	var errs []error
	if c.Dir != "" {
		if _, err := os.Stat(c.Dir); err == nil {
			// A test run leaves untracked files behind, which only a forced removal deletes.
			errs = append(errs, gitRun(ctx, c.Repo, "worktree", "remove", "--force", c.Dir))
		}
	}
	if c.fetched != "" {
		errs = append(errs, gitRun(ctx, c.Repo, "update-ref", "-d", c.fetched))
	}
	return errors.Join(errs...)
}

func gitRun(ctx context.Context, dir string, args ...string) error {
	cmd := exec.CommandContext(ctx, "git", args...)
	cmd.Dir = dir
	// A missing credential must fail the fetch rather than wait for someone to type one.
	cmd.Env = append(os.Environ(), "GIT_TERMINAL_PROMPT=0")
	if out, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("git %s in %s: %w: %s", args[0], dir, err, strings.TrimSpace(string(out)))
	}
	return nil
}
