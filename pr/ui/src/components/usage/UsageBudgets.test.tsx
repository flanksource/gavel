// Tests the usage and budgets page: its header, where an admin adds a budget, the resource cards
// picking what the chart draws, the budgets table below them, which an admin edits, and the detailed
// breakdown of the month behind a disclosure.
import { fireEvent, render, screen, waitFor, within } from '@testing-library/react';
import { afterEach, expect, it, vi } from 'vitest';
import { queryTestWrapper } from '../todos/queryTestWrapper';
import type { BudgetStatus } from './format';
import { UsageBudgets } from './UsageBudgets';

const gib = 2 ** 30;

const defaultBudgets: BudgetStatus[] = [
  { resource: 'cpu', kind: 'cumulative', amount: 40, window: 'now/M', used: 12.3 },
  { resource: 'storage', kind: 'concurrent', amount: 20, used: 3 },
];

// stubServer answers the page's reads under api, /api for a member or a platform org's prefix,
// with budgets as the organization's, which a PUT sets when canEdit, recording each request's
// method and URL.
function stubServer(api = '/api', budgets = defaultBudgets, canEdit = false) {
  const urls: string[] = [];
  const requests: { method: string; url: string; body?: unknown }[] = [];
  budgets = [...budgets];
  vi.stubGlobal('fetch', vi.fn(async (input: RequestInfo | URL, init?: RequestInit) => {
    const url = new URL(String(input), 'http://gavel.test');
    urls.push(url.pathname + url.search);
    const method = init?.method ?? 'GET';
    const body = init?.body ? JSON.parse(String(init.body)) : undefined;
    requests.push({ method, url: url.pathname + url.search, body });
    const path = url.pathname === '/api/me' ? url.pathname : url.pathname.startsWith(api) ? `/api${url.pathname.slice(api.length)}` : `unstubbed ${url.pathname}`;
    if (method === 'PUT' && canEdit && path.startsWith('/api/budgets/')) {
      const [, , , resource, kind] = path.split('/');
      const set = { resource, kind, amount: body.amount, window: body.window, used: 0 } as BudgetStatus;
      budgets = [...budgets.filter(b => b.resource !== resource || b.kind !== kind || b.model), set];
      return new Response(JSON.stringify(set));
    }
    switch (path) {
      case '/api/budgets': return new Response(JSON.stringify({ budgets, canEdit }));
      case '/api/me': return new Response(JSON.stringify({ org: { role: 'org:member' } }));
      case '/api/usage': return new Response(JSON.stringify({
        window: 'now/M',
        usage: {
          since: '2026-12-01T00:00:00Z',
          compute: { coreSeconds: 12.3 * 3600, gibSeconds: 3600, runs: 3, running: { runs: 0, cpuMillicores: 0, memoryBytes: 0 } },
          tokens: { input: 0, output: 0, reasoning: 0, cacheRead: 0, cacheWrite: 0, counted: 0 },
          costUSD: 0, calls: 0, otherCurrencyCalls: 0, storageBytes: 3 * gib,
        },
      }));
      case '/api/usage/series': return new Response(JSON.stringify({
        window: url.searchParams.get('window'),
        series: { from: '2026-12-01T00:00:00Z', to: '2026-12-02T00:00:00Z', step: 'day', buckets: [
          { start: '2026-12-01T00:00:00Z', coreSeconds: 12.3 * 3600, gibSeconds: 3600, sandboxCoreSeconds: 0, sandboxGibSeconds: 0, storageBytes: 3 * gib, models: [] },
        ] },
      }));
      default: return new Response(JSON.stringify({ error: `no stub for ${url.pathname}` }), { status: 404 });
    }
  }));
  return Object.assign(urls, { requests });
}

afterEach(() => {
  vi.unstubAllGlobals();
});

it('heads the page with what it shows, and offers a member no budget to add', async () => {
  stubServer();
  render(<UsageBudgets />, { wrapper: queryTestWrapper() });

  expect(await screen.findByRole('heading', { level: 2, name: 'Usage and budgets' })).toBeTruthy();
  expect(screen.getByText('What this organization\'s runs and model calls use, and the budgets that cap them.')).toBeTruthy();
  expect(await screen.findByRole('table', { name: 'Budgets' })).toBeTruthy();
  expect(screen.queryByRole('button', { name: 'Add budget' })).toBeNull();
});

it("lets an admin add a budget from the page's header, in a dialog that closes and lists it", async () => {
  const { requests } = stubServer('/api', [], true);
  render(<UsageBudgets />, { wrapper: queryTestWrapper() });

  const header = (await screen.findByRole('heading', { level: 2, name: 'Usage and budgets' })).closest('header')!;
  fireEvent.click(await within(header).findByRole('button', { name: 'Add budget' }));
  const dialog = within(screen.getByRole('dialog', { name: 'Add a budget' }));
  fireEvent.change(dialog.getByLabelText('Amount (core-hours)'), { target: { value: '40' } });
  fireEvent.click(dialog.getByRole('button', { name: 'Save budget' }));

  await waitFor(() => expect(requests).toContainEqual({ method: 'PUT', url: '/api/budgets/cpu/cumulative', body: { amount: 40, window: 'now/M' } }));
  expect(await screen.findByRole('row', { name: accessibleName => accessibleName.startsWith('CPU this month') })).toBeTruthy();
  await waitFor(() => expect(screen.queryByRole('dialog')).toBeNull());
});

