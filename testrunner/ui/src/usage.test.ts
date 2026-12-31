import { describe, expect, it } from 'vitest';
import type { AIUsage, JobUsage } from './types';
import { aiFacts, resourceFacts, sumAI, sumUsage } from './usage';

const texts = (facts: { text: string }[]) => facts.map(fact => fact.text);
const GIB = 1024 ** 3;

describe('resourceFacts', () => {
  it.each<[string, JobUsage | undefined, string[]]>([
    ['a running job', { cpuPercent: 340.4, cpuSeconds: 754, memoryBytes: 2.1 * GIB, memoryPeakBytes: 3.4 * GIB }, ['340% CPU', '2.1 GiB']],
    ['a job that has ended', { cpuSeconds: 754, memoryPeakBytes: 3.4 * GIB }, ['12m 34s CPU', '3.4 GiB peak']],
    ['a job whose CPU use nobody measured yet', { cpuSeconds: 0, memoryBytes: 200 * 1024 ** 2 }, ['200 MiB']],
    ['a job without measurements', { cpuSeconds: 0 }, []],
    ['a builder that does not tell', undefined, []],
  ])('says what %s uses, and no zeros', (_, usage, want) => {
    expect(texts(resourceFacts(usage))).toEqual(want);
  });

  it('keeps the peak and the CPU time of a running job for the tooltip', () => {
    const [cpu, memory] = resourceFacts({ cpuPercent: 340, cpuSeconds: 754, memoryBytes: GIB, memoryPeakBytes: 3.4 * GIB });
    expect(cpu.title).toBe('100% is one core, 12m 34s CPU time in all');
    expect(memory.title).toBe('Memory, 3.4 GiB at most');
  });
});

describe('aiFacts', () => {
  const sonnet: AIUsage = { model: 'claude-sonnet-5', inputTokens: 100_000, outputTokens: 9_600, cacheReadTokens: 10_000, costUsd: 0.4213 };

  it('says the tokens, the cost and the models, with each model in the tooltip', () => {
    const facts = aiFacts([sonnet]);
    expect(texts(facts)).toEqual(['120k tokens', '$0.42', 'claude-sonnet-5']);
    expect(facts[0].title).toBe('claude-sonnet-5: 100,000 input, 9,600 output, 10,000 cache read tokens, $0.42');
  });

  it('says no cost in all when that of one model is unknown', () => {
    expect(texts(aiFacts([sonnet, { model: 'local', inputTokens: 500, outputTokens: 0 }]))).toEqual(['120k tokens', 'claude-sonnet-5, local']);
  });

  it.each([[undefined], [[]], [[{ model: 'a', inputTokens: 0, outputTokens: 0 }]]])('says nothing without use', ai => {
    expect(aiFacts(ai)).toEqual([]);
  });
});

describe('sums', () => {
  it('adds up jobs, but not their peaks, which were at different times', () => {
    expect(sumUsage([{ cpuPercent: 100, cpuSeconds: 5, memoryBytes: 10, memoryPeakBytes: 20 }, undefined, { cpuPercent: 50, cpuSeconds: 1, memoryBytes: 5, memoryPeakBytes: 9 }]))
      .toEqual({ cpuPercent: 150, cpuSeconds: 6, memoryBytes: 15 });
    expect(sumUsage([undefined])).toBeUndefined();
  });

  it('adds up models, whose cost is unknown once a part of it is', () => {
    expect(sumAI([
      [{ model: 'a', inputTokens: 1, outputTokens: 2, costUsd: 1 }, { model: 'b', inputTokens: 1, outputTokens: 0, costUsd: 1 }],
      undefined,
      [{ model: 'a', inputTokens: 3, outputTokens: 4, cacheReadTokens: 5, costUsd: 2 }, { model: 'b', inputTokens: 1, outputTokens: 0 }],
    ])).toEqual([
      { model: 'a', inputTokens: 4, outputTokens: 6, cacheReadTokens: 5, cacheWriteTokens: 0, costUsd: 3 },
      { model: 'b', inputTokens: 2, outputTokens: 0, cacheReadTokens: 0, cacheWriteTokens: 0 },
    ]);
  });
});
