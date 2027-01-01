// Tests the organization's sticky sandboxes page and panel: the page's header, and the table of
// sandboxes with each one's size, what it is doing, its share in use over the last day, week and
// month, and the disk it holds.
import { fireEvent, render, screen, waitFor, within } from '@testing-library/react';
import { afterEach, expect, it, vi } from 'vitest';
import { queryTestWrapper } from './todos/queryTestWrapper';
import { sandboxSummary, StickySandboxesPage, StickySandboxesPanel } from './StickySandboxes';

const hours = (h: number) => h * 3600;

// stubServer answers the sticky sandbox routes with one sandbox, cache, on template, and its
// utilization, and the organization's template, gavel-beta-current.
function stubServer(canEdit: boolean, template = 'gavel-beta-current') {
  vi.stubGlobal('fetch', vi.fn(async (input: RequestInfo | URL) => {
    if (String(input) === '/api/sandbox-template') {
      return new Response(JSON.stringify({ name: 'gavel-beta-current', size: { cpuMillicores: 2000, memoryBytes: 4 * 2 ** 30 }, base: 'gavel-runner', egress: [] }));
    }
    if (String(input) === '/api/sticky-sandboxes') {
      return new Response(JSON.stringify({
        canEdit,
        sandboxes: [{ id: 's1', name: 'cache', status: 'ready', template, cpuMillicores: 2000, memoryBytes: 4 * 2 ** 30, running: true, busy: false, waiting: 0 }],
      }));
    }
    if (String(input) === '/api/sticky-sandboxes/utilization') {
      return new Response(JSON.stringify({
        sandboxes: [{
          sandbox: 's1', name: 'cache', windows: [
            { window: '1d', upSeconds: hours(24), busySeconds: hours(6), runs: 3 },
            { window: '7d', upSeconds: hours(100), busySeconds: hours(10), runs: 12 },
            { window: '30d', upSeconds: hours(100), busySeconds: 1800, runs: 1 },
          ],
        }],
      }));
    }
    throw new Error(`unexpected fetch ${String(input)}`);
  }));
}

afterEach(() => {
  vi.unstubAllGlobals();
});

// cells are the text of each cell of the sandboxes table's rows, header first.
function cells(table: HTMLElement) {
  return within(table).getAllByRole('row').map(row => Array.from(row.querySelectorAll('th, td'), cell => cell.textContent));
}

it('lists each sandbox in a table: its size, what it is doing, its share in use in each window and its disk', async () => {
  stubServer(false);
  render(<StickySandboxesPanel renderHeader={button => button} />, { wrapper: queryTestWrapper() });

  const table = await screen.findByRole('table', { name: 'Sticky sandboxes' });
  await within(table).findByText('25% · 10% · 0.5%');
  expect(cells(table)).toEqual([
    ['Sandbox', 'Status', 'In use, of the time it ran · day / 7 days / 30 days', 'Storage'],
    ['cache2 CPU · 4 GiB', 'Ready', '25% · 10% · 0.5%1 run in 30 days, ran 100h', 'Not measured yet'],
  ]);
});

it('shows the disk each sandbox holds and when it was measured, once it was', async () => {
  vi.useFakeTimers({ toFake: ['Date'] });
  vi.setSystemTime(new Date('2026-12-12T10:12:00Z'));
  vi.stubGlobal('fetch', vi.fn(async (input: RequestInfo | URL) => {
    if (String(input) === '/api/sticky-sandboxes') {
      return new Response(JSON.stringify({
        canEdit: false,
        sandboxes: [{ id: 's1', name: 'cache', status: 'ready', storageBytes: 1.5 * 2 ** 30, storageMeasuredAt: '2026-12-12T10:00:00Z', running: true, busy: false, waiting: 0 }],
      }));
    }
    return new Response(JSON.stringify({ sandboxes: [] }));
  }));
  render(<StickySandboxesPanel renderHeader={button => button} />, { wrapper: queryTestWrapper() });

  const row = within(await screen.findByRole('table', { name: 'Sticky sandboxes' })).getAllByRole('row')[1];
  expect(within(row).getByText('1.5 GiB')).toBeTruthy();
  expect(within(row).getByText('measured 12m ago')).toBeTruthy();
  vi.useRealTimers();
});

