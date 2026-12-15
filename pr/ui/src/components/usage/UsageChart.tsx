// Usage so far or storage held, with a dashed projection to the window's end.
import { Suspense, use } from 'react';
import { UiTable } from '@flanksource/clicky-ui/icons';
import { loadRecharts } from '../platform/recharts';
import { SettingsDisclosure } from '../settings/SettingsDisclosure';
import { figure, formatAmount, type Kind } from './format';
import type { ChartPoint, Resource } from './series';

const two = (n: number) => String(n).padStart(2, '0');

// utcDate writes a moment's UTC day, as 31/12/2026: budget windows run in UTC.
export function utcDate(at: number): string {
  const date = new Date(at);
  return `${two(date.getUTCDate())}/${two(date.getUTCMonth() + 1)}/${date.getUTCFullYear()}`;
}

// utcDateTime writes a moment in UTC as 31/12/2026 14:00.
function utcDateTime(at: number): string {
  const date = new Date(at);
  return `${utcDate(at)} ${two(date.getUTCHours())}:${two(date.getUTCMinutes())}`;
}

// lastMeasured is the latest point with a value, skipping trailing gaps.
function lastMeasured(points: ChartPoint[]) {
  return [...points].reverse().find((p): p is ChartPoint & { value: number } => p.value !== null);
}

export interface UsageChartProps {
  title: string;
  resource: Resource;
  kind: Kind;
  points: ChartPoint[];
  // Absent when no budget counts the window drawn.
  budget?: number;
  // pace is what the use comes to at the window's end at its rate so far; absent for a rolling window.
  pace?: { at: number; value: number };
}

const used = 'color-mix(in srgb, var(--primary) 60%, var(--muted-foreground))';

function Chart({ resource, kind, points, pace }: UsageChartProps) {
  const { Area, ComposedChart, CartesianGrid, Line, ReferenceDot, ResponsiveContainer, Tooltip, XAxis, YAxis } = use(loadRecharts());
  const last = lastMeasured(points);
  // The pace line runs from the latest point to the window's end, on the same time axis.
  const paceData = pace && last ? [{ at: last.at, pace: last.value }, { at: pace.at, pace: pace.value }] : [];
  const data = [...points.map(p => ({ at: p.at, value: p.value })), ...paceData.map(p => ({ at: p.at, pace: p.pace }))]
    .sort((a, b) => a.at - b.at);
  const top = Math.max(pace?.value ?? 0, ...points.map(p => p.value ?? 0)) * 1.1 || 1;
  return (
    <ResponsiveContainer width="100%" height="100%" initialDimension={{ width: 640, height: 240 }}>
      <ComposedChart data={data} margin={{ top: 16, right: 0, bottom: 0, left: 0 }}>
        <CartesianGrid vertical={false} stroke="currentColor" strokeOpacity={0.11} />
        <XAxis dataKey="at" type="number" scale="time" domain={['dataMin', 'dataMax']} tickFormatter={at => utcDate(Number(at)).slice(0, 5)}
          tick={{ fill: 'currentColor', fontSize: 12 }} tickLine={false} axisLine={false} interval="preserveStartEnd" />
        <YAxis domain={[0, top]} mirror tickSize={0} tickMargin={0} allowDecimals={resource !== 'tokens'}
          tickFormatter={v => resource === 'usd' && top < 1 ? `$${figure(Number(v))}` : formatAmount(resource, kind, Number(v)).split(' ')[0]}
          tick={{ fill: 'currentColor', fontSize: 11, dy: -8, stroke: 'var(--background)', strokeWidth: 3, paintOrder: 'stroke' }} tickLine={false} axisLine={false} />
        <Tooltip labelFormatter={at => utcDateTime(Number(at))} formatter={v => formatAmount(resource, kind, Number(v))} />
        <Area dataKey="value" name={resource === 'storage' ? 'Held' : 'Used'} type="linear" stroke={used} strokeWidth={2.3} fill={used} fillOpacity={0.065}
          connectNulls={false} isAnimationActive={false} />
        {pace && <Line dataKey="pace" name="Projected" type="linear" stroke={used} strokeOpacity={0.65} strokeWidth={1.8} strokeDasharray="5 5" dot={false} connectNulls isAnimationActive={false} />}
        {pace && last && <ReferenceDot x={last.at} y={last.value} r={4.3} stroke="var(--background)" strokeWidth={1.7} fill={used} />}
      </ComposedChart>
    </ResponsiveContainer>
  );
}

export function UsageChart(props: UsageChartProps) {
  const { title, resource, kind, points, budget, pace } = props;
  const held = resource === 'storage';
  const last = lastMeasured(points)?.value ?? 0;
  const amount = (v: number) => formatAmount(resource, kind, v);
  return (
    <figure className="flex flex-col gap-2">
      <div className="h-52 text-muted-foreground">
        <Suspense fallback={null}>
          <Chart {...props} />
        </Suspense>
      </div>
      <ul aria-label="Legend" className="sr-only">
        <li>{`${held ? 'Held' : 'Used'}: ${amount(last)}`}</li>
        {pace && <li>{`On pace for ${amount(pace.value)} by ${utcDate(pace.at)}`}</li>}
        {budget !== undefined && <li>{`Budget: ${amount(budget)}`}</li>}
      </ul>
      <SettingsDisclosure icon={<UiTable />} title="Show as a table">
        <div className="max-h-72 overflow-auto">
          <table aria-label={title} className="w-full text-left tabular-nums text-foreground">
            <thead className="sticky top-0 bg-background text-muted-foreground">
              <tr>
                <th className="border-b border-border px-2 py-1 font-medium">Time (UTC)</th>
                <th className="border-b border-border px-2 py-1 text-right font-medium">{held ? 'Held' : 'Used so far'}</th>
              </tr>
            </thead>
            <tbody>
              {points.map(p => (
                <tr key={p.at} className="even:bg-muted/50">
                  <td className="px-2 py-1.5">{utcDateTime(p.at)}</td>
                  <td className="px-2 py-1.5 text-right">{p.value === null ? 'not measured' : amount(p.value)}</td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      </SettingsDisclosure>
    </figure>
  );
}
