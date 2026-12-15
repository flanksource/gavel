// The platform dashboard's substrate metrics panel, and MetricsViewPanel, which draws any Mission
// Control View gavel serves: timeseries as line charts and single values as figures.
import { Suspense, use, type ReactNode } from 'react';
import { useQuery } from '@tanstack/react-query';
import { StatStrip } from '@flanksource/clicky-ui/data';
import { fetchJSON, HttpError, queryKeys } from '../../query';
import { PanelHeading } from './PanelHeading';
import { formatDateTime } from './dates';
import { loadRecharts } from './recharts';

export interface MetricPoint {
  time: string;
  value: number;
}

export interface MetricSeries {
  labels: Record<string, string>;
  points: MetricPoint[];
}

export interface MetricPanel {
  name: string;
  description?: string;
  type: string;
  unit?: string;
  series?: MetricSeries[];
  value?: number;
  unsupported?: string;
}

// MetricsView is a Mission Control View's panels, as gavel's View routes answer them.
export interface MetricsView {
  missionControl: string;
  title?: string;
  refreshError?: string;
  lastRefreshedAt: string;
  panels: MetricPanel[];
}

// seriesSlots is how many series one chart draws: the categorical palette's slots in index.css.
const seriesSlots = 8;

// seriesLabel names a series by its labels' values, or its label pairs when it has several.
export function seriesLabel(labels: Record<string, string>, panel: string): string {
  const names = Object.keys(labels).sort();
  if (names.length === 0) return panel;
  if (names.length === 1) return labels[names[0]];
  return names.map(name => `${name}=${labels[name]}`).join(', ');
}

export type TimeRow = { time: string } & Record<string, number | string>;

// timeRows lines the series up by time, one row per sample time, each series' value under s<index>.
export function timeRows(series: MetricSeries[]): TimeRow[] {
  const rows = new Map<string, TimeRow>();
  series.forEach((line, index) => {
    for (const point of line.points) {
      const row = rows.get(point.time) ?? { time: point.time };
      row[`s${index}`] = point.value;
      rows.set(point.time, row);
    }
  });
  return [...rows.values()].sort((a, b) => Date.parse(a.time) - Date.parse(b.time));
}

function clock(time: string): string {
  return new Date(time).toLocaleTimeString([], { hour: '2-digit', minute: '2-digit' });
}

function figure(value: number): string {
  return Number.isInteger(value) ? String(value) : value.toFixed(2);
}

// Column is a series as the chart and table show it: its values are under key in each time row.
interface Column {
  key: string;
  label: string;
}

// LinesChart draws columns, each in the --series-* slot of its place.
function LinesChart({ rows, columns }: { rows: TimeRow[]; columns: Column[] }) {
  const { CartesianGrid, Legend, Line, LineChart, ResponsiveContainer, Tooltip, XAxis, YAxis } = use(loadRecharts());
  const labels = Object.fromEntries(columns.map(column => [column.key, column.label]));
  return (
    // initialDimension sizes the first render, before the container is measured.
    <ResponsiveContainer width="100%" height="100%" initialDimension={{ width: 480, height: 192 }}>
      <LineChart data={rows} margin={{ top: 4, right: 8, bottom: 0, left: 0 }}>
        <CartesianGrid vertical={false} stroke="currentColor" strokeOpacity={0.15} />
        <XAxis dataKey="time" tickFormatter={clock} minTickGap={32} tick={{ fill: 'currentColor', fontSize: 11 }} tickLine={false} axisLine={false} />
        <YAxis width={40} tick={{ fill: 'currentColor', fontSize: 11 }} tickLine={false} axisLine={false} />
        <Tooltip labelFormatter={label => clock(String(label))} formatter={(value, key) => [figure(Number(value)), labels[String(key)]]} />
        {columns.length > 1 && <Legend formatter={(key: string) => <span className="text-xs text-foreground">{labels[key]}</span>} iconSize={8} />}
        {columns.map((column, index) => (
          <Line key={column.key} dataKey={column.key} stroke={`var(--series-${index + 1})`} strokeWidth={2} dot={false} activeDot={{ r: 4 }} connectNulls={false} isAnimationActive={false} />
        ))}
      </LineChart>
    </ResponsiveContainer>
  );
}

