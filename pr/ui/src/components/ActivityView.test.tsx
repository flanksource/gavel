import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { act, fireEvent, render, screen, waitFor } from '@testing-library/react';
import { afterEach, describe, expect, it, vi } from 'vitest';
import { queryKeys } from '../query';
import type { ActivitySnapshot, ArtifactKindStats, CacheStatus, GitMetrics, LatencyStat } from '../types';
import { ActivityView } from './ActivityView';

// ActivityView's own stream-handling logic is exercised against a stubbed
// global EventSource, not the connection-multiplexing hub (covered separately
// by eventHub.test.ts) — so openEventStream is mocked straight through to
// `new EventSource(url)`.
vi.mock('../eventHub', () => ({
  openEventStream: (url: string) => new EventSource(url),
}));

const firstSnapshot: ActivitySnapshot = {
  entries: [],
  stats: { total: 13, cacheHits: 5, errors: 0, totalBytes: 2048, totalNs: 13_000_000, byKind: {} },
};

const cacheStatus: CacheStatus = {
  enabled: true,
  driver: 'postgres',
  dsnSource: 'config',
  dsnMasked: 'postgres://***',
  retentionSec: 3600,
  counts: { pull_requests: 5 },
};

const artifactStats: ArtifactKindStats[] = [
  { kind: 'github-actions-zip', count: 1183, bytes: 52_428_800, tombstoned: 0, expiring: 1183 },
  { kind: 'todo-attachment', count: 3, bytes: 2048, tombstoned: 0, expiring: 1 },
];

function jsonFor(url: string): unknown {
  if (url === '/api/activity') return firstSnapshot;
  if (url === '/api/git/metrics') return gitMetrics;
  if (url === '/api/artifacts/stats') return artifactStats;
  if (url === '/api/v1/devtools/cache') return [];
  return cacheStatus;
}

const statusScan: LatencyStat = {
  labels: { result: 'unchanged', fsmonitor: 'false', untracked_cache: 'true' },
  count: 362, totalMs: 19_884, avgMs: 54.9, p50Ms: 41.2, p95Ms: 128,
};

const gitMetrics: GitMetrics = {
  tracking: true,
  fsmonitor: false,
  untrackedCache: true,
  trackedRepos: 25,
  hotWorktrees: 6,
  idleWorktrees: 11,
  backoffWorktrees: 100,
  scansInFlight: 4,
  rangesComputed: 0,
  scanTriggers: null,
  refsScans: null,
  statusScans: [statusScan],
  commands: null,
  queueWait: null,
  reads: null,
};

class FakeEventSource {
  static instances: FakeEventSource[] = [];
  readonly listener = vi.fn();
  readonly close = vi.fn();
  onerror: ((event: Event) => void) | null = null;

  constructor(readonly url: string) {
    FakeEventSource.instances.push(this);
  }

  addEventListener(type: string, listener: EventListener) {
    if (type === 'message') this.listener.mockImplementation(listener);
  }

  removeEventListener(type: string) {
    if (type === 'message') this.listener.mockReset();
  }

  emit(payload: unknown) {
    this.listener(new MessageEvent('message', { data: JSON.stringify(payload) }));
  }
}

function createClient() {
  return new QueryClient({ defaultOptions: { queries: { retry: false, refetchOnWindowFocus: false } } });
}

function renderActivity(client: QueryClient) {
  return render(
    <QueryClientProvider client={client}>
      <ActivityView />
    </QueryClientProvider>,
  );
}

function setVisibility(value: DocumentVisibilityState) {
  Object.defineProperty(document, 'visibilityState', { configurable: true, value });
  document.dispatchEvent(new Event('visibilitychange'));
}

afterEach(() => {
  Object.defineProperty(document, 'visibilityState', { configurable: true, value: 'visible' });
  FakeEventSource.instances = [];
  vi.useRealTimers();
  vi.unstubAllGlobals();
  vi.restoreAllMocks();
});

