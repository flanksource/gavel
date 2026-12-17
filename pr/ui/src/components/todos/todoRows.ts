import { useMemo } from 'react';
import type { CacheResourceParams } from '@flanksource/clicky-ui/hooks';
import type { TodoItem, TodoListResponse } from '../../types';
import { filterEq, useListing } from '../../cacheListings';
import { countsFromItems } from './format';
import { todoWindowStart, type TodoListSpan } from './todoWindow';

/** One row of the cached `todos` listing: a todo summary plus the caller's own `hidden` flag. */
export type TodoRow = TodoItem & { orgId?: string; hidden?: boolean };

function spanParams(span: TodoListSpan, now: number): CacheResourceParams {
  return span === 'recent' ? { updatedAt: `gte.${todoWindowStart(now)}` } : {};
}

/** Rows of one workspace. */
export function workspaceTodoParams(dir: string, span: TodoListSpan = 'recent', now = Date.now()): CacheResourceParams {
  return { dir: filterEq(dir.trim()), ...spanParams(span, now) };
}

/** Rows of every workspace the caller has not hidden. */
export function visibleTodoParams(span: TodoListSpan = 'recent', now = Date.now()): CacheResourceParams {
  return { hidden: 'is.false', ...spanParams(span, now) };
}

/**
 * The list a workspace's rows make. Counts come from the rows themselves: the
 * cache serves rows, not the server's per-workspace aggregate.
 */
export function todoListFromRows(rows: readonly TodoItem[], dir?: string): TodoListResponse {
  const items = [...rows];
  return { ...(dir ? { dir } : {}), counts: countsFromItems(items), items };
}

/**
 * The all-workspace list a row set makes. Every row must name its workspace:
 * the list is grouped by it, so a row without one would silently vanish.
 */
export function workspaceTodoListFromRows(rows: readonly TodoItem[]): TodoListResponse {
  const missing = rows.find(row => !row.dir?.trim());
  if (missing) throw new Error(`Failed to load todos: todo ${missing.ref} omitted its workspace directory`);
  return todoListFromRows(rows);
}

/** The todos of one workspace in span; `error` is set when the rows are unusable. */
export function useWorkspaceTodoList(dir: string, { enabled = true, span = 'recent' }: { enabled?: boolean; span?: TodoListSpan } = {}) {
  const query = useListing<TodoRow>('todos', { params: workspaceTodoParams(dir, span), enabled: enabled && !!dir.trim() });
  const data = useMemo(() => query.data && todoListFromRows(query.data.rows, dir.trim()), [query.data, dir]);
  return { data, error: query.error, isFetching: query.isFetching, isPending: query.isPending };
}

/** The todos of every visible workspace in span. */
export function useVisibleTodoList({ enabled = true, span = 'recent' }: { enabled?: boolean; span?: TodoListSpan } = {}) {
  const query = useListing<TodoRow>('todos', { params: visibleTodoParams(span), enabled });
  const parsed = useMemo(() => {
    if (!query.data) return { data: undefined, error: '' };
    try {
      return { data: workspaceTodoListFromRows(query.data.rows), error: '' };
    } catch (cause) {
      return { data: undefined, error: cause instanceof Error ? cause.message : String(cause) };
    }
  }, [query.data]);
  return { ...parsed, error: parsed.error || query.error?.message || '', isFetching: query.isFetching };
}
