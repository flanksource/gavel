import { afterEach, describe, expect, it, vi } from 'vitest';
import { fetchLatestSeq, processMount, processSources, traceProfileId, withProcessSource } from './traces';
import type { TracesStatus } from './types';

it('resolves the same process stream name against the selected runner', () => {
  const process = {
    tree: { kind: 'process_tree', stream: 'tree' },
    samples: { kind: 'process_samples', stream: 'samples' },
    stacks: { kind: 'stacks', stream: 'stacks' },
  };
  const status: TracesStatus = {
    runs: { local: { mount: '/query/local' }, builder: { mount: '/query/builder' } },
    process_run: 'local',
    process,
    sessions: { tree: 'tree', samples: 'samples', stacks: 'stacks' },
    process_sources: [{ run: 'local', label: 'Local', process }, { run: 'builder', label: 'builder · lint', process }],
  };
  const selected = withProcessSource(status, processSources(status)[1]);
  expect([processMount(status), processMount(selected), selected?.sessions]).toEqual(['/query/local', '/query/builder', undefined]);
});

describe('traceProfileId', () => {
  it.each([
    ['process_samples', 'profile-traces-process-samples'],
    ['process_tree', 'profile-traces-process-tree'],
    ['http', 'profile-traces-http'],
  ])('names the %s result profile as the query server surfaces it', (kind, id) => {
    expect(traceProfileId(kind)).toBe(id);
  });
});

describe('fetchLatestSeq', () => {
  afterEach(() => vi.unstubAllGlobals());

  it('reads the newest seq of the stream from the kind result profile', async () => {
    const fetchMock = vi.fn(async () => new Response(JSON.stringify([{ seq: 42 }])));
    vi.stubGlobal('fetch', fetchMock);
    await expect(fetchLatestSeq('/q', { kind: 'process_samples', stream: 's1' })).resolves.toBe(42);
    const url = new URL(String((fetchMock.mock.calls[0] as unknown[])[0]), 'http://host');
    expect([url.pathname, url.searchParams.get('stream'), url.searchParams.get('sort')]).toEqual([
      '/q/api/v1/profile/profile-traces-process-samples',
      's1',
      'seq',
    ]);
  });
});
