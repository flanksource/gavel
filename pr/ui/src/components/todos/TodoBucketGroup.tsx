import { useCallback, useMemo, useState } from 'react';
import { Button, ListMenuHeader, ListMenuItems, ListMenuSection } from '@flanksource/clicky-ui/components';
import { Badge } from '@flanksource/clicky-ui/data';
import type { TodoDensity, TodoStatus } from '../../types';
import { UiChevronDown, UiChevronRight } from '@flanksource/clicky-ui/icons';
import { MetaDueDate, SeverityHigh, SeverityLow, SeverityMedium } from '../../icons/issues';
import { countsFromItems, TodoActionCounts, TodoCountsBar, TodoRow, type TodoRowTarget } from './format';
import type { TagIndex } from './tagResolve';
import { defaultTodoFilters, isEntryVisible, type TodoFilters } from './todoFilter';
import { GroupSelectAll } from './TodoGroupSelectAll';
import type { TodoSelection } from './todoSelection';
import type { ResolvedRange } from './todoTimeRange';
import type { SelectedTodo } from './useWorkspaceTodos';
import type { TodoBucket } from './todoGroup';

function BucketIcon({ bucket }: { bucket: TodoBucket }) {
  const Icon = bucket.key === 'high'
    ? SeverityHigh
    : bucket.key === 'medium'
      ? SeverityMedium
      : bucket.key === 'low'
        ? SeverityLow
        : MetaDueDate;
  return <Icon width={14} height={14} className="shrink-0" />;
}

// TodoBucketGroup is one collapsible severity/age section of the flattened todo
// list. Unlike WorkspaceTodoGroup it spans workspaces, so each row names its
// owning workspace and there is no batch-run control (a run targets a single
// workspace directory). The Closed/Status filter hides matching rows but
// leaves the header counts whole, mirroring the workspace grouping.
// On a phone (`onFocusStatus` set) the header counts only what needs action,
// exactly as WorkspaceTodoGroup's does.
export function TodoBucketGroup({ bucket, selected, onSelect, filters, onFocusStatus, range, density = 'comfortable', selection, tagsByDir, inbox }: {
  inbox?: boolean;
  bucket: TodoBucket;
  selected: SelectedTodo | null;
  // The row's identity, not the entry: a bucket row already carries its own
  // workspace dir, so callers pass their stable `select` straight through
  // instead of minting a closure per row.
  onSelect: (target: TodoRowTarget) => void;
  filters?: TodoFilters;
  onFocusStatus?: (status: TodoStatus) => void;
  range?: ResolvedRange | null;
  density?: TodoDensity;
  selection?: TodoSelection;
  tagsByDir?: Map<string, TagIndex>;
}) {
  const [open, setOpen] = useState(true);
  const active = filters ?? defaultTodoFilters();
  // Memoised for the same reason as WorkspaceTodoGroup: filtering allocates a
  // new array, and doing it on every render changed `visible` identity and
  // re-rendered every row underneath.
  const visible = useMemo(
    () => bucket.entries.filter(e => isEntryVisible(e, active, range)),
    [bucket.entries, active, range],
  );
  const hiddenCount = bucket.entries.length - visible.length;
  const counts = useMemo(() => countsFromItems(bucket.entries.map(e => e.todo)), [bucket.entries]);
  const ChevronIcon = open ? UiChevronDown : UiChevronRight;

  // A bucket spans workspaces, so each target carries its own row's dir.
  const bulkTargets = useMemo(
    () => visible.map(entry => ({ dir: entry.workspace.dir, ref: entry.todo.ref })),
    [visible],
  );

  const toggleSelected = selection?.toggleSelected;
  const handleToggleSelect = useCallback(
    (target: TodoRowTarget) => toggleSelected?.(target),
    [toggleSelected],
  );

  return (
    <ListMenuSection>
      <ListMenuHeader>
        {selection && (
          <GroupSelectAll label={bucket.label} targets={bulkTargets} selection={selection} />
        )}
        <Button
          variant="ghost"
          type="button"
          onClick={() => setOpen(o => !o)}
          className="flex h-auto min-w-0 flex-1 items-center justify-start gap-2 p-0 text-left hover:opacity-80"
        >
          <ChevronIcon className="text-muted-foreground text-xs" />
          <BucketIcon bucket={bucket} />
          <span className={`min-w-0 flex-1 truncate text-sm font-semibold ${bucket.tone}`}>{bucket.label}</span>
        </Button>
        {inbox ? <Badge size="xs" count={visible.length} className="tabular-nums" /> : onFocusStatus ? (
          <TodoActionCounts counts={counts} statusFilter={active.statuses} onFocus={onFocusStatus} />
        ) : (
          <TodoCountsBar counts={counts} />
        )}
      </ListMenuHeader>
      {open && <ListMenuItems items={visible} getItemKey={entry => `${entry.workspace.dir}\t${entry.todo.ref}`}>{entry => (
        <TodoRow
          todo={entry.todo}
          inbox={inbox}
          active={selected?.dir === entry.workspace.dir && selected?.ref === entry.todo.ref}
          onSelect={onSelect}
          density={density}
          workspace={entry.workspace.name}
          dir={entry.workspace.dir}
          selectable={Boolean(selection)}
          selected={selection?.isSelected({ dir: entry.workspace.dir, ref: entry.todo.ref })}
          onToggleSelect={handleToggleSelect}
          tags={tagsByDir?.get(entry.workspace.dir)}
          mobile={Boolean(onFocusStatus)}
        />
      )}</ListMenuItems>}
      {open && visible.length === 0 && (
        <div className="px-3 py-2 text-xs text-muted-foreground">
          {hiddenCount > 0 ? `${hiddenCount} todo${hiddenCount === 1 ? '' : 's'} hidden by filter` : 'No todos'}
        </div>
      )}
    </ListMenuSection>
  );
}