// SeriesLines draws a timeseries panel's first seriesSlots series, each in its --series-* slot,
// with every series' numbers as a table: three of the colors are faint on the light surface.
function SeriesLines({ panel }: { panel: MetricPanel }) {
  const series = panel.series ?? [];
  const columns = series.map((line, index) => ({ key: `s${index}`, label: seriesLabel(line.labels, panel.name) }));
  const rows = timeRows(series);
  return (
    <figure className="flex flex-col gap-1">
      <figcaption className="text-xs text-muted-foreground">
        <span className="text-foreground">{panel.name}</span>
        {panel.description && <> · {panel.description}</>}
      </figcaption>
      {series.length === 0 ? (
        <p className="text-xs text-muted-foreground">No samples in the view's range.</p>
      ) : (
        <div className="h-48 text-muted-foreground">
          <Suspense fallback={null}>
            <LinesChart rows={rows} columns={columns.slice(0, seriesSlots)} />
          </Suspense>
        </div>
      )}
      {series.length > seriesSlots && (
        <p className="text-xs text-muted-foreground">The chart shows {seriesSlots} of {series.length} series; the table lists them all.</p>
      )}
      {series.length > 0 && (
        <details className="text-xs">
          <summary className="cursor-pointer text-muted-foreground">Show as a table</summary>
          <table aria-label={panel.name} className="mt-1 w-full border-collapse text-left">
            <thead className="text-muted-foreground">
              <tr>
                <th className="border-b border-border px-2 py-1 font-medium">Time</th>
                {columns.map(column => (
                  <th key={column.key} className="border-b border-border px-2 py-1 font-medium">{column.label}</th>
                ))}
              </tr>
            </thead>
            <tbody>
              {rows.map(row => (
                <tr key={row.time} className="border-b border-border">
                  <td className="px-2 py-1 font-mono">{formatDateTime(row.time)}</td>
                  {columns.map(column => {
                    const value = row[column.key];
                    return <td key={column.key} className="px-2 py-1">{typeof value === 'number' ? figure(value) : '—'}</td>;
                  })}
                </tr>
              ))}
            </tbody>
          </table>
        </details>
      )}
    </figure>
  );
}

export function SubstrateMetricsPanel() {
  return <MetricsViewPanel heading="Substrate metrics" source="substrate-metrics" url="/api/platform/substrate/metrics" context="load substrate's metrics" />;
}

// MetricsViewPanel draws the View url answers under heading, with note below it; source names
// its query, context its failures.
export function MetricsViewPanel({ heading, source, url, context, note }: {
  heading: string;
  source: string;
  url: string;
  context: string;
  note?: ReactNode;
}) {
  const metrics = useQuery({
    queryKey: queryKeys.platform(source),
    queryFn: ({ signal }) => fetchJSON<MetricsView>({ url, signal, context }),
  });
  const view = metrics.data;
  const values = view?.panels.filter(panel => (panel.type === 'number' || panel.type === 'gauge') && !panel.unsupported) ?? [];
  const lines = view?.panels.filter(panel => panel.type === 'timeseries' && !panel.unsupported) ?? [];
  const unsupported = view?.panels.filter(panel => panel.unsupported) ?? [];

  return (
    <section className="flex flex-col gap-3">
      <PanelHeading>
        {heading}
        {view && (
          <> · <a className="underline" href={view.missionControl.replace(/\/api\/?$/, '')} target="_blank" rel="noreferrer">{view.title || 'Mission Control'}</a>
            <span className="font-normal"> · refreshed {formatDateTime(view.lastRefreshedAt)}</span>
          </>
        )}
      </PanelHeading>
      {note && <p className="text-xs text-muted-foreground">{note}</p>}
      {metrics.error && (source === 'measured-usage' && metrics.error instanceof HttpError && metrics.error.status === 404 ? (
        <p role="status" className="text-[13px] text-muted-foreground" title={metrics.error.message}>
          CPU and memory samples are unavailable. Ask your administrator to configure Mission Control.
        </p>
      ) : <p role="alert" className="text-red-600">{metrics.error.message}</p>)}
      {view?.refreshError && <p role="status" className="text-amber-600">Mission Control couldn't refresh the view, so what it shows may be old or missing: {view.refreshError}</p>}
      {values.length > 0 && (
        <StatStrip items={values.map(panel => ({
          label: panel.name,
          value: panel.value === undefined ? 'no data' : `${figure(panel.value)}${panel.unit ? `${panel.unit === '%' ? '' : ' '}${panel.unit}` : ''}`,
        }))} />
      )}
      {lines.length > 0 && (
        <div className="grid gap-4 lg:grid-cols-2">
          {lines.map(panel => <SeriesLines key={panel.name} panel={panel} />)}
        </div>
      )}
      {unsupported.length > 0 && (
        <ul className="text-xs text-muted-foreground">
          {unsupported.map(panel => <li key={panel.name}>{panel.name}: {panel.unsupported}</li>)}
        </ul>
      )}
    </section>
  );
}
