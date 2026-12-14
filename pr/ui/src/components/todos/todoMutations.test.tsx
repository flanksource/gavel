import type { ReactNode } from 'react';
import { act, renderHook } from '@testing-library/react';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { afterEach, describe, expect, it, vi } from 'vitest';
import type { CacheResourcePage } from '@flanksource/clicky-ui/hooks';
import type { TodoItem } from '../../types';
import {
  optimisticallySetTodoCaches,
  todoMutationJSON,
  useCreateTodoMutation,
  useDeleteTodoMutation,
  useTodoLandMutation,
  useUpdateTodoMutation,
} from './todoMutations';
import { queryKeys } from '../../query';
import { todoPage, visibleTodosKey, workspaceTodosKey } from '../../testSupport/todoListing';
import { todoQueryKeys } from './todoQueries';
import type { TodoRow } from './todoRows';

const workspaceList = visibleTodosKey();

function todo(overrides: Partial<TodoItem> = {}): TodoItem {
  return {
    ref: 'todo-1',
    title: 'Original title',
    status: 'pending',
    priority: 'medium',
    ...overrides,
  };
}

const list = (items: TodoRow[]) => todoPage(items);
const rowsOf = (queryClient: QueryClient, key: readonly unknown[]) => queryClient.getQueryData<CacheResourcePage<TodoRow>>(key)?.rows;

function client() {
  return new QueryClient({ defaultOptions: { queries: { retry: false }, mutations: { retry: false } } });
}

function wrapper(queryClient: QueryClient) {
  return function Wrapper({ children }: { children: ReactNode }) {
    return <QueryClientProvider client={queryClient}>{children}</QueryClientProvider>;
  };
}

afterEach(() => vi.unstubAllGlobals());

