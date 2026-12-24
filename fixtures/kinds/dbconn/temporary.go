package dbconn

import (
	"errors"
	"fmt"
	"strings"
	"sync"

	dbcontext "github.com/flanksource/commons-db/context"
	"github.com/flanksource/commons-db/models"

	"github.com/flanksource/gavel/connectionuse"
	"github.com/flanksource/gavel/connectionuse/prepare"
	"github.com/flanksource/gavel/fixtures"
)

// temporary makes the credentials of the declarations with access: temporary,
// one for each, when it is first used.
type temporary struct {
	// base resolves the references the declarations name.
	base  dbcontext.Context
	lease fixtures.ConnectionLease

	mu   sync.Mutex
	made map[string]*models.Connection
}

// temporaryLayer answers a named entry declared with access: temporary with a
// credential made for it, and everything else through next.
func (t *temporary) temporaryLayer(set fixtures.ConnectionSet, next dbcontext.ConnectionResolver) dbcontext.ConnectionResolver {
	return func(ctx dbcontext.Context, reference string) (*models.Connection, error) {
		name := strings.TrimPrefix(reference, refPrefix)
		access := set.Access[name]
		ref, declared := set.Named[name].(string)
		if !declared || !access.Temporary() {
			return next(ctx, reference)
		}
		connection, err := t.make(ref, access)
		if err != nil {
			return nil, fmt.Errorf("connections.%s: %w", name, err)
		}
		return connection, nil
	}
}

func (t *temporary) make(ref string, access connectionuse.Access) (*models.Connection, error) {
	t.mu.Lock()
	defer t.mu.Unlock()
	key := fmt.Sprint(ref, access)
	if _, made := t.made[key]; !made {
		if t.lease.Release == nil {
			return nil, errors.New("access: temporary is for the connections of a step, or of a list under setup.connections: nothing here would give the credential back")
		}
		credential, err := prepare.Mint(t.base, prepare.Options{Plugins: fixtures.PluginRegistry(), Reason: t.lease.Reason},
			prepare.MintRequest{Reference: ref, Access: access, Needed: t.lease.Needed})
		if err != nil {
			return nil, err
		}
		t.lease.Release(credential.Release)
		if t.made == nil {
			t.made = map[string]*models.Connection{}
		}
		t.made[key] = credential.Connection
	}
	copied := *t.made[key]
	return &copied, nil
}

// use is a declared default, with a credential made for it when it asks for
// one.
func (c *Connections) use(d declaredDefault) (*Resolved, error) {
	if !d.access.Temporary() {
		return d.resolved, nil
	}
	made, err := c.make(d.resolved.Ref, d.access)
	if err != nil {
		return nil, fmt.Errorf("connections: %q: %w", d.ref, err)
	}
	hydrated, err := dbcontext.HydrateConnection(c.context, made)
	if err != nil {
		return nil, fmt.Errorf("hydrate connection %q: %w", d.ref, err)
	}
	return answering(c.context, hydrated), nil
}
