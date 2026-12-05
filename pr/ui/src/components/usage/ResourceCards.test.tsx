// Tests the resource cards: each resource's use against the budget that caps it, or this month's use
// when none does, how near its limit it is, and picking the one the chart draws.
import { fireEvent, render, screen, within } from '@testing-library/react';
import { expect, it, vi } from 'vitest';
import type { Usage } from '../UsagePanel';
import type { BudgetStatus } from './format';
import { mainBudget, ResourceCards } from './ResourceCards';

const gib = 2 ** 30;

const usage: Usage = {
  since: '2026-12-01T00:00:00Z',
  compute: { coreSeconds: 9 * 3600, gibSeconds: 18 * 3600, runs: 12, running: { runs: 0, cpuMillicores: 0, memoryBytes: 0 } },
  tokens: { input: 1500, output: 500, reasoning: 0, cacheRead: 9000, cacheWrite: 0, counted: 2000 },
  costUSD: 4.5,
  calls: 4,
  otherCurrencyCalls: 0,
  storageBytes: 3.5 * gib,
};

const budgets: BudgetStatus[] = [
  { resource: 'cpu', kind: 'concurrent', amount: 8, used: 2 },
  { resource: 'cpu', kind: 'cumulative', amount: 40, window: 'now/M', used: 12.3 },
  { resource: 'storage', kind: 'concurrent', amount: 10, used: 3.5 },
  { resource: 'usd', kind: 'cumulative', amount: 5, window: 'now/M', used: 4.9, model: 'claude-opus-*' },
  { resource: 'usd', kind: 'cumulative', amount: 50, window: 'now-30d', used: 45 },
];

it("follows a resource's budget over a window before one at once, and never a model's own", () => {
  expect(mainBudget(budgets, 'cpu')?.kind).toBe('cumulative');
  expect(mainBudget(budgets, 'usd')?.amount).toBe(50);
  expect(mainBudget(budgets, 'storage')?.kind).toBe('concurrent');
  expect(mainBudget(budgets, 'tokens')).toBeUndefined();
});

it("shows each resource's use against its budget, or this month's use when it has none", () => {
  render(<ResourceCards budgets={budgets} usage={usage} selected="cpu" onPick={() => {}} />);
  const card = (name: string) => within(screen.getByRole('button', { name: new RegExp(`^${name}`) })).getAllByText(/./).map(e => e.textContent);
  expect(card('CPU')).toEqual(['CPU', '12.3 core-hours', 'of 40 core-hours this month', 'Within budget']);
  expect(card('Memory')).toEqual(['Memory', '18 GiB-hours', 'this month', 'No budget']);
  expect(card('Storage')).toEqual(['Storage', '3.5 GiB', 'of 10 GiB at once', 'Within budget']);
  expect(card('Tokens')).toEqual(['Tokens', '2,000 tokens', 'this month', 'No budget']);
  expect(card('Model cost')).toEqual(['Model cost', '$45.00', 'of $50.00 in the last 30 days', 'Near its limit']);
});

it('says a used-up budget is used up', () => {
  render(<ResourceCards budgets={[{ resource: 'memory', kind: 'cumulative', amount: 10, window: 'now/M', used: 12 }]} usage={usage} selected="cpu" onPick={() => {}} />);
  expect(within(screen.getByRole('button', { name: /^Memory/ })).getByText('Used up')).toBeTruthy();
});

it('picks the resource the chart draws', () => {
  const onPick = vi.fn();
  render(<ResourceCards budgets={budgets} usage={usage} selected="cpu" onPick={onPick} />);
  expect(screen.getByRole('button', { name: /^CPU/ }).getAttribute('aria-pressed')).toBe('true');
  expect(screen.getByRole('button', { name: /^Storage/ }).getAttribute('aria-pressed')).toBe('false');
  fireEvent.click(screen.getByRole('button', { name: /^Storage/ }));
  expect(onPick).toHaveBeenCalledWith('storage');
});
