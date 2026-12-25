package git

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"time"

	commonsgit "github.com/flanksource/commons-db/git"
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
		// A fetch that fails can have written the ref by then, so Close removes it either way.
		checkout.fetched = "refs/gavel/checkouts/" + suffix
		if fetchErr := gitRun(ctx, checkout.Repo, "fetch", "--quiet", "--no-tags", "--no-recurse-submodules", "--no-write-fetch-head", "--refmap=", "origin", "+"+ref+":"+checkout.fetched); fetchErr != nil {
			return nil, errors.Join(fmt.Errorf("%w; fetching it from origin failed too: %w", err, fetchErr), checkout.Close())
		}
		if checkout.SHA, err = RevParse(checkout.Repo, checkout.fetched); err != nil {
			return nil, errors.Join(err, checkout.Close())
		}
	}
	checkout.Dir = filepath.Join(filepath.Dir(checkout.Repo), fmt.Sprintf(".%s-%s-%s", filepath.Base(checkout.Repo), checkout.SHA[:12], suffix))
	// A successful checkout can leave a smudge filter holding Git's output pipe open.
	if err := commonsgit.AddLocalWorktree(ctx, checkout.worktree()); err != nil && (!errors.Is(err, exec.ErrWaitDelay) || ctx.Err() != nil) {
		return nil, errors.Join(fmt.Errorf("check out %s: %w", ref, err), checkout.Close())
	}
	return checkout, nil
}

func (c *RefCheckout) worktree() commonsgit.LocalWorktreeOptions {
	return commonsgit.LocalWorktreeOptions{Repository: c.Repo, Path: c.Dir, Commit: c.SHA}
}

// IsHead reports whether the commit is the one the original checkout has checked out.
func (c *RefCheckout) IsHead() bool {
	head, err := RevParse(c.Repo, "HEAD")
	return err == nil && head == c.SHA
}

// Path is path, a file or directory of the original checkout, in the worktree. It needs to exist
// only there, and a symlink in the repository leads where it does at the worktree's commit.
func (c *RefCheckout) Path(path string) (string, error) {
	relative, err := c.relative(path)
	if err != nil {
		return "", err
	}
	inside := filepath.Join(c.Dir, relative)
	target, err := filepath.EvalSymlinks(inside)
	if err != nil {
		return "", fmt.Errorf("%s doesn't exist at %s", relative, c.SHA)
	}
	dir, err := filepath.EvalSymlinks(c.Dir)
	if err != nil {
		return "", err
	}
	if fromDir, err := filepath.Rel(dir, target); err != nil || !filepath.IsLocal(fromDir) {
		return "", fmt.Errorf("%s is outside the repository %s at %s", path, c.Repo, c.SHA)
	}
	return inside, nil
}

// relative is path from the repository's root. Only the symlinks that lead to the root are
// resolved: one inside the repository may lead elsewhere in another commit.
func (c *RefCheckout) relative(path string) (string, error) {
	path, err := filepath.Abs(path)
	if err != nil {
		return "", err
	}
	repo, err := filepath.EvalSymlinks(c.Repo)
	if err != nil {
		return "", err
	}
	for root := path; ; root = filepath.Dir(root) {
		if resolved, err := filepath.EvalSymlinks(root); err == nil && resolved == repo {
			return filepath.Rel(root, path)
		}
		if filepath.Dir(root) == root {
			break
		}
	}
	// A symlink outside the repository can lead to a directory below its root.
	original, err := evalExisting(path)
	if err != nil {
		return "", err
	}
	relative, err := filepath.Rel(repo, original)
	if err != nil || !filepath.IsLocal(relative) {
		return "", fmt.Errorf("%s is outside the repository %s", path, c.Repo)
	}
	return relative, nil
}

// evalExisting resolves the symlinks of the part of path that exists.
func evalExisting(path string) (string, error) {
	resolved, err := filepath.EvalSymlinks(path)
	if parent := filepath.Dir(path); errors.Is(err, os.ErrNotExist) && parent != path {
		if resolved, err = evalExisting(parent); err == nil {
			resolved = filepath.Join(resolved, filepath.Base(path))
		}
	}
	return resolved, err
}

// Close removes the worktree and what was fetched for it. It outlives the run's context, which may
// be cancelled by then.
func (c *RefCheckout) Close() error {
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	var errs []error
	if c.Dir != "" {
		errs = append(errs, commonsgit.RemoveLocalWorktree(ctx, c.worktree()))
	}
	if c.fetched != "" {
		errs = append(errs, gitRun(ctx, c.Repo, "update-ref", "-d", c.fetched))
	}
	return errors.Join(errs...)
}

// RepositoryEnv are the variables that point git at a repository, worktree or index whatever
// directory it runs in. A git hook has them set to the caller's.
var RepositoryEnv = []string{"GIT_DIR", "GIT_WORK_TREE", "GIT_INDEX_FILE", "GIT_COMMON_DIR", "GIT_PREFIX"}

// gitRun runs git without hooks: a relative core.hooksPath would run the ones of the commit being
// checked out, and nothing here is the user's own checkout or commit.
func gitRun(ctx context.Context, dir string, args ...string) error {
	cmd := exec.CommandContext(ctx, "git", append([]string{"-c", "core.hooksPath=" + os.DevNull}, args...)...)
	cmd.Dir = dir
	cmd.Env = slices.DeleteFunc(os.Environ(), func(entry string) bool {
		name, _, _ := strings.Cut(entry, "=")
		return slices.Contains(RepositoryEnv, name)
	})
	// A missing credential must fail the fetch rather than wait for someone to type one.
	cmd.Env = append(cmd.Env, "GIT_TERMINAL_PROMPT=0")
	// A filter outlives the git it is killed with and holds the output open.
	cmd.WaitDelay = time.Second
	// ErrWaitDelay is a git that succeeded and left something, such as a filter's daemon, running.
	if out, err := cmd.CombinedOutput(); err != nil && !errors.Is(err, exec.ErrWaitDelay) {
		return fmt.Errorf("git %s in %s: %w: %s", args[0], dir, err, strings.TrimSpace(string(out)))
	}
	return nil
}
