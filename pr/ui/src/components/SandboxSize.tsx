// An organization's sandbox size: the CPU and memory each of its substrate environments gets, the
// default it falls back to, and a form for whoever may set it or return it to the default.
import { useState, type ReactNode } from 'react';
import { useMutation, useQuery, useQueryClient, type QueryKey } from '@tanstack/react-query';
import { Button } from '@flanksource/clicky-ui/components';
import { UiChip, UiMemoryStick } from '@flanksource/clicky-ui/icons';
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
  // The settings rows show the current size in the inputs. The platform's inline form
  // shows it separately and starts empty.
  layout?: 'settings' | 'inline';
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
export function SandboxSizeEditor<T extends PlatformSandboxSize>({ className, layout = 'inline', header, url, queryKey, canEdit, notes, hideWithoutSizes, changes = [] }: SandboxSizeEditorProps<T>) {
  const settings = layout === 'settings';
  const inputClass = settings
    ? 'ml-auto h-8 w-24 rounded-lg bg-muted px-2 text-right text-sm font-medium! tabular-nums focus-visible:outline-primary'
    : 'w-28 rounded border border-border bg-background px-2 py-1 text-sm tabular-nums';
  const queryClient = useQueryClient();
  const sandboxSize = useQuery({
    queryKey,
    queryFn: ({ signal }) => fetchJSON<T>({ url, signal, context: 'load the organization\'s sandbox size' }),
    retry: false,
  });
  const data = sandboxSize.data;
  const current = data?.size ?? data?.default;
  const [cpuDraft, setCPU] = useState<string>();
  const [memoryDraft, setMemory] = useState<string>();
  const cpu = cpuDraft ?? (settings && current ? String(current.cpuMillicores / 1000) : '');
  const memory = memoryDraft ?? (settings && current ? String(current.memoryBytes / gib) : '');
  const stored = (data: T) => {
    if (settings) {
      setCPU(undefined);
      setMemory(undefined);
    }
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
  const error = sandboxSize.error ?? save.error ?? reset.error;
  const entered = cpu && memory ? { cpu: Number(cpu), memory: Number(memory) } : null;
  const changed = entered && (!settings || Math.round(entered.cpu * 1000) !== current?.cpuMillicores || Math.round(entered.memory * gib) !== current?.memoryBytes);
  const pending = save.isPending || reset.isPending;

  return (
    <section className={className}>
      {header}
      {data && (
        <>
          {current && <p className={settings && canEdit(data) ? 'sr-only' : undefined}>{`${sizeName(current)} per environment, ${data.size ? 'set for this organization' : 'the default'}`}</p>}
          {data.size && data.default && <p className="text-xs text-muted-foreground">{`The default is ${sizeName(data.default)}.`}</p>}
          {data.defaultError && <p className="text-xs text-muted-foreground">{`gavel couldn't read the default: ${data.defaultError}`}</p>}
          {!settings && canEdit(data) && (
            <p className="text-xs text-muted-foreground">
              A new size rebuilds the organization's sticky sandboxes, so their caches start empty, before their next run.
            </p>
          )}
          {canEdit(data) && (
            <form className={settings ? undefined : 'flex flex-wrap items-end gap-3'} onSubmit={event => {
              event.preventDefault();
              if (changed && !pending) save.mutate();
            }}>
              <label className={settings ? 'flex items-center gap-3 border-b border-border pb-3 font-medium' : 'flex flex-col gap-1'}>
                {settings && <UiChip className="size-4 text-muted-foreground" />}
                <span className="text-sm font-medium">CPU (cores)</span>
                <input className={inputClass} type="number" min="0.1" step="0.1" disabled={pending} value={cpu} onChange={event => setCPU(event.target.value)} />
              </label>
              <label className={settings ? 'flex items-center gap-3 py-3 font-medium' : 'flex flex-col gap-1'}>
                {settings && <UiMemoryStick className="size-4 text-muted-foreground" />}
                <span className="text-sm font-medium">Memory (GiB)</span>
                <input className={inputClass} type="number" min="0.25" step="0.25" disabled={pending} value={memory} onChange={event => setMemory(event.target.value)} />
              </label>
              <div className={settings ? 'mt-2 flex flex-wrap items-center gap-4' : 'contents'}>
                {settings && (
                  <p className={`mr-auto max-w-prose text-[13px]! ${changed || data.size ? 'text-amber-700 dark:text-amber-400' : 'text-muted-foreground'}`}>
                    Resizing rebuilds sticky sandboxes and clears their caches.
                  </p>
                )}
                <Button type="submit" disabled={pending || !changed}>Save size</Button>
                {data.size && (
                  <Button type="button" variant="ghost" disabled={pending} onClick={() => reset.mutate()}>Use the default</Button>
                )}
              </div>
            </form>
          )}
          {notes?.(data, entered)}
        </>
      )}
      {error && <p role="alert" className="text-red-600">{errorText(error)}</p>}
    </section>
  );
}
