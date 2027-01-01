import { Button, ListMenu } from '@flanksource/clicky-ui/components';
import { UiAdd, UiCheck } from '@flanksource/clicky-ui/icons';
import type { Project } from '../types';
import { Spinner } from '../icons/Spinner';
import { useWorkspaceTodos } from './todos/useWorkspaceTodos';
import { WorkspaceTodoGroup } from './todos/WorkspaceTodoGroup';
import { TodoBucketGroup } from './todos/TodoBucketGroup';
import { TodoDetail } from './todos/TodoDetail';
import { TodoDetailStack } from './todos/TodoDetailStack';
import { TodoToolbar } from './todos/TodoToolbar';
import { useOpenCreateTodo } from './todos/CreateTodoDialog';
import { bucketTodos, flattenTodos } from './todos/todoGroup';
import { isChildTodo, isWorkspaceShown } from './todos/todoFilter';
import { useTodoFamily } from './todos/useTodoFamily';
import { useTodoListMode } from './todos/useTodoListMode';

// MenubarTodos is the compact, single-column todos view for the menubar popover.
// It mirrors the PRs tab's master-detail idiom: a workspace-grouped list, and
// tapping a todo swaps in its detail behind a back button. It shares the data
// layer with the dashboard TodoView via useWorkspaceTodos, so both stay in sync.
//
// The row above the list is the same TodoToolbar the dashboard renders: it is
// responsive and never wraps, so the narrow popover gets the full set of
// grouping, sorting, status/priority/issue filters and time filtering rather
// than a weaker menubar-only variant.
// The workspace list is derived from the projects listing, so an empty `projects` means
// one of three things and this view must not conflate them: projectsLoaded is
// false while the first fetch is in flight, projectError holds the reason it
// failed, and only with neither set is "no workspaces configured" the truth.
export function MenubarTodos({ projects, projectsLoaded, projectError }: {
  projects: Project[];
  projectsLoaded: boolean;
  projectError?: string;
}) {
  const todos = useWorkspaceTodos(projects);
  const openCreateTodo = useOpenCreateTodo();
  const {
    workspaces, byDir, loadingList, selected, select, detail, loadingDetail, detailError, error,
    updateItem, deleted, filters, setFilters, toggleStatus, groupBy, created, selection,
    tagsByDir,
  } = todos;
  const { selecting, setSelecting, rowSelection, onFocusStatus } = useTodoListMode({ filters, setFilters, selection });

  // Severity/age grouping flattens todos across workspaces into buckets; the
  // default 'workspace' grouping keeps the per-workspace sections (the only mode
  // that supports batch runs on the dashboard).
  const buckets = groupBy === 'workspace'
    ? null
    : bucketTodos(flattenTodos(workspaces, byDir).filter(entry => !isChildTodo(entry.todo)), groupBy, Date.now());
  const family = useTodoFamily(todos);
  // Waiting on either fetch is "loading": the workspaces come from the projects
  // listing and the todos from the todos listing.
  const pending = loadingList || !projectsLoaded;
  const StatusIcon = pending ? Spinner : UiCheck;

  const list = (
    <div className="flex h-full min-h-0 flex-col">
      {workspaces.length > 0 && (
        <div className="flex shrink-0 items-center gap-1.5 border-b border-border px-2">
          <div className="min-w-0 flex-1">
            <TodoToolbar todos={todos} selecting={selecting} onSelectingChange={setSelecting} />
          </div>
          <Button
            variant="ghost"
            type="button"
            onClick={() => openCreateTodo({ workspaces, onOpen: created })}
            title="New todo"
            className="inline-flex h-8 shrink-0 items-center justify-start gap-1 rounded-md border border-border px-2 text-xs text-muted-foreground hover:bg-muted hover:text-foreground"
          >
            <UiAdd className="text-xs" />
            New
          </Button>
        </div>
      )}

      {error && (
        <div role="alert" className="shrink-0 border-b border-destructive/30 bg-destructive/5 px-3 py-2 text-xs text-destructive">
          {error}
        </div>
      )}
      <div className="min-h-0 flex-1 overflow-y-auto">
        {workspaces.length === 0 ? (
          projectError ? (
            <div role="alert" className="px-3 py-6 text-center text-xs text-destructive">{projectError}</div>
          ) : (
            <div className="px-3 py-6 text-center text-xs text-muted-foreground">
              <StatusIcon className="mx-auto mb-2 text-2xl" />
              <p>{pending ? 'Loading' : 'No workspaces configured'}</p>
            </div>
          )
        ) : buckets ? (
          buckets.length > 0 ? (
            <ListMenu virtualize={{ estimateRowHeight: 64 }}>
              {buckets.map(bucket => (
                <TodoBucketGroup
                  key={bucket.key}
                  bucket={bucket}
                  selected={selected}
                  onSelect={select}
                  filters={filters}
                  onFocusStatus={onFocusStatus}
                  selection={rowSelection}
                  tagsByDir={tagsByDir}
                />
              ))}
            </ListMenu>
          ) : (
            <div className="px-3 py-6 text-center text-xs text-muted-foreground">No todos</div>
          )
        ) : (
          <ListMenu virtualize={{ estimateRowHeight: 64 }}>
            {workspaces.filter(ws => isWorkspaceShown(filters, ws.dir)).map(ws => (
              <WorkspaceTodoGroup
                key={ws.dir}
                workspace={ws}
                data={byDir[ws.dir]}
                filters={filters}
                onToggleStatus={toggleStatus}
                onFocusStatus={onFocusStatus}
                selectedRef=""
                onSelect={select}
                selection={rowSelection}
                tags={tagsByDir?.get(ws.dir)}
              />
            ))}
          </ListMenu>
        )}
      </div>
    </div>
  );

  // The detail covers the list rather than replacing it, so the back arrow
  // returns to the row it was opened from instead of the top of the list.
  return (
    <TodoDetailStack
      list={list}
      detail={selected && (
        <div className="flex h-full min-h-0 flex-col">
          <TodoDetail
            invalidStep={todos.invalidStep}
            onInvalidStep={todos.setInvalidStep}
            todo={detail}
            loading={loadingDetail}
            loadError={detailError}
            dir={selected.dir}
            onChanged={updateItem}
            onDeleted={deleted}
            onBack={() => select(null)}
            view={todos.detailView}
            onViewChange={todos.setDetailView}
            {...family}
          />
        </div>
      )}
    />
  );
}
