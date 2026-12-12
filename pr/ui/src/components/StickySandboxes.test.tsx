// Tests the organization's sticky sandboxes page and panel: the page's header, each sandbox with its
// size, the disk it holds and what it is doing, and how much it ran and was used over the last day,
// week and month.
import { render, screen, within } from '@testing-library/react';
import { afterEach, expect, it, vi } from 'vitest';
import { queryTestWrapper } from './todos/queryTestWrapper';
import { StickySandboxesPage, StickySandboxesPanel } from './StickySandboxes';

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

it('shows each sandbox with how much it ran and was used in each window', async () => {
  stubServer(false);
  render(<StickySandboxesPanel />, { wrapper: queryTestWrapper() });

  expect(await screen.findByText('· 2 CPU · 4 GiB · storage not measured yet · running · ready', { exact: false })).toBeTruthy();
  const table = await screen.findByRole('table', { name: 'Utilization of sticky sandbox cache' });
  const rows = within(table).getAllByRole('row').map(row => Array.from(row.querySelectorAll('th, td'), cell => cell.textContent));
  expect(rows).toEqual([
    ['', 'Last day', 'Last 7 days', 'Last 30 days'],
    ['Running', '24h', '100h', '100h'],
    ['In use', '6h (25%)', '10h (10%)', '30m (0.5%)'],
    ['Runs', '3', '12', '1'],
  ]);
});

it('shows the disk each sandbox holds, once measured', async () => {
  vi.stubGlobal('fetch', vi.fn(async (input: RequestInfo | URL) => {
    if (String(input) === '/api/sticky-sandboxes') {
      return new Response(JSON.stringify({
        canEdit: false,
        sandboxes: [
          { id: 's1', name: 'cache', status: 'ready', cpuMillicores: 2000, memoryBytes: 4 * 2 ** 30, storageBytes: 1.5 * 2 ** 30, running: true, busy: false, waiting: 0 },
          { id: 's2', name: 'fresh', status: 'ready', cpuMillicores: 2000, memoryBytes: 4 * 2 ** 30, running: true, busy: false, waiting: 0 },
        ],
      }));
    }
    return new Response(JSON.stringify({ sandboxes: [] }));
  }));
  render(<StickySandboxesPanel />, { wrapper: queryTestWrapper() });

  expect(await screen.findByText('· 2 CPU · 4 GiB · 1.5 GiB stored · running · ready', { exact: false })).toBeTruthy();
  expect(screen.getByText('· 2 CPU · 4 GiB · storage not measured yet · running · ready', { exact: false })).toBeTruthy();
});

it('shows no table for a sandbox the utilization has nothing on', async () => {
  vi.stubGlobal('fetch', vi.fn(async (input: RequestInfo | URL) => {
    if (String(input) === '/api/sticky-sandboxes') {
      return new Response(JSON.stringify({ canEdit: true, sandboxes: [{ id: 's2', name: 'fresh', status: 'creating', running: false, busy: false, waiting: 0 }] }));
    }
    return new Response(JSON.stringify({ sandboxes: [] }));
  }));
  render(<StickySandboxesPanel />, { wrapper: queryTestWrapper() });

  expect(await screen.findByText('fresh')).toBeTruthy();
  expect(screen.queryByRole('table')).toBeNull();
});

it('says when a sandbox runs an older template, and that it is rebuilt from the organization\'s', async () => {
  stubServer(false, 'gavel-beta-older');
  render(<StickySandboxesPanel />, { wrapper: queryTestWrapper() });

  expect(await screen.findByText(
    'Runs template gavel-beta-older, not the organization\'s gavel-beta-current: gavel rebuilds it from that once no run uses it, its caches starting empty.',
  )).toBeTruthy();
});

it('says nothing of the template of a sandbox on the organization\'s', async () => {
  stubServer(false);
  render(<StickySandboxesPanel />, { wrapper: queryTestWrapper() });

  await screen.findByRole('table', { name: 'Utilization of sticky sandbox cache' });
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
  expect(within(header).getByText(/stays running between test and lint runs, so they keep the Go, golangci-lint, npm and pnpm caches/)).toBeTruthy();
  expect(await screen.findByRole('heading', { name: 'Storage' })).toBeTruthy();
  expect(await screen.findByText('No sticky sandboxes: each run gets an environment of its own.')).toBeTruthy();
  expect(screen.getAllByText(/stays running between test and lint runs/)).toHaveLength(1);
});