it('says what each sandbox is doing, and why when the status says', async () => {
  vi.stubGlobal('fetch', vi.fn(async (input: RequestInfo | URL) => {
    if (String(input) === '/api/sticky-sandboxes') {
      const sandbox = { cpuMillicores: 2000, memoryBytes: 4 * 2 ** 30, running: true, busy: false, waiting: 0 };
      return new Response(JSON.stringify({
        canEdit: false,
        sandboxes: [
          { ...sandbox, id: 's1', name: 'busy', status: 'ready', busy: true, waiting: 2 },
          { ...sandbox, id: 's2', name: 'idle', status: 'ready', running: false },
          { ...sandbox, id: 's3', name: 'new', status: 'creating', running: false },
          { ...sandbox, id: 's4', name: 'broken', status: 'failed', statusMessage: 'its environment could not be created' },
          { ...sandbox, id: 's5', name: 'going', status: 'deleting' },
          { ...sandbox, id: 's6', name: 'resting', status: 'suspended', running: false, statusMessage: 'suspended: no run used it for 15m0s; the next run that does resumes it' },
        ],
      }));
    }
    return new Response(JSON.stringify({ sandboxes: [] }));
  }));
  render(<StickySandboxesPanel renderHeader={button => button} />, { wrapper: queryTestWrapper() });

  const table = await screen.findByRole('table', { name: 'Sticky sandboxes' });
  await within(table).findByText('busy');
  expect(cells(table).slice(1).map(row => row[1])).toEqual([
    'Running a run, 2 waiting',
    'Not running',
    'Creating',
    'Failedits environment could not be created',
    'Being deleted',
    'Suspendedsuspended: no run used it for 15m0s; the next run that does resumes it',
  ]);
});

it('says a sandbox the utilization has nothing on has no runs yet', async () => {
  vi.stubGlobal('fetch', vi.fn(async (input: RequestInfo | URL) => {
    if (String(input) === '/api/sticky-sandboxes') {
      return new Response(JSON.stringify({ canEdit: true, sandboxes: [{ id: 's2', name: 'fresh', status: 'creating', running: false, busy: false, waiting: 0 }] }));
    }
    return new Response(JSON.stringify({ sandboxes: [] }));
  }));
  render(<StickySandboxesPanel renderHeader={button => button} />, { wrapper: queryTestWrapper() });

  const row = within(await screen.findByRole('table', { name: 'Sticky sandboxes' })).getAllByRole('row')[1];
  expect(within(row).getByText('fresh')).toBeTruthy();
  expect(within(row).getByText('size unknown')).toBeTruthy();
  expect(within(row).getByText('No runs yet')).toBeTruthy();
});

it('sums up a sandbox in a line for the run picker', () => {
  const sandbox = { id: 's1', name: 'cache', status: 'ready', cpuMillicores: 2000, memoryBytes: 4 * 2 ** 30, running: true, busy: false, waiting: 0 };
  expect(sandboxSummary(sandbox)).toBe('2 CPU · 4 GiB · storage not measured yet · running · ready');
  expect(sandboxSummary({ ...sandbox, storageBytes: 1.5 * 2 ** 30, busy: true, waiting: 1 })).toBe('2 CPU · 4 GiB · 1.5 GiB stored · running · in use, 1 waiting');
});

it('says when a sandbox runs an older template, and that it is rebuilt from the organization\'s', async () => {
  stubServer(false, 'gavel-beta-older');
  render(<StickySandboxesPanel renderHeader={button => button} />, { wrapper: queryTestWrapper() });

  expect(await screen.findByText(
    'Runs template gavel-beta-older, not the organization\'s gavel-beta-current: gavel rebuilds it from that once no run uses it, its caches starting empty.',
  )).toBeTruthy();
});

it('says nothing of the template of a sandbox on the organization\'s', async () => {
  stubServer(false);
  render(<StickySandboxesPanel renderHeader={button => button} />, { wrapper: queryTestWrapper() });

  await screen.findByText('25% · 10% · 0.5%');
  expect(screen.queryByText(/Runs template/)).toBeNull();
});

it('heads the page with what a sticky sandbox is, above the storage and the sandboxes', async () => {
  vi.stubGlobal('fetch', vi.fn(async (input: RequestInfo | URL) => {
    const url = new URL(String(input), 'http://gavel.test');
    switch (url.pathname) {
      case '/api/budgets': return new Response(JSON.stringify({ budgets: [], canEdit: false }));
      case '/api/sticky-sandboxes': return new Response(JSON.stringify({ canEdit: false, sandboxes: [] }));
      default: return new Response(JSON.stringify({ error: `no stub for ${url.pathname}` }), { status: 404 });
    }
  }));
  render(<StickySandboxesPage />, { wrapper: queryTestWrapper() });

  const header = (await screen.findByRole('heading', { level: 2, name: 'Sticky sandboxes' })).closest('header')!;
  expect(within(header).getByText(/Reuse Go, golangci-lint, npm and pnpm caches between test and lint runs/)).toBeTruthy();
  expect(await screen.findByRole('heading', { name: 'Storage' })).toBeTruthy();
  expect(await screen.findByText('Each run currently starts in a fresh environment.')).toBeTruthy();
  expect(screen.getByRole('heading', { level: 3, name: "This organization's sticky sandboxes" })).toBeTruthy();
  expect(screen.getAllByText(/caches between test and lint runs/)).toHaveLength(1);
});

