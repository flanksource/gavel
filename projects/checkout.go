package projects

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	gavelgit "github.com/flanksource/gavel/git"
)

// ErrUnregisteredCheckout marks a directory that is neither a registered project's checkout nor
// one of its worktrees: an operation addressed to it is refused before git runs there.
var ErrUnregisteredCheckout = errors.New("not a registered project checkout")

// Checkout is a registered project's worktree, its main checkout included.
type Checkout struct {
	Project Project
	// Dir is the project's main checkout, where repository-wide git commands run.
	Dir string
	// Worktree is the worktree the resolved directory names, as git lists it.
	Worktree gavelgit.Worktree
}

// RegisteredCheckout resolves dir to the checkout of the registered project that owns it: the
// checkout itself, or a worktree git lists for it. Any other directory is refused, so a caller
// naming a path cannot have gavel probe arbitrary directories.
func RegisteredCheckout(ctx context.Context, dir string) (string, error) {
	checkout, err := ResolveCheckout(ctx, dir)
	return checkout.Dir, err
}

// ResolveCheckout is RegisteredCheckout that also returns the project and the worktree dir names,
// as git lists it — the main checkout's own entry when dir is the checkout.
func ResolveCheckout(ctx context.Context, dir string) (Checkout, error) {
	if dir == "" || !filepath.IsAbs(dir) {
		return Checkout{}, fmt.Errorf("%w: expected an absolute directory, got %q", ErrUnregisteredCheckout, dir)
	}
	catalog, err := Shared(ctx)
	if err != nil {
		return Checkout{}, err
	}
	project, err := catalog.ForDir(ctx, dir)
	if main, linked := linkedWorktreeCheckout(dir); errors.Is(err, ErrNotFound) && linked {
		// A worktree placed beside its checkout rather than inside it belongs to the project of the
		// checkout its .git file names; the worktree list below confirms it.
		project, err = catalog.ForDir(ctx, main)
	}
	if errors.Is(err, ErrNotFound) {
		return Checkout{}, fmt.Errorf("%w: %s is not a registered project checkout or one of its worktrees", ErrUnregisteredCheckout, dir)
	}
	if err != nil {
		return Checkout{}, err
	}
	checkout := project.ResolvedDir()
	worktrees, err := gavelgit.ListWorktrees(checkout)
	if err != nil {
		return Checkout{}, err
	}
	want := canonicalDir(dir)
	for _, wt := range worktrees {
		if canonicalDir(wt.Path) == want {
			return Checkout{Project: project, Dir: checkout, Worktree: wt}, nil
		}
	}
	return Checkout{}, fmt.Errorf("%w: %s is inside project %s but is neither its checkout nor one of its worktrees", ErrUnregisteredCheckout, dir, project.Name)
}

// linkedWorktreeCheckout is the main checkout a linked worktree's .git file points into
// ("gitdir: <checkout>/.git/worktrees/<name>"), read without running git in dir.
func linkedWorktreeCheckout(dir string) (string, bool) {
	data, err := os.ReadFile(filepath.Join(dir, ".git"))
	if err != nil {
		return "", false
	}
	gitDir, ok := strings.CutPrefix(strings.TrimSpace(string(data)), "gitdir: ")
	if !ok || !filepath.IsAbs(gitDir) || filepath.Base(filepath.Dir(gitDir)) != "worktrees" {
		return "", false
	}
	return filepath.Dir(filepath.Dir(filepath.Dir(gitDir))), true
}

func canonicalDir(dir string) string {
	if resolved, err := filepath.EvalSymlinks(dir); err == nil {
		return resolved
	}
	return filepath.Clean(dir)
}
