package main

import (
	"context"
	"fmt"
	"path/filepath"
	"sort"
	"strings"

	"github.com/flanksource/commons/logger"
	"github.com/flanksource/gavel/todos"
	"github.com/flanksource/gavel/todos/query"
	todoruntime "github.com/flanksource/gavel/todos/runtime"
	"github.com/flanksource/gavel/todos/types"
	"github.com/google/uuid"
)

// The plain `gavel todo plan|labels|land` commands act on the workspace they run
// in. Everything else under `gavel todo` is the todo entity, which resolves its
// TODOs itself.

// openRuntimeTodosProvider is the provider constructor the plain TODO commands
// use. It is a variable solely so command tests can exercise routing without
// requiring a process-owned PostgreSQL instance.
var openRuntimeTodosProvider = func(ctx context.Context, workDir string) (todos.Provider, error) {
	project, err := projectForDir(ctx, workDir)
	if err != nil {
		return nil, err
	}
	return todoruntime.Open(ctx, project.WorkspaceOptions())
}

func newTodosProvider(workDir string) (todos.Provider, error) {
	return openRuntimeTodosProvider(context.Background(), workDir)
}

// TodoTargetOptions is the one TODO a plain command acts on.
type TodoTargetOptions struct {
	IDs []string `args:"true" required:"true"`
}

func (o TodoTargetOptions) One() (string, error) {
	if len(o.IDs) != 1 || strings.TrimSpace(o.IDs[0]) == "" {
		return "", fmt.Errorf("exactly one TODO ID or alias is required")
	}
	return strings.TrimSpace(o.IDs[0]), nil
}

// todoTarget is a resolved TODO together with the workspace that owns it: the
// provider every subsequent write must go through, and the directory a run
// executes in. They differ from the caller's own only for a TODO named by a UUID
// from outside its workspace.
type todoTarget struct {
	Provider todos.Provider
	WorkDir  string
	Todo     *types.TODO
}

// resolveRequestedTargets resolves references to TODOs and the workspace each one
// belongs to.
//
// A UUID names exactly one issue in the database, so it is resolved globally when
// the caller's workspace does not hold it. Short ids and titles stay
// workspace-scoped — those genuinely can collide between projects.
//
// A TODO found this way is re-read through its owning workspace's provider, as
// runtime.GlobalGet's contract requires: the global read reconciles nothing, and
// acting through the caller's provider would write against the wrong working
// directory and the wrong .gavel.yaml.
func resolveRequestedTargets(ctx context.Context, provider todos.Provider, workDir string, args []string) ([]todoTarget, error) {
	resolved := make([]todoTarget, 0, len(args))
	seen := map[string]struct{}{}
	var listed types.TODOS
	for _, ref := range args {
		target, err := resolveRequestedTarget(ctx, provider, workDir, ref, &listed)
		if err != nil {
			return nil, err
		}
		key := target.Todo.ID
		if key == "" {
			key = todos.TODOReference(target.Todo)
		}
		if _, ok := seen[key]; ok {
			continue
		}
		seen[key] = struct{}{}
		resolved = append(resolved, target)
	}
	sort.SliceStable(resolved, func(i, j int) bool {
		return todoSortKey(resolved[i].Todo) < todoSortKey(resolved[j].Todo)
	})
	return resolved, nil
}

