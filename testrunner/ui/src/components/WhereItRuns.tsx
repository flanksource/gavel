import { useState } from 'react';
import { AccordionList, Button } from '@flanksource/clicky-ui/components';
import { AnsiHtml, Badge, Icon, type BadgeTone, type StaticIconComponent } from '@flanksource/clicky-ui/data';
import {
  UiCloudUpload,
  UiError,
  UiHourglass,
  UiPass,
  UiPlayCircle,
  UiRefresh,
  UiSkipCircle,
} from '@flanksource/clicky-ui/icons';
import { announcement, formatElapsed, isActive, placeInLine, runnerLines, type RouteView, type RunnerLine, type RunnerState, type RunPlacement } from '../remoteWork';
import type { RemoteWork, Route } from '../types';
import { TraceLink, UseFacts } from './UseFacts';

const STATES: Record<RunnerState, { label: string; tone: BadgeTone; icon: StaticIconComponent }> = {
  queued: { label: 'Queued', tone: 'warning', icon: UiHourglass },
  preparing: { label: 'Preparing', tone: 'info', icon: UiCloudUpload },
  running: { label: 'Running', tone: 'info', icon: UiPlayCircle },
  done: { label: 'Done', tone: 'success', icon: UiPass },
  failed: { label: 'Failed', tone: 'danger', icon: UiError },
  replaced: { label: 'Placed again', tone: 'neutral', icon: UiRefresh },
  unused: { label: 'Not used', tone: 'neutral', icon: UiSkipCircle },
  cancelled: { label: 'Cancelled', tone: 'neutral', icon: UiSkipCircle },
};

function StateBadge({ state }: { state: RunnerState }) {
  const { label, tone, icon } = STATES[state];
  return <Badge tone={tone} size="xs" icon={icon} className="shrink-0">{label}</Badge>;
}

const elapsedSince = (since: string | undefined, now: number): string | undefined =>
  since ? formatElapsed(now - Date.parse(since)) : undefined;

/** Stands in for the run summary while everything waits, which would otherwise read 0%. */
export function WaitingBadge({ work, now }: { work: RemoteWork; now: number }) {
  const label = work.state === 'queued' ? 'Waiting' : 'Preparing';
  return (
    // A narrow header has no room for it, and the strip above says the same there.
    <Badge tone="warning" size="sm" icon={UiHourglass} className="shrink-0 tabular-nums max-sm:hidden!">
      {`${label} · ${formatElapsed(now - Date.parse(work.since))}`}
    </Badge>
  );
}

// On a narrow screen the sentence takes a second line of its own rather than being cut off.
function LineHeader({ line, now }: { line: RunnerLine; now: number }) {
  const time = line.duration === undefined ? elapsedSince(line.since, now) : formatElapsed(line.duration);
  const place = placeInLine(line.queue);
  return (
    <span className="flex min-w-0 flex-1 flex-wrap items-center gap-x-2 gap-y-0.5 text-xs">
      <StateBadge state={line.state} />
      <span className="min-w-0 truncate font-medium">{line.name}</span>
      <span className="min-w-0 flex-1 basis-0 truncate text-muted-foreground max-sm:order-last max-sm:basis-full! max-sm:whitespace-normal!" title={line.message}>
        {line.message}
      </span>
      <UseFacts usage={line.usage} ai={line.ai} className="max-sm:order-last max-sm:basis-full!" />
      <span className="ml-auto flex shrink-0 items-center gap-2 tabular-nums text-muted-foreground">
        {place && <span>{place}</span>}
        {time && <span>{time}</span>}
      </span>
    </span>
  );
}

function routeError(route: Route): string {
  if (route.outcome === 'busy') return 'Was busy';
  return route.outcome === 'lost' ? 'Connection lost' : 'Error';
}

function Units({ view }: { view: RouteView }) {
  const [shown, setShown] = useState(false);
  const noun = view.route.kind === 'lint' ? 'paths' : 'packages';
  return (
    <div>
      <Button type="button" variant="ghost" size="sm" aria-expanded={shown} onClick={() => setShown(!shown)}>
        {shown ? `Hide ${noun}` : `Show ${noun}`}
      </Button>
      {shown && (
        <ul className="max-h-40 overflow-y-auto pl-2 font-mono">
          {view.units.map(unit => <li key={unit} className="break-all">{unit}</li>)}
        </ul>
      )}
    </div>
  );
}

