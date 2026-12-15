// Usage over the selected window, with a forecast for windows that reset on the calendar.
import { useState } from 'react';
import { useQuery } from '@tanstack/react-query';
import { Select } from '@flanksource/clicky-ui/components';
import { fetchJSON, queryKeys } from '../../query';
import { useBudgetColors } from './BudgetBadge';
import { budgetWindows, errorText, figure, formatAmount, resourceNames, type BudgetStatus } from './format';
import { chartPoints, pace, windowEnd, type Resource, type UsageSeriesResponse } from './series';
import { UsageChart, utcDate } from './UsageChart';

interface WindowOption {
  value: string;
  label: string;
  period: string;
}

const rolling: WindowOption[] = [
  { value: 'now-7d', label: 'Last 7 days', period: 'in the last 7 days' },
  { value: 'now-30d', label: 'Last 30 days', period: 'in the last 30 days' },
  { value: 'now-90d', label: 'Last 90 days', period: 'in the last 90 days' },
];

// windowOptions are the windows the chart draws: the budget's own first, else this month.
function windowOptions(budget?: BudgetStatus): WindowOption[] {
  const value = budget?.kind === 'cumulative' && budget.window ? budget.window : 'now/M';
  const first = budgetWindows.find(w => w.value === value) ?? rolling.find(w => w.value === value)
    ?? { value, label: `Since ${value}`, period: `since ${value}` };
  return [first, ...rolling.filter(w => w.value !== first.value)];
}

const shortDate = new Intl.DateTimeFormat('en-US', { month: 'short', day: 'numeric', timeZone: 'UTC' });
const shortTime = new Intl.DateTimeFormat('en-US', { hour: 'numeric', minute: '2-digit', timeZone: 'UTC', timeZoneName: 'short' });

// nextDay is the UTC midnight after day (YYYY-MM-DD), so a range's last day counts whole.
function nextDay(day: string): string {
  const date = new Date(`${day}T00:00:00Z`);
  date.setUTCDate(date.getUTCDate() + 1);
  return date.toISOString().replace('.000Z', 'Z');
}

interface Props {
  // url is where the organization's usage series is read: /api/usage/series, or a platform org's.
  url: string;
  resource: Resource;
  // budget is the budget the resource's card follows, if one caps it, or the per-model budget charted.
  budget?: BudgetStatus;
  // model is the pattern of the models whose calls the chart counts; every model's without it.
  model?: string;
}

export function UsageChartSection({ url, resource, budget, model }: Props) {
  const colors = useBudgetColors();
  const options = windowOptions(budget);
  const [choice, setChoice] = useState(options[0].value);
  const [range, setRange] = useState({ from: '', to: '' });
  const custom = choice === 'custom';
  const query = custom
    ? range.from && range.to ? `from=${encodeURIComponent(`${range.from}T00:00:00Z`)}&to=${encodeURIComponent(nextDay(range.to))}` : ''
    : `window=${encodeURIComponent(choice)}`;
  const filtered = query && model ? `${query}&model=${encodeURIComponent(model)}` : query;
  const series = useQuery({
    queryKey: queryKeys.usageSeries(url, filtered),
    queryFn: ({ signal }) => fetchJSON<UsageSeriesResponse>({ url: `${url}?${filtered}`, signal, context: 'load the organization\'s usage over the window' }),
    enabled: filtered !== '',
  });

  const held = resource === 'storage';
  const option = options.find(o => o.value === choice);
  const name = model ? `${resourceNames[resource]} for ${model}` : resourceNames[resource];
  const title = custom
    ? range.from && range.to ? `${name} from ${utcDate(Date.parse(`${range.from}T00:00:00Z`))} to ${utcDate(Date.parse(`${range.to}T00:00:00Z`))}` : name
    : `${name} ${option?.period ?? ''}`;
  const limit = budget && (held || (budget.kind === 'cumulative' && budget.window === choice)) ? budget.amount : undefined;
  const data = series.data?.series;
  const points = data ? chartPoints(data, resource) : [];
  const end = !held && !custom && data ? windowEnd(choice, new Date(data.to)) : undefined;
  const last = points.at(-1)?.value ?? 0;
  const projected = end && data ? { at: end.getTime(), value: pace(last, Date.parse(data.from), Date.parse(data.to), end.getTime()) } : undefined;
  let forecast: string | undefined;
  let color: string | undefined;
  if (projected && data) {
    if (limit !== undefined && last >= limit) {
      forecast = 'Limit reached.';
      color = colors.limit;
    } else if (limit !== undefined && projected.value > limit) {
      const start = Date.parse(data.from);
      const at = start + (projected.at - start) * (limit / projected.value);
      const when = choice === 'now/d' ? `at ${shortTime.format(at)}` : `on ${shortDate.format(at)}`;
      forecast = `At this rate, you’ll reach your limit ${when}.`;
      color = colors.warning;
    } else {
      // The reset instant is exclusive, so name the final day of the current window.
      forecast = `Projected usage: ${formatAmount(resource, 'cumulative', projected.value)} by ${shortDate.format(projected.at - 1)}`;
    }
  }
  const sandboxShare = data && (resource === 'cpu' || resource === 'memory')
    ? data.buckets.reduce((sum, b) => sum + (resource === 'cpu' ? b.sandboxCoreSeconds : b.sandboxGibSeconds), 0) / 3600
    : undefined;

  return (
    <section aria-labelledby="usage-chart-title" className="flex flex-col gap-3 pt-5">
      <div className="flex flex-wrap items-center justify-between gap-3">
        <div>
          <h2 id="usage-chart-title" className="text-[15px] font-semibold tracking-tight">{model ? name : `${name} usage`}</h2>
          {forecast && <p className="mt-0.5 text-[13px] text-muted-foreground" style={{ color }}>{forecast}</p>}
        </div>
        <div className="flex flex-wrap items-center gap-2 text-sm">
          <label className="flex items-center gap-2">
            <Select className="h-8 w-auto border-0 bg-muted shadow-none" aria-label="Window" value={choice} onChange={event => setChoice(event.target.value)}>
              {options.map(o => <option key={o.value} value={o.value}>{o.label}</option>)}
              <option value="custom">Custom range…</option>
            </Select>
          </label>
          {custom && (
            <>
              <label className="flex items-center gap-1">From<input type="date" aria-label="From" className="rounded border border-border bg-background px-2 py-1" value={range.from} onChange={e => setRange({ ...range, from: e.target.value })} /></label>
              <label className="flex items-center gap-1">To<input type="date" aria-label="To" className="rounded border border-border bg-background px-2 py-1" value={range.to} onChange={e => setRange({ ...range, to: e.target.value })} /></label>
            </>
          )}
        </div>
      </div>
      {data && <UsageChart title={title} resource={resource} kind={held ? 'concurrent' : 'cumulative'} points={points} budget={limit} pace={projected} />}
      {sandboxShare !== undefined && sandboxShare > 0 && (
        <p className="text-[13px] text-muted-foreground">{`Of which sticky sandboxes: ${figure(sandboxShare)} ${resource === 'cpu' ? 'core-hours' : 'GiB-hours'}.`}</p>
      )}
      {held && <p className="text-[13px] text-muted-foreground">Peak disk usage across sticky sandboxes, measured while idle.</p>}
      {series.error && <p role="alert" className="text-destructive">{errorText(series.error)}</p>}
    </section>
  );
}
