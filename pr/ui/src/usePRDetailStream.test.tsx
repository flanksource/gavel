import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { act, render, screen, waitFor } from '@testing-library/react';
import type { PropsWithChildren } from 'react';
import { afterEach, describe, expect, it, vi } from 'vitest';
import { queryKeys } from './query';
import type { PRItem } from './types';
import { usePRDetailStream } from './usePRDetailStream';

// usePRDetailStream's own stream-handling logic is exercised against a
// stubbed global EventSource, not the connection-multiplexing hub (covered
// separately by eventHub.test.ts) — so openEventStream is mocked straight
// through to `new EventSource(url)`.
vi.mock('./eventHub', () => ({
  openEventStream: (url: string) => new EventSource(url),
}));

const firstPR: PRItem = {
  number: 7,
  title: 'Cache detail frames',
  author: 'octocat',
  repo: 'acme/gavel',
  source: 'detail-cache',
  target: 'main',
  state: 'OPEN',
  isDraft: false,
  url: 'https://example.com/acme/gavel/pull/7',
  updatedAt: '2026-08-02T09:00:00Z',
};
const secondPR = { ...firstPR, number: 8, title: 'Isolate detail frames' };

class FakeEventSource {
  static instances: FakeEventSource[] = [];
  readonly listeners = new Map<string, EventListener>();
  readonly close = vi.fn();
  onerror: ((event: Event) => void) | null = null;

  constructor(readonly url: string) {
    FakeEventSource.instances.push(this);
  }

  addEventListener(type: string, listener: EventListener) {
    this.listeners.set(type, listener);
  }

  removeEventListener(type: string, listener: EventListener) {
    if (this.listeners.get(type) === listener) this.listeners.delete(type);
  }

  emit(type: string, data: unknown) {
    this.listeners.get(type)?.(new MessageEvent(type, { data: JSON.stringify(data) }));
  }

  fail() {
    this.onerror?.(new Event('error'));
  }
}

function Probe({ selected, listUpdatedAt, revalidateMs }: { selected: PRItem | null; listUpdatedAt?: string; revalidateMs?: number }) {
  const stream = usePRDetailStream(selected, { listUpdatedAt, revalidateMs });
  return (
    <>
      <div data-testid="detail" data-loading={stream.loading}>
        {stream.detail?.pr?.title || stream.detail?.error || 'empty'}
      </div>
      <button onClick={stream.refresh}>Refresh detail</button>
    </>
  );
}

function Provider({ client, children }: PropsWithChildren<{ client: QueryClient }>) {
  return <QueryClientProvider client={client}>{children}</QueryClientProvider>;
}

afterEach(() => {
  FakeEventSource.instances = [];
  vi.unstubAllGlobals();
  vi.restoreAllMocks();
  vi.useRealTimers();
});

