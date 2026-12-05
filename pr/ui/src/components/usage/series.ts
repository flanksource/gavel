// Turns an organization's usage buckets (GET /api/usage/series) into the usage chart's points:
// cumulative resources add up from the window's start, storage is what was held in each bucket.

export type Resource = 'cpu' | 'memory' | 'tokens' | 'usd' | 'storage';

export interface UsageBucket {
  start: string;
  coreSeconds: number;
  gibSeconds: number;
  sandboxCoreSeconds: number;
  sandboxGibSeconds: number;
  // storageBytes is the most disk the sticky sandboxes held in the bucket; absent when unmeasured.
  storageBytes?: number;
  models: { model: string; counted: number; costUSD: number }[];
}

export interface UsageSeries {
  from: string;
  to: string;
  step: 'hour' | 'day';
  buckets: UsageBucket[];
}

export interface UsageSeriesResponse {
  window?: string;
  series: UsageSeries;
}

// ChartPoint is a resource's value at a time, in milliseconds since the epoch; null is a gap.
export interface ChartPoint {
  at: number;
  value: number | null;
}

const gib = 2 ** 30;

// amount is what bucket adds to a cumulative resource, in the unit its budget counts.
function amount(bucket: UsageBucket, resource: Exclude<Resource, 'storage'>): number {
  switch (resource) {
    case 'cpu': return bucket.coreSeconds / 3600;
    case 'memory': return bucket.gibSeconds / 3600;
    case 'tokens': return bucket.models.reduce((sum, m) => sum + m.counted, 0);
    case 'usd': return bucket.models.reduce((sum, m) => sum + m.costUSD, 0);
  }
}

// chartPoints are resource's points over series: for a cumulative resource, 0 at the window's
// start and the running total at each bucket's end; for storage, what each bucket held, in GiB.
export function chartPoints(series: UsageSeries, resource: Resource): ChartPoint[] {
  if (resource === 'storage') {
    return series.buckets.map(b => ({ at: Date.parse(b.start), value: b.storageBytes === undefined ? null : b.storageBytes / gib }));
  }
  const ends = [...series.buckets.slice(1).map(b => b.start), series.to];
  let total = 0;
  return [
    { at: Date.parse(series.from), value: 0 },
    ...series.buckets.map((b, i) => {
      total += amount(b, resource);
      return { at: Date.parse(ends[i]), value: total };
    }),
  ];
}

// windowEnd is where a calendar budget window (now/M, now/w, now/d) resets, in UTC as budget
// windows are and with weeks from Monday; undefined for a rolling window, which never resets.
export function windowEnd(window: string, now: Date): Date | undefined {
  const y = now.getUTCFullYear(), m = now.getUTCMonth(), d = now.getUTCDate();
  switch (window.trim()) {
    case 'now/M': return new Date(Date.UTC(y, m + 1, 1));
    case 'now/w': return new Date(Date.UTC(y, m, d + 7 - ((now.getUTCDay() + 6) % 7)));
    case 'now/d': return new Date(Date.UTC(y, m, d + 1));
    default: return undefined;
  }
}

// pace is what used, spent from `from` until now, comes to at end at the same rate.
export function pace(used: number, from: number, now: number, end: number): number {
  return now > from ? used * (end - from) / (now - from) : used;
}
