import { describe, expect, it, vi } from 'vitest';
import { aggregateGavelShards, failedTestsLabel, testDuration, timeAgo } from './utils';
import type { GavelResultsSummary } from './types';

function makeShard(overrides: Partial<GavelResultsSummary> = {}): GavelResultsSummary {
  return {
    artifactId: 1,
    artifactUrl: '',
    testsPassed: 0,
    testsFailed: 0,
    testsSkipped: 0,
    testsTotal: 0,
    lintViolations: 0,
    lintLinters: 0,
    hasBench: false,
    ...overrides,
  };
}

describe('aggregateGavelShards testsTimedOut', () => {
  it('sums timed-out counts across shards, treating an absent count as zero', () => {
    const agg = aggregateGavelShards([
      makeShard({ testsFailed: 3, testsTimedOut: 1 }),
      makeShard({ testsFailed: 2 }),
      makeShard({ testsFailed: 4, testsTimedOut: 2 }),
    ]);

    expect(agg).toMatchObject({ testsFailed: 9, testsTimedOut: 3 });
  });

  it('keeps timed-out a subset of failed in the aggregate', () => {
    const agg = aggregateGavelShards([
      makeShard({ testsFailed: 1, testsTimedOut: 1 }),
      makeShard({ testsFailed: 1, testsTimedOut: 1 }),
    ])!;

    expect(agg.testsTimedOut).toBeLessThanOrEqual(agg.testsFailed);
  });
});

describe('testDuration', () => {
  const MS = 1_000_000;
  it.each([
    [0, '0ms'],
    [500_000, '<1ms'],
    [42 * MS, '42ms'],
    [999.6 * MS, '1.0s'],
    [59_960 * MS, '1m 00s'],
    [1_250 * MS, '1.3s'],
    [59_900 * MS, '59.9s'],
    [62_000 * MS, '1m 02s'],
    [3_725_000 * MS, '1h 02m'],
  ])('formats %d ns as %s', (ns, want) => {
    expect(testDuration(ns)).toBe(want);
  });
});

describe('failedTestsLabel', () => {
  it.each([
    ['no timeouts', { testsFailed: 3 }, '3 failed'],
    ['zero timeouts', { testsFailed: 3, testsTimedOut: 0 }, '3 failed'],
    ['some timeouts', { testsFailed: 3, testsTimedOut: 1 }, '3 failed (1 timed out)'],
    ['all timed out', { testsFailed: 2, testsTimedOut: 2 }, '2 failed (2 timed out)'],
  ])('renders %s', (_name, counts, expected) => {
    expect(failedTestsLabel(counts)).toBe(expected);
  });
});

describe('timeAgo', () => {
  const now = Date.parse('2026-11-18T12:00:00Z');
  const at = (secondsAgo: number) => new Date(now - secondsAgo * 1000).toISOString();
  it.each([
    [2, 'just now'],
    [42, '42s ago'],
    [5 * 60, '5m ago'],
    [3 * 3600, '3h ago'],
    [2 * 86400, '2d ago'],
  ])('formats %ss before now as %s', (secondsAgo, expected) => {
    vi.useFakeTimers({ now });
    expect(timeAgo(at(secondsAgo))).toBe(expected);
    vi.useRealTimers();
  });

  it('names an unparseable timestamp instead of printing NaN', () => {
    expect(timeAgo('not a date')).toBe('unknown');
  });
});