describe('PR detail automatic refresh', () => {
  it('refreshes a loaded panel when its list revision advances', () => {
    vi.stubGlobal('EventSource', FakeEventSource);
    const client = new QueryClient();
    const view = render(<Provider client={client}><Probe selected={firstPR} listUpdatedAt={firstPR.updatedAt} /></Provider>);
    act(() => {
      FakeEventSource.instances[0].emit('pr', { pr: { title: 'Loaded', updatedAt: firstPR.updatedAt }, comments: [{ id: 1 }] });
      FakeEventSource.instances[0].emit('done', null);
    });
    view.rerender(<Provider client={client}><Probe selected={firstPR} listUpdatedAt="2026-08-02T10:00:00Z" /></Provider>);
    expect(FakeEventSource.instances).toHaveLength(2);
    expect(FakeEventSource.instances[1].url).toBe(FakeEventSource.instances[0].url);
    expect(client.getQueryData(queryKeys.prDetail(firstPR.repo, firstPR.number))).toMatchObject({ comments: [{ id: 1 }] });
  });

  it('revalidates a list revision received while the previous detail stream is in flight', () => {
    vi.stubGlobal('EventSource', FakeEventSource);
    const client = new QueryClient();
    const view = render(<Provider client={client}><Probe selected={firstPR} listUpdatedAt={firstPR.updatedAt} /></Provider>);
    const firstStream = FakeEventSource.instances[0];
    act(() => firstStream.emit('pr', { pr: { title: 'Loaded', updatedAt: firstPR.updatedAt }, comments: [{ id: 1 }] }));
    view.rerender(<Provider client={client}><Probe selected={firstPR} listUpdatedAt="2026-08-02T10:00:00Z" /></Provider>);
    expect(FakeEventSource.instances).toHaveLength(1);
    act(() => firstStream.emit('done', null));
    expect(FakeEventSource.instances).toHaveLength(2);
    act(() => FakeEventSource.instances[1].fail());
    expect(FakeEventSource.instances).toHaveLength(2);
  });

  it('revalidates on the age interval without stacking requests or retaining a timer after closing', () => {
    vi.useFakeTimers();
    vi.stubGlobal('EventSource', FakeEventSource);
    const client = new QueryClient();
    const interval = 30_000;
    const view = render(<Provider client={client}><Probe selected={firstPR} revalidateMs={interval} /></Provider>);
    act(() => vi.advanceTimersByTime(interval / 2));
    act(() => {
      FakeEventSource.instances[0].emit('pr', { pr: { title: 'Loaded' }, fetchedAt: new Date().toISOString(), comments: [{ id: 1 }] });
      FakeEventSource.instances[0].emit('done', null);
    });
    act(() => vi.advanceTimersByTime(interval));
    expect(FakeEventSource.instances).toHaveLength(2);
    act(() => vi.advanceTimersByTime(interval));
    expect(FakeEventSource.instances).toHaveLength(2);
    view.unmount();
    act(() => vi.advanceTimersByTime(interval));
    expect(FakeEventSource.instances).toHaveLength(2);
    expect(FakeEventSource.instances[1].close).toHaveBeenCalledOnce();
  });
});

