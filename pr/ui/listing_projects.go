package ui

import (
	"context"
	"errors"
	"slices"
	"time"

	"github.com/flanksource/clicky/cache/collection"
	"github.com/google/uuid"

	"github.com/flanksource/gavel/listcache"
	"github.com/flanksource/gavel/tenant"
)

// openProjectListing caches the workspace catalog's projects, keyed by name: the one
// field the catalog keeps unique, where two projects may share a short name. Hidden and
// RepoIcon are the caller's view: the caller's hidden-projects filter and the homepages
// of the Server's tracked PRs. So are a hosted repository's Owner and OwnerHidden.
func openProjectListing(ctx context.Context, store *listcache.Store, l *Listings) (*listcache.Listing[ProjectRow], error) {
	return listcache.Open(ctx, store, listcache.Spec[ProjectRow]{
		Name: "projects",
		// Projects have no source timestamp. Only explicit activity ranks them.
		Ref:     collection.Ref(func(ProjectRow) time.Time { return time.Time{} }),
		Prewarm: collection.Prewarm{All: true, ExplicitTouches: true},
		ID:      projectRowID,
		Org:     func(row ProjectRow) uuid.UUID { return row.Org },
		Source: func(ctx context.Context, org uuid.UUID, name string) (ProjectRow, error) {
			s, err := l.server(org)
			if err != nil {
				return ProjectRow{}, err
			}
			return s.projectRow(ctx, name)
		},
		Indexes: []collection.Index[ProjectRow]{
			{Name: "short", Values: func(row ProjectRow) []string { return filed(row.Short) }},
			{Name: "repos", Values: func(row ProjectRow) []string { return row.Repos }},
			{Name: "todoBackend", Values: func(row ProjectRow) []string { return filed(row.TodoBackend) }},
		},
		View: func(ctx context.Context) (func(ProjectRow) ProjectRow, error) {
			s, err := l.server(tenant.Current(ctx).OrgID)
			if err != nil {
				return nil, err
			}
			return s.projectView(ctx)
		},
	})
}

func projectRowID(row ProjectRow) string { return row.Name }

// projectView adapts a cached project to the caller as projectList shows it: a project
// the caller hides is marked hidden and carries no TODO counts.
func (s *Server) projectView(ctx context.Context) (func(ProjectRow) ProjectRow, error) {
	hidden, err := hiddenProjects(ctx, s)
	if err != nil {
		return nil, err
	}
	var counts map[string]*todoCounts
	var owners map[string]string
	var hiddenOwners map[string]bool
	if s.hosted {
		if tenant.Current(ctx).UserID == nil {
			return nil, errors.New("project listing: hosted counts require a user")
		}
		projects, err := s.catalogProjectCounts(ctx, hidden)
		if err != nil {
			return nil, err
		}
		counts = make(map[string]*todoCounts, len(projects))
		for _, p := range projects {
			counts[p.Name] = p.TodoCounts
		}
		if owners, err = s.hostedRepoOwners(ctx); err != nil {
			return nil, err
		}
		if hiddenOwners, err = s.hiddenOwners(ctx, tenant.Current(ctx)); err != nil {
			return nil, err
		}
	}
	s.mu.RLock()
	homepages := repoHomepages(s.prs)
	s.mu.RUnlock()
	return func(row ProjectRow) ProjectRow {
		row.Hidden = hidden.has(row.Dir)
		row.Owner = owners[row.Dir]
		row.OwnerHidden = hiddenOwners[row.Owner]
		if counts != nil {
			row.TodoCounts = counts[row.Name]
		}
		if row.Hidden {
			row.TodoCounts = nil
		}
		row.RepoIcon = repoIconFor(row.Repos, homepages)
		return row
	}, nil
}

// projectRow reads one catalog project with its TODO counts: ErrNotFound when the
// catalog has no project of that name.
func (s *Server) projectRow(ctx context.Context, name string) (ProjectRow, error) {
	if row, ok, batched := prefetched[ProjectRow](ctx, name); batched {
		if !ok {
			return ProjectRow{}, collection.ErrNotFound
		}
		return row, nil
	}
	rows, err := s.projectRows(ctx, func(p projectInfo) bool { return p.Name == name })
	if err != nil {
		return ProjectRow{}, err
	}
	if len(rows) == 0 {
		return ProjectRow{}, collection.ErrNotFound
	}
	return rows[0], nil
}

// projectRows are the catalog projects keep selects, with their TODO counts.
func (s *Server) projectRows(ctx context.Context, keep func(projectInfo) bool) ([]ProjectRow, error) {
	if s.workspaceData == nil {
		return nil, errors.New("project listing: workspace data has not started")
	}
	catalog, err := s.catalogProjects()
	if err != nil {
		return nil, err
	}
	counted := slices.DeleteFunc(catalog, func(p projectInfo) bool { return !keep(p) })
	if !s.hosted {
		counted, err = s.withCatalogCounts(s.systemContext(ctx), counted, workspaceSet{})
		if err != nil {
			return nil, err
		}
	}
	rows := make([]ProjectRow, 0, len(counted))
	for _, project := range counted {
		rows = append(rows, ProjectRow{Org: s.orgID(), projectInfo: project})
	}
	return rows, nil
}

// syncProjectListing re-reads the catalog projects of workspaceIDs, or every catalog
// project when there are none, into the project listing.
func (s *Server) syncProjectListing(ctx context.Context, workspaceIDs ...uuid.UUID) error {
	if s.listings == nil {
		return nil
	}
	if len(workspaceIDs) == 0 {
		rows, err := s.projectRows(ctx, func(projectInfo) bool { return true })
		if err != nil {
			return err
		}
		return syncListing(ctx, listingSync[ProjectRow]{Listing: s.listings.Projects, Org: s.orgID(), ID: projectRowID, Rows: rows})
	}
	keys := []collection.Key{}
	for _, entry := range s.workspaceData.workspaceEntries(workspaceIDs) {
		keys = append(keys, listcache.Key(s.orgID(), entry.Project.Name))
	}
	return s.listings.Projects.Refresh(ctx, keys...)
}

// syncListings brings the todo and project listings up to date with workspaceIDs, or
// with the whole organization when there are none.
func (s *Server) syncListings(ctx context.Context, workspaceIDs ...uuid.UUID) error {
	if s.listings == nil {
		return nil
	}
	return errors.Join(s.syncTodoListing(ctx, workspaceIDs...), s.syncProjectListing(ctx, workspaceIDs...), s.syncPRTodos(ctx))
}
