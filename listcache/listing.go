package listcache

import (
	"cmp"
	"context"
	"fmt"
	"io/fs"
	"slices"
	"strings"
	"time"

	"github.com/flanksource/clicky/cache"
	"github.com/flanksource/clicky/cache/collection"
	"github.com/flanksource/clicky/cache/registry"
	"github.com/flanksource/commons/logger"
	"github.com/google/uuid"

	"github.com/flanksource/gavel/tenant"
)

// DefaultTTL bounds how long a listing row outlives its last write in L2.
const DefaultTTL = 24 * time.Hour

// Spec declares one organization-scoped listing.
type Spec[T any] struct {
	// Name is the registry resource name and the collection namespace.
	Name string
	ID   func(T) string
	// Org is the organization a row belongs to: the collection scope.
	Org func(T) uuid.UUID
	// Source reads one row from the system the listing caches.
	Source     func(ctx context.Context, org uuid.UUID, id string) (T, error)
	Indexes    []collection.Index[T]
	Ref        *collection.Reference[T]
	Prewarm    collection.Prewarm
	SourceMany func(context.Context, uuid.UUID, []string) ([]T, error)
	TTL        time.Duration
	// Middleware runs around every read of the listing's source.
	Middleware []collection.SourceMiddleware
	// View, when set, adapts each served row to the request, such as the
	// caller's own read state, before the registry filters it. Cached rows hold
	// only what every member of the organization sees.
	View func(ctx context.Context) (func(T) T, error)
	// Visibility resolves row permissions and their revision for scoped resource reads.
	Visibility func(ctx context.Context) (func(T) bool, string, error)
	// PrivateOwner returns an owner ID for a private row or "" for public rows.
	PrivateOwner func(T) string
	// Window, when set, holds only the recent rows in the collection's L0 and
	// reads the rest from their system on request.
	Window *Window[T]
}

// WindowRequest selects one partition and its lower activity bound.
type WindowRequest struct {
	Org          uuid.UUID
	PrivateOwner string
	Since        time.Time
}

// Window keeps a listing's recent rows, those updated or read within Since,
// in the collection's L0. A request whose filter bounds the row type's ref
// field (tagged `index:"<name>,sort" cache:"ref"`) at or after now-Since is
// answered from L0; any other request reads Changed.
type Window[T any] struct {
	// Updated is a row's ref field: the time its tag ranks and sorts it by.
	Updated func(T) time.Time
	Since   time.Duration
	// Changed reads every row of org updated at or after since; a zero since
	// reads every row. It warms and refreshes L0, and answers what L0 lacks.
	Changed func(ctx context.Context, req WindowRequest) ([]T, error)
}

// Listing is an organization-scoped collection served as a registry resource.
type Listing[T any] struct {
	*collection.Collection[T]
	Name     string
	view     func(ctx context.Context) (func(T) T, error)
	visible  func(ctx context.Context) (func(T) bool, string, error)
	KeyOf    func(T) collection.Key
	private  bool
	complete bool
	window   *Window[T]
}

// Close releases an initialized listing, including during a partial dashboard startup.
func (l *Listing[T]) Close(ctx context.Context) error {
	if l == nil {
		return nil
	}
	return l.Collection.Close(ctx)
}

