// Tests the usage and budgets page: the resource cards pick what the chart draws, the budgets table
// sits below them, and the detailed breakdown of the month waits behind a disclosure.
import { fireEvent, render, screen, within } from '@testing-library/react';
import { afterEach, expect, it, vi } from 'vitest';
import { queryTestWrapper } from '../todos/queryTestWrapper';
import type { BudgetStatus } from './format';
import { UsageBudgets } from './UsageBudgets';

const gib = 2 ** 30;

const budgets: BudgetStatus[] = [
  { resource: 'cpu', kind: 'cumulative', amount: 40, window: 'now/M', used: 12.3 },
  { resource: 'storage', kind: 'concurrent', amount: 20, used: 3 },
];

function stubServer() {
  const urls: string[] = [];
  vi.stubGlobal('fetch', vi.fn(async (input: RequestInfo | URL) => {
    const url = new URL(String(input), 'http://gavel.test');
    urls.push(url.pathname + url.search);
    switch (url.pathname) {
      case '/api/budgets': return new Response(JSON.stringify({ budgets, canEdit: false }));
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
  return urls;
}

afterEach(() => {
  vi.unstubAllGlobals();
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
