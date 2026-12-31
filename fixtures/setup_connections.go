package fixtures

import (
	"context"
	"errors"
	"fmt"
	"os"

	"github.com/flanksource/commons-db/connection/plugin"
	dbcontext "github.com/flanksource/commons-db/context"

	"github.com/flanksource/gavel/connectionuse"
)

// takeConnectionUses is an authored setup without its `connections:` list, and
// that list; nil when connections are configured by kind instead.
func takeConnectionUses(setup any) (any, *ConnectionUses, error) {
	root, ok := setup.(orderedObject)
	if !ok {
		return setup, nil, nil
	}
	rest := make(orderedObject, 0, len(root))
	var uses *ConnectionUses
	for _, member := range root {
		if list, ok := member.Value.([]any); ok && member.Key == "connections" {
			uses = &ConnectionUses{}
			if err := uses.parse(list); err != nil {
				return nil, nil, err
			}
			continue
		}
		rest = append(rest, member)
	}
	return rest, uses, nil
}

// waitsForParams reports whether a setup can only be prepared once the form is
// answered: it, or a connection it uses, reads params.
func (d declaredSetup) waitsForParams() (bool, error) {
	if setupReadsParams(d.spec) {
		return true, nil
	}
	_, err := d.connecting(setupVars(nil), nil)
	if errors.Is(err, errParamsUnanswered) {
		return true, nil
	}
	return false, err
}

// setupVars are the roots a setup's connections render over: the environment,
// and the steps that ran once there is a scope.
func setupVars(scope *StepScope) map[string]any {
	if scope == nil {
		return map[string]any{"env": NewEnv(os.Environ()).Map()}
	}
	vars := stepIDRoots(scope)
	vars["env"], vars["steps"] = scope.Env.Map(), scope.StepOutputs()
	return vars
}

func (d declaredSetup) connecting(vars map[string]any, host dbcontext.ConnectionResolver) (connecting, error) {
	set, err := d.connections.Render(vars)
	if err != nil {
		return connecting{}, err
	}
	uses, err := d.spec.uses.render(vars, set)
	return connecting{uses: uses, target: plugin.TargetHost, reason: "fixture setup",
		catalog: CatalogRequest{WorkDir: d.sourceDir, Host: host, Set: set}}, err
}

// connect adds the setup's `connections:` list to what was prepared. The
// setup's own env and dotenv win over it.
func (d declaredSetup) connect(ctx context.Context, prepared *PreparedSetup, vars map[string]any, host dbcontext.ConnectionResolver) error {
	if d.spec.uses == nil {
		return nil
	}
	connecting, err := d.connecting(vars, host)
	if err != nil {
		return fmt.Errorf("%s: setup: %w", d.mdPath, err)
	}
	if _, bounded := ctx.Deadline(); !bounded {
		if err := connectionuse.RequireTTL(connecting.uses, "the whole file"); err != nil {
			return fmt.Errorf("%s: setup: %w", d.mdPath, err)
		}
	}
	given, err := connecting.prepare(ctx)
	if err != nil {
		return fmt.Errorf("%s: setup: %w", d.mdPath, err)
	}
	if given == nil {
		return nil
	}
	if prepared.Env == nil {
		prepared.Env = map[string]string{}
	}
	for name, value := range given.Env {
		if _, set := prepared.Env[name]; !set {
			prepared.Env[name] = value
		}
	}
	prepared.pathVars, prepared.given = given.PathVars, given
	teardown := prepared.cleanup
	prepared.cleanup = func() error {
		err := given.Release(context.WithoutCancel(ctx))
		if teardown != nil {
			err = errors.Join(err, teardown())
		}
		return err
	}
	return nil
}
