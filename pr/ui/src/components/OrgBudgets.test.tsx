// Tests the organization's budgets table: each budget with how much of it is used, in its unit, when
// it resets and how near its limit it is, and an admin setting and removing budgets, which members only see.
import { fireEvent, render, screen, waitFor, within } from '@testing-library/react';
import { afterEach, expect, it, vi } from 'vitest';
import { queryTestWrapper } from './todos/queryTestWrapper';
import { OrgBudgets, type BudgetStatus } from './OrgBudgets';
import { windowEnd } from './usage/series';
import { utcDate } from './usage/UsageChart';

const monthlyCPU: BudgetStatus = { resource: 'cpu', kind: 'cumulative', amount: 40, window: 'now/M', used: 12.25, since: '2026-11-01T00:00:00Z' };
const memoryAtOnce: BudgetStatus = { resource: 'memory', kind: 'concurrent', amount: 16, used: 16 };
const monthlyUSD: BudgetStatus = { resource: 'usd', kind: 'cumulative', amount: 50, window: 'now-30d', used: 4.5, since: '2026-10-20T00:00:00Z' };

const models = [
  { id: 'claude-opus-5', label: 'Claude Opus 5', provider: 'anthropic' },
  { id: 'claude-opus-5-5', label: 'Claude Opus 5.5', provider: 'anthropic' },
  { id: 'gpt-6.2-sol', label: 'GPT-6.2 Sol', provider: 'openai', aliases: ['sol'] },
  { id: 'acme/fine-tune', used: true },
];

// stubServer answers /api/budgets from budgets, a PUT replacing the budget of the same resource,
// kind and model, and /api/models from models matched as a budget matches them, recording every
// request.
function stubServer(budgets: BudgetStatus[], canEdit: boolean, refusal?: string) {
  const requests: { method: string; url: string; body?: unknown }[] = [];
  vi.stubGlobal('fetch', vi.fn(async (input: RequestInfo | URL, init?: RequestInit) => {
    const url = String(input);
    const method = init?.method ?? 'GET';
    const body = init?.body ? JSON.parse(String(init.body)) : undefined;
    requests.push({ method, url, body });
    if (url.startsWith('/api/models')) {
      const pattern = new URL(url, 'http://gavel').searchParams.get('pattern');
      const matches = pattern === null ? null : models.filter(model => pattern.endsWith('*') ? model.id.startsWith(pattern.slice(0, -1)) : model.id === pattern).map(model => model.id);
      return new Response(JSON.stringify({ models, matches }));
    }
    // The dialog's preview reads usage, which these tests don't cover.
    if (url.startsWith('/api/usage')) return new Response(JSON.stringify({ error: 'no usage in this test' }), { status: 404 });
    if (method === 'PUT' && refusal) return new Response(JSON.stringify({ error: refusal }), { status: 400 });
    if (method === 'PUT') {
      const [, , , resource, kind] = url.split('?')[0].split('/');
      const model = new URL(url, 'http://gavel').searchParams.get('model') ?? undefined;
      const set = { resource, kind, amount: body.amount, window: body.window, model, used: 0 } as BudgetStatus;
      const same = budgets.findIndex(b => b.resource === resource && b.kind === kind && b.model === model);
      budgets.splice(same === -1 ? budgets.length : same, same === -1 ? 0 : 1, set);
      return new Response(JSON.stringify(set));
    }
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
  expect(screen.queryByRole('button', { name: 'Add budget' })).toBeNull();
  expect(screen.queryByRole('button', { name: /^Edit the/ })).toBeNull();
  expect(screen.getByText(/A used-up budget refuses new runs and stops the ones running/)).toBeTruthy();
  expect(screen.getByText(/token and model cost budgets hold back agent runs only/)).toBeTruthy();
  expect(screen.getByText(/waits its turn for room/)).toBeTruthy();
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

it('lets an admin remove a budget', async () => {
  const requests = stubServer([monthlyCPU], true);
  render(<OrgBudgets />, { wrapper: queryTestWrapper() });

  fireEvent.click(await screen.findByRole('button', { name: 'Remove the CPU this month budget' }));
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
  await waitFor(() => expect(requests).toContainEqual({ method: 'DELETE', url: '/api/budgets/tokens/cumulative?model=openai%2Fgpt-5', body: undefined }));
});


it('lets an admin add a budget in a dialog, which closes and lists it', async () => {
  const requests = stubServer([], true);
  render(<OrgBudgets />, { wrapper: queryTestWrapper() });

  fireEvent.click(await screen.findByRole('button', { name: 'Add budget' }));
  const dialog = within(screen.getByRole('dialog', { name: 'Add a budget' }));
  fireEvent.change(dialog.getByLabelText('Amount (core-hours)'), { target: { value: '40' } });
  fireEvent.click(dialog.getByRole('button', { name: 'Save budget' }));

  await waitFor(() => expect(requests).toContainEqual({ method: 'PUT', url: '/api/budgets/cpu/cumulative', body: { amount: 40, window: 'now/M' } }));
  expect((await budgetRow('CPU this month')).used).toBe('0 of 40 core-hours');
  await waitFor(() => expect(screen.queryByRole('dialog')).toBeNull());
});

it('lets an admin edit a budget in a dialog', async () => {
  const requests = stubServer([monthlyCPU], true);
  render(<OrgBudgets />, { wrapper: queryTestWrapper() });

  fireEvent.click(await screen.findByRole('button', { name: 'Edit the CPU this month budget' }));
  const dialog = within(screen.getByRole('dialog', { name: 'Edit the CPU this month budget' }));
  fireEvent.change(dialog.getByLabelText('Amount (core-hours)'), { target: { value: '60' } });
  fireEvent.click(dialog.getByRole('button', { name: 'Save budget' }));

  await waitFor(() => expect(requests).toContainEqual({ method: 'PUT', url: '/api/budgets/cpu/cumulative', body: { amount: 60, window: 'now/M' } }));
  expect((await budgetRow('CPU this month')).used).toBe('0 of 60 core-hours');
});
