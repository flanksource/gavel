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
  const row = await screen.findByRole('row', { name: new RegExp(`^${name.replace(/[*/]/g, '\\$&')}`) });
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
  expect(screen.queryByRole('button', { name: 'Set budget' })).toBeNull();
  expect(screen.getByText(/A used-up budget refuses new runs and stops the ones running/)).toBeTruthy();
  expect(screen.getByText(/token and model cost budgets hold back agent runs only/)).toBeTruthy();
  expect(screen.getByText(/waits its turn for room/)).toBeTruthy();
});

it('says when there are no budgets', async () => {
  stubServer([], false);
  render(<OrgBudgets />, { wrapper: queryTestWrapper() });

  expect(await screen.findByText('No budgets: this organization\'s runs and model calls are not capped.')).toBeTruthy();
});

it('lets an admin set a cumulative budget with its window', async () => {
  const requests = stubServer([], true);
  render(<OrgBudgets />, { wrapper: queryTestWrapper() });
  await screen.findByRole('button', { name: 'Set budget' });

  fireEvent.change(screen.getByLabelText('Resource'), { target: { value: 'tokens' } });
  fireEvent.change(screen.getByLabelText('Amount (tokens)'), { target: { value: '2000000' } });
  fireEvent.change(screen.getByLabelText('Budget window'), { target: { value: 'now/w' } });
  fireEvent.click(screen.getByRole('button', { name: 'Set budget' }));

  await waitFor(() => expect(requests).toContainEqual({ method: 'PUT', url: '/api/budgets/tokens/cumulative', body: { amount: 2000000, window: 'now/w' } }));
});

it('lets an admin set a token or model cost budget for the models a pattern matches, previewing them', async () => {
  const requests = stubServer([], true);
  render(<OrgBudgets />, { wrapper: queryTestWrapper() });
  await screen.findByRole('button', { name: 'Set budget' });
  expect(screen.queryByLabelText('Models'), 'model calls spend no CPU').toBeNull();

  fireEvent.change(screen.getByLabelText('Resource'), { target: { value: 'usd' } });
  expect(screen.getByText('Counts every model\'s calls.')).toBeTruthy();
  const options = await waitFor(() => {
    const listed = Array.from(document.querySelectorAll('datalist#budget-models option')).map(option => (option as HTMLOptionElement).value);
    expect(listed.length).toBeGreaterThan(0);
    return listed;
  });
  expect(options).toEqual(['claude-opus-5', 'claude-opus-5-5', 'gpt-6.2-sol', 'acme/fine-tune']);

  fireEvent.change(screen.getByLabelText('Models'), { target: { value: 'claude-opus-*' } });
  expect(await screen.findByText('Counts the calls of claude-opus-5, claude-opus-5-5.')).toBeTruthy();
  fireEvent.change(screen.getByLabelText('Models'), { target: { value: 'claude-opus-4' } });
  expect(await screen.findByText('Matches no model known yet; it counts the calls of one that matches once one is made.')).toBeTruthy();

  fireEvent.change(screen.getByLabelText('Models'), { target: { value: 'acme/fine-tune' } });
  fireEvent.change(screen.getByLabelText('Amount (USD)'), { target: { value: '20' } });
  fireEvent.click(screen.getByRole('button', { name: 'Set budget' }));
  await waitFor(() => expect(requests).toContainEqual({
    method: 'PUT', url: '/api/budgets/usd/cumulative?model=acme%2Ffine-tune', body: { amount: 20, window: 'now/M' },
  }));
});

it('offers concurrent budgets only for CPU and memory, which take no window', async () => {
  const requests = stubServer([], true);
  render(<OrgBudgets />, { wrapper: queryTestWrapper() });
  await screen.findByRole('button', { name: 'Set budget' });

  fireEvent.change(screen.getByLabelText('Resource'), { target: { value: 'usd' } });
  expect(screen.queryByLabelText('Kind'), 'model cost is spent, not held').toBeNull();
  fireEvent.change(screen.getByLabelText('Resource'), { target: { value: 'memory' } });
  fireEvent.change(screen.getByLabelText('Kind'), { target: { value: 'concurrent' } });
  expect(screen.queryByLabelText('Budget window')).toBeNull();
  fireEvent.change(screen.getByLabelText('Amount (GiB)'), { target: { value: '32' } });
  fireEvent.click(screen.getByRole('button', { name: 'Set budget' }));

  await waitFor(() => expect(requests).toContainEqual({ method: 'PUT', url: '/api/budgets/memory/concurrent', body: { amount: 32 } }));
});

it('offers a storage budget only at once, in GiB, which refuses new sticky sandboxes', async () => {
  const requests = stubServer([{ resource: 'storage', kind: 'concurrent', amount: 10, used: 3.5 }], true);
  render(<OrgBudgets />, { wrapper: queryTestWrapper() });

  expect(await budgetRow('Storage at once')).toEqual({ budget: 'Storage at onceSticky sandboxes', used: '3.5 of 10 GiB', resets: 'Held, not spent', status: 'Within budget' });
  expect(screen.getByText(/A storage budget, the disk the sticky sandboxes hold, refuses only new sticky sandboxes/)).toBeTruthy();
  fireEvent.change(screen.getByLabelText('Resource'), { target: { value: 'storage' } });
  expect(screen.queryByLabelText('Kind'), 'storage is held, never spent over a window').toBeNull();
  expect(screen.queryByLabelText('Budget window')).toBeNull();
  fireEvent.change(screen.getByLabelText('Amount (GiB)'), { target: { value: '20' } });
  fireEvent.click(screen.getByRole('button', { name: 'Set budget' }));

  await waitFor(() => expect(requests).toContainEqual({ method: 'PUT', url: '/api/budgets/storage/concurrent', body: { amount: 20 } }));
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

it('says why a budget wasn\'t set', async () => {
  stubServer([], true, 'invalid budget: amount must be more than 0, got 0');
  render(<OrgBudgets />, { wrapper: queryTestWrapper() });
  await screen.findByRole('button', { name: 'Set budget' });

  fireEvent.change(screen.getByLabelText('Amount (core-hours)'), { target: { value: '0' } });
  fireEvent.click(screen.getByRole('button', { name: 'Set budget' }));

  expect((await screen.findByRole('alert')).textContent).toContain('amount must be more than 0, got 0');
});
