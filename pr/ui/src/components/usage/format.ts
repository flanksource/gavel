// How the usage and budgets page names resources and budgets and writes their amounts: CPU and
// memory in core- and GiB-hours over a window or cores and GiB at once, storage in GiB.
import type { Resource } from './series';

export type Kind = 'cumulative' | 'concurrent';

// BudgetStatus is a budget and how much of it is used: since its window started for a cumulative
// budget, held by running runs now for a concurrent one.
export interface BudgetStatus {
  resource: Resource;
  kind: Kind;
  // model, on a token or model cost budget, is the pattern of the models whose calls it counts;
  // absent counts every model.
  model?: string;
  amount: number;
  window?: string;
  used: number;
  since?: string;
}

export const resourceNames: Record<Resource, string> = { cpu: 'CPU', memory: 'Memory', tokens: 'Tokens', usd: 'Model cost', storage: 'Storage' };

// budgetWindows are the windows a cumulative budget can count over.
export const budgetWindows = [
  { value: 'now/M', label: 'This month', period: 'this month' },
  { value: 'now-30d', label: 'Last 30 days', period: 'in the last 30 days' },
  { value: 'now/w', label: 'This week', period: 'this week' },
  { value: 'now/d', label: 'Today', period: 'today' },
];

export const count = new Intl.NumberFormat('en-US');
export const usd = new Intl.NumberFormat('en-US', { style: 'currency', currency: 'USD' });

// Keep small amounts of usage distinguishable from zero.
export function figure(n: number): string {
  if (n > 0 && n < 1) return String(Number(n.toPrecision(2)));
  return String(Number(n.toFixed(1)));
}

export function unit(resource: Resource, kind: Kind): string {
  if (resource === 'cpu') return kind === 'concurrent' ? 'cores' : 'core-hours';
  if (resource === 'memory') return kind === 'concurrent' ? 'GiB' : 'GiB-hours';
  if (resource === 'storage') return 'GiB';
  return resource === 'tokens' ? 'tokens' : 'USD';
}

// formatAmount writes value of resource in its unit: dollars as currency, tokens whole.
export function formatAmount(resource: Resource, kind: Kind, value: number): string {
  if (resource === 'usd') return usd.format(value);
  if (resource === 'tokens') return `${count.format(Math.round(value))} tokens`;
  return `${figure(value)} ${unit(resource, kind)}`;
}

// sameBudget reports whether a and b are the same budget: a budget is its resource, kind and models.
export function sameBudget(a: BudgetStatus, b?: BudgetStatus): boolean {
  return b !== undefined && a.resource === b.resource && a.kind === b.kind && (a.model ?? '') === (b.model ?? '');
}

export function budgetName(budget: BudgetStatus): string {
  const period = budget.kind === 'concurrent'
    ? 'at once'
    : budgetWindows.find(w => w.value === budget.window)?.period ?? `since ${budget.window}`;
  return `${resourceNames[budget.resource]}${budget.model ? ` for ${budget.model}` : ''} ${period}`;
}

export function amounts(budget: BudgetStatus): string {
  if (budget.resource === 'usd') return `${usd.format(budget.used)} of ${usd.format(budget.amount)}`;
  if (budget.resource === 'tokens') return `${count.format(budget.used)} of ${count.format(budget.amount)} tokens`;
  return `${figure(budget.used)} of ${figure(budget.amount)} ${unit(budget.resource, budget.kind)}`;
}

export function errorText(error: unknown): string {
  return error instanceof Error ? error.message : String(error);
}
