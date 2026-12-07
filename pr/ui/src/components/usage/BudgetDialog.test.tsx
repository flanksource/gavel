// Tests the budget dialog: what a budget caps and how, its amount, window and models, a preview of
// it against what the organization uses, what happens when it is reached, and editing one.
import { fireEvent, render, screen, waitFor, within } from '@testing-library/react';
import { afterEach, expect, it, vi } from 'vitest';
import { queryTestWrapper } from '../todos/queryTestWrapper';
import { BudgetDialog } from './BudgetDialog';
import type { BudgetStatus } from './format';

const gib = 2 ** 30;

const models = [
  { id: 'claude-opus-5', label: 'Claude Opus 5', provider: 'anthropic' },
  { id: 'claude-opus-5-5', label: 'Claude Opus 5.5', provider: 'anthropic' },
  { id: 'gpt-6.2-sol', label: 'GPT-6.2 Sol', provider: 'openai', aliases: ['sol'] },
  { id: 'acme/fine-tune', used: true },
];

// stubServer answers the models a budget can name, the organization's usage series (30 core-hours
// and $3 of claude-opus-5 in any window, 50 core-hours in any range from one time to another) and its
// running runs (6 GiB), and a budget PUT, recording every request.
function stubServer(refusal?: string) {
  const requests: { method: string; url: string; body?: unknown }[] = [];
  vi.stubGlobal('fetch', vi.fn(async (input: RequestInfo | URL, init?: RequestInit) => {
    const url = new URL(String(input), 'http://gavel.test');
    const method = init?.method ?? 'GET';
    const body = init?.body ? JSON.parse(String(init.body)) : undefined;
    requests.push({ method, url: url.pathname + url.search, body });
    if (method === 'PUT') {
      return refusal ? new Response(JSON.stringify({ error: refusal }), { status: 400 }) : new Response(JSON.stringify(body));
    }
    switch (url.pathname) {
      case '/api/models': {
        const pattern = url.searchParams.get('pattern');
        const matches = pattern === null ? null : models.filter(m => pattern.endsWith('*') ? m.id.startsWith(pattern.slice(0, -1)) : m.id === pattern).map(m => m.id);
        return new Response(JSON.stringify({ models, matches }));
      }
      case '/api/usage/series': return new Response(JSON.stringify({
        window: url.searchParams.get('window'),
        series: { from: '2026-12-01T00:00:00Z', to: '2026-12-05T00:00:00Z', step: 'day', buckets: [
          { start: '2026-12-01T00:00:00Z', coreSeconds: (url.searchParams.has('from') ? 50 : 30) * 3600, gibSeconds: 0, sandboxCoreSeconds: 0, sandboxGibSeconds: 0, models: [{ model: 'claude-opus-5', counted: 1000, costUSD: 3 }] },
        ] },
      }));
      case '/api/usage': return new Response(JSON.stringify({
        window: 'now/M',
        usage: {
          since: '2026-12-01T00:00:00Z',
          compute: { coreSeconds: 0, gibSeconds: 0, runs: 2, running: { runs: 2, cpuMillicores: 3000, memoryBytes: 6 * gib } },
          tokens: { input: 0, output: 0, reasoning: 0, cacheRead: 0, cacheWrite: 0, counted: 0 },
          costUSD: 0, calls: 0, otherCurrencyCalls: 0, storageBytes: 4 * gib,
        },
      }));
      default: return new Response(JSON.stringify({ error: `no stub for ${url.pathname}` }), { status: 404 });
    }
  }));
  return requests;
}

afterEach(() => {
  vi.unstubAllGlobals();
});

function dialog(name = 'Add a budget') {
  return within(screen.getByRole('dialog', { name }));
}

it('sets a total budget over a window, and closes', async () => {
  const requests = stubServer();
  const onClose = vi.fn();
  render(<BudgetDialog onClose={onClose} />, { wrapper: queryTestWrapper() });

  fireEvent.click(dialog().getByRole('button', { name: 'Tokens' }));
  fireEvent.change(dialog().getByLabelText('Amount (tokens)'), { target: { value: '2000000' } });
  fireEvent.change(dialog().getByLabelText('Budget window'), { target: { value: 'now/w' } });
  fireEvent.click(dialog().getByRole('button', { name: 'Save budget' }));

  await waitFor(() => expect(requests).toContainEqual({ method: 'PUT', url: '/api/budgets/tokens/cumulative', body: { amount: 2000000, window: 'now/w' } }));
  await waitFor(() => expect(onClose).toHaveBeenCalled());
});

