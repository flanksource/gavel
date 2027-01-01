// The Runs tab of a hosted organization: its sandbox runs (push checks and agent runs) newest
// first in a list, and the selected run's details, why it failed, its time against its timeout,
// its log and its spec.
import { type ComponentPropsWithoutRef, useMemo, useState } from 'react';
import { useQuery } from '@tanstack/react-query';
import { Button, CopyButton, SegmentedControl, SplitPane, Tabs } from '@flanksource/clicky-ui/components';
import { RowAge } from './PRRow';
import { dashboardSplit, EmptyPane } from './DashboardLayout';
import { JsonView, LogViewer, StatusDot, Timestamp } from '@flanksource/clicky-ui/data';
import { UiPlayCircle } from '@flanksource/clicky-ui/icons';
import { fetchJSON, queryKeys, responseError } from '../query';
import { HIDDEN_PROJECTS_FILTER } from './todos/todoQueries';
import { useNow } from '../useNow';
import { TestRunResults } from './tests/TestRunResults';
import type { RunSnapshot } from './tests/types';

export interface SandboxRun {
  id: string;
  kind: string;
  status: string;
  // statusMessage says why the run waits, or why it was refused or failed before it ran.
  statusMessage?: string;
  exitCode?: number;
  ref?: string;
  sha?: string;
  repo?: string;
  repoId?: string;
  user?: string;
  todoId?: string;
  todoTitle?: string;
  backend: string;
  hasLog: boolean;
  createdAt: string;
  startedAt?: string;
  finishedAt?: string;
  // backendRef names the run's job in its backend.
  backendRef?: string;
  template?: string;
  cpuMillicores?: number;
  memoryBytes?: number;
  // spec's models name first the one an agent run's step calls; requested is what the step asked
  // for when its key doesn't enable it, and droppedFallbacks the step's fallbacks no key enables.
  spec?: { args?: string[]; cell?: string; step?: string; pr?: string; models?: string[]; requested?: string; droppedFallbacks?: string[]; [key: string]: unknown };
  // timeoutSeconds is the longest the run may work.
  timeoutSeconds?: number;
  // lost marks a run still recorded as running past its lifetime: its job can no longer report.
  lost?: boolean;
  // events are what happened to the run, oldest first.
  events?: RunEvent[];
  // phase is the status the run is shown with, which its events refine: waiting for worker,
  // starting, rejected, failed to assign or failed to start, else status (sandbox.RunPhase).
  phase?: string;
  // resultRuns are the IDs of the gavel results the run uploaded, oldest first, served by
  // /api/projects/{repo}/ci-runs/{id}.
  resultRuns?: string[];
}

// RunEvent is one thing that happened to a run. source is gavel, whose kind is the status the run
// moved to, waiting/stopping, or what captain reported of the run's environment (created, deleted,
// …), or substrate, whose kind is what it reported of the run's sandbox (assigned, suspended, …).
export interface RunEvent {
  id: string;
  at: string;
  source: string;
  kind: string;
  message: string;
  // data are the event's details, such as the environment's name or the worker it was placed on.
  data?: Record<string, unknown>;
}

export const kindLabels: Record<string, string> = { 'push-check': 'Push check', agent: 'Agent run', test: 'Test', lint: 'Lint' };

type DotStatus = 'success' | 'error' | 'warning' | 'info';

const statusDots: Record<string, DotStatus> = { succeeded: 'success', failed: 'error', provisioning: 'info', running: 'info', cancelled: 'warning' };

// A run is active while it waits for room, for its sandbox, or runs.
const activeStatuses = ['queued', 'provisioning', 'running'];

function isActive(run: SandboxRun): boolean {
  return !run.lost && activeStatuses.includes(run.status);
}

// While a run is queued or running the list refreshes, so its status and log follow it.
const activeRefreshMs = 5000;

export function runStatus(run: SandboxRun): string {
  if (run.lost) return 'lost';
  const status = run.phase || run.status;
  return run.status === 'failed' && run.exitCode !== undefined ? `${status} (exit ${run.exitCode})` : status;
}

