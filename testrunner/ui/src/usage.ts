// What a job or a run used, as gavel and a builder tell it. What nobody told is
// absent, and never shown as 0.
import { formatBytes, formatShort } from '@flanksource/clicky-ui/utils';
import type { AIUsage, JobUsage } from './types';

// clicky-ui has these two in its chat package, which a run's page loads only when it needs it.
const compactTokens = (count: number): string => formatShort(count).replace('K', 'k');
const formatCost = (usd: number): string => `$${usd.toFixed(usd < 0.01 ? 4 : 2)}`;

export interface UseFact {
  text: string;
  /** What the text leaves out, for a tooltip. */
  title: string;
}

export function formatMemory(bytes: number): string {
  return formatBytes(bytes).replace(/ ([KMGT])B$/, ' $1iB');
}

export function formatCpuTime(seconds: number): string {
  if (seconds < 60) return `${seconds.toFixed(1)}s`;
  const whole = Math.round(seconds);
  const hours = Math.floor(whole / 3600);
  const minutes = Math.floor((whole % 3600) / 60);
  return hours ? `${hours}h ${minutes}m` : `${minutes}m ${whole % 60}s`;
}

const tokensOf = (used: AIUsage): number =>
  used.inputTokens + used.outputTokens + (used.cacheReadTokens ?? 0) + (used.cacheWriteTokens ?? 0);

function modelDetail(used: AIUsage): string {
  const counts = [
    [used.inputTokens, 'input'], [used.outputTokens, 'output'],
    [used.cacheReadTokens, 'cache read'], [used.cacheWriteTokens, 'cache write'],
  ] as const;
  const tokens = counts.flatMap(([count, kind]) => (count ? [`${count.toLocaleString('en-US')} ${kind}`] : [])).join(', ');
  return `${used.model}: ${[tokens && `${tokens} tokens`, used.costUsd && formatCost(used.costUsd)].filter(Boolean).join(', ')}`;
}

/** The CPU and memory of a job: now while it runs, and in all once it has ended. */
export function resourceFacts(usage: JobUsage | undefined): UseFact[] {
  if (!usage) return [];
  const facts: UseFact[] = [];
  const total = usage.cpuSeconds ? `${formatCpuTime(usage.cpuSeconds)} CPU time in all` : '';
  if (usage.cpuPercent) facts.push({ text: `${Math.round(usage.cpuPercent)}% CPU`, title: ['100% is one core', total].filter(Boolean).join(', ') });
  else if (total) facts.push({ text: `${formatCpuTime(usage.cpuSeconds)} CPU`, title: total });
  const peak = usage.memoryPeakBytes ? `${formatMemory(usage.memoryPeakBytes)} at most` : '';
  if (usage.memoryBytes) facts.push({ text: formatMemory(usage.memoryBytes), title: ['Memory', peak].filter(Boolean).join(', ') });
  else if (peak) facts.push({ text: `${formatMemory(usage.memoryPeakBytes!)} peak`, title: 'The most memory it used' });
  return facts;
}

/** Tokens, their cost if the cost of every model is known, and the models. */
export function aiFacts(ai: AIUsage[] | undefined): UseFact[] {
  const used = (ai ?? []).filter(one => tokensOf(one) > 0 || one.costUsd);
  if (!used.length) return [];
  const title = used.map(modelDetail).join('\n');
  const facts: UseFact[] = [];
  const tokens = used.reduce((sum, one) => sum + tokensOf(one), 0);
  if (tokens) facts.push({ text: `${compactTokens(tokens)} tokens`, title });
  if (used.every(one => one.costUsd)) facts.push({ text: formatCost(used.reduce((sum, one) => sum + one.costUsd!, 0)), title });
  facts.push({ text: used.map(one => one.model).join(', '), title });
  return facts;
}

/** What several jobs use together. */
export function sumUsage(usages: (JobUsage | undefined)[]): JobUsage | undefined {
  const known = usages.filter((usage): usage is JobUsage => !!usage);
  if (!known.length) return undefined;
  const sum = (field: keyof JobUsage) => known.reduce((total, usage) => total + (usage[field] ?? 0), 0);
  // Peaks at different times do not add up to one.
  return { cpuSeconds: sum('cpuSeconds'), cpuPercent: sum('cpuPercent'), memoryBytes: sum('memoryBytes'), ...(known.length === 1 ? { memoryPeakBytes: sum('memoryPeakBytes') } : {}) };
}

/** What several jobs' calls to models used together, by model. The cost of a model is unknown once a part of it is. */
export function sumAI(lists: (AIUsage[] | undefined)[]): AIUsage[] {
  const byModel = new Map<string, AIUsage>();
  for (const one of lists.flatMap(list => list ?? [])) {
    const sum = byModel.get(one.model);
    byModel.set(one.model, !sum ? one : {
      model: one.model,
      inputTokens: sum.inputTokens + one.inputTokens,
      outputTokens: sum.outputTokens + one.outputTokens,
      cacheReadTokens: (sum.cacheReadTokens ?? 0) + (one.cacheReadTokens ?? 0),
      cacheWriteTokens: (sum.cacheWriteTokens ?? 0) + (one.cacheWriteTokens ?? 0),
      ...(sum.costUsd && one.costUsd ? { costUsd: sum.costUsd + one.costUsd } : {}),
    });
  }
  return [...byModel.values()];
}
