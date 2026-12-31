import type { TodoRunUsage } from '../../types';

/** A test run's usage: nothing spent, but for what the test names. */
export function runUsage(overrides: Partial<TodoRunUsage> = {}): TodoRunUsage {
  return {
    durationMs: 0, waitedMs: 0, costUsd: 0, inputTokens: 0, outputTokens: 0, reasoningTokens: 0, cacheReadTokens: 0, cacheWriteTokens: 0,
    totalTokens: 0, contextTokens: 0, contextWindow: 0, ...overrides,
  };
}