describe('todo mutations', () => {
  it('reuses the creation key after a lost response and rotates it after success', async () => {
    const keys: (string | null)[] = [];
    vi.stubGlobal('fetch', vi.fn(async (_url, init) => {
      keys.push(new Headers(init.headers).get('Idempotency-Key'));
      if (keys.length === 1) throw new Error('lost response');
      return Response.json({ todo: todo() });
    }));
    const hook = renderHook(() => useCreateTodoMutation('/repo'), { wrapper: wrapper(client()) });
    const create = () => hook.result.current.mutateAsync({ body: '{}' });
    await act(async () => {
      await expect(create()).rejects.toThrow('lost response');
      await create();
      await create();
    });
    expect(keys[0]).toBeTruthy();
    expect(keys[1]).toEqual(keys[0]);
    expect(keys[2]).not.toEqual(keys[0]);
  });

  it('stores a created todo and invalidates every cached todo list, per-workspace and all-workspace alike', async () => {
    const queryClient = client();
    const created = todo({ ref: 'created-1', title: 'Created' });
    queryClient.setQueryData(workspaceTodosKey('/repo'), list([]));
    queryClient.setQueryData(workspaceTodosKey('/other'), list([]));
    queryClient.setQueryData(workspaceList, list([]));
    queryClient.setQueryData(queryKeys.todoPRLinks('/repo', 'todo-1'), []);
    vi.stubGlobal('fetch', vi.fn(async () => new Response(JSON.stringify({ todo: created }), {
      status: 200,
      headers: { 'Content-Type': 'application/json' },
    })));

    const hook = renderHook(() => useCreateTodoMutation('/repo'), { wrapper: wrapper(queryClient) });
    await act(() => hook.result.current.mutateAsync({ body: JSON.stringify({ title: 'Created' }) }));

    expect(queryClient.getQueryData(todoQueryKeys.item('/repo', created.ref))).toEqual(created);
    expect(queryClient.getQueryState(workspaceTodosKey('/repo'))?.isInvalidated).toBe(true);
    expect(queryClient.getQueryState(workspaceTodosKey('/other'))?.isInvalidated).toBe(true);
    expect(queryClient.getQueryState(workspaceList)?.isInvalidated).toBe(true);
    expect(queryClient.getQueryState(queryKeys.todoPRLinks('/repo', 'todo-1'))?.isInvalidated).toBe(false);
  });

  it('updates the matching rows of every cached list and leaves another workspace\'s row unchanged', async () => {
    const queryClient = client();
    const original = todo();
    const updated = todo({ title: 'Server title' });
    queryClient.setQueryData(todoQueryKeys.item('/repo', original.ref), original);
    queryClient.setQueryData(workspaceTodosKey('/repo'), list([{ ...original, dir: '/repo' }]));
    queryClient.setQueryData(workspaceList, list([{ ...original, dir: '/repo', hidden: false }, { ...original, dir: '/other' }]));
    queryClient.setQueryData(todoQueryKeys.item('/other', original.ref), original);
    queryClient.setQueryData(workspaceTodosKey('/other'), list([{ ...original, dir: '/other' }]));
    vi.stubGlobal('fetch', vi.fn(async () => new Response(JSON.stringify(updated), {
      status: 200,
      headers: { 'Content-Type': 'application/json' },
    })));

    const hook = renderHook(() => useUpdateTodoMutation('/repo'), { wrapper: wrapper(queryClient) });
    await act(() => hook.result.current.mutateAsync({
      ref: original.ref,
      body: JSON.stringify({ ref: original.ref, title: updated.title }),
    }));

    expect(queryClient.getQueryData(todoQueryKeys.item('/repo', original.ref))).toEqual(updated);
    expect(rowsOf(queryClient, workspaceTodosKey('/repo'))).toEqual([{ ...updated, dir: '/repo' }]);
    expect(queryClient.getQueryData(todoQueryKeys.item('/other', original.ref))).toEqual(original);
    expect(rowsOf(queryClient, workspaceTodosKey('/other'))).toEqual([{ ...original, dir: '/other' }]);
    expect(rowsOf(queryClient, workspaceList)).toEqual([{ ...updated, dir: '/repo', hidden: false }, { ...original, dir: '/other' }]);
  });

  it('restores exact item/list caches when an optimistic mutation is rolled back', () => {
    const queryClient = client();
    const original = todo();
    queryClient.setQueryData(todoQueryKeys.item('/repo', original.ref), original);
    queryClient.setQueryData(workspaceTodosKey('/repo'), list([{ ...original, dir: '/repo' }]));
    queryClient.setQueryData(workspaceList, list([{ ...original, dir: '/repo' }]));

    const rollback = optimisticallySetTodoCaches(queryClient, '/repo', { ...original, title: 'Optimistic' });
    expect(queryClient.getQueryData<TodoItem>(todoQueryKeys.item('/repo', original.ref))?.title).toBe('Optimistic');
    expect(rowsOf(queryClient, workspaceTodosKey('/repo'))?.[0]?.title).toBe('Optimistic');
    expect(rowsOf(queryClient, workspaceList)?.[0]?.title).toBe('Optimistic');

    rollback();
    expect(queryClient.getQueryData(todoQueryKeys.item('/repo', original.ref))).toEqual(original);
    expect(rowsOf(queryClient, workspaceTodosKey('/repo'))).toEqual([{ ...original, dir: '/repo' }]);
    expect(rowsOf(queryClient, workspaceList)).toEqual([{ ...original, dir: '/repo' }]);
  });

  describe('archiving a todo', () => {
    const archive = async (request: { ref: string; children?: 'archive' | 'detach' }) => {
      const queryClient = client();
      queryClient.setQueryData(workspaceList, list([]));
      const fetchMock = vi.fn(async (_url: string, _init?: RequestInit) => new Response(null, { status: 204 }));
      vi.stubGlobal('fetch', fetchMock);
      const hook = renderHook(() => useDeleteTodoMutation('/repo'), { wrapper: wrapper(queryClient) });
      await act(() => hook.result.current.mutateAsync(request));
      return { fetchMock, queryClient, url: new URL(String(fetchMock.mock.calls[0][0]), 'http://dashboard') };
    };

    it.each(['archive', 'detach'] as const)('sends the %s disposition of open children with the delete', async children => {
      const { fetchMock, url } = await archive({ ref: 'parent-1', children });

      expect(url.pathname).toBe('/api/todos/item');
      expect(Object.fromEntries(url.searchParams)).toMatchObject({ ref: 'parent-1', children });
      expect(fetchMock.mock.calls[0][1]).toMatchObject({ method: 'DELETE' });
    });

    it('sends no children parameter when none was chosen', async () => {
      const { url } = await archive({ ref: 'plain-1' });

      expect(url.searchParams.has('children')).toBe(false);
    });

    it('refreshes the workspace list so promoted children appear and archived ones go', async () => {
      const { queryClient } = await archive({ ref: 'parent-1', children: 'detach' });

      expect(queryClient.getQueryState(workspaceList)?.isInvalidated).toBe(true);
    });
  });

  it('refreshes the todo\'s pull request links once a run lands, since a landed PR becomes its PR', async () => {
    const queryClient = client();
    queryClient.setQueryData(queryKeys.todoPRLinks('/repo', 'todo-1'), []);
    vi.stubGlobal('fetch', vi.fn(async () => new Response(JSON.stringify({ via: 'pr' }), {
      status: 200,
      headers: { 'Content-Type': 'application/json' },
    })));

    const hook = renderHook(() => useTodoLandMutation('/repo', 'todo-1'), { wrapper: wrapper(queryClient) });
    await act(() => hook.result.current.mutateAsync({ via: 'pr' }));

    expect(queryClient.getQueryState(queryKeys.todoPRLinks('/repo', 'todo-1'))?.isInvalidated).toBe(true);
  });

  it('adds context to JSON server, non-JSON, and network failures', async () => {
    vi.stubGlobal('fetch', vi.fn()
      .mockResolvedValueOnce(new Response(JSON.stringify({ error: 'provider unavailable' }), { status: 503 }))
      .mockResolvedValueOnce(new Response('proxy exploded', { status: 502 }))
      .mockRejectedValueOnce(new Error('connection refused')));

    await expect(todoMutationJSON('/api/todos/new', { method: 'POST' }, 'Failed to create todo'))
      .rejects.toThrow('Failed to create todo: provider unavailable');
    await expect(todoMutationJSON('/api/todos/new', { method: 'POST' }, 'Failed to create todo'))
      .rejects.toThrow('Failed to create todo: proxy exploded');
    await expect(todoMutationJSON('/api/todos/new', { method: 'POST' }, 'Failed to create todo'))
      .rejects.toThrow('Failed to create todo: connection refused');
  });
});
