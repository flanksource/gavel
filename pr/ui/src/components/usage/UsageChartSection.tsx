// The usage chart's section: a resource over a window, by default its budget's own, with the budget
// as a line where the budget counts the window drawn and the pace to where a calendar window resets.
import { useState } from 'react';
import { useQuery } from '@tanstack/react-query';
import { Select } from '@flanksource/clicky-ui/components';
import { fetchJSON, queryKeys } from '../../query';
import { errorText, figure, resourceNames, type BudgetStatus } from './format';
import { period } from './ResourceCards';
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
  const first = budget?.kind === 'cumulative' && budget.window
    ? { value: budget.window, label: "The budget's window", period: period(budget) }
    : { value: 'now/M', label: 'This month', period: 'this month' };
  return [first, ...rolling.filter(w => w.value !== first.value)];
}

// missingLine says why budget, which caps the resource, has no line on a chart of drawn, the
// period the chart covers; undefined when the line is drawn.
function missingLine(budget: BudgetStatus, drawn: string): string | undefined {
  if (budget.kind === 'concurrent') return 'The budget caps what runs hold at once, not what they use over time, so it isn\'t drawn.';
  return `The budget counts ${period(budget)}, so it isn't drawn ${drawn}. Pick \u201cThe budget's window\u201d to see it.`;
}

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
  // A budget over a window counts only that window; storage's is held, so it caps any window.
  const budgetLine = budget && (held || (budget.kind === 'cumulative' && budget.window === choice)) ? budget.amount : undefined;
  const noLine = budget && budgetLine === undefined ? missingLine(budget, custom ? 'over a custom range' : option?.period ?? '') : undefined;
  const data = series.data?.series;
  const points = data ? chartPoints(data, resource) : [];
  const end = !held && !custom && data ? windowEnd(choice, new Date(data.to)) : undefined;
  const last = points.at(-1)?.value ?? 0;
  const projected = end && data ? { at: end.getTime(), value: pace(last, Date.parse(data.from), Date.parse(data.to), end.getTime()) } : undefined;
  const sandboxShare = data && (resource === 'cpu' || resource === 'memory')
    ? data.buckets.reduce((sum, b) => sum + (resource === 'cpu' ? b.sandboxCoreSeconds : b.sandboxGibSeconds), 0) / 3600
    : undefined;

  return (
    <section aria-labelledby="usage-chart-title" className="flex flex-col gap-3 rounded-lg border border-border p-5">
      <div className="flex flex-wrap items-center justify-between gap-3">
        <h2 id="usage-chart-title" className="text-base font-semibold">{title}</h2>
        <div className="flex flex-wrap items-center gap-2 text-sm">
          <label className="flex items-center gap-2">
            <span>Window</span>
            <Select className="w-auto" aria-label="Window" value={choice} onChange={event => setChoice(event.target.value)}>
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
      {data && <UsageChart title={title} resource={resource} kind={held ? 'concurrent' : 'cumulative'} points={points} budget={budgetLine} pace={projected} />}
      {sandboxShare !== undefined && sandboxShare > 0 && (
        <p className="text-xs text-muted-foreground">{`Of which sticky sandboxes: ${figure(sandboxShare)} ${resource === 'cpu' ? 'core-hours' : 'GiB-hours'}.`}</p>
      )}
      {data && noLine && <p className="text-xs text-muted-foreground">{noLine}</p>}
      {held && <p className="text-xs text-muted-foreground">The most disk the sticky sandboxes held together, measured while no run uses them: what they hold, not what they spend.</p>}
      {series.error && <p role="alert" className="text-destructive">{errorText(series.error)}</p>}
    </section>
  );
}
