// The organization's sticky sandboxes page: environments kept running between test and lint runs so
// their caches stay warm, the disk they hold, and how much each ran and was used over the last day,
// week and month.
// Every member sees them and picks one for a run; only an admin creates and deletes them, since
// each holds its size, and counts towards the budgets, for as long as it runs.
import { useState } from 'react';
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { Button } from '@flanksource/clicky-ui/components';
import { UiTrash } from '@flanksource/clicky-ui/icons';
import { HttpError, fetchJSON, mutationJSON, queryKeys } from '../query';
import { useSandboxTemplate } from './OrgSandboxTemplate';
import { StickyStorage } from './usage/StickyStorage';

export interface StickySandbox {
  id: string;
  name: string;
  status: string;
  statusMessage?: string;
  // template is the substrate template its environment runs.
  template?: string;
  cpuMillicores?: number;
  memoryBytes?: number;
  // storageBytes is the disk it holds, what it wrote since its environment was created, measured
  // while no run uses it; absent until first measured.
  storageBytes?: number;
  running: boolean;
  busy: boolean;
  waiting: number;
}

export interface StickySandboxes {
  sandboxes: StickySandbox[];
  canEdit: boolean;
}

// UtilizationWindow is how long a sandbox ran in a window, how long runs used it, and how many
// started in it.
interface UtilizationWindow {
  window: string;
  upSeconds: number;
  busySeconds: number;
  runs: number;
}

interface StickyUtilization {
  sandbox: string;
  name: string;
  windows: UtilizationWindow[];
}

const windowNames: Record<string, string> = { '1d': 'Last day', '7d': 'Last 7 days', '30d': 'Last 30 days' };

const gib = 2 ** 30;
const inputClass = 'rounded border border-border bg-background px-2 py-1 text-sm';

function figure(n: number): string {
  return String(Number(n.toFixed(1)));
}

function errorText(error: unknown): string {
  return error instanceof Error ? error.message : String(error);
}

// duration shows seconds in minutes under an hour, else in hours.
function duration(seconds: number): string {
  return seconds < 3600 ? `${Math.round(seconds / 60)}m` : `${figure(seconds / 3600)}h`;
}

// useStickySandboxes loads the organization's sticky sandboxes; a dashboard without them answers 404.
export function useStickySandboxes() {
  return useQuery({
    queryKey: queryKeys.stickySandboxes(),
    queryFn: ({ signal }) => fetchJSON<StickySandboxes>({ url: '/api/sticky-sandboxes', signal, context: 'load the organization\'s sticky sandboxes' }),
    retry: false,
  });
}

// sandboxSummary says what a sticky sandbox holds and what it is doing.
export function sandboxSummary(sandbox: StickySandbox): string {
  const size = sandbox.cpuMillicores && sandbox.memoryBytes
    ? `${figure(sandbox.cpuMillicores / 1000)} CPU · ${figure(sandbox.memoryBytes / gib)} GiB`
    : 'size unknown';
  const stored = sandbox.storageBytes === undefined ? 'storage not measured yet' : `${figure(sandbox.storageBytes / gib)} GiB stored`;
  const state = sandbox.busy ? `in use${sandbox.waiting > 0 ? `, ${sandbox.waiting} waiting` : ''}` : sandbox.status;
  return `${size} · ${stored} · ${sandbox.running ? 'running' : 'not running'} · ${state}`;
}

// UtilizationTable shows how much a sandbox ran and was used in each window.
function UtilizationTable({ name, windows }: { name: string; windows: UtilizationWindow[] }) {
  const cell = 'px-2 py-0.5 text-right';
  return (
    <table aria-label={`Utilization of sticky sandbox ${name}`} className="text-xs">
      <thead>
        <tr>
          <th />
          {windows.map(w => <th key={w.window} className={`${cell} font-normal text-muted-foreground`}>{windowNames[w.window] ?? w.window}</th>)}
        </tr>
      </thead>
      <tbody>
        <tr>
          <th className="pr-2 text-left font-normal text-muted-foreground">Running</th>
          {windows.map(w => <td key={w.window} className={cell}>{duration(w.upSeconds)}</td>)}
        </tr>
        <tr>
          <th className="pr-2 text-left font-normal text-muted-foreground">In use</th>
          {windows.map(w => (
            <td key={w.window} className={cell}>
              {`${duration(w.busySeconds)}${w.upSeconds > 0 ? ` (${figure((w.busySeconds / w.upSeconds) * 100)}%)` : ''}`}
            </td>
          ))}
        </tr>
        <tr>
          <th className="pr-2 text-left font-normal text-muted-foreground">Runs</th>
          {windows.map(w => <td key={w.window} className={cell}>{w.runs}</td>)}
        </tr>
      </tbody>
    </table>
  );
}

