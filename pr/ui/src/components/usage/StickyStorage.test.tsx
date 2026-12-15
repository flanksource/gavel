// Tests the sticky sandboxes' storage section: the disk they hold now against the storage budget, what
// they held over time against it, and where an admin adds or edits that budget.
import { fireEvent, render, screen, within } from '@testing-library/react';
import { afterEach, expect, it, vi } from 'vitest';
import { queryTestWrapper } from '../todos/queryTestWrapper';
import type { BudgetStatus } from './format';
import { StickyStorage } from './StickyStorage';

const gib = 2 ** 30;

function stubServer(budgets: BudgetStatus[], canEdit = false) {
  vi.stubGlobal('fetch', vi.fn(async (input: RequestInfo | URL) => {
    const url = new URL(String(input), 'http://gavel.test');
    switch (url.pathname) {
      case '/api/budgets': return new Response(JSON.stringify({ budgets, canEdit }));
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

  expect(await screen.findByText('3.5 GiB')).toBeTruthy();
  expect(screen.getByText('held now, of a 4 GiB budget')).toBeTruthy();
  expect(screen.getByText('Near its limit')).toBeTruthy();
  expect(screen.getByRole('progressbar', { name: 'Storage held of its budget' }).getAttribute('aria-valuenow')).toBe('88');
  expect(await screen.findByRole('heading', { name: 'Storage this month' })).toBeTruthy();
  expect(within(await screen.findByRole('list', { name: 'Legend' })).getByText('Budget: 4 GiB')).toBeTruthy();
});

it('says when no budget caps the storage', async () => {
  stubServer([]);
  render(<StickyStorage />, { wrapper: queryTestWrapper() });

  expect(await screen.findByText('3.5 GiB')).toBeTruthy();
  expect(screen.getByText('held now')).toBeTruthy();
  expect(screen.getByText('No storage budget: new sticky sandboxes are not refused for their disk.')).toBeTruthy();
  expect(screen.queryByRole('progressbar')).toBeNull();
});

it('says what the storage counts and what a used-up budget refuses', async () => {
  stubServer([]);
  render(<StickyStorage />, { wrapper: queryTestWrapper() });

  expect(await screen.findByText('What each sandbox wrote to disk since its environment was created, measured while no run uses it. Once the budget is used up, new sticky sandboxes are refused; the ones there go on serving runs.')).toBeTruthy();
});

it('offers a member no storage budget to add or edit', async () => {
  stubServer([{ resource: 'storage', kind: 'concurrent', amount: 4, used: 3.5 }]);
  render(<StickyStorage />, { wrapper: queryTestWrapper() });

  await screen.findByText('held now, of a 4 GiB budget');
  expect(screen.queryByRole('button', { name: /storage budget/ })).toBeNull();
});

it('lets an admin add a storage budget, in the budget dialog opened on storage', async () => {
  stubServer([], true);
  render(<StickyStorage />, { wrapper: queryTestWrapper() });

  fireEvent.click(await screen.findByRole('button', { name: 'Add storage budget' }));
  const dialog = within(await screen.findByRole('dialog', { name: 'Add a budget' }));
  expect(dialog.getByRole('button', { name: 'Storage' }).getAttribute('aria-pressed')).toBe('true');
  expect(dialog.getByLabelText('Amount (GiB)')).toBeTruthy();
  fireEvent.click(dialog.getByRole('button', { name: 'Cancel' }));
  expect(screen.queryByRole('dialog')).toBeNull();
});

it('lets an admin edit the storage budget, in the budget dialog', async () => {
  stubServer([{ resource: 'storage', kind: 'concurrent', amount: 4, used: 3.5 }], true);
  render(<StickyStorage />, { wrapper: queryTestWrapper() });

  fireEvent.click(await screen.findByRole('button', { name: 'Edit storage budget' }));
  const dialog = within(await screen.findByRole('dialog', { name: /^Edit the / }));
  expect((dialog.getByLabelText('Amount (GiB)') as HTMLInputElement).value).toBe('4');
});