function runDot(run: SandboxRun): DotStatus | undefined {
  return run.lost ? 'warning' : statusDots[run.status];
}

// formatSeconds is a duration the way people read it: 45s, 12m 3s, 3h 20m, 3d 21h.
export function formatSeconds(total: number): string {
  const s = Math.max(0, Math.floor(total));
  if (s < 60) return `${s}s`;
  if (s < 3600) return `${Math.floor(s / 60)}m ${s % 60}s`;
  if (s < 86400) return `${Math.floor(s / 3600)}h ${Math.floor((s % 3600) / 60)}m`;
  return `${Math.floor(s / 86400)}d ${Math.floor((s % 86400) / 3600)}h`;
}

function seconds(from: string, to: string | number): number {
  return (new Date(to).getTime() - new Date(from).getTime()) / 1000;
}

function branch(ref?: string): string {
  return ref?.replace(/^refs\/heads\//, '') ?? '';
}

async function fetchRunLog(id: string, signal: AbortSignal): Promise<string> {
  const response = await fetch(`/api/sandbox-runs/${encodeURIComponent(id)}/log`, { signal });
  if (!response.ok) {
    const body = await response.text();
    let payload: unknown = body;
    try {
      payload = JSON.parse(body);
    } catch {
      // Not JSON: responseError reports the status.
    }
    throw new Error(responseError(payload, response.status));
  }
  return response.text();
}

// useSandboxRuns loads the organization's runs, or only those the query selects, refreshing while
// any is queued or running.
export function useSandboxRuns(query: { todo?: string; id?: string; exclude?: string } = {}, enabled = true) {
  const search = new URLSearchParams(query).toString();
  return useQuery({
    queryKey: queryKeys.sandboxRuns(search),
    queryFn: ({ signal }) => fetchJSON<SandboxRun[]>({
      url: search ? `/api/sandbox-runs?${search}` : '/api/sandbox-runs',
      signal,
      context: query.todo ? `load the sandbox runs of todo ${query.todo}` : 'load sandbox runs',
    }),
    enabled,
    refetchInterval: query => (query.state.data ?? []).some(isActive) ? activeRefreshMs : false,
  });
}

type RunFilter = 'all' | 'active' | 'failed';

function matchesFilter(run: SandboxRun, filter: RunFilter): boolean {
  if (filter === 'active') return isActive(run);
  if (filter === 'failed') return run.status === 'failed' || !!run.lost;
  return true;
}

// Elapsed is a run's time so far, or how long it has been queued: fixed once it ends, ticking until then.
function Elapsed({ run, separated }: { run: SandboxRun; separated: boolean }) {
  const now = useNow();
  const from = run.startedAt ?? (run.status === 'queued' ? run.createdAt : undefined);
  if (run.lost || !from) return null;
  return <>{separated && ' · '}<span className="tabular-nums">{formatSeconds(seconds(from, run.finishedAt ?? now))}</span></>;
}

// runRowClass lays out a run's row: its dot, what ran and its age, then a line of details.
export const runRowClass = 'grid w-full grid-cols-[1.25rem_minmax(0,1fr)_auto] items-center gap-x-2 gap-y-1 py-2 text-left text-sm hover:bg-muted focus-visible:outline-2 focus-visible:outline-primary aria-selected:bg-primary/10 [&>:first-child]:row-span-2 [&>:first-child]:justify-self-center';

export function RunRow({ run, inProject, ...button }: ComponentPropsWithoutRef<'button'> & { run: SandboxRun; inProject?: boolean }) {
  const dot = runDot(run);
  const at = inProject ? run.startedAt ?? run.createdAt : run.createdAt;
  return (
    <button
      type="button"
      {...button}
      className={runRowClass}
    >
      {dot ? <StatusDot status={dot} size="sm" /> : <span className="size-2 rounded-full bg-muted-foreground/40" />}
      <span className="truncate">
        <span className="font-medium">{kindLabels[run.kind] ?? run.kind}</span>
        {run.spec?.cell && <span className="font-mono"> {run.spec.cell}</span>}
        <span className="text-muted-foreground">{inProject ? ` · ${branch(run.ref)} · ${runStatus(run)}` : ` ${run.repo ?? ''}`}</span>
      </span>
      <span className="text-xs text-muted-foreground"><RowAge iso={at} title={new Date(at).toLocaleString()} /></span>
      <span className="col-start-2 col-end-4 truncate text-xs text-muted-foreground">
        {inProject ? run.user : (
          <>
            <span className="font-mono">{branch(run.ref)}{run.sha ? `@${run.sha.slice(0, 7)}` : ''}</span>
            {' · '}<span className={run.lost ? 'text-amber-600' : ''}>{runStatus(run)}</span>
          </>
        )}
        <Elapsed run={run} separated={!inProject || !!run.user} />
      </span>
    </button>
  );
}

function RunList({ shown, total, selectedId, onSelect, filter, onFilter }: {
  shown: SandboxRun[];
  total: number;
  selectedId: string;
  onSelect: (id: string) => void;
  filter: RunFilter;
  onFilter: (filter: RunFilter) => void;
}) {
  const step = (from: number, by: number) => {
    const next = shown[Math.min(shown.length - 1, Math.max(0, from + by))];
    if (!next) return;
    onSelect(next.id);
    document.querySelector<HTMLElement>(`[data-run-id="${next.id}"]`)?.focus();
  };

  return (
    <div className="run-queue flex h-full min-h-0 flex-col">
      <div className="run-filters px-4 py-2">
        <h1 className="hidden">Runs</h1>
        <SegmentedControl<RunFilter>
          aria-label="Show runs"
          value={filter}
          onChange={onFilter}
          options={[
            { id: 'all', label: `All ${total}` },
            { id: 'active', label: 'Active' },
            { id: 'failed', label: 'Failed' },
          ]}
        />
      </div>
      <div role="listbox" aria-label="Runs" className="min-h-0 flex-1 overflow-y-auto">
        {shown.length === 0 && <EmptyPane icon={UiPlayCircle}>{total === 0 ? 'No sandbox runs yet. Pushes and hosted agent runs show up here.' : 'No runs match.'}</EmptyPane>}
        {shown.map((run, i) => (
          <RunRow
            key={run.id}
            run={run}
            role="option"
            data-run-id={run.id}
            aria-selected={run.id === selectedId}
            onClick={() => onSelect(run.id)}
            onKeyDown={e => {
              if (e.key === 'ArrowDown' || e.key === 'j') { e.preventDefault(); step(i, 1); }
              if (e.key === 'ArrowUp' || e.key === 'k') { e.preventDefault(); step(i, -1); }
            }}
          />
        ))}
      </div>
    </div>
  );
}

const lostReason = 'Still recorded as running past its timeout and the time it had to report back: its job is gone and its record was never closed.';

// reason is the one line under a run's status that says why it waits or how it ended.
function reason(run: SandboxRun): string | undefined {
  if (run.lost) return lostReason;
  if (run.status === 'failed' || run.status === 'cancelled') {
    if (run.statusMessage) return run.statusMessage;
    return run.exitCode !== undefined ? `The job exited with code ${run.exitCode}; the errors are in its log.` : undefined;
  }
  if (run.status === 'queued') return run.statusMessage || undefined;
  return undefined;
}

function formatSize(run: SandboxRun): string {
  const parts = [
    run.cpuMillicores ? `${run.cpuMillicores / 1000} CPU` : '',
    run.memoryBytes ? `${+(run.memoryBytes / 2 ** 30).toFixed(1)} GiB` : '',
  ].filter(Boolean);
  return parts.join(' · ');
}

const errorLine = /\b(error|err|fail(ed|ure)?|panic|fatal)\b|^--- FAIL|exit status [1-9]/i;

function RunLog({ run }: { run: SandboxRun }) {
  const [errorsOnly, setErrorsOnly] = useState(false);
  const log = useQuery({
    queryKey: [...queryKeys.sandboxRunLog(run.id), run.status],
    queryFn: ({ signal }) => fetchRunLog(run.id, signal),
    retry: false,
  });
  const shown = useMemo(
    () => (errorsOnly && log.data ? log.data.split('\n').filter(line => errorLine.test(line)).join('\n') : log.data),
    [errorsOnly, log.data],
  );

  if (log.error) {
    return <p className="text-xs text-muted-foreground">{isActive(run) ? 'The log is kept once the run ends. ' : ''}{log.error.message}</p>;
  }
  if (log.data === undefined) return <p className="text-xs text-muted-foreground">Loading the log…</p>;
  const download = () => {
    const url = URL.createObjectURL(new Blob([log.data!], { type: 'text/plain' }));
    const link = Object.assign(document.createElement('a'), { href: url, download: `run-${run.id}.log` });
    link.click();
    URL.revokeObjectURL(url);
  };
  // With maxHeight the viewer renders every line and scrolls, yet it still offers "Show more" past
  // collapsedLines, so no count may trigger it.
  return (
    <div className="flex flex-1 flex-col gap-2">
      <div className="flex items-center justify-between gap-2">
        <SegmentedControl
          aria-label="Log lines"
          size="sm"
          value={errorsOnly ? 'errors' : 'all'}
          onChange={id => setErrorsOnly(id === 'errors')}
          options={[{ id: 'all', label: 'All lines' }, { id: 'errors', label: 'Errors' }]}
        />
        <Button variant="outline" size="sm" onClick={download}>Download</Button>
      </div>
      <div role="log" className="relative min-h-[60vh] flex-1 md:min-h-80">
        {shown ? <LogViewer logs={shown} collapsedLines={Infinity} maxHeight="none" variant="terminal" className="absolute inset-0 flex flex-col [&>pre]:mt-0 [&>pre]:min-h-0 [&>pre]:flex-1" /> : <p className="text-xs text-muted-foreground">No error lines in this log.</p>}
      </div>
    </div>
  );
}

const eventDots: Record<string, DotStatus> = { ...statusDots, waiting: 'info', stopping: 'warning', assigned: 'info' };

// RunEventChain shows what happened to a run as a chain of badges, oldest first, with the time
// between each; a run still active ends in the time since its last event. Clicking a badge shows
// its message under the chain, and its details when it has any; the run's reason line already
// says how it ended.
export function RunEventChain({ run }: { run: SandboxRun }) {
  const now = useNow();
  const events = run.events ?? [];
  const [picked, setPicked] = useState<string>();
  if (events.length === 0) return null;
  const event = events.find(item => item.id === picked);
  const gap = (from: string, to: string | number) => (
    <span className="flex items-center gap-0.5 px-0.5 text-[11px] tabular-nums text-muted-foreground">
      +{formatSeconds(seconds(from, to))}<span aria-hidden>›</span>
    </span>
  );
  return (
    <div className="flex flex-col gap-1.5">
      <ol aria-label="Run events" className="flex flex-wrap items-center gap-y-1 text-xs">
        {events.map((e, i) => (
          <li key={e.id} className="flex items-center">
            {i > 0 && gap(events[i - 1].at, e.at)}
            <button
              type="button"
              aria-pressed={e === event}
              onClick={() => setPicked(e === event ? undefined : e.id)}
              title={e.message}
              className={`flex items-center gap-1.5 rounded-full px-2 py-0.5 ring-1 ring-inset ring-border hover:bg-muted focus-visible:outline-2 focus-visible:outline-primary ${e === event ? 'bg-muted' : ''}`}
            >
              {eventDots[e.kind] ? <StatusDot status={eventDots[e.kind]} size="sm" /> : <span className="size-2 rounded-full bg-muted-foreground/40" />}
              {e.kind}
              {e.source !== 'gavel' && <span className="text-[11px] text-muted-foreground">{e.source}</span>}
            </button>
          </li>
        ))}
        {isActive(run) && <li className="flex items-center">{gap(events[events.length - 1].at, now)}<span className="text-[11px] text-muted-foreground">now</span></li>}
      </ol>
      {event && <p className="text-xs text-muted-foreground">
        <span className="text-foreground">{event.kind}</span> <Timestamp value={event.at} format="short" />: <span className="break-words">{event.message || '—'}</span>
      </p>}
      {event?.data && Object.keys(event.data).length > 0 && (
        <section aria-label={`${event.kind} details`} className="text-xs">
          <JsonView data={event.data} defaultOpenDepth={1} />
        </section>
      )}
    </div>
  );
}

// RunResults shows the gavel results a run uploaded, with a picker when it uploaded several.
function RunResults({ run, resultRuns }: { run: SandboxRun; resultRuns: string[] }) {
  const [choice, setPicked] = useState<string>();
  const picked = choice && resultRuns.includes(choice) ? choice : resultRuns[resultRuns.length - 1];
  const project = run.repo ?? '';
  const results = useQuery({
    queryKey: ['ci-runs', project, picked],
    queryFn: ({ signal }) => fetchJSON<RunSnapshot>({
      url: `/api/projects/${encodeURIComponent(project)}/ci-runs/${encodeURIComponent(picked)}`,
      signal,
      context: `load the results of run ${run.id}`,
    }),
  });
  return (
    <div className="flex flex-col gap-2">
      {resultRuns.length > 1 && (
        <SegmentedControl
          aria-label="Results"
          size="sm"
          value={picked}
          onChange={setPicked}
          options={resultRuns.map(id => ({ id, label: id }))}
        />
      )}
      {results.error && <p role="alert" className="text-red-600">{results.error.message}</p>}
      {!results.data && !results.error && <p className="text-muted-foreground">Loading results…</p>}
      {results.data && (
        <div className="h-[70vh] min-h-0 rounded border border-border">
          <TestRunResults
            snapshot={results.data}
            done
            runKey={picked}
            projectName={project}
            projectDir={run.repoId ? `repo:${run.repoId}` : ''}
          />
        </div>
      )}
    </div>
  );
}

function RunDetail({ run }: { run: SandboxRun }) {
  const resultRuns = run.resultRuns ?? [];
  const [selectedTab, setTab] = useState<string>();
  const tab = selectedTab === 'results' && !resultRuns.length ? 'log' : selectedTab ?? (resultRuns.length ? 'results' : 'log');
  const why = reason(run);
  const args = run.spec?.args?.join(' ');

  return (
    <div className="flex min-h-full flex-col gap-4 p-4 text-sm md:p-8">
      <header className="flex items-start justify-between gap-2">
        <div className="min-w-0 flex-1">
          <div className="flex items-center gap-2">
            {runDot(run) && <StatusDot status={runDot(run)!} label={runStatus(run)} />}
            {!runDot(run) && <span className="text-muted-foreground">{runStatus(run)}</span>}
            <h2 className="break-words text-xl font-semibold tracking-tight">{kindLabels[run.kind] ?? run.kind} · {run.repo}</h2>
          </div>
          {why && <p title={why} className={`mt-0.5 truncate text-xs ${run.status === 'failed' || run.lost ? 'text-red-700' : 'text-muted-foreground'}`}>{why}</p>}
          <p className="mt-0.5 text-xs text-muted-foreground">
            <span className="font-mono">{branch(run.ref)}{run.sha ? `@${run.sha.slice(0, 7)}` : ''}</span>
            {run.user ? ` · by ${run.user}` : ''}
          </p>
        </div>
        <CopyButton value={run.id} label="Copy run ID" />
      </header>

      <RunEventChain run={run} />

      <dl className="grid grid-cols-2 gap-x-6 gap-y-2 text-xs sm:grid-cols-3 xl:grid-cols-4">
        {[
          { label: 'Created', value: <Timestamp value={run.createdAt} format="short" /> },
          { label: 'Started', value: run.startedAt ? <Timestamp value={run.startedAt} format="short" /> : '—' },
          { label: 'Finished', value: run.finishedAt ? <Timestamp value={run.finishedAt} format="short" /> : '—' },
          { label: 'Size', value: formatSize(run) },
          { label: 'Timeout', value: run.timeoutSeconds ? formatSeconds(run.timeoutSeconds) : undefined },
          { label: 'Template', value: run.template, mono: true },
          { label: 'Backend', value: run.backend },
          { label: 'Job', value: run.backendRef, mono: true },
          { label: 'Test cell', value: run.spec?.cell, mono: true },
          { label: 'Args', value: args, mono: true },
          { label: 'Step', value: run.spec?.step },
          { label: 'Model', value: run.kind === 'agent' && run.spec?.models?.[0] && (run.spec.requested
            ? `${run.spec.models[0]}, in place of ${run.spec.requested}, which its key doesn't enable`
            : run.spec.models[0]) },
          { label: 'Fallbacks dropped', value: run.spec?.droppedFallbacks?.length && `${run.spec.droppedFallbacks.join(', ')}, which no LLM token enables` },
          { label: 'Todo', value: run.todoTitle },
          { label: 'PR', value: run.spec?.pr && <a className="text-primary hover:underline" href={run.spec.pr} target="_blank" rel="noreferrer">{run.spec.pr.replace(/^https:\/\/github\.com\//, '')}</a> },
        ].filter(item => item.value).map(item => (
          <div key={item.label} className="min-w-0">
            <dt className="text-muted-foreground">{item.label}</dt>
            <dd className={`truncate ${item.mono ? 'font-mono' : ''}`} title={typeof item.value === 'string' ? item.value : undefined}>{item.value}</dd>
          </div>
        ))}
      </dl>

      <div className="flex flex-1 flex-col gap-3">
        <Tabs
          tabs={[...(resultRuns.length > 0 ? [{ id: 'results', label: 'Results' }] : []), { id: 'log', label: 'Log' }, { id: 'spec', label: 'Spec' }]}
          value={tab}
          onChange={setTab}
        />
        {tab === 'results' && resultRuns.length > 0
          ? <RunResults run={run} resultRuns={resultRuns} />
          : tab === 'spec' ? <JsonView data={run.spec ?? {}} defaultOpenDepth={2} /> : <RunLog run={run} />}
      </div>
    </div>
  );
}

export function RunsView({ selectedId, onSelect, mobile }: { selectedId: string; onSelect: (id: string) => void; mobile?: boolean }) {
  const runs = useSandboxRuns({ exclude: HIDDEN_PROJECTS_FILTER });
  const [filter, setFilter] = useState<RunFilter>('all');
  const listed = (runs.data ?? []).find(run => run.id === selectedId);
  // A link, such as a GitHub check's, opens its run even when the list leaves it out.
  const linked = useSandboxRuns({ id: selectedId }, !!selectedId && !!runs.data && !listed);
  const selected = listed ?? linked.data?.find(run => run.id === selectedId);
  const changeFilter = (next: RunFilter) => {
    setFilter(next);
    if (selected && !matchesFilter(selected, next)) onSelect('');
  };

  if (runs.error) return <p role="alert" className="p-4 text-sm text-red-600">{runs.error.message}</p>;
  if (!runs.data) return <p className="p-4 text-sm text-muted-foreground">Loading runs…</p>;
  const shown = runs.data.filter(run => matchesFilter(run, filter));
  const list = <RunList shown={shown} total={runs.data.length} selectedId={selectedId} onSelect={onSelect} filter={filter} onFilter={changeFilter} />;
  const detail = selected && matchesFilter(selected, filter)
    ? <RunDetail key={selected.id} run={selected} />
    : <EmptyPane icon={UiPlayCircle}>{selectedId && !selected ? (linked.isFetching ? 'Loading run…' : 'This run was not found') : 'Select a run'}</EmptyPane>;
  if (mobile) return selectedId ? <div className="h-full overflow-y-auto">{detail}</div> : list;
  return (
    <SplitPane
      className="h-full min-h-0"
      defaultSplit={dashboardSplit}
      minLeft={18}
      minRight={40}
      leftClass="border-r border-border"
      left={list}
      right={<div className="h-full overflow-y-auto">{detail}</div>}
    />
  );
}
