import { useMemo } from 'react';
import { Button } from '@flanksource/clicky-ui/components';
import { DataTable } from '@flanksource/clicky-ui/data';
import type { DataTableColumn, DataTableGroupingMode } from '@flanksource/clicky-ui/data';
import { UiClose, UiFolder, UiRefresh } from '@flanksource/clicky-ui/icons';
import { Spinner } from '../../icons/Spinner';
import type { Project, TodoGroupBy, TodoItem, TodoPhase } from '../../types';
import { TODO_PHASES } from '../../types';
import { buildRoute, emptyRouteState } from '../../routes';
import { TodoPhaseCell, phase as phaseMeta } from './TodoPhaseCell';
import type { TagIndex } from './tagResolve';
import { todoVisibleLabels } from './tagResolve';
import {
  SessionBadge,
  StatusIcon,
  TodoChildCountBadge,
  TodoCountsBar,
  TodoDiffBadge,
  TodoDisplayControls,
  TodoPlanIndicator,
  TodoRunsCost,
  TodoVerificationIndicator,
  countsFromItems,
  isLiveRun,
  priorityBadgeClass,
  priorityIcon,
  statusLabel,
} from './format';
import { TODO_ACTIVITY_FILTER_LABEL, useTodoFilterBar } from './todoFilterBar';
import {
  AGE_BUCKETS,
  SEVERITY_BUCKETS,
  ageKey,
  severityKey,
  type TodoEntry,
} from './todoGroup';
import { defaultTodoSort, type TodoSortColumn } from './todoSort';
import { selectionKey } from './todoSelection';
import { useTodoBulkContext, useTodoBulkToolbar } from './todoActions';
import type { ChildCount } from './todoFamily';
import { TodoTagRow } from './TodoTag';
import type { WorkspaceTodos } from './useWorkspaceTodos';
import { TodoPRBadge } from './TodoPRBadge';

// A DataTable row is the same {todo, workspace} pair the list groups on. The
// index signature is DataTable's `T extends Record<string, unknown>` constraint;
// every column reads through an `accessor`, so no key is ever resolved as a path.
export type TodoTableRow = TodoEntry & Record<string, unknown>;

// The row id doubles as the bulk-selection key, so a todo checked in the table
// is the same todo the bulk bar acts on.
export const todoTableRowId = (row: TodoTableRow): string =>
  selectionKey({ dir: row.workspace.dir, ref: row.todo.ref });

const todoTableRowHref = (row: TodoTableRow, scopeProject: string): string =>
  buildRoute({
    ...emptyRouteState(),
    tab: 'todos',
    selectedPath: row.todo.ref,
    scopeProject,
  });

// The phase's own label, so a column header reads the same word the detail
// pane's phase strip and the session viewer use.
const phaseLabel = (phase: TodoPhase): string => phaseMeta(phase).label;

const AGE_ORDER = [...AGE_BUCKETS.map(b => b.key), 'none'];
const AGE_LABELS: Record<string, string> = {
  ...Object.fromEntries(AGE_BUCKETS.map(b => [b.key, b.label])),
  none: 'No activity',
};

// byDefinedOrder ranks a group key against a fixed list, so severity reads
// high→medium→low and age reads today→older however the rows happen to be
// sorted. DataTable keeps first-appearance order otherwise, which follows the
// sort column and would shuffle the group headers with it.
function byDefinedOrder(order: string[]) {
  return (a: { key: string }, b: { key: string }) => {
    const rank = (key: string) => {
      const at = order.indexOf(key);
      return at === -1 ? order.length : at;
    };
    return rank(a.key) - rank(b.key);
  };
}

// todoGroupingModes are the strategies behind DataTable's native grouping
// picker, driving the same groupBy preference the split layout's Group menu
// does. They bucket with todoGroup's own severityKey/ageKey rather than a copy.
export function todoGroupingModes(
  { workspaces, now }: { workspaces: Project[]; now: number },
): DataTableGroupingMode<TodoTableRow>[] {
  const workspaceNames = new Map(workspaces.map(ws => [ws.dir, ws.name || ws.dir]));
  const workspaceOrder = workspaces.map(ws => ws.dir);
  const meta = (rows: TodoTableRow[]) => <TodoCountsBar counts={countsFromItems(rows.map(r => r.todo))} />;

  return [
    {
      type: 'custom',
      value: 'workspace',
      label: 'Workspace',
      getGroupKey: row => row.workspace.dir,
      getGroupLabel: key => workspaceNames.get(key) ?? key,
      getGroupMeta: (_key, rows) => meta(rows),
      metaAlign: 'end',
      compareGroups: byDefinedOrder(workspaceOrder),
    },
    {
      type: 'custom',
      value: 'severity',
      label: 'Severity',
      getGroupKey: row => severityKey(row),
      getGroupLabel: key => SEVERITY_BUCKETS.find(b => b.key === key)?.label ?? key,
      getGroupMeta: (_key, rows) => meta(rows),
      metaAlign: 'end',
      compareGroups: byDefinedOrder(SEVERITY_BUCKETS.map(b => b.key)),
    },
    {
      type: 'custom',
      value: 'age',
      label: 'Age',
      getGroupKey: row => ageKey(row, now),
      getGroupLabel: key => AGE_LABELS[key] ?? key,
      getGroupMeta: (_key, rows) => meta(rows),
      metaAlign: 'end',
      compareGroups: byDefinedOrder(AGE_ORDER),
    },
    { type: 'none', value: 'none', label: 'None' },
  ];
}

