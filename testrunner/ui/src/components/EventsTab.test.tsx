import { cleanup, fireEvent, render, screen, waitFor } from '@testing-library/react';
import { afterEach, describe, expect, it, vi } from 'vitest';
import { fetchEvents, latestEventRun, type EventBatch, type EventFileStatus } from '../events';
import { EventsTab } from './EventsTab';

const batch = (over: Partial<EventBatch>): EventBatch => ({
  id: 'b1', group: 'api', status: 'passed', attempt: 1, events: ['hook:1', 'hook:2'], created: '2026-12-31T10:00:00Z',
  started: '2026-12-31T10:00:01Z', finished: '2026-12-31T10:00:03Z', run: 'run-1', error: '', ...over,
});
const file: EventFileStatus = {
  file: '/repo/deploys.fixture.yaml', paused: false, pending: 3, maxPending: 100,
  sources: [
    { id: 'hook', kind: 'webhook', state: 'listening', path: '/webhooks/deploys', stored: 4, duplicate: 1, filtered: 0, refused: 0 },
    { id: 'jobs', kind: 'sqs', state: 'retrying', error: 'queue is gone', stored: 0, duplicate: 0, filtered: 0, refused: 0 },
  ],
  batches: [batch({ id: 'b2', status: 'running', finished: null, run: '' }), batch({})],
  events: [{ key: 'hook:1', id: 'delivery-1', source: 'hook', time: '2026-12-31T10:00:00Z', group: 'api', bytes: 12 }],
};
const answer = (status: number, body: unknown) => new Response(JSON.stringify(body), { status, headers: { 'Content-Type': 'application/json' } });

afterEach(() => {
  cleanup();
  vi.unstubAllGlobals();
});

describe('the events tab', () => {
  it('shows each source, its URL and failure, and links a batch to its run', () => {
    render(<EventsTab files={[file]} />);
    expect(screen.getByText(`${window.location.origin}/webhooks/deploys`)).toBeTruthy();
    expect(screen.getByText('4 received · 1 repeated')).toBeTruthy();
    expect(screen.getByText('queue is gone')).toBeTruthy();
    expect(screen.getByText('3 of 100 waiting to run')).toBeTruthy();
    expect(screen.getByText('delivery-1')).toBeTruthy();
    expect(screen.getByRole('link', { name: 'Open results' }).getAttribute('href')).toBe('/runs/run-1/');
  });

  it('replays only a finished batch, and pauses', async () => {
    const fetch = vi.fn(async () => answer(202, { status: 'queued' }));
    vi.stubGlobal('fetch', fetch);
    render(<EventsTab files={[file]} />);
    const replays = screen.getAllByRole('button', { name: 'Replay' });
    expect(replays).toHaveLength(1);
    fireEvent.click(replays[0]!);
    await waitFor(() => expect(screen.getByRole('status').textContent).toBe('Replay queued'));
    fireEvent.click(screen.getByRole('button', { name: 'Pause' }));
    await waitFor(() => expect(fetch).toHaveBeenCalledTimes(2));
    expect(fetch.mock.calls.map(call => [(call as unknown[])[0], JSON.parse(((call as unknown[])[1] as RequestInit).body as string)])).toEqual([
      ['/api/events/replay', { file: file.file, batch: 'b1' }],
      ['/api/events/pause', { file: file.file }],
    ]);
  });

  it('keeps a test event that was refused, with the reason', async () => {
    const fetch = vi.fn(async (_url: string, _init: RequestInit) => answer(400, { error: 'if: no such key: service' }));
    vi.stubGlobal('fetch', fetch);
    render(<EventsTab files={[file]} />);
    fireEvent.click(screen.getByRole('button', { name: 'Send test event' }));
    fireEvent.change(screen.getByLabelText('Body (JSON)'), { target: { value: '{"n": 1}' } });
    fireEvent.change(screen.getByLabelText(/^Headers/), { target: { value: 'X-Id: a:b\n' } });
    fireEvent.click(screen.getByRole('button', { name: 'Send event' }));
    await waitFor(() => expect(screen.getByRole('alert').textContent).toBe('if: no such key: service'));
    expect(JSON.parse(fetch.mock.calls[0]![1].body as string)).toEqual({ file: file.file, source: 'hook', event: { n: 1 }, headers: { 'X-Id': 'a:b' } });
    expect((screen.getByLabelText('Body (JSON)') as HTMLTextAreaElement).value).toBe('{"n": 1}');
  });
});

describe('the events API', () => {
  it('has no listeners on a host that answers with its page', async () => {
    vi.stubGlobal('fetch', vi.fn(async () => new Response('<html></html>', { headers: { 'Content-Type': 'text/html' } })));
    expect(await fetchEvents()).toBeNull();
  });

  it('finds the run that finished last', () => {
    const other = { ...file, batches: [batch({ run: 'run-2', finished: '2026-12-31T11:00:00Z' })] };
    expect(latestEventRun([file, other])).toBe('run-2');
    expect(latestEventRun([])).toBeUndefined();
  });
});
