// Tests the organization's budgets table: each budget with how much of it is used, in its unit, when
// it resets and how near its limit it is, and an admin opening budgets to edit and removing them,
// which members only see.
import { fireEvent, render, screen, waitFor, within } from '@testing-library/react';
import { afterEach, expect, it, vi } from 'vitest';
import { queryTestWrapper } from './todos/queryTestWrapper';
import { OrgBudgets, type BudgetStatus } from './OrgBudgets';
import { windowEnd } from './usage/series';
import { utcDate } from './usage/UsageChart';

const monthlyCPU: BudgetStatus = { resource: 'cpu', kind: 'cumulative', amount: 40, window: 'now/M', used: 12.25, since: '2026-11-01T00:00:00Z' };
const memoryAtOnce: BudgetStatus = { resource: 'memory', kind: 'concurrent', amount: 16, used: 16 };
const monthlyUSD: BudgetStatus = { resource: 'usd', kind: 'cumulative', amount: 50, window: 'now-30d', used: 4.5, since: '2026-10-20T00:00:00Z' };

// stubServer answers /api/budgets from budgets, a DELETE removing the first, recording every request.
function stubServer(budgets: BudgetStatus[], canEdit: boolean) {
  const requests: { method: string; url: string; body?: unknown }[] = [];
  vi.stubGlobal('fetch', vi.fn(async (input: RequestInfo | URL, init?: RequestInit) => {
    const url = String(input);
    const method = init?.method ?? 'GET';
    const body = init?.body ? JSON.parse(String(init.body)) : undefined;
    requests.push({ method, url, body });
    if (method === 'DELETE') {
      budgets.splice(0, 1);
      return new Response(JSON.stringify({}));
    }
    return new Response(JSON.stringify({ budgets, canEdit }));
  }));
  return requests;
}

afterEach(() => {
  vi.unstubAllGlobals();
});

// budgetRow is the budgets table's row for the budget named name: its scope, use, when it resets
// and how near its limit it is.
async function budgetRow(name: string) {
  const row = await screen.findByRole('row', { name: accessibleName => accessibleName.startsWith(name) });
  const [budget, used, , resets, status] = within(row).getAllByRole('cell').map(cell => cell.textContent);
  return { budget, used, resets, status };
}

it('shows each budget\'s use in its unit, and the ones used up', async () => {
  stubServer([monthlyCPU, memoryAtOnce, monthlyUSD], false);
  render(<OrgBudgets />, { wrapper: queryTestWrapper() });

  expect(await budgetRow('CPU this month')).toEqual({ budget: 'CPU this monthEvery run', used: '12.3 of 40 core-hours',
    resets: utcDate(windowEnd('now/M', new Date())!.getTime()), status: 'Within budget' });
  expect(await budgetRow('Memory at once')).toEqual({ budget: 'Memory at onceEvery run', used: '16 of 16 GiB', resets: 'Held, not spent', status: 'Used up' });
  expect(await budgetRow('Model cost in the last 30 days')).toEqual({ budget: 'Model cost in the last 30 daysEvery model', used: '$4.50 of $50.00',
    resets: 'Rolling', status: 'Within budget' });
  expect(screen.getByText(/Only an organization admin can change budgets/)).toBeTruthy();
  expect(screen.queryByRole('button', { name: /^Edit the/ })).toBeNull();
  expect(screen.getByText(/A used-up budget refuses new runs and stops the ones running/)).toBeTruthy();
  expect(screen.getByText(/token and model cost budgets hold back agent runs only/)).toBeTruthy();
  expect(screen.getByText(/waits its turn for room/)).toBeTruthy();
});

it("shows each budget's status as a pill tinted its color", async () => {
  stubServer([monthlyCPU, memoryAtOnce], false);
  render(<OrgBudgets />, { wrapper: queryTestWrapper() });

  const fine = await screen.findByText('Within budget');
  expect(fine.closest('[data-markdown-tone="success"]')).toBeTruthy();
  expect(screen.getByText('Used up').closest('[data-markdown-tone="danger"]')).toBeTruthy();
});

it('says when there are no budgets', async () => {
  stubServer([], false);
  render(<OrgBudgets />, { wrapper: queryTestWrapper() });

  expect(await screen.findByText('No budgets: this organization\'s runs and model calls are not capped.')).toBeTruthy();
});




it('explains that a storage budget refuses only new sticky sandboxes', async () => {
  stubServer([{ resource: 'storage', kind: 'concurrent', amount: 10, used: 3.5 }], true);
  render(<OrgBudgets />, { wrapper: queryTestWrapper() });

  expect(await budgetRow('Storage at once')).toEqual({ budget: 'Storage at onceSticky sandboxes', used: '3.5 of 10 GiB', resets: 'Held, not spent', status: 'Within budget' });
  expect(screen.getByText(/A storage budget, the disk the sticky sandboxes hold, refuses only new sticky sandboxes/)).toBeTruthy();
});

it('lets an admin remove a budget, once they confirm', async () => {
  const requests = stubServer([monthlyCPU], true);
  render(<OrgBudgets />, { wrapper: queryTestWrapper() });

  fireEvent.click(await screen.findByRole('button', { name: 'Remove the CPU this month budget' }));
  expect(screen.getByRole('dialog', { name: 'Remove the CPU this month budget?' })).toBeTruthy();
  expect(requests.filter(request => request.method === 'DELETE')).toEqual([]);

  fireEvent.click(screen.getByRole('button', { name: 'Remove budget' }));
  await waitFor(() => expect(requests).toContainEqual({ method: 'DELETE', url: '/api/budgets/cpu/cumulative', body: undefined }));
  expect(await screen.findByText('No budgets: this organization\'s runs and model calls are not capped.')).toBeTruthy();
});

it('names the models a budget counts, and removes that budget alone', async () => {
  const opus: BudgetStatus = { resource: 'tokens', kind: 'cumulative', amount: 1000, window: 'now/M', model: 'openai/gpt-5', used: 250, since: '2026-11-01T00:00:00Z' };
  const requests = stubServer([opus], true);
  render(<OrgBudgets />, { wrapper: queryTestWrapper() });

  expect((await budgetRow('Tokens for openai/gpt-5 this month')).budget).toBe('Tokens for openai/gpt-5 this monthModels matching openai/gpt-5');
  expect((await budgetRow('Tokens for openai/gpt-5 this month')).used).toBe('250 of 1,000 tokens');
  fireEvent.click(screen.getByRole('button', { name: 'Remove the Tokens for openai/gpt-5 this month budget' }));
  fireEvent.click(screen.getByRole('button', { name: 'Remove budget' }));
  await waitFor(() => expect(requests).toContainEqual({ method: 'DELETE', url: '/api/budgets/tokens/cumulative?model=openai%2Fgpt-5', body: undefined }));
});

it('opens a budget to an admin to edit from its row', async () => {
  stubServer([monthlyCPU], true);
  const onEdit = vi.fn();
  render(<OrgBudgets onEdit={onEdit} />, { wrapper: queryTestWrapper() });

  fireEvent.click(await screen.findByRole('button', { name: 'Edit the CPU this month budget' }));
  expect(onEdit).toHaveBeenCalledWith(monthlyCPU);
});