it('lets an admin edit a budget from its row, in a dialog', async () => {
  const { requests } = stubServer('/api', defaultBudgets, true);
  render(<UsageBudgets />, { wrapper: queryTestWrapper() });

  fireEvent.click(await screen.findByRole('button', { name: 'Edit the CPU this month budget' }));
  const dialog = within(screen.getByRole('dialog', { name: 'Edit the CPU this month budget' }));
  fireEvent.change(dialog.getByLabelText('Amount (core-hours)'), { target: { value: '60' } });
  fireEvent.click(dialog.getByRole('button', { name: 'Save budget' }));

  await waitFor(() => expect(requests).toContainEqual({ method: 'PUT', url: '/api/budgets/cpu/cumulative', body: { amount: 60, window: 'now/M' } }));
  const row = await screen.findByRole('row', { name: accessibleName => accessibleName.startsWith('CPU this month') });
  await waitFor(() => expect(within(row).getAllByRole('cell')[1].textContent).toBe('0 of 60 core-hours'));
});

it('draws the resource whose card is picked, CPU first', async () => {
  stubServer();
  render(<UsageBudgets />, { wrapper: queryTestWrapper() });

  expect(await screen.findByRole('heading', { name: 'CPU this month' })).toBeTruthy();
  expect(within(await screen.findByRole('list', { name: 'Legend' })).getByText('Budget: 40 core-hours')).toBeTruthy();

  fireEvent.click(await screen.findByRole('button', { name: /^Storage/ }));
  expect(await screen.findByRole('heading', { name: 'Storage this month' })).toBeTruthy();
  expect(await screen.findByText('Held: 3 GiB')).toBeTruthy();
});

it('lists the budgets, and keeps the breakdown of the month behind a disclosure', async () => {
  stubServer();
  render(<UsageBudgets />, { wrapper: queryTestWrapper() });

  expect(await screen.findByRole('table', { name: 'Budgets' })).toBeTruthy();
  const breakdown = screen.getByText('Breakdown: runs, storage and tokens by kind').closest('details');
  expect(breakdown?.open).toBe(false);
});

it("shows a platform admin an organization's page from the platform's routes, which they only read", async () => {
  const api = '/api/platform/orgs/org-1';
  const urls = stubServer(api);
  render(<UsageBudgets api={api} />, { wrapper: queryTestWrapper() });

  expect(await screen.findByRole('heading', { name: 'CPU this month' })).toBeTruthy();
  expect(await screen.findByRole('table', { name: 'Budgets' })).toBeTruthy();
  expect(urls.filter(u => !u.startsWith('/api/me')).every(u => u.startsWith(api)), urls.join(', ')).toBe(true);
  expect(screen.queryByRole('button', { name: 'Add budget' })).toBeNull();
});

it("charts a per-model budget picked in the table: its models' use and its line, until a card is picked", async () => {
  const opus: BudgetStatus = { resource: 'tokens', kind: 'cumulative', amount: 1000, window: 'now/M', model: 'claude-opus-*', used: 250 };
  const urls = stubServer('/api', [...defaultBudgets, opus]);
  render(<UsageBudgets />, { wrapper: queryTestWrapper() });
  expect(await screen.findByRole('heading', { name: 'CPU this month' })).toBeTruthy();
  expect(screen.queryByRole('button', { name: 'Chart the CPU this month budget' })).toBeNull();

  const chart = await screen.findByRole('button', { name: 'Chart the Tokens for claude-opus-* this month budget' });
  expect(chart.getAttribute('aria-pressed')).toBe('false');
  fireEvent.click(chart);
  expect(await screen.findByRole('heading', { name: 'Tokens for claude-opus-* this month' })).toBeTruthy();
  const series = new URL(urls.filter(u => u.startsWith('/api/usage/series')).at(-1)!, 'http://gavel.test');
  expect(series.searchParams.get('model')).toBe('claude-opus-*');
  expect(series.searchParams.get('window')).toBe('now/M');
  expect(within(await screen.findByRole('list', { name: 'Legend' })).getByText('Budget: 1,000 tokens')).toBeTruthy();
  expect(chart.getAttribute('aria-pressed')).toBe('true');

  fireEvent.click(screen.getByRole('button', { name: /^CPU/ }));
  expect(await screen.findByRole('heading', { name: 'CPU this month' })).toBeTruthy();
  expect(screen.getByRole('button', { name: 'Chart the Tokens for claude-opus-* this month budget' }).getAttribute('aria-pressed')).toBe('false');
});
