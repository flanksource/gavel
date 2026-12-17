import { renderHook, waitFor } from '@testing-library/react';
import { afterEach, describe, expect, it, vi } from 'vitest';
import type { TodoItem } from '../../types';
import { isListingRequest, listingParams, listingResponse } from '../../testSupport/cacheResponse';
import { queryTestWrapper } from './queryTestWrapper';
import { todoWindowStart } from './todoWindow';
import { todoListFromRows, useVisibleTodoList, useWorkspaceTodoList, workspaceTodoListFromRows } from './todoRows';

const repo = '/work/repo';

function row(overrides: Partial<TodoItem> & Pick<TodoItem, 'ref' | 'status'>): TodoItem {
  return { title: `Todo ${overrides.ref}`, priority: 'medium', dir: repo, ...overrides };
}

const statusMix: TodoItem[] = [
  row({ ref: 'a', status: 'pending' }),
  row({ ref: 'b', status: 'draft' }),
  row({ ref: 'c', status: 'in_progress' }),
  row({ ref: 'd', status: 'review' }),
  row({ ref: 'e', status: 'ask' }),
  row({ ref: 'f', status: 'failed' }),
  row({ ref: 'g', status: 'unverified' }),
  row({ ref: 'h', status: 'verified' }),
  row({ ref: 'i', status: 'completed' }),
  row({ ref: 'j', status: 'skipped' }),
];

afterEach(() => vi.unstubAllGlobals());

describe('todoListFromRows', () => {
  it('buckets every status the way the server counts them: completed is closed, everything else is open', () => {
    expect(todoListFromRows(statusMix, repo).counts).toEqual({
      total: 10, open: 9, draft: 1, pending: 1, inProgress: 1, review: 1, ask: 1, failed: 1, unverified: 1, verified: 1, completed: 1, skipped: 1,
    });
  });

  it('counts an unknown status as pending, as the server does', () => {
    const counts = todoListFromRows([row({ ref: 'x', status: 'queued' as TodoItem['status'] })]).counts;
    expect(counts).toMatchObject({ total: 1, open: 1, pending: 1 });
  });

  it('keeps the rows and names the workspace only when it is given', () => {
    expect(todoListFromRows(statusMix, repo)).toMatchObject({ dir: repo, items: statusMix });
    expect(todoListFromRows(statusMix)).not.toHaveProperty('dir');
  });
});

describe('todoWindowStart', () => {
  it.each([
    ['mid-hour', '2026-12-11T07:25:00.000Z', '2026-12-04T08:00:00.000Z'],
    ['on the hour', '2026-12-11T07:00:00.000Z', '2026-12-04T07:00:00.000Z'],
  ])('rounds the start seven days back up to the hour, %s', (_, now, start) => {
    expect(todoWindowStart(Date.parse(now))).toBe(start);
  });
});

describe('workspaceTodoListFromRows', () => {
  it('refuses a row that does not say which workspace it belongs to', () => {
    expect(() => workspaceTodoListFromRows([row({ ref: 'orphan', status: 'pending', dir: ' ' })]))
      .toThrow('todo orphan omitted its workspace directory');
  });
});

describe('cached todo list hooks', () => {
  function stubListing(rows: TodoItem[]) {
    const fetchMock = vi.fn(async (_url: string) => listingResponse(rows));
    vi.stubGlobal('fetch', fetchMock);
    return fetchMock;
  }

  it('reads one workspace through a quoted dir filter and derives its counts from the rows', async () => {
    const fetchMock = stubListing(statusMix);

    const { result } = renderHook(() => useWorkspaceTodoList(repo), { wrapper: queryTestWrapper() });

    await waitFor(() => expect(result.current.data?.items).toHaveLength(10));
    const url = fetchMock.mock.calls[0]![0];
    expect(isListingRequest(url, 'todos')).toBe(true);
    expect(Object.fromEntries(listingParams(url))).toEqual({
      dir: `eq."${repo}"`, updatedAt: `gte.${todoWindowStart(Date.now())}`, limit: '1000', offset: '0',
    });
    expect(result.current.data?.counts).toMatchObject({ total: 10, open: 9, completed: 1 });
  });

  it('reads nothing for a blank workspace', () => {
    const fetchMock = stubListing([]);

    renderHook(() => useWorkspaceTodoList('  '), { wrapper: queryTestWrapper() });

    expect(fetchMock).not.toHaveBeenCalled();
  });

  it('reads the recent todos of every visible workspace by excluding the caller\'s hidden ones', async () => {
    const fetchMock = stubListing(statusMix);

    const { result } = renderHook(() => useVisibleTodoList(), { wrapper: queryTestWrapper() });

    await waitFor(() => expect(result.current.data?.items).toHaveLength(10));
    expect(Object.fromEntries(listingParams(fetchMock.mock.calls[0]![0]))).toEqual({
      hidden: 'is.false', updatedAt: `gte.${todoWindowStart(Date.now())}`, limit: '1000', offset: '0',
    });
    expect(result.current.error).toBe('');
  });

  it('reads every todo, older ones included, without the window bound', async () => {
    const fetchMock = stubListing(statusMix);

    const { result } = renderHook(() => useVisibleTodoList({ span: 'all' }), { wrapper: queryTestWrapper() });

    await waitFor(() => expect(result.current.data?.items).toHaveLength(10));
    expect(Object.fromEntries(listingParams(fetchMock.mock.calls[0]![0]))).toEqual({ hidden: 'is.false', limit: '1000', offset: '0' });
  });

  it('reports a row without a workspace instead of dropping it', async () => {
    stubListing([row({ ref: 'orphan', status: 'pending', dir: '' })]);

    const { result } = renderHook(() => useVisibleTodoList(), { wrapper: queryTestWrapper() });

    await waitFor(() => expect(result.current.error).toContain('todo orphan omitted its workspace directory'));
    expect(result.current.data).toBeUndefined();
  });

  it('reports a failed read', async () => {
    vi.stubGlobal('fetch', vi.fn(async () => new Response('store unavailable', { status: 503 })));

    const { result } = renderHook(() => useVisibleTodoList(), { wrapper: queryTestWrapper() });

    await waitFor(() => expect(result.current.error).toBe('todos: 503 store unavailable'));
  });
});
