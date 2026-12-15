// Shows the organization what it used in a window: the CPU and memory its sandbox runs held, what
// runs now, the disk its sticky sandboxes hold, and its model calls' tokens by kind and cost. Shown as a page in Clerk's organization profile.
import { useState } from 'react';
import { useQuery } from '@tanstack/react-query';
import { Select } from '@flanksource/clicky-ui/components';
import { fetchJSON, queryKeys } from '../query';
import { count, errorText, figure, usd } from './usage/format';

export interface Usage {
  since: string;
  compute: {
    coreSeconds: number;
    gibSeconds: number;
    runs: number;
    running: { runs: number; cpuMillicores: number; memoryBytes: number };
    sandboxes?: {
      coreSeconds: number;
      gibSeconds: number;
      running: { runs: number; cpuMillicores: number; memoryBytes: number };
    };
  };
  tokens: { input: number; output: number; reasoning: number; cacheRead: number; cacheWrite: number; counted: number };
  costUSD: number;
  calls: number;
  otherCurrencyCalls: number;
  storageBytes: number;
}

export interface UsageResponse {
  window: string;
  usage: Usage;
}

const windows = [
  { value: 'now/M', label: 'This month' },
  { value: 'now-30d', label: 'Last 30 days' },
  { value: 'now/w', label: 'This week' },
];

const gib = 2 ** 30;

// UsagePanel reads the organization's usage from api: /api for the member's own, or a platform org's prefix.
export function UsagePanel({ api = '/api' }: { api?: string }) {
  const [selected, setSelected] = useState(windows[0].value);
  const usage = useQuery({
    queryKey: queryKeys.usage(selected, api),
    queryFn: ({ signal }) => fetchJSON<UsageResponse>({ url: `${api}/usage?window=${encodeURIComponent(selected)}`, signal, context: 'load the organization\'s usage' }),
  });
  const data = usage.data?.usage;

  return (
    <div className="flex flex-col gap-5 text-[13px] tabular-nums text-foreground">
      <label className="flex items-center justify-between gap-2 text-sm [&>div]:w-auto">
        <span>Reporting window</span>
        <Select className="h-8 w-auto border-0 bg-muted shadow-none" aria-label="Window" value={selected} onChange={event => setSelected(event.target.value)}>
          {windows.map(w => <option key={w.value} value={w.value}>{w.label}</option>)}
        </Select>
      </label>
      {data && <Compute usage={data} />}
      {data && <Storage usage={data} />}
      {data && <ModelCalls usage={data} />}
      {usage.error && <p role="alert" className="text-destructive">{errorText(usage.error)}</p>}
    </div>
  );
}

function Compute({ usage }: { usage: Usage }) {
  const { compute } = usage;
  return (
    <section className="flex flex-col gap-1">
      <h3 className="text-sm font-medium">Sandbox runs</h3>
      <div className="flex flex-wrap gap-x-4">
        <span>{`${figure(compute.coreSeconds / 3600)} core-hours`}</span>
        <span>{`${figure(compute.gibSeconds / 3600)} GiB-hours`}</span>
        <span>{`${count.format(compute.runs)} runs`}</span>
      </div>
      <div>
        {`${compute.running.runs} running · ${figure(compute.running.cpuMillicores / 1000)} CPU · ${figure(compute.running.memoryBytes / gib)} GiB`}
      </div>
      {compute.sandboxes && (compute.sandboxes.coreSeconds > 0 || compute.sandboxes.running.runs > 0) && (
        <div>
          {`Of which sticky sandboxes: ${figure(compute.sandboxes.coreSeconds / 3600)} core-hours · ${figure(compute.sandboxes.gibSeconds / 3600)} GiB-hours · `}
          {`${compute.sandboxes.running.runs} running · ${figure(compute.sandboxes.running.cpuMillicores / 1000)} CPU · ${figure(compute.sandboxes.running.memoryBytes / gib)} GiB`}
        </div>
      )}
      <p className="text-muted-foreground">
        Each sandbox counts its allocated CPU and memory for as long as it ran, whatever it used of it. Sticky sandboxes count even when idle.
      </p>
    </section>
  );
}

function Storage({ usage }: { usage: Usage }) {
  return (
    <section aria-labelledby="usage-storage" className="flex flex-col gap-1">
      <h3 id="usage-storage" className="text-sm font-medium">Storage</h3>
      <div>{`${figure(usage.storageBytes / gib)} GiB held by sticky sandboxes now`}</div>
      <p className="text-muted-foreground">
        Measured while idle: what each wrote to disk since its environment was created, regardless of the window.
      </p>
    </section>
  );
}

function ModelCalls({ usage }: { usage: Usage }) {
  const { tokens } = usage;
  const rows: { name: string; value: number; counted: boolean }[] = [
    { name: 'Input', value: tokens.input, counted: true },
    { name: 'Cache writes', value: tokens.cacheWrite, counted: true },
    { name: 'Output', value: tokens.output, counted: true },
    { name: 'Reasoning', value: tokens.reasoning, counted: true },
    { name: 'Cache reads', value: tokens.cacheRead, counted: false },
  ];
  return (
    <section className="flex flex-col gap-2">
      <h3 className="text-sm font-medium">Model calls</h3>
      <div className="flex flex-wrap gap-x-4">
        <span>{`${count.format(tokens.counted)} tokens counted`}</span>
        <span>{usd.format(usage.costUSD)}</span>
        <span>{`${count.format(usage.calls)} calls`}</span>
      </div>
      <table aria-label="Tokens by kind" className="w-full text-left">
        <tbody className="divide-y divide-border">
          {rows.map(row => (
            <tr key={row.name}>
              <td className="py-1.5">{row.name}</td>
              <td className="text-right">{count.format(row.value)}</td>
              <td className="w-28 pl-3 text-right text-muted-foreground">{row.counted ? 'counted' : 'not counted'}</td>
            </tr>
          ))}
        </tbody>
      </table>
      <p className="text-muted-foreground">
        USD totals use the cost the provider reported for each call, or else its list price. The provider bills your organization directly.
        {usage.otherCurrencyCalls > 0 && ` ${count.format(usage.otherCurrencyCalls)} calls priced in another currency count toward tokens only.`}
      </p>
    </section>
  );
}
