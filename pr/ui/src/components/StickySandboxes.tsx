// The organization's sticky sandboxes: environments kept running between test and lint runs so
// their caches stay warm. Every member sees them and picks one for a run; only an admin creates and
// deletes them, since each holds its size, and counts towards the budgets, for as long as it runs.
import { useState } from 'react';
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { Button } from '@flanksource/clicky-ui/components';
import { UiTrash } from '@flanksource/clicky-ui/icons';
import { HttpError, fetchJSON, mutationJSON, queryKeys } from '../query';

export interface StickySandbox {
  id: string;
  name: string;
  status: string;
  statusMessage?: string;
  cpuMillicores?: number;
  memoryBytes?: number;
  running: boolean;
  busy: boolean;
  waiting: number;
}

export interface StickySandboxes {
  sandboxes: StickySandbox[];
  canEdit: boolean;
}

const gib = 2 ** 30;
const inputClass = 'rounded border border-border bg-background px-2 py-1 text-sm';

function figure(n: number): string {
  return String(Number(n.toFixed(1)));
}

function errorText(error: unknown): string {
  return error instanceof Error ? error.message : String(error);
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
  const state = sandbox.busy ? `in use${sandbox.waiting > 0 ? `, ${sandbox.waiting} waiting` : ''}` : sandbox.status;
  return `${size} · ${sandbox.running ? 'running' : 'not running'} · ${state}`;
}

export function StickySandboxesPanel() {
  const queryClient = useQueryClient();
  const sandboxes = useStickySandboxes();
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
      <p className="text-xs text-muted-foreground">
        A sticky sandbox stays running between test and lint runs, so they keep the Go, golangci-lint, npm and pnpm caches.
        It runs one run at a time, the rest waiting their turn, each from a fresh checkout. It counts at its full size, in
        usage and against the budgets, for as long as it runs, whether or not a run uses it.
      </p>
      {data && data.sandboxes.length === 0 && <p>No sticky sandboxes: each run gets an environment of its own.</p>}
      {data && data.sandboxes.map(sandbox => (
        <div key={sandbox.id} className="flex items-center justify-between gap-2 rounded border border-border px-3 py-1">
          <div className="flex flex-col">
            <span><span className="font-mono">{sandbox.name}</span>{` · ${sandboxSummary(sandbox)}`}</span>
            {sandbox.statusMessage && <span className="text-xs text-muted-foreground">{sandbox.statusMessage}</span>}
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
