package entity

import (
	"context"
	"fmt"
	"strings"

	"github.com/flanksource/clicky/entity"
	"github.com/flanksource/gavel/todos"
	"github.com/flanksource/gavel/todos/query"
	"github.com/flanksource/gavel/todos/types"
)

// ListOpts are the parameters of `todo list`: the selector, plus the scope and
// presentation choices a terminal list makes.
type ListOpts struct {
	query.ListOpts
	// All reads every registered project. The CLI otherwise reads only the
	// workspace it runs in; HTTP and MCP lists read every project either way.
	All bool `flag:"all" help:"List every registered project (the CLI otherwise lists the current workspace)"`
	// Done keeps verified and completed TODOs, which a CLI list leaves out unless
	// it asks for them or filters by status. HTTP and MCP lists always keep them.
	Done    bool   `flag:"done" help:"Include verified and completed TODOs (the CLI otherwise leaves them out)"`
	GroupBy string `flag:"group-by" help:"Group TODOs by file, directory, repo, all, or none" enum:"file,directory,repo,all,none"`
}

// cliScoped is opts as a terminal list means them: the current workspace unless
// it names a scope or asks for --all, without finished TODOs unless it asks.
func (d Deps) cliScoped(ctx context.Context, opts ListOpts) (ListOpts, error) {
	if entity.OperationSurfaceFromContext(ctx) != "cli" {
		return opts, nil
	}
	named := strings.TrimSpace(opts.Dir) != "" || strings.TrimSpace(opts.Project) != ""
	if opts.All && named {
		return opts, rejected(fmt.Errorf("--all lists every registered project; drop --dir/--project, or drop --all"))
	}
	if !opts.All && !named && strings.TrimSpace(opts.Parent) == "" {
		dir, err := d.dir(ctx, query.ListOpts{})
		if err != nil {
			return opts, rejected(err)
		}
		opts.Dir = dir
	}
	if !opts.Done && len(opts.Status) == 0 {
		opts.ExcludeStatus = append(opts.ExcludeStatus, string(types.StatusVerified), string(types.StatusCompleted))
	}
	return opts, nil
}

// grouped orders matched TODOs by groupBy and names each one's group, so a page
// windows the grouped order and every row carries the group it falls under.
func grouped(matched types.TODOS, groupBy, workDir string) (types.TODOS, map[*types.TODO]string, error) {
	switch groupBy {
	case "", todos.GroupByNone:
		return matched, nil, nil
	case todos.GroupByFile, todos.GroupByDirectory, todos.GroupByRepo, todos.GroupByAll:
	default:
		return nil, nil, rejected(fmt.Errorf("unknown --group-by %q: expected file, directory, repo, all or none", groupBy))
	}
	ordered := make(types.TODOS, 0, len(matched))
	names := make(map[*types.TODO]string, len(matched))
	for _, group := range todos.GroupTODOsWithWorkDir(matched, groupBy, workDir) {
		for _, todo := range group.TODOs {
			ordered = append(ordered, todo)
			names[todo] = group.Name
		}
	}
	return ordered, names, nil
}