// todoTableColumns are the full-width layout's columns. Every cell reuses the
// renderer the list row already uses, so the two layouts show the same todo the
// same way — only the arrangement differs.
//
// Only the four columns whose keys are TodoSortColumn are sortable, and the
// rest say so explicitly: DataTable treats a column as sortable unless
// `sortable: false`, and the sort state here IS the shared TodoSort preference
// — a header for any other key would write a column loadTodoSort then rejects,
// silently resetting the user's sort on the next reload.
//
// Workspace is deliberately among the unsortable ones: TodoSort sorts TodoItem,
// which carries no workspace, and grouping by workspace already organises by it.
export function todoTableColumns(
  { groupBy, tagsByDir, parentTitles, childCounts }: {
    groupBy: TodoGroupBy;
    tagsByDir?: Map<string, TagIndex>;
    // Title of every todo by full id, so a child the search surfaced can say which parent it hangs under.
    parentTitles?: Map<string, string>;
    // Every parent's children by its full id, so a parent row can badge how many it has.
    childCounts?: Map<string, ChildCount>;
  },
): DataTableColumn<TodoTableRow>[] {
  const columns: DataTableColumn<TodoTableRow>[] = [
    {
      key: 'status',
      label: 'Status',
      sortable: false,
      shrink: true,
      accessor: row => row.todo.status,
      render: (_value, row) => <TodoStatusCell todo={row.todo} />,
    },
    {
      key: 'title',
      label: 'Title',
      sortable: true,
      grow: true,
      minWidth: 240,
      accessor: row => row.todo.title,
      render: (_value, row) => {
        const children = row.todo.id ? childCounts?.get(row.todo.id) : undefined;
        return (
          <span className="flex min-w-0 items-baseline gap-2">
            <span className="min-w-0 truncate font-medium text-foreground" title={row.todo.title}>
              {row.todo.title}
            </span>
            {children && <TodoChildCountBadge done={children.done} total={children.total} />}
            {row.todo.pr && <TodoPRBadge pr={row.todo.pr} link />}
            {row.todo.parentId && <ParentHint title={parentTitles?.get(row.todo.parentId)} />}
          </span>
        );
      },
    },
  ];

  // Under workspace grouping the header already names the workspace, so the
  // column would repeat it on every row.
  if (groupBy !== 'workspace') {
    columns.push({
      key: 'workspace',
      label: 'Workspace',
      sortable: false,
      shrink: true,
      maxWidth: 200,
      accessor: row => row.workspace.name || row.workspace.dir,
      render: (value, row) => (
        <span className="inline-flex min-w-0 items-center gap-1 text-muted-foreground" title={row.workspace.dir}>
          <UiFolder className="shrink-0 text-[11px]" />
          <span className="truncate">{String(value ?? '')}</span>
        </span>
      ),
    });
  }

  columns.push(
    {
      key: 'priority',
      label: 'Priority',
      sortable: true,
      shrink: true,
      accessor: row => row.todo.priority,
      render: (_value, row) => <TodoPriorityCell priority={row.todo.priority} />,
    },
    // One column per lifecycle phase, in pipeline order, each carrying that
    // phase's own status, progress and elapsed time. They come from the list
    // payload, so none of them costs a request per row.
    ...TODO_PHASES.map((phase): DataTableColumn<TodoTableRow> => ({
      key: `phase.${phase}`,
      label: phaseLabel(phase),
      sortable: false,
      shrink: true,
      accessor: row => row.todo.phases?.[phase]?.state ?? '',
      render: (_value, row) => <TodoPhaseCell todo={row.todo} phase={phase} />,
    })),
    {
      key: 'cost',
      label: 'Cost',
      sortable: false,
      shrink: true,
      align: 'right',
      accessor: row => (row.todo.runTotals ?? row.todo.sessionSummary)?.costUsd,
      render: (_value, row) => <TodoRunsCost todo={row.todo} />,
    },
    {
      key: 'tags',
      label: 'Tags',
      sortable: false,
      accessor: row => todoVisibleLabels(row.todo),
      render: (_value, row) => {
        const index = tagsByDir?.get(row.workspace.dir);
        const labels = index ? todoVisibleLabels(row.todo) : [];
        if (!index || labels.length === 0) return null;
        return <TodoTagRow labels={labels} index={index} max={4} size="xxs" showKey={false} />;
      },
    },
    {
      key: 'created',
      label: 'Created',
      sortable: true,
      shrink: true,
      accessor: row => row.todo.created,
      kind: 'timestamp',
    },
    {
      key: 'updated',
      label: 'Last activity',
      sortable: true,
      shrink: true,
      accessor: row => row.todo.lastRun,
      kind: 'timestamp',
    },
    {
      key: 'signals',
      label: '',
      sortable: false,
      shrink: true,
      align: 'right',
      accessor: row => row.todo.ref,
      render: (_value, row) => <TodoSignalsCell todo={row.todo} />,
    },
  );

  return columns;
}