// Open builds the listing's collection on store.
func Open[T any](ctx context.Context, store *Store, spec Spec[T]) (*Listing[T], error) {
	if spec.Name == "" || spec.ID == nil || spec.Org == nil {
		return nil, fmt.Errorf("listing %q: name, id and org are required", spec.Name)
	}
	ttl := spec.TTL
	if ttl == 0 {
		ttl = DefaultTTL
	}
	scopeOf := func(row T) string {
		org := spec.Org(row)
		if org != tenant.LocalOrgID && spec.PrivateOwner != nil {
			if owner := spec.PrivateOwner(row); owner != "" {
				return org.String() + "/user/" + owner
			}
		}
		return org.String()
	}
	opts := collection.Options[T]{
		Namespace:   "gavel:" + spec.Name + ":v2",
		Partitioned: true,
		PartitionTenant: func(scope string) string {
			org, _, _ := strings.Cut(scope, "/")
			return org
		},
		ID:         spec.ID,
		Scope:      scopeOf,
		Store:      store.ChangeStore,
		TTL:        ttl,
		Indexes:    spec.Indexes,
		Ref:        spec.Ref,
		Prewarm:    spec.Prewarm,
		Middleware: spec.Middleware,
		OnError:    func(err error) { logger.Warnf("listing %s cache: %v", spec.Name, err) },
	}
	// Clicky's scheduler supplies the partition but has no request context.
	sourceContext := func(ctx context.Context, name string) (context.Context, uuid.UUID, error) {
		org, err := uuid.Parse(name)
		if err != nil {
			return nil, uuid.Nil, fmt.Errorf("listing %s: scope %q is not an organization: %w", spec.Name, name, err)
		}
		ctx, err = tenant.ForPartition(ctx, org)
		return ctx, org, err
	}
	if spec.SourceMany != nil {
		opts.SourceMany = func(ctx context.Context, scope string, ids []string) ([]T, error) {
			prefix, _, _ := strings.Cut(scope, "/")
			ctx, org, err := sourceContext(ctx, prefix)
			if err != nil {
				return nil, err
			}
			rows, err := spec.SourceMany(ctx, org, ids)
			if err != nil {
				return nil, err
			}
			for _, row := range rows {
				if scopeOf(row) != scope {
					return nil, fmt.Errorf("listing %s: batch row outside %s: %w", spec.Name, scope, fs.ErrPermission)
				}
			}
			return rows, nil
		}
	}
	if spec.Source != nil {
		opts.Source = func(ctx context.Context, k collection.Key) (T, error) {
			name, _, _ := strings.Cut(k.Scope, "/")
			ctx, org, err := sourceContext(ctx, name)
			if err != nil {
				var zero T
				return zero, err
			}
			row, err := spec.Source(ctx, org, k.ID)
			if err == nil && scopeOf(row) != k.Scope {
				var zero T
				return zero, collection.ErrNotFound
			}
			return row, err
		}
	}
	if w := spec.Window; w != nil {
		if w.Updated == nil || w.Since <= 0 || w.Changed == nil {
			return nil, fmt.Errorf("listing %s: a window needs Updated, a positive Since and Changed", spec.Name)
		}
		changed := func(ctx context.Context, scope string, since time.Time) ([]T, error) {
			name, owner, _ := strings.Cut(scope, "/user/")
			ctx, org, err := sourceContext(ctx, name)
			if err != nil {
				return nil, err
			}
			rows, err := w.Changed(ctx, WindowRequest{Org: org, PrivateOwner: owner, Since: since})
			if err != nil || spec.PrivateOwner == nil || org == tenant.LocalOrgID {
				return rows, err
			}
			return slices.DeleteFunc(rows, func(row T) bool { return scopeOf(row) != scope }), nil
		}
		opts.Prewarm = collection.Prewarm{Since: w.Since}
		opts.SourceChanged = changed
		opts.QuerySource = windowSource(spec, changed)
	}
	c, err := collection.New(ctx, opts)
	if err != nil {
		return nil, fmt.Errorf("listing %s: %w", spec.Name, err)
	}
	return &Listing[T]{
		Collection: c, Name: spec.Name, view: spec.View, visible: spec.Visibility, private: spec.PrivateOwner != nil,
		window: spec.Window, complete: opts.Prewarm.All,
		KeyOf: func(row T) collection.Key { return collection.Key{Scope: scopeOf(row), ID: spec.ID(row)} },
	}, nil
}

// windowSource answers what L0 does not hold from the window's Changed: a
// whole read of the rows updated since q.Since, as the registry asks.
func windowSource[T any](spec Spec[T], changed func(context.Context, string, time.Time) ([]T, error)) collection.QuerySource[T] {
	updated := spec.Window.Updated
	return func(ctx context.Context, q collection.Query[T]) (collection.Page[T], error) {
		if len(q.Filters) > 0 || len(q.Facets) > 0 || q.Scopes == nil {
			return collection.Page[T]{}, fmt.Errorf("listing %s: its source reads the rows of named organizations, without index filters or facets", spec.Name)
		}
		var rows []T
		for _, scope := range q.Scopes {
			read, err := changed(ctx, scope, q.Since)
			if err != nil {
				return collection.Page[T]{}, err
			}
			for _, row := range read {
				if (q.Until.IsZero() || updated(row).Before(q.Until)) && (q.Match == nil || q.Match(row)) {
					rows = append(rows, row)
				}
			}
		}
		slices.SortStableFunc(rows, func(a, b T) int {
			by := updated(a).Compare(updated(b))
			if q.Desc {
				by = -by
			}
			return cmp.Or(by, cmp.Compare(spec.ID(a), spec.ID(b)))
		})
		page := collection.Page[T]{Total: len(rows)}
		start := min(q.Offset, len(rows))
		end := len(rows)
		if q.Limit > 0 {
			end = min(start+q.Limit, end)
		}
		page.Items, page.HasMore = rows[start:end], end < len(rows)
		return page, nil
	}
}

