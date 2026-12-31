// An organization's sandbox size: the CPU and memory each of its substrate environments gets, the
// default it falls back to, and a form for whoever may set it or return it to the default.
import { useState, type ReactNode } from 'react';
import { useMutation, useQuery, useQueryClient, type QueryKey } from '@tanstack/react-query';
import { Button } from '@flanksource/clicky-ui/components';
import { HttpError, fetchJSON, mutationJSON } from '../query';

export interface PlatformSize {
  cpuMillicores: number;
  memoryBytes: number;
}

// PlatformSandboxSize is the organization's own size, null without one, and the default it gets
// then; defaultError says why the default is missing.
export interface PlatformSandboxSize {
  size: PlatformSize | null;
  default?: PlatformSize;
  defaultError?: string;
}

// EnteredSize is the size typed into the form, in cores and GiB.
export interface EnteredSize {
  cpu: number;
  memory: number;
}

const gib = 2 ** 30;
const inputClass = 'w-28 rounded border border-border bg-background px-2 py-1 text-sm tabular-nums';

// figure shows n with at most two decimals.
export function figure(n: number): string {
  return String(Number(n.toFixed(2)));
}

export function sizeName(size: PlatformSize): string {
  return `${figure(size.cpuMillicores / 1000)} CPU · ${figure(size.memoryBytes / gib)} GiB`;
}

function errorText(error: unknown): string {
  return error instanceof Error ? error.message : String(error);
}

interface SandboxSizeEditorProps<T extends PlatformSandboxSize> {
  className: string;
  // header is the section's heading and what it says of the size.
  header: ReactNode;
  url: string;
  queryKey: QueryKey;
  // canEdit says whether the caller may set the size, given what the route answered.
  canEdit: (data: T) => boolean;
  // notes says more about the size, given what the route answered and the size typed in, if any.
  notes?: (data: T, entered: EnteredSize | null) => ReactNode;
  // hideWithoutSizes shows nothing on a dashboard without sandbox sizes, which answers 404,
  // rather than saying why.
  hideWithoutSizes?: boolean;
  // changes are the queries a saved size makes stale, such as the template it makes.
  changes?: QueryKey[];
}

// SandboxSizeEditor is a section showing the size url answers and, to whoever may, a form to set
// or reset it.
export function SandboxSizeEditor<T extends PlatformSandboxSize>({ className, header, url, queryKey, canEdit, notes, hideWithoutSizes, changes = [] }: SandboxSizeEditorProps<T>) {
  const queryClient = useQueryClient();
  const sandboxSize = useQuery({
    queryKey,
    queryFn: ({ signal }) => fetchJSON<T>({ url, signal, context: 'load the organization\'s sandbox size' }),
    retry: false,
  });
  const [cpu, setCPU] = useState('');
  const [memory, setMemory] = useState('');
  const stored = (data: T) => {
    queryClient.setQueryData(queryKey, data);
    return Promise.all(changes.map(key => queryClient.invalidateQueries({ queryKey: key })));
  };
  const save = useMutation({
    mutationFn: () => mutationJSON<T>({
      url, method: 'PUT', context: 'save the sandbox size',
      body: { cpuMillicores: Math.round(Number(cpu) * 1000), memoryBytes: Math.round(Number(memory) * gib) },
    }),
    onSuccess: stored,
  });
  const reset = useMutation({
    mutationFn: () => mutationJSON<T>({ url, method: 'DELETE', context: 'return to the default sandbox size' }),
    onSuccess: stored,
  });
  if (hideWithoutSizes && sandboxSize.error instanceof HttpError && sandboxSize.error.status === 404) return null;
  const data = sandboxSize.data;
  const error = sandboxSize.error ?? save.error ?? reset.error;
  const entered = cpu && memory ? { cpu: Number(cpu), memory: Number(memory) } : null;

  return (
    <section className={className}>
      {header}
      {data && (
        <>
          {data.size
            ? <p>{`${sizeName(data.size)} per environment, set for this organization`}</p>
            : data.default && <p>{`${sizeName(data.default)} per environment, the default`}</p>}
          {data.size && data.default && <p className="text-[13px] text-muted-foreground">{`The default is ${sizeName(data.default)}.`}</p>}
          {data.defaultError && <p className="text-[13px] text-muted-foreground">{`gavel couldn't read the default: ${data.defaultError}`}</p>}
          {notes?.(data, entered)}
          {canEdit(data) && (
            <>
              <p className="text-[13px] text-muted-foreground">
                A new size rebuilds the organization's sticky sandboxes, so their caches start empty, before their next run.
              </p>
              <form
                className="flex flex-wrap items-end gap-3"
                onSubmit={event => {
                  event.preventDefault();
                  save.mutate();
                }}
              >
                <label className="flex flex-col gap-1">
                  <span className="text-sm font-medium">CPU (cores)</span>
                  <input className={inputClass} type="number" min="0.1" step="0.1" value={cpu} onChange={event => setCPU(event.target.value)} />
                </label>
                <label className="flex flex-col gap-1">
                  <span className="text-sm font-medium">Memory (GiB)</span>
                  <input className={inputClass} type="number" min="0.25" step="0.25" value={memory} onChange={event => setMemory(event.target.value)} />
                </label>
                <Button type="submit" disabled={save.isPending || !cpu || !memory}>Save size</Button>
                {data.size && (
                  <Button type="button" variant="ghost" disabled={reset.isPending} onClick={() => reset.mutate()}>Use the default</Button>
                )}
              </form>
            </>
          )}
        </>
      )}
      {error && <p role="alert" className="text-red-600">{errorText(error)}</p>}
    </section>
  );
}
