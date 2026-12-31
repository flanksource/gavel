// Package resource owns the Clicky collections used by GitHub reads.
package resource

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io/fs"
	"reflect"
	"strings"
	"time"

	"github.com/flanksource/clicky/cache/collection"
	"github.com/flanksource/gavel/tenant"
	"github.com/google/uuid"
)

// Scope binds the request to an organization and a credential fingerprint.
// ID includes the repository and all dimensions affecting the representation.
type Request struct {
	Name, Scope, ID string
	TTL             time.Duration
	// Refresh requires this process's loader, even after a concurrent shared load.
	Refresh bool
	// Force asks the source unless a process sharing the store confirmed the
	// value within MaxAge. Zero MaxAge joins only a read already in progress.
	Force  bool
	MaxAge time.Duration
}

// LoadContext is what a loader receives and the only context GitHub reads
// accept, so a read cannot be made outside a collection's source callback.
type LoadContext interface {
	context.Context
	loading()
}

type loadContext struct{ context.Context }

func (loadContext) loading() {}

// Rebind carries a loader's permission to read to a context derived from it.
func Rebind(_ LoadContext, ctx context.Context) LoadContext { return loadContext{ctx} }

// Stream reads something still being written, such as a running job's log,
// which no collection can hold.
func Stream(ctx context.Context, read func(LoadContext) error) error {
	if err := tenant.CheckMembership(ctx); err != nil {
		return err
	}
	return read(loadContext{ctx})
}

// A snapshot owns its encoded value. Readers can freely attach logs or
// decorate a returned value without modifying another caller's snapshot.
type snapshot struct {
	ID        string
	Org       string
	Value     json.RawMessage
	ExpiresAt time.Time
}

func (req Request) newSnapshot(key collection.Key, body json.RawMessage) snapshot {
	return snapshot{ID: key.ID, Org: key.Scope, Value: body, ExpiresAt: time.Now().Add(req.TTL)}
}

type sourceKey struct{}
type source func(context.Context, collection.Key) (snapshot, error)

func loadSnapshot(ctx context.Context, k collection.Key) (snapshot, error) {
	load, ok := ctx.Value(sourceKey{}).(source)
	if !ok {
		return snapshot{}, fmt.Errorf("github collection %s has no loader", k.ID)
	}
	return load(ctx, k)
}

func bind[T any](ctx context.Context, req Request) (*collection.Collection[snapshot], collection.Key, error) {
	var empty collection.Key
	if err := ctx.Err(); err != nil {
		return nil, empty, err
	}
	org, principal, ok := strings.Cut(req.Scope, ":")
	id, err := uuid.Parse(org)
	if err != nil || id == uuid.Nil || !ok || principal == "" || req.ID == "" || req.Name == "" || req.TTL <= 0 {
		return nil, empty, fmt.Errorf("invalid GitHub collection request for %q", req.Name)
	}
	if err := tenant.CheckMembership(ctx); err != nil {
		return nil, empty, err
	}
	caller := tenant.Current(ctx)
	if caller.OrgID != id && (!caller.IsLocal() || caller.UserID != nil) {
		return nil, empty, fmt.Errorf("GitHub resource organization mismatch: %w", fs.ErrPermission)
	}
	digest := sha256.Sum256([]byte(principal + "\x00" + req.ID))
	key := collection.Key{Scope: id.String(), ID: hex.EncodeToString(digest[:])}
	c, err := catalogFor(ctx).get(ctx, req, reflect.TypeFor[T]())
	return c, key, err
}

func decode[T any](row snapshot) (T, error) {
	var value T
	err := json.Unmarshal(row.Value, &value)
	return value, err
}

// Read binds the loader only for this operation. Credentials never enter
// the registry, the stored value or a long-lived background closure.
func Read[T any](ctx context.Context, req Request, load func(LoadContext) (T, error)) (T, error) {
	var zero T
	if load == nil {
		return zero, fmt.Errorf("missing GitHub loader for %s", req.Name)
	}
	c, key, err := bind[T](ctx, req)
	if err != nil {
		return zero, err
	}
	ctx = context.WithValue(ctx, sourceKey{}, source(func(ctx context.Context, k collection.Key) (snapshot, error) {
		value, err := load(loadContext{ctx})
		if err != nil {
			return snapshot{}, err
		}
		body, err := json.Marshal(value)
		if err != nil {
			return snapshot{}, err
		}
		return req.newSnapshot(k, body), nil
	}))
	if req.Refresh || req.Force {
		if req.Refresh {
			err = c.Refresh(ctx, key)
		} else {
			err = c.RefreshIfOlder(ctx, req.MaxAge, key)
		}
		if err != nil {
			return zero, err
		}
		row, ok, err := c.Lookup(ctx, key)
		if err != nil {
			return zero, err
		}
		if !ok {
			return zero, collection.ErrNotFound
		}
		return decode[T](row)
	}
	row, err := c.Get(ctx, key)
	if err != nil {
		return zero, err
	}
	return decode[T](row)
}

// Peek never calls the source, including after a transient failure.
func Peek[T any](ctx context.Context, req Request) (T, bool, error) {
	var zero T
	c, key, err := bind[T](ctx, req)
	if err != nil {
		return zero, false, err
	}
	row, found, err := c.Lookup(ctx, key)
	if !found || err != nil {
		return zero, false, err
	}
	value, err := decode[T](row)
	return value, err == nil, err
}

// Put seeds a related resource, for example a job in a fetched workflow.
func Put[T any](ctx context.Context, req Request, value T) error {
	c, key, err := bind[T](ctx, req)
	if err != nil {
		return err
	}
	body, err := json.Marshal(value)
	if err != nil {
		return err
	}
	return c.Put(ctx, req.newSnapshot(key, body))
}

func Delete[T any](ctx context.Context, req Request) error {
	c, key, err := bind[T](ctx, req)
	if err != nil {
		return err
	}
	return c.Delete(ctx, key)
}
