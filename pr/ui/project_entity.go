package ui

import (
	"context"
	"fmt"
	"net/http"
	"sync"

	"github.com/flanksource/gavel/projects"

	"github.com/flanksource/clicky"
	"github.com/flanksource/clicky/entity"
	rpchttp "github.com/flanksource/clicky/rpc/http"
	"github.com/flanksource/gavel/todos/query"
)

// The project entity declares the registered projects as a read-only clicky
// entity beside todos. Declaring it once is what gives the assistant its
// project tools and the chat's context picker its project listing, both served
// from the same list /api/projects answers with. Create, update and delete stay
// on the hand-written /api/projects routes.

var projectEntityOnce sync.Once

// GetID and GetName make projectInfo an entity item. A project is addressed by
// its short name, which is also what a TODO list's --project takes and what a
// TODO row names its project with.
func (p projectInfo) GetID() string   { return p.Short }
func (p projectInfo) GetName() string { return p.Name }

// registerProjectEntity declares the entity exactly once; registering twice
// would duplicate every generated command and route.
func registerProjectEntity() {
	projectEntityOnce.Do(func() {
		readOnly, destructive := true, false
		clicky.NewEntity[projectInfo, ProjectListOptions, projectInfo]("project").
			Aliases("projects").
			ListWithContext(listProjectEntities).
			GetWithContext(getProjectInfo).
			ToolHints(entity.MCPToolHints{
				Icon: "folder", Group: "Projects",
				ReadOnlyHint: &readOnly, DestructiveHint: &destructive,
			}).
			Register()
	})
}

// loadProjectsTracked reads the project catalog, timed as file work.
func loadProjectsTracked(ctx context.Context) ([]projects.Project, error) {
	stopFile := rpchttp.Track(ctx, "file")
	defer stopFile()
	return loadProjects(ctx)
}

// listProjects resolves every registered project's wire shape, the hidden ones
// marked so the project picker can offer to show them again. A project whose
// TODO counts cannot be loaded carries the failure on its own row.
func listProjects(ctx context.Context, hidden workspaceSet) ([]projectInfo, error) {
	ps, err := loadProjectsTracked(ctx)
	if err != nil {
		return nil, err
	}
	return listProjectInfos(ctx, ps, hidden), nil
}

// listProjectEntities is listProjects for the surfaces that address a project
// by its short name, which refuse a catalog where two projects share one: a
// filter by that name could not say which project it meant. The dashboard's own
// /api/projects keeps listing such a catalog, so the projects bar stays usable
// while the clash is fixed.
func listProjectEntities(ctx context.Context, opts ProjectListOptions) ([]projectInfo, error) {
	if !opts.Hidden {
		ps, err := visibleProjects(ctx, entityServer(ctx))
		if err != nil {
			return nil, err
		}
		if _, err := query.IndexByShortName(projects.TodoWorkspaces(ps)); err != nil {
			return nil, err
		}
		return listProjectInfos(ctx, ps, workspaceSet{}), nil
	}
	ps, err := loadProjectsTracked(ctx)
	if err != nil {
		return nil, err
	}
	if _, err := query.IndexByShortName(projects.TodoWorkspaces(ps)); err != nil {
		return nil, err
	}
	hidden, err := hiddenProjects(ctx, entityServer(ctx))
	if err != nil {
		return nil, err
	}
	return listProjectInfos(ctx, ps, hidden), nil
}

// ProjectListOptions are the parameters of `project list`.
type ProjectListOptions struct {
	Hidden bool `flag:"hidden" help:"Include the projects the hidden-projects filter hides, marked hidden"`
}

// getProjectInfo resolves one visible registered project by its short name, or
// by its full name as the catalog stores it. An unknown name is a 404 rather
// than a server fault.
func getProjectInfo(ctx context.Context, ref string) (projectInfo, error) {
	ps, err := visibleProjects(ctx, entityServer(ctx))
	if err != nil {
		return projectInfo{}, err
	}
	byShort, err := query.IndexByShortName(projects.TodoWorkspaces(ps))
	if err != nil {
		return projectInfo{}, err
	}
	name := ref
	if ws, ok := byShort[ref]; ok {
		name = ws.Name
	}
	p, ok := projects.ByName(ps, name)
	if !ok {
		return projectInfo{}, entity.NewStatusError(http.StatusNotFound, "not_found",
			fmt.Sprintf("no registered project has the short name or name %q", ref))
	}
	return listProjectInfos(ctx, []projects.Project{p}, workspaceSet{})[0], nil
}