// Covers reports whether a missing row can be treated as deleted by a recent scan.
func (l *Listing[T]) Covers(row T, now time.Time) bool {
	return l.window == nil || !l.window.Updated(row).Before(now.Add(-l.window.Since))
}

// Held reconciles complete catalogs against their resident rows even after L2
// expiry. Windowed catalogs include historical lookups for partition revocation.
func (l *Listing[T]) Held(ctx context.Context, org uuid.UUID, match func(T) bool) ([]T, error) {
	scopes, err := l.storedScopes(ctx, org)
	if err != nil {
		return nil, err
	}
	q := collection.Query[T]{Scopes: scopes, Match: match}

	read := l.Stored
	if l.complete {
		read = l.Query
	}
	page, err := read(ctx, q)
	return page.Items, err
}

// WarmOrg starts the configured L0 policy for the organization's partitions.
func (l *Listing[T]) WarmOrg(ctx context.Context, org uuid.UUID) error {
	scopes, err := l.storedScopes(ctx, org)
	if err != nil {
		return err
	}
	if err := l.Prewarm(ctx, scopes...); err != nil {
		return fmt.Errorf("listing %s: warm organization %s: %w", l.Name, org, err)
	}
	return nil
}

// Key addresses the row id of org.
func Key(org uuid.UUID, id string) collection.Key {
	return collection.Key{Scope: org.String(), ID: id}
}

// Register serves l on r as a resource readable only by the request's organization.
func Register[T any](r *registry.Registry, l *Listing[T]) error {
	src := l.Resource(l.options())
	return registry.NewResource[T](l.Name).From(src).RegisterIn(r)
}

// ChangesFor binds a detail snapshot to the same scopes and revision as the registry feed.
func (l *Listing[T]) ChangesFor(ctx context.Context) (cache.ChangeFeed, error) {
	return l.Access(l.options()).Changes(ctx)
}

// QueryFor reads a caller's visible rows using the registry's scope and projection.
func (l *Listing[T]) QueryFor(ctx context.Context, q collection.Query[T]) (collection.Page[T], error) {
	return l.Access(l.options()).Query(ctx, q)
}

func (l *Listing[T]) options() collection.ResourceOptions[T] {
	opts := collection.ResourceOptions[T]{
		Scopes: l.readScopes, Project: l.view,
		AuthorizationRevision: func(ctx context.Context) (string, error) {
			if err := tenant.CheckMembership(ctx); err != nil {
				return "", err
			}
			scope := tenant.Current(ctx)
			var authorization string
			if scope.UserID != nil {
				authorization = scope.UserID.String() + "/" + scope.Role
			}
			if l.visible != nil {
				_, revision, err := l.visible(ctx)
				return authorization + "/" + revision, err
			}
			return authorization, nil
		},
	}
	if l.visible != nil {
		opts.Authorize = func(ctx context.Context, _ collection.ResourceOperation) error { return tenant.CheckMembership(ctx) }
		opts.Visible = func(ctx context.Context) (func(T) bool, error) {
			visible, _, err := l.visible(ctx)
			return visible, err
		}
	}
	return opts
}

func (l *Listing[T]) readScopes(ctx context.Context) ([]string, error) {
	scopes, err := OrgScopes(ctx)
	if err != nil {
		return nil, err
	}
	scope := tenant.Current(ctx)
	if l.private && !scope.IsLocal() && scope.UserID != nil {
		scopes = append(scopes, scopes[0]+"/user/"+scope.UserID.String())
	}
	return scopes, nil
}

// storedScopes is for system reconciliation only, including formerly visible rows.
func (l *Listing[T]) storedScopes(ctx context.Context, org uuid.UUID) ([]string, error) {
	scopes := []string{org.String()}
	if l.private && org != tenant.LocalOrgID {
		all, err := l.Scopes(ctx)
		if err != nil {
			return nil, err
		}
		for _, scope := range all {
			if strings.HasPrefix(scope, scopes[0]+"/user/") {
				scopes = append(scopes, scope)
			}
		}
	}
	return scopes, nil
}

// OrgScopes is the request's organization: the only scope it may read.
func OrgScopes(ctx context.Context) ([]string, error) {
	scope, err := tenant.FromContext(ctx)
	if err != nil {
		return nil, err
	}
	org := scope.OrgID
	if org == uuid.Nil {
		return nil, fmt.Errorf("listing: the request acts for no organization: %w", fs.ErrPermission)
	}
	return []string{org.String()}, nil
}
