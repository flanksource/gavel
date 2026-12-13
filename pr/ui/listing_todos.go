package ui

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/flanksource/clicky/cache/collection"
	"github.com/google/uuid"

	"github.com/flanksource/gavel/listcache"
	"github.com/flanksource/gavel/tenant"
	"github.com/flanksource/gavel/todos"
	"github.com/flanksource/gavel/todos/native"
	todoruntime "github.com/flanksource/gavel/todos/runtime"
)

func openTodoListing(ctx context.Context, store *listcache.Store, l *Listings) (*listcache.Listing[TodoRow], error) {
	return listcache.Open(ctx, store, listcache.Spec[TodoRow]{
		Name: "todos",
		ID:   todoRowID,
		Org:  func(row TodoRow) uuid.UUID { return row.Org },
		Source: func(ctx context.Context, org uuid.UUID, id string) (TodoRow, error) {
			s, err := l.server(org)
			if err != nil {
				return TodoRow{}, err
			}
			return s.todoRow(ctx, id)
		},
		Indexes: []collection.Index[TodoRow]{
			{Name: "dir", Values: func(row TodoRow) []string { return filed(row.Dir) }},
			{Name: "workspaceId", Values: func(row TodoRow) []string { return filed(row.WorkspaceID) }},
			{Name: "status", Values: func(row TodoRow) []string { return filed(string(row.Status)) }},
			{Name: "priority", Values: func(row TodoRow) []string { return filed(string(row.Priority)) }},
			{Name: "labels", Values: func(row TodoRow) []string { return row.Labels }},
			{Name: "parentId", Values: func(row TodoRow) []string { return filed(row.ParentID) }},
		},
		View: func(ctx context.Context) (func(TodoRow) TodoRow, error) {
			s, err := l.server(tenant.FromContext(ctx).OrgID)
			if err != nil {
				return nil, err
			}
			hidden, err := hiddenProjects(ctx, s)
			if err != nil {
				return nil, err
			}
			return func(row TodoRow) TodoRow {
				row.Hidden = hidden.has(row.Dir)
				return row
			}, nil
		},
		PrivateOwner: func(row TodoRow) string {
			if native.Visibility(row.Visibility) == native.VisibilityPublic {
				return ""
			}
			if row.CreatedBy == "" {
				return "unowned"
			}
			return row.CreatedBy
		},
		// L0 holds the todos updated, or read, within todoWindow: the list's
		// default filter. Older todos are read from the database on request.
		Window: &listcache.Window[TodoRow]{
			Updated: func(row TodoRow) time.Time { return row.UpdatedAt },
			Since:   todoWindow,
			Changed: func(ctx context.Context, req listcache.WindowRequest) ([]TodoRow, error) {
				s, err := l.server(req.Org)
				if err != nil {
					return nil, err
				}
				filters := todos.DiscoveryFilters{UpdatedSince: req.Since}
				if req.Org != tenant.LocalOrgID {
					filters.Visibility = string(native.VisibilityPublic)
					if req.PrivateOwner != "" {
						if req.PrivateOwner == "unowned" {
							return nil, nil
						}
						filters.Visibility, filters.CreatedBy = string(native.VisibilityPrivate), req.PrivateOwner
					}
				}
				return s.recentTodoRows(ctx, filters)
			},
		},
	})
}

// todoWindow is how far back the todos L0 holds reach.
const todoWindow = 7 * 24 * time.Hour

func (s *Server) recentTodoRows(ctx context.Context, filters todos.DiscoveryFilters) ([]TodoRow, error) {
	resp, err := s.orgTodoList(s.systemContext(ctx), filters, nil)
	if err != nil {
		return nil, err
	}
	return s.todoRows(resp.Items), nil
}

// filed is the index values of a single-valued field: none when it is empty.
func filed(value string) []string {
	if value == "" {
		return nil
	}
	return []string{value}
}