function RouteDetail({ view, name, now, traces }: { view: RouteView; name: string; now: number; traces: Record<string, string> }) {
  const { route, work } = view;
  const time = elapsedSince(route.started, route.finished ? Date.parse(route.finished) : now);
  const place = placeInLine(work?.queue);
  return (
    <li className="flex flex-col gap-1 rounded border border-border bg-card px-2 py-1">
      <div className="flex flex-wrap items-center gap-x-2 gap-y-0.5">
        <span className="font-medium">{name}</span>
        <span>{view.what}</span>
        <StateBadge state={view.state} />
        {time && <span className="ml-auto tabular-nums text-muted-foreground">{time}</span>}
      </div>
      {work && isActive(work) && <p className="break-words">{work.message}{place ? ` (${place})` : ''}</p>}
      {work && <WorkUse work={work} name={`${name}, ${view.what}`} trace={traces[work.id]} />}
      {route.reason && (
        <p className="break-words text-muted-foreground">Why here: <span className="text-foreground">{route.reason}</span></p>
      )}
      {route.error && (
        <p className={route.outcome === 'failed' ? 'break-words text-red-700 dark:text-red-300' : 'break-words text-muted-foreground'}>
          {routeError(route)}: <AnsiHtml as="span" text={route.error} className="whitespace-pre-wrap break-words" />
        </p>
      )}
      {view.units.length > 0 && <Units view={view} />}
    </li>
  );
}

function WorkUse({ work, name, trace }: { work: RemoteWork; name: string; trace: string | undefined }) {
  if (!work.usage && !work.ai?.length && !trace) return null;
  return (
    <div className="flex flex-wrap items-center gap-x-3 gap-y-0.5">
      <UseFacts usage={work.usage} ai={work.ai} />
      {trace && <TraceLink url={trace} what={name} />}
    </div>
  );
}

function LineDetail({ line, now }: { line: RunnerLine; now: number }) {
  return (
    <div className="flex flex-col gap-1 text-xs">
      {line.work.map(work => (
        <div key={work.id}>
          <p className="break-words">{work.kind === 'lint' ? 'Lint' : 'Test'} · {work.message}</p>
          {work.job && <p className="break-all text-muted-foreground">Job {work.job}</p>}
          <WorkUse work={work} name={`${line.name}, ${work.kind}`} trace={line.traces[work.id]} />
        </div>
      ))}
      {line.routes.length > 0 && (
        <ul className="flex flex-col gap-1">
          {line.routes.map(view => <RouteDetail key={view.route.id} view={view} name={line.name} now={now} traces={line.traces} />)}
        </ul>
      )}
    </div>
  );
}

/** The way to what a line's work does in detail, beside its header, which is a button. */
function LineTrace({ line, onOpenProcesses }: { line: RunnerLine; onOpenProcesses: (() => void) | undefined }) {
  if (line.runner === 'local') {
    return onOpenProcesses && (
      <Button type="button" variant="link" size="sm" className="h-auto shrink-0 p-0 text-xs" title="What ran on this machine, on the Processes tab" onClick={onOpenProcesses}>
        Processes
      </Button>
    );
  }
  const traces = Object.values(line.traces);
  // Of several jobs, each has its own link in the open line.
  return traces.length === 1 && <TraceLink url={traces[0]} what={line.name} />;
}

/**
 * Where the run's work is: one line per runner, expandable into its routes.
 * Renders nothing for a run without remote work or routes. onOpenProcesses opens
 * what ran on this machine, on a page that has it.
 */
export function WhereItRuns({ snapshot, now, onOpenProcesses }: { snapshot: RunPlacement; now: number; onOpenProcesses?: (() => void) | undefined }) {
  // By runner, not by row: a runner that appears later must not move the open panel.
  const [open, setOpen] = useState<string | null>(null);
  const lines = runnerLines(snapshot);
  if (lines.length === 0) return null;
  const openIndex = lines.findIndex(line => line.runner === open);
  return (
    <section aria-label="Where this runs" className="flex max-h-[45vh] shrink-0 flex-col gap-1 overflow-y-auto border-b border-border px-density-3 py-density-2">
      <h2 className="text-xs font-medium uppercase tracking-wide text-muted-foreground">Where this runs</h2>
      <p role="status" aria-live="polite" className="sr-only">{announcement(lines)}</p>
      {/* shrink-0: the section scrolls; the list must not be squeezed inside it. */}
      <AccordionList
        items={lines}
        readOnly
        density="compact"
        idPrefix="runner"
        className="shrink-0"
        expanded={openIndex < 0 ? null : openIndex}
        onExpandedChange={index => setOpen(index === null ? null : lines[index].runner)}
        renderHeader={({ item }) => <LineHeader line={item} now={now} />}
        renderMeta={({ item }) => <LineTrace line={item} onOpenProcesses={onOpenProcesses} />}
        renderBody={({ item }) => <LineDetail line={item} now={now} />}
      />
    </section>
  );
}

export function WaitingForRunner({ work }: { work: RemoteWork }) {
  return (
    <div>
      <Icon icon={UiHourglass} className="text-3xl text-muted-foreground" />
      <p className="mt-2">{work.message}</p>
    </div>
  );
}
