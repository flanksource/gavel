// Package entity declares a registered project's git worktrees and branches as
// clicky entities: one declaration generates `gavel git worktree …`
// and `gavel git branch …`, their /api/v1 routes, OpenAPI, MCP and chat tools, and the
// native lookups pickers read. A worktree is addressed by its absolute path and
// every operation runs against that worktree, never a call's working directory.
package entity

import (
	"context"
	"errors"
	"net/http"
	"sync"

	"github.com/flanksource/clicky/entity"
	"github.com/flanksource/gavel/projects"
)

// Register declares the worktree and branch entities in clicky's
// process-global registry, once: a second declaration would duplicate every
// generated command and route.
var Register = sync.OnceFunc(func() {
	registerWorktree()
	registerBranch()
})

// resolveCheckout resolves dir to the registered project checkout or worktree
// it names. A directory outside every registered project is the caller's
// mistake, answered as a 400 rather than a server fault.
func resolveCheckout(ctx context.Context, dir string) (projects.Checkout, error) {
	checkout, err := projects.ResolveCheckout(ctx, dir)
	if errors.Is(err, projects.ErrUnregisteredCheckout) {
		return projects.Checkout{}, entity.NewStatusError(http.StatusBadRequest, "invalid_repo", err.Error())
	}
	return checkout, err
}
