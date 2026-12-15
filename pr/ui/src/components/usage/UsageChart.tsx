// The usage chart: a resource's use so far over a window, or the storage held, with its budget as
// a line across it and the pace to the window's end dashed; the same figures as a table.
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
function lastMeasured(points: ChartPoint[]): ChartPoint | undefined {
  return [...points].reverse().find(p => p.value !== null);
}

export interface UsageChartProps {
  title: string;
  resource: Resource;
  kind: Kind;
  points: ChartPoint[];
  // budget is the amount to draw a line at; absent when no budget counts the window drawn.
  budget?: number;
  // pace is what the use comes to at the window's end at its rate so far; absent for a rolling window.
  pace?: { at: number; value: number };
}

const colors = { used: 'var(--color-primary, #2563eb)', budget: '#b91c1c' };

function Chart({ resource, kind, points, budget, pace }: UsageChartProps) {
  const { Area, ComposedChart, CartesianGrid, Line, ReferenceLine, ResponsiveContainer, Tooltip, XAxis, YAxis } = use(loadRecharts());
  const last = lastMeasured(points);
  // The pace line runs from the latest point to the window's end, on the same time axis.
  const paceData = pace && last ? [{ at: last.at, pace: last.value }, { at: pace.at, pace: pace.value }] : [];
  const data = [...points.map(p => ({ at: p.at, value: p.value })), ...paceData.map(p => ({ at: p.at, pace: p.pace }))]
    .sort((a, b) => a.at - b.at);
  const top = Math.max(budget ?? 0, pace?.value ?? 0, ...points.map(p => p.value ?? 0)) * 1.1 || 1;
  return (
    <ResponsiveContainer width="100%" height="100%" initialDimension={{ width: 640, height: 240 }}>
      <ComposedChart data={data} margin={{ top: 8, right: 16, bottom: 0, left: 0 }}>
        <CartesianGrid vertical={false} stroke="currentColor" strokeOpacity={0.15} />
        <XAxis dataKey="at" type="number" scale="time" domain={['dataMin', 'dataMax']} tickFormatter={at => utcDate(Number(at)).slice(0, 5)}
          tick={{ fill: 'currentColor', fontSize: 13 }} tickLine={false} axisLine={false} />
        <YAxis domain={[0, top]} width={56} allowDecimals={resource !== 'tokens'}
          tickFormatter={v => resource === 'usd' && top < 1 ? `$${figure(Number(v))}` : formatAmount(resource, kind, Number(v)).split(' ')[0]}
          tick={{ fill: 'currentColor', fontSize: 13 }} tickLine={false} axisLine={false} />
        <Tooltip labelFormatter={at => utcDateTime(Number(at))} formatter={v => formatAmount(resource, kind, Number(v))} />
        <Area dataKey="value" type="linear" stroke={colors.used} strokeWidth={2.5} fill={colors.used} fillOpacity={0.08}
          connectNulls={false} isAnimationActive={false} />
        {pace && <Line dataKey="pace" type="linear" stroke={colors.used} strokeWidth={2} strokeDasharray="6 5" dot={false} connectNulls isAnimationActive={false} />}
        {budget !== undefined && <ReferenceLine y={budget} stroke={colors.budget} strokeWidth={2} />}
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
      <ul aria-label="Legend" className="flex flex-wrap gap-x-5 gap-y-1 text-[13px]">
        <li className="flex items-center gap-1.5"><span aria-hidden className="inline-block h-[3px] w-4" style={{ background: colors.used }} />{`${held ? 'Held' : 'Used'}: ${amount(last)}`}</li>
        {pace && <li className="flex items-center gap-1.5"><span aria-hidden className="inline-block w-4 border-t-2 border-dashed" style={{ borderColor: colors.used }} />{`On pace for ${amount(pace.value)} by ${utcDate(pace.at)}`}</li>}
        {budget !== undefined && <li className="flex items-center gap-1.5"><span aria-hidden className="inline-block h-0.5 w-4" style={{ background: colors.budget }} />{`Budget: ${amount(budget)}`}</li>}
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