describe('usePRDetailStream', () => {
  it('stores progressive frames under the parameterized PR key and closes replaced and terminal streams', async () => {
    vi.stubGlobal('EventSource', FakeEventSource);
    const client = new QueryClient({ defaultOptions: { queries: { retry: false } } });
    const view = render(
      <Provider client={client}>
        <Probe selected={firstPR} />
      </Provider>,
    );
    await waitFor(() => expect(FakeEventSource.instances).toHaveLength(1));
    const firstStream = FakeEventSource.instances[0];

    act(() => firstStream.emit('pr', { pr: { title: 'First detail' }, comments: [{ id: 1 }] }));
    act(() => firstStream.emit('runs', { runs: { '42': { id: 42 } } }));
    expect(await screen.findByText('First detail')).toBeTruthy();
    expect(client.getQueryData(queryKeys.prDetail(firstPR.repo, firstPR.number))).toMatchObject({
      pr: { title: 'First detail' },
      comments: [{ id: 1 }],
      runs: { '42': { id: 42 } },
    });

    view.rerender(
      <Provider client={client}>
        <Probe selected={secondPR} />
      </Provider>,
    );
    await waitFor(() => expect(FakeEventSource.instances).toHaveLength(2));
    expect(firstStream.close).toHaveBeenCalledTimes(1);
    expect(client.getQueryData(queryKeys.prDetail(secondPR.repo, secondPR.number))).toBeUndefined();

    const secondStream = FakeEventSource.instances[1];
    act(() => secondStream.emit('done', null));
    expect(secondStream.close).toHaveBeenCalledTimes(1);
    expect(screen.getByTestId('detail').dataset.loading).toBe('false');

    act(() => screen.getByRole('button', { name: 'Refresh detail' }).click());
    await waitFor(() => expect(FakeEventSource.instances).toHaveLength(3));
    expect(FakeEventSource.instances.map(s => s.url)).toEqual([
      '/api/prs/detail?repo=acme%2Fgavel&number=7',
      '/api/prs/detail?repo=acme%2Fgavel&number=8',
      '/api/prs/detail?repo=acme%2Fgavel&number=8&refresh=1',
    ]);
  });

  it('accepts a PR frame with no comments and stores an empty list', async () => {
    vi.stubGlobal('EventSource', FakeEventSource);
    const client = new QueryClient({ defaultOptions: { queries: { retry: false } } });
    render(
      <Provider client={client}>
        <Probe selected={firstPR} />
      </Provider>,
    );
    await waitFor(() => expect(FakeEventSource.instances).toHaveLength(1));

    act(() => FakeEventSource.instances[0].emit('pr', { pr: { title: 'No comments yet' }, comments: null }));

    expect(await screen.findByText('No comments yet')).toBeTruthy();
    expect(client.getQueryData(queryKeys.prDetail(firstPR.repo, firstPR.number))).toMatchObject({
      pr: { title: 'No comments yet' },
      comments: [],
    });
    expect(screen.getByTestId('detail').dataset.loading).toBe('true');
    act(() => FakeEventSource.instances[0].emit('done', null));
    expect(screen.getByTestId('detail').dataset.loading).toBe('false');
  });

  it('rejects a PR frame whose comments field is not a list', async () => {
    vi.stubGlobal('EventSource', FakeEventSource);
    const client = new QueryClient({ defaultOptions: { queries: { retry: false } } });
    render(
      <Provider client={client}>
        <Probe selected={firstPR} />
      </Provider>,
    );
    await waitFor(() => expect(FakeEventSource.instances).toHaveLength(1));

    act(() => FakeEventSource.instances[0].emit('pr', { pr: { title: 'Broken' }, comments: 'nope' }));

    expect(await screen.findByText('Pull request detail stream received an invalid PR update.')).toBeTruthy();
  });

  it('surfaces a transport failure in the selected cache entry and closes the stream', async () => {
    vi.stubGlobal('EventSource', FakeEventSource);
    const client = new QueryClient({ defaultOptions: { queries: { retry: false } } });
    render(
      <Provider client={client}>
        <Probe selected={firstPR} />
      </Provider>,
    );
    await waitFor(() => expect(FakeEventSource.instances).toHaveLength(1));

    act(() => FakeEventSource.instances[0].fail());

    expect(await screen.findByText('Connection lost')).toBeTruthy();
    expect(client.getQueryData(queryKeys.prDetail(firstPR.repo, firstPR.number))).toEqual({ error: 'Connection lost' });
    expect(FakeEventSource.instances[0].close).toHaveBeenCalledTimes(1);
  });

  describe('refreshing a loaded PR', () => {
    const key = queryKeys.prDetail(firstPR.repo, firstPR.number);

    async function refreshLoaded() {
      vi.stubGlobal('EventSource', FakeEventSource);
      const client = new QueryClient({ defaultOptions: { queries: { retry: false } } });
      client.setQueryData(key, { pr: { title: 'Loaded' }, runs: { 42: { databaseId: 42 } }, gavelResults: [{ artifactId: 1 }], error: 'Earlier failure' });
      const invalidate = vi.spyOn(client, 'invalidateQueries');
      render(
        <Provider client={client}>
          <Probe selected={firstPR} />
        </Provider>,
      );
      act(() => screen.getByRole('button', { name: 'Refresh detail' }).click());
      await waitFor(() => expect(FakeEventSource.instances).toHaveLength(2));
      return { client, invalidate, stream: FakeEventSource.instances[1] };
    }

    it('replaces runs and gavel results that are gone and clears the earlier error', async () => {
      const { client, stream } = await refreshLoaded();

      act(() => {
        stream.emit('pr', { pr: { title: 'Refreshed' }, comments: [] });
        stream.emit('runs', { runs: {}, error: 'load workflow run 42: status 403' });
        stream.emit('gavel', { gavelResults: [] });
      });

      expect(client.getQueryData(key)).toEqual({
        pr: { title: 'Refreshed' }, comments: [], runs: {}, runsError: 'load workflow run 42: status 403', gavelResults: [], error: undefined,
      });
    });

    it('shows a failed refresh over the loaded detail and stops loading', async () => {
      const { client, stream } = await refreshLoaded();

      act(() => {
        stream.emit('error', { error: 'GraphQL request: status 500' });
        stream.fail();
      });

      expect(client.getQueryData(key)).toMatchObject({ pr: { title: 'Loaded' }, error: 'GraphQL request: status 500' });
      expect(screen.getByTestId('detail').dataset.loading).toBe('false');
      expect(stream.close).toHaveBeenCalledTimes(1);
    });

    it('refetches the open job logs of the repository', async () => {
      const { invalidate } = await refreshLoaded();

      expect(invalidate).toHaveBeenCalledWith({ queryKey: ['prs', 'job-logs', firstPR.repo] });
    });
  });
});