describe('ActivityView queries', () => {
  it('owns bootstrap and stream snapshots in React Query and reuses them after remount', async () => {
    const calls: string[] = [];
    vi.stubGlobal('fetch', vi.fn(async (input: RequestInfo | URL) => {
      const url = String(input);
      calls.push(url);
      if (url === '/api/v1/devtools/cache') return Response.json([{ resource: 'todos', scopes: [] }]);
      return {
        ok: true,
        json: async () => jsonFor(url),
      } as Response;
    }));
    vi.stubGlobal('EventSource', FakeEventSource);
    const client = createClient();

    const first = renderActivity(client);
    expect(await screen.findByRole('option', { name: 'todos' })).toBeTruthy();
    expect(screen.getByText('No active scopes')).toBeTruthy();
    expect(await screen.findByText('Gavel database')).toBeTruthy();
    expect(screen.getByText('Artifact retention on disk')).toBeTruthy();
    expect(calls.filter(url => url === '/api/v1/devtools/cache')).toHaveLength(1);
    await screen.findByText('13', { selector: '.text-2xl' });
    expect(client.getQueryData(queryKeys.activityCache())).toEqual(cacheStatus);
    expect(calls.filter(url => url === '/api/activity')).toHaveLength(1);
    expect(calls.filter(url => url === '/api/activity/cache')).toHaveLength(1);

    const streamed: ActivitySnapshot = {
      entries: [],
      stats: { ...firstSnapshot.stats, total: 21 },
    };
    act(() => FakeEventSource.instances[0]?.emit(streamed));
    await screen.findByText('21', { selector: '.text-2xl' });
    expect(client.getQueryData(queryKeys.activity())).toEqual(streamed);

    act(() => FakeEventSource.instances[0]?.emit({ entries: 'invalid', stats: streamed.stats }));
    expect((await screen.findByRole('alert')).textContent).toContain('invalid update');
    expect(client.getQueryData(queryKeys.activity())).toEqual(streamed);

    first.unmount();
    renderActivity(client);
    await screen.findByText('21', { selector: '.text-2xl' });
    expect(calls.filter(url => url === '/api/activity')).toHaveLength(1);
    expect(calls.filter(url => url === '/api/activity/cache')).toHaveLength(1);
  });

  it('summarises stored artifacts per kind: count, stored size and how many expire', async () => {
    vi.stubGlobal('fetch', vi.fn(async (input: RequestInfo | URL) => ({ ok: true, json: async () => jsonFor(String(input)) }) as Response));
    vi.stubGlobal('EventSource', FakeEventSource);
    renderActivity(createClient());

    const panel = await screen.findByRole('region', { name: 'Artifacts' });
    const rows = Array.from(panel.querySelectorAll('[data-kind]')).map(row => [
      row.getAttribute('data-kind'),
      Array.from(row.querySelectorAll('[data-field]')).map(cell => `${cell.getAttribute('data-field')}=${cell.textContent}`),
    ]);
    expect(rows).toEqual([
      ['github-actions-zip', ['count=1,183', 'bytes=50.0 MB', 'expiring=1,183']],
      ['todo-attachment', ['count=3', 'bytes=2.0 KB', 'expiring=1']],
    ]);
  });

  it('does not read or stream activity while the document is hidden', async () => {
    setVisibility('hidden');
    vi.stubGlobal('fetch', vi.fn());
    vi.stubGlobal('EventSource', FakeEventSource);

    renderActivity(createClient());

    await waitFor(() => expect(screen.getByText('HTTP Activity')).toBeTruthy());
    expect(fetch).not.toHaveBeenCalled();
    expect(FakeEventSource.instances).toHaveLength(0);
  });

  it('clears activity and refreshes git metrics and cache status only after a successful reset', async () => {
    let resetFails = true;
    const resetGitMetrics: GitMetrics = { ...gitMetrics, statusScans: null };
    const refreshedCache: CacheStatus = { ...cacheStatus, counts: { pull_requests: 6 } };
    vi.stubGlobal('fetch', vi.fn(async (input: RequestInfo | URL) => {
      const url = String(input);
      if (url === '/api/v1/devtools/cache') return Response.json([]);
      if (url === '/api/activity') {
        return new Response(JSON.stringify(firstSnapshot), { status: 200, headers: { 'Content-Type': 'application/json' } });
      }
      if (url === '/api/activity/cache') {
        return new Response(JSON.stringify(resetFails ? cacheStatus : refreshedCache), { status: 200, headers: { 'Content-Type': 'application/json' } });
      }
      if (url === '/api/git/metrics') {
        return new Response(JSON.stringify(resetFails ? gitMetrics : resetGitMetrics), { status: 200, headers: { 'Content-Type': 'application/json' } });
      }
      if (url === '/api/artifacts/stats') return Response.json(artifactStats);
      if (resetFails) {
        return new Response(JSON.stringify({ error: 'recorder unavailable' }), { status: 503, headers: { 'Content-Type': 'application/json' } });
      }
      return new Response(JSON.stringify({ status: 'reset' }), { status: 200, headers: { 'Content-Type': 'application/json' } });
    }));
    vi.stubGlobal('EventSource', FakeEventSource);
    const client = createClient();
    renderActivity(client);
    await screen.findByText('13', { selector: '.text-2xl' });

    fireEvent.click(screen.getByRole('button', { name: 'Reset' }));
    expect((await screen.findByRole('alert')).textContent).toContain('Reset activity: recorder unavailable');
    expect(client.getQueryData(queryKeys.activity())).toEqual(firstSnapshot);
    expect(client.getQueryData(queryKeys.gitMetrics())).toEqual(gitMetrics);
    expect(client.getQueryData(queryKeys.activityCache())).toEqual(cacheStatus);

    resetFails = false;
    fireEvent.click(screen.getByRole('button', { name: 'Reset' }));
    await screen.findByText('0', { selector: '.text-2xl' });
    expect(client.getQueryData(queryKeys.activity())).toEqual({
      entries: [],
      stats: { total: 0, cacheHits: 0, errors: 0, totalBytes: 0, totalNs: 0, byKind: {} },
    });
    await screen.findByText('No scans recorded yet.');
    expect(client.getQueryData(queryKeys.gitMetrics())).toEqual(resetGitMetrics);
    expect(client.getQueryData(queryKeys.activityCache())).toEqual(refreshedCache);
  });
});