it('counts the calls of the models a pattern matches, previewing them', async () => {
  const requests = stubServer();
  render(<BudgetDialog onClose={() => {}} />, { wrapper: queryTestWrapper() });
  expect(dialog().queryByLabelText('Models'), 'model calls spend no CPU').toBeNull();

  fireEvent.click(dialog().getByRole('button', { name: 'Model cost' }));
  expect(dialog().getByText('Counts every model\'s calls.')).toBeTruthy();
  const options = await waitFor(() => {
    const listed = Array.from(document.querySelectorAll('datalist#budget-models option')).map(option => (option as HTMLOptionElement).value);
    expect(listed.length).toBeGreaterThan(0);
    return listed;
  });
  expect(options).toEqual(['claude-opus-5', 'claude-opus-5-5', 'gpt-6.2-sol', 'acme/fine-tune']);

  fireEvent.change(dialog().getByLabelText('Models'), { target: { value: 'claude-opus-*' } });
  expect(await dialog().findByText('Counts the calls of claude-opus-5, claude-opus-5-5.')).toBeTruthy();
  await waitFor(() => expect(requests.map(r => r.url)).toContain('/api/usage/series?window=now%2FM&model=claude-opus-*'));
  fireEvent.change(dialog().getByLabelText('Models'), { target: { value: 'claude-opus-4' } });
  expect(await dialog().findByText('Matches no model known yet; it counts the calls of one that matches once one is made.')).toBeTruthy();

  fireEvent.change(dialog().getByLabelText('Models'), { target: { value: 'acme/fine-tune' } });
  fireEvent.change(dialog().getByLabelText('Amount (USD)'), { target: { value: '20' } });
  fireEvent.click(dialog().getByRole('button', { name: 'Save budget' }));
  await waitFor(() => expect(requests).toContainEqual({
    method: 'PUT', url: '/api/budgets/usd/cumulative?model=acme%2Ffine-tune', body: { amount: 20, window: 'now/M' },
  }));
});

it('caps CPU and memory over a window or at once, which takes no window', async () => {
  const requests = stubServer();
  render(<BudgetDialog onClose={() => {}} />, { wrapper: queryTestWrapper() });

  fireEvent.click(dialog().getByRole('button', { name: 'Model cost' }));
  expect(dialog().queryByRole('button', { name: /^At once/ }), 'model cost is spent, not held').toBeNull();
  fireEvent.click(dialog().getByRole('button', { name: 'Memory' }));
  fireEvent.click(dialog().getByRole('button', { name: /^At once/ }));
  expect(dialog().queryByLabelText('Budget window')).toBeNull();
  fireEvent.change(dialog().getByLabelText('Amount (GiB)'), { target: { value: '32' } });
  fireEvent.click(dialog().getByRole('button', { name: 'Save budget' }));

  await waitFor(() => expect(requests).toContainEqual({ method: 'PUT', url: '/api/budgets/memory/concurrent', body: { amount: 32 } }));
});

it('caps storage only at once, in GiB, refusing only new sticky sandboxes', async () => {
  const requests = stubServer();
  render(<BudgetDialog onClose={() => {}} />, { wrapper: queryTestWrapper() });

  fireEvent.click(dialog().getByRole('button', { name: 'Storage' }));
  expect(dialog().queryByRole('button', { name: /^At once/ }), 'storage is held, never spent over a window').toBeNull();
  expect(dialog().queryByLabelText('Budget window')).toBeNull();
  expect(dialog().getByText(/refuses new sticky sandboxes; the ones there go on serving runs/)).toBeTruthy();
  fireEvent.change(dialog().getByLabelText('Amount (GiB)'), { target: { value: '20' } });
  fireEvent.click(dialog().getByRole('button', { name: 'Save budget' }));

  await waitFor(() => expect(requests).toContainEqual({ method: 'PUT', url: '/api/budgets/storage/concurrent', body: { amount: 20 } }));
});

it('previews the budget against what the organization uses in its window, or holds now', async () => {
  stubServer();
  render(<BudgetDialog onClose={() => {}} />, { wrapper: queryTestWrapper() });

  fireEvent.change(dialog().getByLabelText('Amount (core-hours)'), { target: { value: '40' } });
  expect(await dialog().findByText('30 core-hours used this month: 75% of this budget.')).toBeTruthy();
  expect(dialog().getByText('Within it so far.')).toBeTruthy();
  fireEvent.change(dialog().getByLabelText('Amount (core-hours)'), { target: { value: '25' } });
  expect(dialog().getByText('Already used up: saving it refuses new runs and stops running ones now.')).toBeTruthy();

  fireEvent.click(dialog().getByRole('button', { name: 'Memory' }));
  fireEvent.click(dialog().getByRole('button', { name: /^At once/ }));
  fireEvent.change(dialog().getByLabelText('Amount (GiB)'), { target: { value: '8' } });
  expect(await dialog().findByText('6 GiB held by running runs now: 75% of this budget.')).toBeTruthy();
});

