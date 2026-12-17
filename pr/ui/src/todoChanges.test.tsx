import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { EventSourceProvider, type EventSourceLike } from '@flanksource/clicky-ui/hooks';
import { act, renderHook, waitFor } from '@testing-library/react';
import type { PropsWithChildren } from 'react';
import { afterEach, expect, it, vi } from 'vitest';
import { listingKey } from './cacheListings';
import { todoQueryKeys } from './components/todos/todoQueries';
import { useHostedTodoChanges } from './todoChanges';

afterEach(() => vi.unstubAllGlobals());

it('invalidates project counts and matching TODO details and renews an expired cursor', async () => {
  const client = new QueryClient({ defaultOptions: { queries: { retry: false } } });
  const invalidate = vi.spyOn(client, 'invalidateQueries');
  const item = todoQueryKeys.globalItem('selected-todo');
  const another = todoQueryKeys.globalItem('unrelated-todo');
  client.setQueryData(item, { id: 'selected-todo' });
  client.setQueryData(another, { id: 'unrelated-todo' });

  const response = (cursor: string) => new Response(null, { headers: { 'X-Change-Cursor': cursor } });
  vi.stubGlobal('fetch', vi.fn()
    .mockResolvedValueOnce(response('old'))
    .mockResolvedValueOnce(new Response(null, { status: 503 }))
    .mockResolvedValueOnce(response('renewed')));
  const streams: FakeSource[] = [];
  class FakeSource extends EventTarget {
    readyState = 1;
    close = vi.fn();
    constructor(readonly url: string) { super(); }
    emit(event: string, frame: object) {
      this.dispatchEvent(new MessageEvent(event, { data: JSON.stringify(frame) }));
    }
  }
  const open = (url: string) => {
    const stream = new FakeSource(url);
    streams.push(stream);
    return stream as unknown as EventSourceLike;
  };
  const wrapper = ({ children }: PropsWithChildren) => (
    <QueryClientProvider client={client}><EventSourceProvider value={open}>{children}</EventSourceProvider></QueryClientProvider>
  );
  const { unmount } = renderHook(() => useHostedTodoChanges(true), { wrapper });
  await waitFor(() => expect(streams.map(stream => stream.url)).toEqual(['/api/cache-data/todos/changes?after=old']));
  invalidate.mockClear();
  act(() => streams[0].emit('updated', { key: 'tenant/selected-todo' }));
  await waitFor(() => expect(invalidate).toHaveBeenCalledWith({ queryKey: listingKey('projects') }));
  expect(client.getQueryState(item)?.isInvalidated).toBe(true);
  expect(client.getQueryState(another)?.isInvalidated).toBe(false);

  act(() => streams[0].emit('reset', { reason: 'expired', scope: 'tenant' }));
  await waitFor(() => expect(streams[1]?.url).toBe('/api/cache-data/todos/changes?after=renewed'), { timeout: 2_500 });
  expect(client.getQueryState(another)?.isInvalidated).toBe(true);
  expect(streams[0].close).toHaveBeenCalledTimes(1);
  unmount();
});
