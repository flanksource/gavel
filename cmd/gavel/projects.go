package main

import (
	"context"
	"fmt"

	"github.com/flanksource/gavel/projects"

	"github.com/flanksource/clicky"
	"github.com/flanksource/gavel/filters"
	"github.com/flanksource/gavel/internal/database"
	"github.com/flanksource/gavel/tenant"
	"github.com/spf13/cobra"
)

// The `project` entity (pr/ui) lists and gets the workspace projects the PR
// dashboard tracks (the store at ~/.config/gavel/projects.json). The catalog
// edits and the hidden-projects filter are plain commands beside its verbs:
// they stay off the served surfaces.

// localFilterStore is the local org's named filters, which the dashboard reads in
// local mode.
func localFilterStore(ctx context.Context, feature string) (*filters.Store, error) {
	db, err := database.Require(ctx, feature)
	if err != nil {
		return nil, err
	}
	return filters.NewStore(db), nil
}

type ProjectsAddOptions struct {
	Args  []string `args:"true"`
	Repos []string `flag:"repo" help:"GitHub repo this directory backs (owner/repo); repeatable"`
}

func runProjectsAdd(opts ProjectsAddOptions) (projects.Project, error) {
	if len(opts.Args) != 2 {
		return projects.Project{}, fmt.Errorf("usage: gavel project add <name> <dir> [--repo owner/repo]")
	}
	ctx := context.Background()
	catalog, err := projects.Shared(ctx)
	if err != nil {
		return projects.Project{}, err
	}
	return catalog.Create(ctx, projects.Project{Name: opts.Args[0], Dir: opts.Args[1], Repos: opts.Repos})
}

type ProjectsUpdateOptions struct {
	Args  []string `args:"true"`
	Repos []string `flag:"repo" help:"Replace the repo list (owner/repo); repeatable"`
}

func runProjectsUpdate(opts ProjectsUpdateOptions) (projects.Project, error) {
	if len(opts.Args) < 1 || len(opts.Args) > 2 {
		return projects.Project{}, fmt.Errorf("usage: gavel project update <name> [dir] [--repo owner/repo]")
	}
	name, ctx := opts.Args[0], context.Background()
	catalog, err := projects.Shared(ctx)
	if err != nil {
		return projects.Project{}, err
	}
	p, err := catalog.Get(ctx, name)
	if err != nil {
		return projects.Project{}, err
	}
	// Only the fields the caller supplied are changed; everything else keeps its
	// stored value (dir is kept unless a second positional is given).
	if len(opts.Args) == 2 {
		p.Dir = opts.Args[1]
	}
	if len(opts.Repos) > 0 {
		p.Repos = opts.Repos
	}
	return catalog.Update(ctx, name, p)
}

type ProjectsDeleteOptions struct {
	Args []string `args:"true"`
}

func runProjectsDelete(opts ProjectsDeleteOptions) (string, error) {
	if len(opts.Args) != 1 {
		return "", fmt.Errorf("usage: gavel project delete <name>")
	}
	ctx := context.Background()
	catalog, err := projects.Shared(ctx)
	if err != nil {
		return "", err
	}
	if err := catalog.Delete(ctx, opts.Args[0]); err != nil {
		return "", err
	}
	return fmt.Sprintf("deleted project %q", opts.Args[0]), nil
}

type ProjectsHiddenOptions struct {
	Args []string `args:"true"`
}

// setProjectHidden backs `project hide` and `project unhide`: it edits the local
// hidden-projects filter and returns it.
func setProjectHidden(hidden bool) func(ProjectsHiddenOptions) (filters.Filter, error) {
	return func(opts ProjectsHiddenOptions) (filters.Filter, error) {
		if len(opts.Args) != 1 {
			return filters.Filter{}, fmt.Errorf("expected exactly one project name, got %d", len(opts.Args))
		}
		ctx := context.Background()
		p, err := getProject(ctx, opts.Args[0])
		if err != nil {
			return filters.Filter{}, err
		}
		store, err := localFilterStore(ctx, "gavel project hide")
		if err != nil {
			return filters.Filter{}, err
		}
		edit := store.Remove
		if hidden {
			edit = store.Add
		}
		return edit(ctx, tenant.Local(), filters.HiddenProjects, p.ResolvedDir())
	}
}

// addProjectCatalogCommands builds the plain catalog commands under one
// generated `project` command; it runs once per generated root. They are
// registered Plain so they stay off /api/v1.
func addProjectCatalogCommands(parent *cobra.Command) {
	add := clicky.AddNamedCommand("add", parent, ProjectsAddOptions{}, runProjectsAdd)
	add.Aliases, add.Short = []string{"create"}, "Register a directory as a project"
	clicky.AddNamedCommand("update", parent, ProjectsUpdateOptions{}, runProjectsUpdate).Short =
		"Change a project's directory or repos"
	remove := clicky.AddNamedCommand("delete", parent, ProjectsDeleteOptions{}, runProjectsDelete)
	remove.Aliases, remove.Short = []string{"rm"}, "Unregister a project"
	clicky.AddNamedCommand("hide", parent, ProjectsHiddenOptions{}, setProjectHidden(true)).Short =
		"Hide a project from the dashboard's lists and git tracking"
	clicky.AddNamedCommand("unhide", parent, ProjectsHiddenOptions{}, setProjectHidden(false)).Short =
		"Show a hidden project again"
}

func init() {
	clicky.RegisterSubCommandFn("project", addProjectCatalogCommands, clicky.SubCommandOptions{Plain: true})
}
