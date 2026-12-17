package entity

import (
	"context"
	"fmt"
	"net/http"
	"strings"

	"github.com/flanksource/clicky/entity"
	"github.com/flanksource/gavel/git/changeset"
	"github.com/flanksource/gavel/lint"
	prcreate "github.com/flanksource/gavel/pr/create"
	"github.com/flanksource/gavel/verify"
)

// requireHumanForHostConfig refuses a caller off the CLI (MCP, chat, a prompt's tool catalog or
// HTTP) once the worktree's changes since its merge-base with its base branch, committed or not,
// touch a file that decides what `gavel <command>` executes on the host. Hooks, tests and linters
// run as the user, outside any agent sandbox, so only a human at a terminal may run them over
// edited config. The base comes from origin's committed config, which the branch cannot retarget.
func requireHumanForHostConfig(ctx context.Context, worktree, command string) error {
	if entity.OperationSurfaceFromContext(ctx) == "cli" {
		return nil
	}
	base, err := prcreate.CommittedBase(worktree)
	if err != nil {
		return fmt.Errorf("resolve the base branch of %s to check its host config against: %w", worktree, err)
	}
	changes, err := changeset.Resolve(ctx, changeset.Options{Dir: worktree, Since: base})
	if err != nil {
		return fmt.Errorf("list the changes of %s since %s: %w", worktree, base, err)
	}
	cfg, err := verify.LoadGavelConfig(worktree)
	if err != nil {
		return fmt.Errorf("load the gavel configuration of %s: %w", worktree, err)
	}
	changed := lint.HostConfigChanges(changes, cfg)
	if len(changed) == 0 {
		return nil
	}
	return entity.NewStatusError(http.StatusForbidden, "host_config_changed", fmt.Sprintf(
		"%s changes %s since %s, which decide what `gavel %s` executes on the host; a human must run `gavel %s` from a terminal once they have reviewed them",
		worktree, strings.Join(changed, ", "), base, command, command))
}