// stubDeletable answers an admin's sticky sandboxes, cache, busy with waiting runs waiting, and
// records every request.
function stubDeletable(waiting: number) {
  const requests: string[] = [];
  vi.stubGlobal('fetch', vi.fn(async (input: RequestInfo | URL, init?: RequestInit) => {
    requests.push(`${init?.method ?? 'GET'} ${String(input)}`);
    if (init?.method === 'DELETE') return new Response(null, { status: 204 });
    if (String(input) === '/api/sticky-sandboxes') {
      return new Response(JSON.stringify({
        canEdit: true,
        sandboxes: [{ id: 's1', name: 'cache', status: 'ready', running: true, busy: waiting >= 0, waiting: Math.max(waiting, 0) }],
      }));
    }
    return new Response(JSON.stringify({ sandboxes: [] }));
  }));
  return requests;
}

it('asks before deleting a sandbox, saying what deleting it ends, and deletes it once confirmed', async () => {
  const requests = stubDeletable(2);
  render(<StickySandboxesPanel renderHeader={button => button} />, { wrapper: queryTestWrapper() });

  fireEvent.click(await screen.findByRole('button', { name: 'Delete sticky sandbox cache' }));
  const dialog = within(await screen.findByRole('dialog', { name: 'Delete sticky sandbox cache?' }));
  expect(dialog.getByText('Gavel deletes its environment, and the caches in it.')).toBeTruthy();
  expect(dialog.getByText('The run in it is stopped, and the 2 runs waiting for it fail.')).toBeTruthy();
  expect(requests.filter(r => r.startsWith('DELETE'))).toEqual([]);
  fireEvent.click(dialog.getByRole('button', { name: 'Delete sandbox' }));

  await waitFor(() => expect(requests).toContain('DELETE /api/sticky-sandboxes/s1'));
  await waitFor(() => expect(screen.queryByRole('dialog')).toBeNull());
});

it('says nothing of runs when deleting a sandbox no run uses, and deletes nothing when cancelled', async () => {
  const requests = stubDeletable(-1);
  render(<StickySandboxesPanel renderHeader={button => button} />, { wrapper: queryTestWrapper() });

  fireEvent.click(await screen.findByRole('button', { name: 'Delete sticky sandbox cache' }));
  const dialog = within(await screen.findByRole('dialog', { name: 'Delete sticky sandbox cache?' }));
  expect(dialog.queryByText(/The run in it/)).toBeNull();
  fireEvent.click(dialog.getByRole('button', { name: 'Cancel' }));

  expect(screen.queryByRole('dialog')).toBeNull();
  expect(requests.filter(r => r.startsWith('DELETE'))).toEqual([]);
});

it('shows in the dialog why the server refused to delete a sandbox', async () => {
  vi.stubGlobal('fetch', vi.fn(async (input: RequestInfo | URL, init?: RequestInit) => {
    if (init?.method === 'DELETE') return new Response(JSON.stringify({ error: 'its environment could not be deleted, which gavel retries' }), { status: 500 });
    if (String(input) === '/api/sticky-sandboxes') {
      return new Response(JSON.stringify({ canEdit: true, sandboxes: [{ id: 's1', name: 'cache', status: 'ready', running: true, busy: false, waiting: 0 }] }));
    }
    return new Response(JSON.stringify({ sandboxes: [] }));
  }));
  render(<StickySandboxesPanel renderHeader={button => button} />, { wrapper: queryTestWrapper() });

  fireEvent.click(await screen.findByRole('button', { name: 'Delete sticky sandbox cache' }));
  const dialog = within(await screen.findByRole('dialog', { name: 'Delete sticky sandbox cache?' }));
  fireEvent.click(dialog.getByRole('button', { name: 'Delete sandbox' }));

  expect((await dialog.findByRole('alert')).textContent).toMatch(/its environment could not be deleted, which gavel retries/);
});