export function ParentHint({ title }: { title: string | undefined }) {
  const label = title ?? 'parent not loaded';
  return (
    <span className="max-w-[40%] shrink-0 truncate text-[11px] text-muted-foreground" title={`Child of ${label}`}>
      ↳ {label}
    </span>
  );
}

// TodoStatusCell is the list row's status affordance: a live run reports its own
// state and elapsed time, anything else falls back to the lifecycle icon.
function TodoStatusCell({ todo }: { todo: TodoItem }) {
  return (
    <span className="inline-flex items-center gap-1.5 whitespace-nowrap">
      {todo.sessionId || todo.runTotals ? (
        <SessionBadge stats={todo.sessionSummary} totals={todo.runTotals} status={todo.status} live={isLiveRun(todo)} waiting={todo.executionState === 'waiting'} />
      ) : (
        <StatusIcon status={todo.status} />
      )}
      <span className="text-xs text-muted-foreground">{statusLabel(todo.status)}</span>
    </span>
  );
}

// Severity is only the row's left border in the list layout. A table has the
// room to make it a column, which is also what makes it sortable.
function TodoPriorityCell({ priority }: { priority: TodoItem['priority'] }) {
  const Icon = priorityIcon(priority);
  return (
    <span
      className={`inline-flex items-center gap-1 whitespace-nowrap rounded border px-1.5 py-0.5 text-[11px] ${priorityBadgeClass(priority)}`}
    >
      <Icon className="text-[11px]" />
      {priority}
    </span>
  );
}

function TodoSignalsCell({ todo }: { todo: TodoItem }) {
  return (
    <span className="inline-flex items-center justify-end gap-2 text-xs text-muted-foreground">
      {todo.hasPlan && <TodoPlanIndicator />}
      {todo.hasVerification && <TodoVerificationIndicator />}
      {todo.diff && <TodoDiffBadge diff={todo.diff} />}
    </span>
  );
}

