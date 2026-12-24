package verify

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"os"
	"slices"

	"github.com/flanksource/commons-db/connection/plugin"

	"github.com/flanksource/gavel/connectionuse"
	"github.com/flanksource/gavel/connectionuse/prepare"
	"github.com/flanksource/gavel/fixtures"
)

// PushedCommitEnv is set on the runs a gavel server starts for a pushed branch.
const PushedCommitEnv = "GAVEL_PUSH_SHA"

// HookUses are the connections a hook of .gavel.yaml is given.
type HookUses struct {
	// Hook names it in errors and to who grants a temporary credential.
	Hook string
	// WorkDir is whose .connections its references resolve through.
	WorkDir string
	Uses    []connectionuse.Use
}

// WithHookConnections runs a hook with the variables its connections set, as
// KEY=VALUE pairs to add to its environment, and gives them back once it
// returns. A run for a pushed branch refuses any: whoever pushes writes
// .gavel.yaml, and could ask for every credential of the server.
func WithHookConnections(ctx context.Context, hook HookUses, run func(env []string) error) error {
	if len(hook.Uses) == 0 {
		return run(nil)
	}
	if os.Getenv(PushedCommitEnv) != "" {
		return fmt.Errorf("hook %q: connections are not given to the hooks of a pushed branch", hook.Hook)
	}
	prepared, err := prepareHook(ctx, hook)
	if err != nil {
		return fmt.Errorf("hook %q: connections: %w", hook.Hook, err)
	}
	env := make([]string, 0, len(prepared.Env))
	for _, name := range slices.Sorted(maps.Keys(prepared.Env)) {
		env = append(env, name+"="+prepared.Env[name])
	}
	err = run(env)
	if released := prepared.Release(ctx); released != nil {
		err = errors.Join(err, fmt.Errorf("hook %q: release connections: %w", hook.Hook, released))
	}
	return err
}

func prepareHook(ctx context.Context, hook HookUses) (*prepare.Prepared, error) {
	if err := connectionuse.RequireTTL(hook.Uses, "a hook"); err != nil {
		return nil, err
	}
	if fixtures.StepConnectionCatalog == nil {
		return nil, errors.New("no connection catalog is registered to resolve them (import fixtures/kinds/dbconn)")
	}
	catalog, err := fixtures.StepConnectionCatalog(ctx, fixtures.CatalogRequest{WorkDir: hook.WorkDir})
	if err != nil {
		return nil, err
	}
	return prepare.Prepare(catalog, prepare.Options{Target: plugin.TargetHost, Plugins: fixtures.PluginRegistry(), Reason: "gavel hook " + hook.Hook}, hook.Uses)
}