// todoRow reads one todo of the Server's organization as the flat list shows it, by
// listing its workspace: ErrNotFound when the organization has no such todo.
func (s *Server) todoRow(ctx context.Context, id string) (TodoRow, error) {
	if row, ok, batched := prefetched[TodoRow](ctx, id); batched {
		if !ok {
			return TodoRow{}, collection.ErrNotFound
		}
		return row, nil
	}
	issueID, err := uuid.Parse(id)
	if err != nil {
		return TodoRow{}, fmt.Errorf("todo listing: id %q: %w", id, err)
	}
	repository, err := s.todoRepository()
	if err != nil {
		return TodoRow{}, err
	}
	issue, err := repository.GetIssue(s.systemContext(ctx), issueID)
	if errors.Is(err, native.ErrNotFound) {
		return TodoRow{}, collection.ErrNotFound
	}
	if err != nil {
		return TodoRow{}, err
	}
	rows, err := s.workspaceTodoRows(ctx, issue.WorkspaceID)
	if err != nil {
		return TodoRow{}, err
	}
	if i := slices.IndexFunc(rows, func(row TodoRow) bool { return row.ID == id }); i >= 0 {
		return rows[i], nil
	}
	return TodoRow{}, collection.ErrNotFound
}

// workspaceTodoRows lists every todo of one workspace of the Server's organization as
// the flat list shows it; a workspace that is gone has none.
func (s *Server) workspaceTodoRows(ctx context.Context, workspaceID uuid.UUID) ([]TodoRow, error) {
	if s.workspaceData == nil {
		return nil, fmt.Errorf("todo listing: workspace data has not started")
	}
	ctx = s.systemContext(ctx)
	repository, err := s.todoRepository()
	if err != nil {
		return nil, err
	}
	workspace, err := repository.GetWorkspace(ctx, workspaceID)
	if errors.Is(err, native.ErrNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	options := todoruntime.WorkspaceOptions{Name: workspace.DisplayName, RootPath: workspace.RootPath, SandboxedRuns: s.hosted}
	provider, err := todoruntime.Resolved(ctx, s.workspaceData.db, options, workspace)
	if err != nil {
		return nil, err
	}
	items, err := provider.List(ctx, todos.DiscoveryFilters{})
	if err != nil {
		return nil, err
	}
	summaries, err := s.todoListRows(items)
	if err != nil {
		return nil, err
	}
	return s.todoRows(summaries), nil
}

func (s *Server) todoRows(summaries []todoSummary) []TodoRow {
	rows := make([]TodoRow, 0, len(summaries))
	for _, summary := range summaries {
		row := TodoRow{Org: s.orgID(), todoSummary: summary}
		if summary.LastRun != nil {
			row.UpdatedAt = summary.LastRun.UTC()
		}
		rows = append(rows, row)
	}
	return rows
}

func (s *Server) todoRepository() (*native.Repository, error) {
	if s.workspaceData == nil {
		return nil, fmt.Errorf("todo listing: workspace data has not started")
	}
	repository, err := native.NewRepository(s.workspaceData.db)
	if err != nil {
		return nil, err
	}
	return repository.ForOrg(s.orgID()), nil
}

// systemContext acts for the Server's organization with no user: a cached row is what
// the whole organization reads, not one member's view.
func (s *Server) systemContext(ctx context.Context) context.Context {
	return tenant.WithScope(ctx, tenant.Scope{OrgID: s.orgID()})
}

// syncTodoListing re-reads the todos of workspaceIDs, or of the whole organization
// when there are none, into the todo listing: changed rows are stored, rows that are
// gone are removed, and unchanged rows emit nothing.
func (s *Server) syncTodoListing(ctx context.Context, workspaceIDs ...uuid.UUID) error {
	if s.listings == nil {
		return nil
	}
	if len(workspaceIDs) == 0 {
		rows, err := s.recentTodoRows(ctx, todos.DiscoveryFilters{UpdatedSince: time.Now().Add(-todoWindow)})
		if err != nil {
			return err
		}
		if err := syncListing(ctx, listingSync[TodoRow]{Listing: s.listings.Todos, Org: s.orgID(), ID: todoRowID, Rows: rows}); err != nil {
			return err
		}
		return s.listings.Todos.WarmOrg(ctx, s.orgID())
	}
	scopes := map[string]bool{}
	var errs []error
	for _, id := range workspaceIDs {
		rows, err := s.workspaceTodoRows(ctx, id)
		if err != nil {
			errs = append(errs, err)
			continue
		}
		// Older todos are read from the database on request, not held.
		floor := time.Now().Add(-todoWindow)
		rows = slices.DeleteFunc(rows, func(row TodoRow) bool { return row.UpdatedAt.Before(floor) })
		workspace := id.String()
		if err := syncListing(ctx, listingSync[TodoRow]{
			Listing: s.listings.Todos, Org: s.orgID(), ID: todoRowID, Rows: rows,
			Held: func(row TodoRow) bool { return row.WorkspaceID == workspace },
		}); err != nil {
			errs = append(errs, err)
			continue
		}
		for _, row := range rows {
			scopes[s.listings.Todos.KeyOf(row).Scope] = true
		}
	}
	// A workspace event can introduce a creator's first private partition.
	for scope := range scopes {
		errs = append(errs, s.listings.Todos.Prewarm(ctx, scope))
	}
	return errors.Join(errs...)
}

func todoRowID(row TodoRow) string { return row.ID }

// listingSync is the current state of some of an organization's rows of a listing.
type listingSync[T any] struct {
	Listing *listcache.Listing[T]
	Org     uuid.UUID
	ID      func(T) string
	// Rows are the current rows Held selects.
	Rows []T
	// Held selects the rows Rows replaces; nil selects every row of Org.
	Held func(T) bool
}

// syncListing refreshes every row of Rows, and every row the listing holds that Held
// selects, from Rows: a changed row is stored, one Rows lacks is removed, and an
// unchanged one emits nothing. No row's source is re-read.
func syncListing[T any](ctx context.Context, sync listingSync[T]) error {
	held, err := sync.Listing.Held(ctx, sync.Org, sync.Held)
	if err != nil {
		return err
	}
	batch := map[string]T{}
	for _, row := range sync.Rows {
		key := sync.Listing.KeyOf(row)
		if key.Scope != sync.Org.String() && !strings.HasPrefix(key.Scope, sync.Org.String()+"/user/") {
			return fmt.Errorf("listing %s: row %s outside organization %s", sync.Listing.Name, key.ID, sync.Org)
		}
		batch[sync.ID(row)] = row
	}
	keys := make([]collection.Key, 0, len(batch)+len(held))
	now := time.Now()
	moved := make(map[string]bool)
	for _, row := range held {
		old := sync.Listing.KeyOf(row)
		next, current := batch[old.ID]
		if !current {
			if sync.Listing.Covers(row, now) {
				keys = append(keys, old)
			}
		} else if old != sync.Listing.KeyOf(next) {
			if err := sync.Listing.Move(ctx, old, next); err != nil {
				return err
			}
			moved[old.ID] = true
		}
	}
	for id, row := range batch {
		if !moved[id] {
			keys = append(keys, sync.Listing.KeyOf(row))
		}
	}
	if len(keys) == 0 {
		return nil
	}
	return sync.Listing.Refresh(context.WithValue(ctx, prefetchKey[T]{}, batch), keys...)
}

type prefetchKey[T any] struct{}

// prefetched is id's row from the batch syncListing read, when ctx carries one: a
// row the batch lacks is gone.
func prefetched[T any](ctx context.Context, id string) (row T, ok, batched bool) {
	batch, batched := ctx.Value(prefetchKey[T]{}).(map[string]T)
	row, ok = batch[id]
	return row, ok, batched
}
