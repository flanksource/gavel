// The organization's sticky sandboxes page: environments kept running between test and lint runs so
// their caches stay warm, the disk they hold, and how much each ran and was used over the last day,
// week and month.
// Every member sees them and picks one for a run; only an admin creates and deletes them, since
// each holds its size, and counts towards the budgets, for as long as it runs.
import { useState } from 'react';
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { Button, Modal } from '@flanksource/clicky-ui/components';
import { UiTrash } from '@flanksource/clicky-ui/icons';
import { HttpError, fetchJSON, mutationJSON, queryKeys } from '../query';
import { timeAgo } from '../utils';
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
  storageMeasuredAt?: string;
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
  const stored = sandbox.storageBytes === undefined ? 'storage not measured yet' : `${figure(sandbox.storageBytes / gib)} GiB stored`;
  const state = sandbox.busy ? `in use${sandbox.waiting > 0 ? `, ${sandbox.waiting} waiting` : ''}` : sandbox.status;
  return `${size(sandbox)} · ${stored} · ${sandbox.running ? 'running' : 'not running'} · ${state}`;
}

// size says how much CPU and memory a sandbox holds while it runs.
function size(sandbox: StickySandbox): string {
  return sandbox.cpuMillicores && sandbox.memoryBytes
    ? `${figure(sandbox.cpuMillicores / 1000)} CPU · ${figure(sandbox.memoryBytes / gib)} GiB`
    : 'size unknown';
}

// sandboxState says what a sandbox is doing, in the color of its pill.
function sandboxState(sandbox: StickySandbox): { label: string; color: string } {
  if (sandbox.status === 'deleting') return { label: 'Being deleted', color: '#4b5563' };
  if (sandbox.status === 'creating') return { label: 'Creating', color: '#1d4ed8' };
  if (sandbox.status === 'failed') return { label: 'Failed', color: '#b91c1c' };
  if (sandbox.busy) return { label: `Running a run${sandbox.waiting > 0 ? `, ${sandbox.waiting} waiting` : ''}`, color: '#1d4ed8' };
  if (sandbox.status === 'suspended') return { label: 'Suspended', color: '#4b5563' };
  if (!sandbox.running) return { label: 'Not running', color: '#4b5563' };
  if (sandbox.status === 'ready') return { label: 'Ready', color: '#15803d' };
  return { label: sandbox.status, color: '#4b5563' };
}

// inUse is the share of each window's running time runs used a sandbox, the windows in order.
function inUse(windows: UtilizationWindow[]): string {
  return windows.map(w => (w.upSeconds > 0 ? `${figure((w.busySeconds / w.upSeconds) * 100)}%` : '–')).join(' · ');
}

// lastWindow says how many runs started in the longest window and how long the sandbox ran in it.
function lastWindow(windows: UtilizationWindow[]): string {
  const w = windows[windows.length - 1];
  const days = w.window.replace(/d$/, '');
  return `${w.runs} ${w.runs === 1 ? 'run' : 'runs'} in ${days} ${days === '1' ? 'day' : 'days'}, ran ${duration(w.upSeconds)}`;
}