// StickySandboxesPage is the settings page: what a sticky sandbox is, the disk they hold, and the
// organization's sandboxes.
export function StickySandboxesPage() {
  return (
    <div className="flex flex-col gap-6 text-sm">
      <header className="flex flex-col gap-1">
        <h2 className="text-xl font-semibold">Sticky sandboxes</h2>
        <p className="text-muted-foreground">
          A sticky sandbox stays running between test and lint runs, so they keep the Go, golangci-lint, npm and pnpm caches.
          It runs one run at a time, the rest waiting their turn, each from a fresh checkout. It counts at its full size, in
          usage and against the budgets, for as long as it runs, whether or not a run uses it.
        </p>
      </header>
      <StickyStorage />
      <StickySandboxesPanel />
    </div>
  );
}

export function StickySandboxesPanel() {
  const queryClient = useQueryClient();
  const sandboxes = useStickySandboxes();
  const utilization = useQuery({
    queryKey: queryKeys.stickySandboxUtilization(),
    queryFn: ({ signal }) => fetchJSON<{ sandboxes: StickyUtilization[] }>({
      url: '/api/sticky-sandboxes/utilization', signal, context: 'load how much the sticky sandboxes were used',
    }),
    retry: false,
  });
  const usedBy = new Map((utilization.data?.sandboxes ?? []).map(u => [u.sandbox, u.windows]));
  const current = useSandboxTemplate().data?.name;
  const [name, setName] = useState('');
  const refresh = () => Promise.all([
    queryClient.invalidateQueries({ queryKey: queryKeys.stickySandboxes() }),
    queryClient.invalidateQueries({ queryKey: queryKeys.budgets() }),
  ]);
  const create = useMutation({
    mutationFn: () => mutationJSON<StickySandbox>({ url: '/api/sticky-sandboxes', method: 'POST', body: { name }, context: `create sticky sandbox ${name}` }),
    onSuccess: () => {
      setName('');
      return refresh();
    },
  });
  const remove = useMutation({
    mutationFn: (sandbox: StickySandbox) => mutationJSON<unknown>({ url: `/api/sticky-sandboxes/${sandbox.id}`, method: 'DELETE', context: `delete sticky sandbox ${sandbox.name}` }),
    onSuccess: refresh,
  });
  // A dashboard without --sandbox substrate has none to show.
  if (sandboxes.error instanceof HttpError && sandboxes.error.status === 404) return null;
  const data = sandboxes.data;
  const error = sandboxes.error ?? remove.error;

  return (
    <section className="flex flex-col gap-2">
      <h3 className="font-medium">Sticky sandboxes</h3>
      {data && data.sandboxes.length === 0 && <p>No sticky sandboxes: each run gets an environment of its own.</p>}
      {data && data.sandboxes.map(sandbox => (
        <div key={sandbox.id} className="flex items-center justify-between gap-2 rounded border border-border px-3 py-1">
          <div className="flex flex-col gap-1">
            <span><span className="font-mono">{sandbox.name}</span>{` · ${sandboxSummary(sandbox)}`}</span>
            {sandbox.statusMessage && <span className="text-xs text-muted-foreground">{sandbox.statusMessage}</span>}
            {current && sandbox.template && sandbox.template !== current && (
              <span className="text-xs text-amber-600">
                {`Runs template ${sandbox.template}, not the organization's ${current}: gavel rebuilds it from that once no run uses it, its caches starting empty.`}
              </span>
            )}
            {usedBy.get(sandbox.id) && <UtilizationTable name={sandbox.name} windows={usedBy.get(sandbox.id)!} />}
          </div>
          {data.canEdit && (
            <Button
              variant="ghost"
              size="icon"
              type="button"
              aria-label={`Delete sticky sandbox ${sandbox.name}`}
              disabled={remove.isPending}
              onClick={() => remove.mutate(sandbox)}
            >
              <UiTrash />
            </Button>
          )}
        </div>
      ))}
      {data && !data.canEdit && <p className="text-muted-foreground">Only an organization admin can create and delete sticky sandboxes.</p>}
      {data?.canEdit && (
        <form
          className="flex flex-wrap items-end gap-3"
          onSubmit={event => {
            event.preventDefault();
            create.mutate();
          }}
        >
          <label className="flex flex-col gap-1">
            <span>Name</span>
            <input className={`${inputClass} w-48 font-mono`} aria-label="Sticky sandbox name" placeholder="e.g. gavel" value={name} onChange={event => setName(event.target.value)} />
          </label>
          <Button type="submit" disabled={create.isPending || name === ''}>Create sticky sandbox</Button>
          {create.error && <p role="alert" className="w-full text-destructive">{errorText(create.error)}</p>}
        </form>
      )}
      {error && <p role="alert" className="text-destructive">{errorText(error)}</p>}
    </section>
  );
}