it('edits a budget: its amount and window, not what it caps', async () => {
  const requests = stubServer();
  const budget: BudgetStatus = { resource: 'cpu', kind: 'cumulative', amount: 40, window: 'now/M', used: 30 };
  render(<BudgetDialog budget={budget} onClose={() => {}} />, { wrapper: queryTestWrapper() });

  const edit = dialog('Edit the CPU this month budget');
  expect(edit.queryByRole('button', { name: 'Memory' }), 'another resource is another budget').toBeNull();
  expect((edit.getByLabelText('Amount (core-hours)') as HTMLInputElement).value).toBe('40');
  expect((edit.getByLabelText('Budget window') as HTMLSelectElement).value).toBe('now/M');
  fireEvent.change(edit.getByLabelText('Amount (core-hours)'), { target: { value: '60' } });
  fireEvent.click(edit.getByRole('button', { name: 'Save budget' }));

  await waitFor(() => expect(requests).toContainEqual({ method: 'PUT', url: '/api/budgets/cpu/cumulative', body: { amount: 60, window: 'now/M' } }));
});

it("says why a budget wasn't set, and stays open", async () => {
  stubServer('invalid budget: amount must be more than 0, got 0');
  const onClose = vi.fn();
  render(<BudgetDialog onClose={onClose} />, { wrapper: queryTestWrapper() });

  fireEvent.change(dialog().getByLabelText('Amount (core-hours)'), { target: { value: '0' } });
  fireEvent.click(dialog().getByRole('button', { name: 'Save budget' }));

  expect((await dialog().findByRole('alert')).textContent).toContain('amount must be more than 0, got 0');
  expect(onClose).not.toHaveBeenCalled();
});

// utc is a UTC time as the series API takes it.
function utc(ms: number): string {
  return new Date(ms).toISOString().replace('.000Z', 'Z');
}

it('sets the budget against the window before its own too', async () => {
  const requests = stubServer();
  render(<BudgetDialog onClose={() => {}} />, { wrapper: queryTestWrapper() });
  const previous = () => new URL(requests.filter(r => r.url.startsWith('/api/usage/series?from=')).at(-1)!.url, 'http://gavel.test').searchParams;
  const now = new Date();
  const [y, m, d] = [now.getUTCFullYear(), now.getUTCMonth(), now.getUTCDate()];

  fireEvent.change(dialog().getByLabelText('Amount (core-hours)'), { target: { value: '40' } });
  expect(await dialog().findByText('50 core-hours used last month: 125% of this budget.')).toBeTruthy();
  expect([previous().get('from'), previous().get('to')]).toEqual([utc(Date.UTC(y, m - 1, 1)), utc(Date.UTC(y, m, 1))]);

  fireEvent.change(dialog().getByLabelText('Budget window'), { target: { value: 'now/w' } });
  expect(await dialog().findByText('50 core-hours used last week: 125% of this budget.')).toBeTruthy();
  const monday = Date.UTC(y, m, d - ((now.getUTCDay() + 6) % 7));
  expect([previous().get('from'), previous().get('to')]).toEqual([utc(monday - 7 * 86400000), utc(monday)]);

  fireEvent.change(dialog().getByLabelText('Budget window'), { target: { value: 'now/d' } });
  expect(await dialog().findByText('50 core-hours used yesterday: 125% of this budget.')).toBeTruthy();
  expect([previous().get('from'), previous().get('to')]).toEqual([utc(Date.UTC(y, m, d - 1)), utc(Date.UTC(y, m, d))]);

  fireEvent.change(dialog().getByLabelText('Budget window'), { target: { value: 'now-30d' } });
  expect(await dialog().findByText('50 core-hours used in the 30 days before: 125% of this budget.')).toBeTruthy();
  const [from, to] = [Date.parse(previous().get('from')!), Date.parse(previous().get('to')!)];
  expect(to - from).toBe(30 * 86400000);
  expect(Math.abs(to - (now.getTime() - 30 * 86400000))).toBeLessThanOrEqual(3600000);

  fireEvent.click(dialog().getByRole('button', { name: /^At once/ }));
  fireEvent.change(dialog().getByLabelText('Amount (cores)'), { target: { value: '4' } });
  await dialog().findByText(/held by running runs now/);
  expect(dialog().queryByText(/used last|used yesterday|used in the 30 days before/)).toBeNull();
});