// resolveRequestedTarget resolves one reference: through this workspace, else as
// a UUID owned elsewhere, else as an exact title. listed caches the workspace's
// TODOs across references. The workspace's own error is the reported failure,
// because it describes the reference the caller actually typed.
func resolveRequestedTarget(ctx context.Context, provider todos.Provider, workDir, ref string, listed *types.TODOS) (todoTarget, error) {
	todo, getErr := provider.Get(ctx, ref)
	if getErr == nil {
		return todoTarget{Provider: provider, WorkDir: workDir, Todo: todo}, nil
	}
	adopted, found, err := adoptGlobalUUID(ctx, provider, workDir, ref)
	if err != nil {
		return todoTarget{}, err
	}
	if found {
		return adopted, nil
	}
	if *listed == nil {
		if *listed, err = provider.List(ctx, todos.DiscoveryFilters{}); err != nil {
			return todoTarget{}, fmt.Errorf("%w (and listing todos to match %q by title failed: %v)", getErr, ref, err)
		}
	}
	titleMatches := query.TitleMatches(*listed, ref)
	if len(titleMatches) != 1 {
		return todoTarget{}, fmt.Errorf("resolve todo %q: %w", ref, getErr)
	}
	return todoTarget{Provider: provider, WorkDir: workDir, Todo: titleMatches[0]}, nil
}

// adoptGlobalUUID resolves a UUID that the caller's workspace does not hold, and
// returns it bound to the workspace that does.
//
// Only a UUID qualifies: it identifies one issue in the whole database, so there
// is nothing for a workspace filter to disambiguate. It reports found=false for
// anything else, and for a UUID nothing owns, so the caller falls through to its
// own error — a global miss must not mask the workspace-scoped message.
func adoptGlobalUUID(ctx context.Context, provider todos.Provider, workDir, ref string) (todoTarget, bool, error) {
	ref = strings.TrimSpace(ref)
	if _, err := uuid.Parse(ref); err != nil {
		return todoTarget{}, false, nil
	}
	global, ok := provider.(todos.GlobalReferenceProvider)
	if !ok {
		return todoTarget{}, false, nil
	}
	todo, err := global.GetGlobal(ctx, ref)
	if err != nil || todo == nil {
		return todoTarget{}, false, nil
	}
	owner := strings.TrimSpace(todo.CWD)
	if owner == "" || !filepath.IsAbs(owner) || filepath.Clean(owner) == filepath.Clean(workDir) {
		return todoTarget{Provider: provider, WorkDir: workDir, Todo: todo}, true, nil
	}
	owned, err := openRuntimeTodosProvider(ctx, owner)
	if err != nil {
		return todoTarget{}, false, fmt.Errorf("todo %s belongs to workspace %s, which could not be opened: %w",
			ref, owner, err)
	}
	reread, err := owned.Get(ctx, todo.ID)
	if err != nil {
		return todoTarget{}, false, fmt.Errorf("todo %s belongs to workspace %s, which could not read it: %w",
			ref, owner, err)
	}
	logger.Infof("TODO %s belongs to %s; running there", reread.ShortID, owner)
	return todoTarget{Provider: owned, WorkDir: owner, Todo: reread}, true, nil
}

// todoSortKey mirrors types.TODOS.Sort's ordering — priority, then name — for a
// slice that carries a provider alongside each TODO.
func todoSortKey(todo *types.TODO) string {
	order := map[types.Priority]int{types.PriorityHigh: 0, types.PriorityMedium: 1, types.PriorityLow: 2}
	rank, ok := order[todo.Priority]
	if !ok {
		rank = 9
	}
	return fmt.Sprintf("%d:%s", rank, strings.ToLower(todos.TODOReference(todo)))
}

// resolveWorkspaceTODO resolves one reference for a command that acts through
// the provider it opened for the current workspace. A UUID naming a TODO in
// another workspace resolves, but is refused rather than acted on through the
// wrong provider, which would write against this directory's .gavel.yaml.
func resolveWorkspaceTODO(ctx context.Context, provider todos.Provider, workDir, ref string) (*types.TODO, error) {
	targets, err := resolveRequestedTargets(ctx, provider, workDir, []string{ref})
	if err != nil {
		return nil, err
	}
	target := targets[0]
	if target.WorkDir != workDir {
		return nil, fmt.Errorf("todo %s belongs to workspace %s; run this command from there (--cwd %s)",
			todos.TODOReference(target.Todo), target.WorkDir, target.WorkDir)
	}
	return target.Todo, nil
}
