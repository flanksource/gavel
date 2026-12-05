// Tests the sticky sandboxes' storage section: the disk they hold now against the storage budget, and
// what they held over time against it.
import { render, screen, within } from '@testing-library/react';
import { afterEach, expect, it, vi } from 'vitest';
import { queryTestWrapper } from '../todos/queryTestWrapper';
import type { BudgetStatus } from './format';
import { StickyStorage } from './StickyStorage';

const gib = 2 ** 30;

function stubServer(budgets: BudgetStatus[]) {
  vi.stubGlobal('fetch', vi.fn(async (input: RequestInfo | URL) => {
    const url = new URL(String(input), 'http://gavel.test');
    switch (url.pathname) {
      case '/api/budgets': return new Response(JSON.stringify({ budgets, canEdit: true }));
      case '/api/usage': return new Response(JSON.stringify({
        window: 'now/M',
        usage: {
          since: '2026-12-01T00:00:00Z',
          compute: { coreSeconds: 0, gibSeconds: 0, runs: 0, running: { runs: 0, cpuMillicores: 0, memoryBytes: 0 } },
          tokens: { input: 0, output: 0, reasoning: 0, cacheRead: 0, cacheWrite: 0, counted: 0 },
          costUSD: 0, calls: 0, otherCurrencyCalls: 0, storageBytes: 3.5 * gib,
        },
      }));
      case '/api/usage/series': return new Response(JSON.stringify({
        window: url.searchParams.get('window'),
        series: { from: '2026-12-01T00:00:00Z', to: '2026-12-02T00:00:00Z', step: 'day', buckets: [
          { start: '2026-12-01T00:00:00Z', coreSeconds: 0, gibSeconds: 0, sandboxCoreSeconds: 0, sandboxGibSeconds: 0, storageBytes: 3 * gib, models: [] },
        ] },
      }));
      default: return new Response(JSON.stringify({ error: `no stub for ${url.pathname}` }), { status: 404 });
    }
  }));
}

afterEach(() => {
  vi.unstubAllGlobals();
});

it('shows the disk the sticky sandboxes hold now against the storage budget, and over time', async () => {
  stubServer([{ resource: 'storage', kind: 'concurrent', amount: 4, used: 3.5 }]);
  render(<StickyStorage />, { wrapper: queryTestWrapper() });

  expect(await screen.findByText('Held now: 3.5 of 4 GiB')).toBeTruthy();
  expect(screen.getByText('Near its limit')).toBeTruthy();
  expect(await screen.findByRole('heading', { name: 'Storage this month' })).toBeTruthy();
  expect(within(await screen.findByRole('list', { name: 'Legend' })).getByText('Budget: 4 GiB')).toBeTruthy();
});

it('says when no budget caps the storage', async () => {
  stubServer([]);
  render(<StickyStorage />, { wrapper: queryTestWrapper() });

  expect(await screen.findByText('Held now: 3.5 GiB')).toBeTruthy();
  expect(screen.getByText('No storage budget: new sticky sandboxes are not refused for their disk.')).toBeTruthy();
});
