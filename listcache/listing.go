package listcache

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"io/fs"
	"iter"
	"slices"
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
	Source  func(ctx context.Context, org uuid.UUID, id string) (T, error)
	Indexes []collection.Index[T]
	TTL     time.Duration
	// View, when set, adapts each served row to the request, such as the
	// caller's own read state, before the registry filters it. Cached rows hold
	// only what every member of the organization sees.
	View func(ctx context.Context) (func(T) T, error)
	// Match, when set, is which of the organization's rows the request may
	// read, such as a member's private rows: other rows are not listed, not
	// found and not in the change feed.
	Match func(ctx context.Context) (func(T) bool, error)
	// Window, when set, holds only the recent rows in the collection's L0 and
	// reads the rest from their system on request.
	Window *Window[T]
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
	Changed func(ctx context.Context, org uuid.UUID, since time.Time) ([]T, error)
}

// Listing is an organization-scoped collection served as a registry resource.
type Listing[T any] struct {
	*collection.Collection[T]
	Name   string
	view   func(ctx context.Context) (func(T) T, error)
	match  func(ctx context.Context) (func(T) bool, error)
	window time.Duration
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
	opts := collection.Options[T]{
		Namespace: "gavel:" + spec.Name + ":v1",
		ID:        spec.ID,
		Scope:     func(row T) string { return spec.Org(row).String() },
		Store:     store.ChangeStore,
		TTL:       ttl,
		Indexes:   spec.Indexes,
		OnError:   func(err error) { logger.Warnf("listing %s cache: %v", spec.Name, err) },
	}
	if spec.Source != nil {
		opts.Source = func(ctx context.Context, k collection.Key) (T, error) {
			org, err := uuid.Parse(k.Scope)
			if err != nil {
				var zero T
				return zero, fmt.Errorf("listing %s: scope %q is not an organization: %w", spec.Name, k.Scope, err)
			}
			return spec.Source(ctx, org, k.ID)
		}
	}
	if w := spec.Window; w != nil {
		if w.Updated == nil || w.Since <= 0 || w.Changed == nil {
			return nil, fmt.Errorf("listing %s: a window needs Updated, a positive Since and Changed", spec.Name)
		}
		changed := func(ctx context.Context, scope string, since time.Time) ([]T, error) {
			org, err := uuid.Parse(scope)
			if err != nil {
				return nil, fmt.Errorf("listing %s: scope %q is not an organization: %w", spec.Name, scope, err)
			}
			return w.Changed(ctx, org, since)
		}
		opts.Prewarm = collection.Prewarm{Since: w.Since}
		opts.SourceChanged = changed
		opts.QuerySource = windowSource(spec, changed)
	}
	c, err := collection.New(ctx, opts)
	if err != nil {
		return nil, fmt.Errorf("listing %s: %w", spec.Name, err)
	}
	l := &Listing[T]{Collection: c, Name: spec.Name, view: spec.View, match: spec.Match}
	if spec.Window != nil {
		l.window = spec.Window.Since
	}
	return l, nil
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

// Held is the rows of org the listing holds that match selects: L0's, for a
// windowed listing, whose older rows only their system holds.
func (l *Listing[T]) Held(ctx context.Context, org uuid.UUID, match func(T) bool) ([]T, error) {
	q := collection.Query[T]{Scopes: []string{org.String()}, Match: match}
	if l.window > 0 {
		// A minute inside the window, so L0, whose floor follows the clock, still covers it.
		q.Since = time.Now().Add(-l.window + time.Minute)
	}
	page, err := l.Query(ctx, q)
	return page.Items, err
}

// WarmOrg loads org's window into L0 before its first read, which would
// otherwise answer from an L0 still warming in the background. A listing
// without a window holds every row and needs no warm.
func (l *Listing[T]) WarmOrg(ctx context.Context, org uuid.UUID) error {
	if l.window == 0 {
		return nil
	}
	if err := l.Prewarm(ctx, org.String()); err != nil {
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
	src := l.Resource(collection.ResourceOptions[T]{Scopes: OrgScopes, Match: l.match})
	if l.match != nil {
		src.Changes = matchedChanges(src)
	}
	if l.view != nil {
		src = viewed(src, l.view)
	}
	return registry.NewResource[T](l.Name).From(src).RegisterIn(r)
}

// matchedChanges drops from src's change feed the added and updated rows the
// request may not read, by looking each changed row up as the request. Every
// other kind (a removal, a dropped batch or scope) names rows that can no
// longer be read to decide, so it reaches every member of the organization: it
// discloses only keys.
func matchedChanges[T any](src registry.Source[T]) registry.ChangesFunc {
	return func(ctx context.Context) (cache.ChangeFeed, error) {
		feed, err := src.Changes(ctx)
		if err != nil {
			return feed, err
		}
		scoped := feed.Allow
		feed.Allow = func(ctx context.Context, change cache.Change) (bool, error) {
			if scoped != nil {
				if ok, err := scoped(ctx, change); !ok || err != nil {
					return ok, err
				}
			}
			if change.Kind != cache.Added && change.Kind != cache.Updated {
				return true, nil
			}
			_, err := src.Lookup(ctx, change.Key)
			if errors.Is(err, fs.ErrNotExist) {
				return false, nil
			}
			return err == nil, err
		}
		return feed, nil
	}
}

func viewed[T any](src registry.Source[T], view func(ctx context.Context) (func(T) T, error)) registry.Source[T] {
	rows, lookup := src.Rows, src.Lookup
	src.Rows = func(ctx context.Context, req registry.Request) (iter.Seq2[T, error], error) {
		adapt, err := view(ctx)
		if err != nil {
			return nil, err
		}
		seq, err := rows(ctx, req)
		if err != nil {
			return nil, err
		}
		return func(yield func(T, error) bool) {
			for row, err := range seq {
				if err == nil {
					row = adapt(row)
				}
				if !yield(row, err) {
					return
				}
			}
		}, nil
	}
	src.Lookup = func(ctx context.Context, id string) (T, error) {
		row, err := lookup(ctx, id)
		if err != nil {
			return row, err
		}
		adapt, err := view(ctx)
		if err != nil {
			var zero T
			return zero, err
		}
		return adapt(row), nil
	}
	return src
}

// OrgScopes is the request's organization: the only scope it may read.
func OrgScopes(ctx context.Context) ([]string, error) {
	org := tenant.FromContext(ctx).OrgID
	if org == uuid.Nil {
		return nil, fmt.Errorf("listing: the request acts for no organization: %w", fs.ErrPermission)
	}
	return []string{org.String()}, nil
}
