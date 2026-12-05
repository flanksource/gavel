// Tests turning an organization's usage buckets into the chart's points: cumulative resources add
// up bucket by bucket, storage is held, and a calendar window's pace runs to where it resets.
import { describe, expect, it } from 'vitest';
import { chartPoints, pace, windowEnd, type UsageSeries } from './series';

const gib = 2 ** 30;

function bucket(start: string, fields: Partial<UsageSeries['buckets'][number]> = {}): UsageSeries['buckets'][number] {
  return { start, coreSeconds: 0, gibSeconds: 0, sandboxCoreSeconds: 0, sandboxGibSeconds: 0, models: [], ...fields };
}

const series: UsageSeries = {
  from: '2026-12-01T00:00:00Z',
  to: '2026-12-03T12:00:00Z',
  step: 'day',
  buckets: [
    bucket('2026-12-01T00:00:00Z', { coreSeconds: 7200, gibSeconds: 3600, storageBytes: 2 * gib, models: [{ model: 'claude-sonnet', counted: 100, costUSD: 0.5 }, { model: 'gpt-5', counted: 20, costUSD: 0.25 }] }),
    bucket('2026-12-02T00:00:00Z', { coreSeconds: 3600, models: [] }),
    bucket('2026-12-03T00:00:00Z', { coreSeconds: 1800, gibSeconds: 7200, storageBytes: 3 * gib, models: [{ model: 'claude-sonnet', counted: 30, costUSD: 1 }] }),
  ],
};

describe('chartPoints', () => {
  it('adds CPU up from the window start, in core-hours, a point at each bucket end', () => {
    expect(chartPoints(series, 'cpu')).toEqual([
      { at: Date.parse('2026-12-01T00:00:00Z'), value: 0 },
      { at: Date.parse('2026-12-02T00:00:00Z'), value: 2 },
      { at: Date.parse('2026-12-03T00:00:00Z'), value: 3 },
      { at: Date.parse('2026-12-03T12:00:00Z'), value: 3.5 },
    ]);
  });

  it('adds memory up in GiB-hours, and tokens and cost over every model', () => {
    expect(chartPoints(series, 'memory').map(p => p.value)).toEqual([0, 1, 1, 3]);
    expect(chartPoints(series, 'tokens').map(p => p.value)).toEqual([0, 120, 120, 150]);
    expect(chartPoints(series, 'usd').map(p => p.value)).toEqual([0, 0.75, 0.75, 1.75]);
  });

  it('draws storage as what was held in each bucket, in GiB, none where nothing was measured', () => {
    expect(chartPoints(series, 'storage')).toEqual([
      { at: Date.parse('2026-12-01T00:00:00Z'), value: 2 },
      { at: Date.parse('2026-12-02T00:00:00Z'), value: null },
      { at: Date.parse('2026-12-03T00:00:00Z'), value: 3 },
    ]);
  });
});

describe('windowEnd', () => {
  const now = new Date('2026-12-05T10:30:00Z');

  it('is where a calendar window resets, in UTC as budget windows are', () => {
    expect(windowEnd('now/M', now)?.toISOString()).toBe('2027-01-01T00:00:00.000Z');
    expect(windowEnd('now/w', now)?.toISOString()).toBe('2026-12-07T00:00:00.000Z');
    expect(windowEnd('now/d', now)?.toISOString()).toBe('2026-12-06T00:00:00.000Z');
  });

  it('is none for a rolling window, which never resets', () => {
    expect(windowEnd('now-30d', now)).toBeUndefined();
  });
});

describe('pace', () => {
  it('is what the use so far comes to at the window end, at the rate it has gone', () => {
    const from = Date.parse('2026-12-01T00:00:00Z');
    expect(pace(10, from, Date.parse('2026-12-03T00:00:00Z'), Date.parse('2026-12-11T00:00:00Z'))).toBe(50);
  });
});