// endedRuns says what deleting a sandbox does to the runs using it and waiting for it, if any.
function endedRuns(sandbox: StickySandbox): string | undefined {
  const waiting = sandbox.waiting === 1 ? 'the run waiting for it fails' : `the ${sandbox.waiting} runs waiting for it fail`;
  if (sandbox.busy) return sandbox.waiting > 0 ? `The run in it is stopped, and ${waiting}.` : 'The run in it is stopped.';
  if (sandbox.waiting > 0) return `${waiting.charAt(0).toUpperCase()}${waiting.slice(1)}.`;
  return undefined;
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
  // deleting is the sandbox an admin is asked to confirm deleting.
  const [deleting, setDeleting] = useState<StickySandbox>();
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
    onSuccess: () => {
      setDeleting(undefined);
      return refresh();
    },
  });
  // A dashboard without --sandbox substrate has none to show.
  if (sandboxes.error instanceof HttpError && sandboxes.error.status === 404) return null;
  const data = sandboxes.data;
  const error = sandboxes.error;

  return (
    <section className="flex flex-col gap-2">
      <h3 className="text-base font-semibold">This organization's sticky sandboxes</h3>
      {data && data.sandboxes.length === 0 && <p>No sticky sandboxes: each run gets an environment of its own.</p>}
      {data && data.sandboxes.length > 0 && (
        <div className="overflow-x-auto rounded-lg border border-border">
          <table aria-label="Sticky sandboxes" className="w-full min-w-[720px] border-collapse text-sm">
            <thead className="bg-muted/50 text-left text-muted-foreground">
              <tr>
                <th className="px-3 py-2 font-semibold">Sandbox</th>
                <th className="px-3 py-2 font-semibold">Status</th>
                <th className="px-3 py-2 font-semibold">In use, of the time it ran · day / 7 days / 30 days</th>
                <th className="px-3 py-2 font-semibold">Storage</th>
                {data.canEdit && <th className="px-3 py-2"><span className="sr-only">Actions</span></th>}
              </tr>
            </thead>
            <tbody>
              {data.sandboxes.map(sandbox => {
                const state = sandboxState(sandbox);
                const windows = usedBy.get(sandbox.id);
                return (
                  <tr key={sandbox.id} className="border-t border-border align-top">
                    <td className="px-3 py-3">
                      <div className="font-medium">{sandbox.name}</div>
                      <div className="text-xs text-muted-foreground">{size(sandbox)}</div>
                      {current && sandbox.template && sandbox.template !== current && (
                        <div className="max-w-xs text-xs text-amber-600">
                          {`Runs template ${sandbox.template}, not the organization's ${current}: gavel rebuilds it from that once no run uses it, its caches starting empty.`}
                        </div>
                      )}
                    </td>
                    <td className="px-3 py-3">
                      {/* The status color at an eighth of its strength tints the pill in either theme. */}
                      <span className="rounded-full px-2 py-0.5 text-xs font-semibold" style={{ color: state.color, background: `${state.color}20` }}>{state.label}</span>
                      {sandbox.statusMessage && <div className="mt-1 max-w-xs text-xs text-muted-foreground">{sandbox.statusMessage}</div>}
                    </td>
                    <td className="px-3 py-3">
                      {windows && windows.length > 0
                        ? (
                            <>
                              <div>{inUse(windows)}</div>
                              <div className="text-xs text-muted-foreground">{lastWindow(windows)}</div>
                            </>
                          )
                        : <span className="text-muted-foreground">No runs yet</span>}
                    </td>
                    <td className="px-3 py-3">
                      {sandbox.storageBytes === undefined
                        ? <span className="text-muted-foreground">Not measured yet</span>
                        : (
                            <>
                              <div>{`${figure(sandbox.storageBytes / gib)} GiB`}</div>
                              {sandbox.storageMeasuredAt && <div className="text-xs text-muted-foreground">{`measured ${timeAgo(sandbox.storageMeasuredAt)}`}</div>}
                            </>
                          )}
                    </td>
                    {data.canEdit && (
                      <td className="px-3 py-3 text-right">
                        <Button
                          variant="ghost"
                          size="icon"
                          type="button"
                          aria-label={`Delete sticky sandbox ${sandbox.name}`}
                          onClick={() => {
                            remove.reset();
                            setDeleting(sandbox);
                          }}
                        >
                          <UiTrash />
                        </Button>
                      </td>
                    )}
                  </tr>
                );
              })}
            </tbody>
          </table>
        </div>
      )}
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
            <span className="font-medium">Name</span>
            <input className={`${inputClass} w-48`} aria-label="Sticky sandbox name" placeholder="e.g. gavel" value={name} onChange={event => setName(event.target.value)} />
          </label>
          <Button type="submit" disabled={create.isPending || name === ''}>Create sticky sandbox</Button>
          {create.error && <p role="alert" className="w-full text-destructive">{errorText(create.error)}</p>}
        </form>
      )}
      {error && <p role="alert" className="text-destructive">{errorText(error)}</p>}
      {deleting && (
        <Modal
          open
          onClose={() => setDeleting(undefined)}
          title={`Delete sticky sandbox ${deleting.name}?`}
          size="sm"
          footer={
            <div className="flex items-center justify-end gap-2">
              <Button variant="outline" onClick={() => setDeleting(undefined)}>Cancel</Button>
              <Button variant="destructive" onClick={() => remove.mutate(deleting)} loading={remove.isPending}>Delete sandbox</Button>
            </div>
          }
        >
          <div className="flex flex-col gap-2 text-sm">
            <p>Gavel deletes its environment, and the caches in it.</p>
            {endedRuns(deleting) && <p>{endedRuns(deleting)}</p>}
            {remove.error && <p role="alert" className="text-destructive">{errorText(remove.error)}</p>}
          </div>
        </Modal>
      )}
    </section>
  );
}