// TodoTable is the full-width layout's list: every workspace's todos in one
// sortable, groupable table under a filter bar wide enough to show its facets
// inline. It reuses the split layout's filter/sort/group preferences and its
// data pipeline, so switching layouts changes the arrangement, not the contents.
export function TodoTable({ todos, projectsLoaded, rows, columns, query, onQueryChange, scopeProject }: {
  todos: WorkspaceTodos;
  projectsLoaded: boolean;
  rows: TodoTableRow[];
  columns: DataTableColumn<TodoTableRow>[];
  query: string;
  onQueryChange: (query: string) => void;
  scopeProject: string;
}) {
  const {
    workspaces, timeRange, setTimeRange, density, groupBy, setGroupBy,
    sortBy, setSortBy, selected, loadingList, refresh, error, selection,
  } = todos;
  const { facets, range } = useTodoFilterBar(todos);
  // The same descriptors the split layout renders, so a bulk action added on
  // the server appears in both without either layout being touched.
  // The label menu needs what the selection currently holds and the taxonomy to
  // offer it from; both are already loaded for the rows themselves.
  const bulkContext = useTodoBulkContext(todos);
  const selectionActions = useTodoBulkToolbar({
    selection: selection.selection,
    ...bulkContext,
    onApplied: refresh,
  });

  // Re-derived whenever the rows are, so the age buckets track the clock the way
  // the list layout's per-render bucketTodos(…, Date.now()) does. Memoised only
  // on `now` staying put between refreshes would leave a dashboard left open
  // overnight still calling yesterday's todos "Today".
  const groupingModes = useMemo(
    () => todoGroupingModes({ workspaces, now: Date.now() }),
    [workspaces, rows],
  );

  // projectError is not surfaced here: the Todos body already renders it as a
  // banner above both layouts, so repeating it inside the table would double it.
  const RefreshIcon = loadingList ? Spinner : UiRefresh;

  return (
    <div className="flex h-full min-h-0 flex-col">
      <DataTable<TodoTableRow>
        className="min-h-0 flex-1"
        data={rows}
        columns={columns}
        getRowId={todoTableRowId}
        // The facets are caller-owned and already applied to `data` above; no
        // column filters are generated, so the bar carries exactly the controls
        // the sidebar toolbar has, with room to show them inline.
        autoFilter={false}
        externalFilters={facets}
        externalTimeRange={range}
        showGlobalFilter
        globalFilter={query}
        onGlobalFilterChange={onQueryChange}
        globalFilterPlaceholder="Search todos"
        manualFilter
        filterBarProps={{
          className: 'shrink-0 border-b border-border bg-card px-2',
          // This row carries search, the workspace facet, the selection notice
          // and its actions, the grouping picker, sort and the column menu.
          // FilterBar's default refuses to wrap above md, so on a laptop the
          // right-hand controls ran off the viewport and the selection count
          // was clipped — unreachable, not merely cramped. Wrapping only takes
          // effect when it genuinely does not fit.
          overflowMode: 'wrap',
          trailing: (
            <>
              <TodoDisplayControls todos={todos} />
              {timeRange && (
                <Button
                  type="button"
                  variant="ghost"
                  size="icon"
                  onClick={() => setTimeRange(null)}
                  title={`Clear ${TODO_ACTIVITY_FILTER_LABEL.toLowerCase()} filter`}
                  aria-label="Clear time filter"
                  className="h-8 w-8 shrink-0 text-muted-foreground hover:bg-muted hover:text-foreground"
                >
                  <UiClose className="text-xs" />
                </Button>
              )}
              <Button
                type="button"
                variant="ghost"
                size="icon"
                onClick={refresh}
                disabled={loadingList}
                title="Refresh todos"
                aria-label="Refresh todos"
                className="h-8 w-8 shrink-0 text-muted-foreground hover:bg-muted hover:text-foreground disabled:opacity-50"
              >
                <RefreshIcon className="text-sm" />
              </Button>
            </>
          ),
        }}
        groupingModes={groupingModes}
        groupingMode={groupBy}
        onGroupingModeChange={value => setGroupBy(value as TodoGroupBy)}
        sort={{ key: sortBy.column, dir: sortBy.dir }}
        onSortChange={next => setSortBy(next ? { column: next.key as TodoSortColumn, dir: next.dir } : defaultTodoSort())}
        manualSort
        // Density is the toolbar picker's preference. Deliberately not persisted
        // here: DataTable would write its own key and the two would drift.
        density={density}
        showDensityControl={false}
        // Selection is unconditional: the checkbox column is what advertises
        // that bulk actions exist at all, and gating it behind a mode meant a
        // user had to find the mode before discovering the capability.
        rowSelection={{
          selectedRowIds: [...selection.selection],
          onSelectionChange: ids => selection.replaceSelection(ids),
          // The header checkbox now reaches every filtered row on its own —
          // virtualization windows the DOM, not the data. This scope stays for
          // the count it puts on screen ("N of M selected"), which is worth
          // having when a filter matches far more rows than fit.
          selectAllPages: {
            noun: 'todos',
            scopes: [{
              total: rows.length,
              onSelectAll: () => selection.replaceSelection(rows.map(todoTableRowId)),
            }],
          },
        }}
        selectionActions={selectionActions}
        // Selecting a todo swaps the filter row for the bulk bar in place, so
        // the rows being acted on never move under the cursor.
        selectionBar="takeover"
        // DataTable renders one real stretched anchor per row. Its default
        // browser adapter intercepts only plain left clicks for SPA navigation;
        // modifier, middle and context-menu actions retain native link behavior.
        getRowHref={row => todoTableRowHref(row, scopeProject)}
        getRowClassName={row => (
          selected?.dir === row.workspace.dir && selected?.ref === row.todo.ref ? 'bg-primary/5' : undefined
        )}
        // A dashboard spanning every workspace carries well over a thousand
        // todos, which is tens of thousands of DOM nodes unwindowed. Virtualize
        // the rows rather than paginate: the data stays whole, so grouping,
        // counts and select-all still see every filtered todo.
        virtualize
        loading={loadingList && rows.length === 0}
        loadingMessage="Loading todos"
        error={error || undefined}
        emptyMessage={projectsLoaded ? 'No todos match these filters' : 'Loading workspaces'}
      />
    </div>
  );
}
