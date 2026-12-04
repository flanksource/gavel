import type { ReactNode } from 'react';
import { act, renderHook } from '@testing-library/react';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { afterEach, describe, expect, it, vi } from 'vitest';
import type { TodoItem, TodoListResponse } from '../../types';
import {
  optimisticallySetTodoCaches,
  todoMutationJSON,
  useCreateTodoMutation,
  useDeleteTodoMutation,
  useTodoLandMutation,
  useUpdateTodoMutation,
} from './todoMutations';
import { queryKeys } from '../../query';
import { HIDDEN_PROJECTS_FILTER, todoQueryKeys } from './todoQueries';

const workspaceList = todoQueryKeys.workspaceList(HIDDEN_PROJECTS_FILTER);

function todo(overrides: Partial<TodoItem> = {}): TodoItem {
  return {
    ref: 'todo-1',
    title: 'Original title',
    status: 'pending',
    priority: 'medium',
    ...overrides,
  };
}

function list(items: TodoItem[]): TodoListResponse {
  return {
    counts: {
      total: items.length,
      open: items.length,
      draft: 0,
      pending: items.length,
      inProgress: 0,
      review: 0,
      ask: 0,
      completed: 0,
      failed: 0,
      unverified: 0,
      verified: 0,
      skipped: 0,
    },
    items,
  };
}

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
  it('stores a created todo and invalidates its direct list plus the shared workspace list', async () => {
    const queryClient = client();
    const created = todo({ ref: 'created-1', title: 'Created' });
    queryClient.setQueryData(todoQueryKeys.list('/repo'), list([]));
    queryClient.setQueryData(todoQueryKeys.list('/other'), list([]));
    queryClient.setQueryData(workspaceList, list([]));
    vi.stubGlobal('fetch', vi.fn(async () => new Response(JSON.stringify({ todo: created }), {
      status: 200,
      headers: { 'Content-Type': 'application/json' },
    })));

    const hook = renderHook(() => useCreateTodoMutation('/repo'), { wrapper: wrapper(queryClient) });
    await act(() => hook.result.current.mutateAsync({ body: JSON.stringify({ title: 'Created' }) }));

    expect(queryClient.getQueryData(todoQueryKeys.item('/repo', created.ref))).toEqual(created);
    expect(queryClient.getQueryState(todoQueryKeys.list('/repo'))?.isInvalidated).toBe(true);
    expect(queryClient.getQueryState(todoQueryKeys.list('/other'))?.isInvalidated).toBe(false);
    expect(queryClient.getQueryState(workspaceList)?.isInvalidated).toBe(true);
  });

  it('updates exact item/list caches and leaves another workspace unchanged', async () => {
    const queryClient = client();
    const original = todo();
    const updated = todo({ title: 'Server title' });
    queryClient.setQueryData(todoQueryKeys.item('/repo', original.ref), original);
    queryClient.setQueryData(todoQueryKeys.list('/repo'), list([original]));
    queryClient.setQueryData(workspaceList, list([{ ...original, dir: '/repo' }]));
    queryClient.setQueryData(todoQueryKeys.item('/other', original.ref), original);
    queryClient.setQueryData(todoQueryKeys.list('/other'), list([original]));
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
    expect(queryClient.getQueryData<TodoListResponse>(todoQueryKeys.list('/repo'))?.items).toEqual([updated]);
    expect(queryClient.getQueryData(todoQueryKeys.item('/other', original.ref))).toEqual(original);
    expect(queryClient.getQueryData<TodoListResponse>(todoQueryKeys.list('/other'))?.items).toEqual([original]);
    expect(queryClient.getQueryData<TodoListResponse>(workspaceList)?.items).toEqual([{ ...updated, dir: '/repo' }]);
  });

  it('restores exact item/list caches when an optimistic mutation is rolled back', () => {
    const queryClient = client();
    const original = todo();
    queryClient.setQueryData(todoQueryKeys.item('/repo', original.ref), original);
    queryClient.setQueryData(todoQueryKeys.list('/repo'), list([original]));
    queryClient.setQueryData(workspaceList, list([{ ...original, dir: '/repo' }]));

    const rollback = optimisticallySetTodoCaches(queryClient, '/repo', { ...original, title: 'Optimistic' });
    expect(queryClient.getQueryData<TodoItem>(todoQueryKeys.item('/repo', original.ref))?.title).toBe('Optimistic');
    expect(queryClient.getQueryData<TodoListResponse>(todoQueryKeys.list('/repo'))?.items[0]?.title).toBe('Optimistic');
    expect(queryClient.getQueryData<TodoListResponse>(workspaceList)?.items[0]?.title).toBe('Optimistic');

    rollback();
    expect(queryClient.getQueryData(todoQueryKeys.item('/repo', original.ref))).toEqual(original);
    expect(queryClient.getQueryData<TodoListResponse>(todoQueryKeys.list('/repo'))?.items).toEqual([original]);
    expect(queryClient.getQueryData<TodoListResponse>(workspaceList)?.items).toEqual([{ ...original, dir: '/repo' }]);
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
