// What a run's runners do, read from a snapshot's remote_work and routes.
import type { AIUsage, JobUsage, RemoteQueue, RemoteWork, RemoteWorkState, Route, Snapshot, SnapshotStatus, Test } from './types';
import { sumAI, sumUsage } from './usage';

/** The states of remote work, and those only a runner's routes can end in. */
export type RunnerState = RemoteWorkState | 'replaced' | 'unused' | 'cancelled';

/** The part of a snapshot that says where its run's work is. */
export interface RunPlacement {
  status: Pick<SnapshotStatus, 'remote_work'>;
  metadata?: { routes?: Route[]; started?: string };
  remote_traces?: Record<string, string>;
}

export interface RouteView {
  route: Route;
  state: RunnerState;
  /** The remote work carrying the route out. */
  work?: RemoteWork;
  what: string;
  units: string[];
}

export interface RunnerLine {
  runner: string;
  name: string;
  state: RunnerState;
  message: string;
  /** When the current state began; unset once the runner is finished. */
  since?: string;
  queue?: RemoteQueue;
  /** Milliseconds a finished runner took. */
  duration?: number;
  routes: RouteView[];
  /** The work that no route describes: a whole job. */
  work: RemoteWork[];
  /** What its jobs use together: those that run, or all of them once none does. */
  usage?: JobUsage;
  /** What all its work used of models. */
  ai: AIUsage[];
  /** Where the builder's dashboard shows each work, by the work's id. */
  traces: Record<string, string>;
}

type LineState = Pick<RunnerLine, 'state' | 'message' | 'since' | 'queue' | 'duration'>;

// Most telling first: a runner with one shard running and another queued is running.
const ACTIVE: RemoteWorkState[] = ['running', 'preparing', 'queued'];

const STATE_WORDS: Record<RunnerState, string> = {
  queued: 'queued', preparing: 'preparing', running: 'running', done: 'done', failed: 'failed',
  replaced: 'placed again', unused: 'not used', cancelled: 'cancelled',
};

const FINISHED_MESSAGES: Record<RunnerState, string> = {
  queued: 'Queued', preparing: 'Preparing', running: 'Running', done: 'Done', failed: 'Failed',
  replaced: 'Busy or lost: its work was placed again',
  unused: 'Lost before taking work',
  cancelled: 'Cancelled before it finished',
};

export const isActive = (work: RemoteWork): boolean => ACTIVE.includes(work.state);

export function formatElapsed(ms: number): string {
  const seconds = Math.max(0, Math.floor(ms / 1000));
  if (seconds < 60) return `${seconds}s`;
  const minutes = Math.floor(seconds / 60);
  if (minutes < 60) return seconds % 60 ? `${minutes}m ${seconds % 60}s` : `${minutes}m`;
  return minutes % 60 ? `${Math.floor(minutes / 60)}h ${minutes % 60}m` : `${minutes / 60}h`;
}

export function placeInLine(queue: RemoteQueue | undefined): string | undefined {
  if (!queue || queue.over) return undefined;
  return queue.ahead === 0 ? 'next in line' : `${queue.ahead} ahead`;
}

function targetOf(route: Route): string {
  if (!route.target) throw new Error(`route ${route.id} has no target`);
  return route.target;
}

const plural = (count: number, noun: string): string => `${count} ${noun}${count === 1 ? '' : 's'}`;

// A unit is "<kind>|<framework or linter>|<path>".
function parseUnit(unit: string): { kind: string; name: string; path: string } {
  const [kind, name, ...path] = unit.split('|');
  if (!name || path.length === 0) throw new Error(`malformed route unit ${JSON.stringify(unit)}`);
  return { kind, name, path: path.join('|') };
}

/** "18 packages" for test units, "2 linters" for lint ones. */
function countUnits(units: string[]): string {
  const parsed = units.map(parseUnit);
  const packages = new Set(parsed.filter(u => u.kind !== 'lint').map(u => u.path)).size;
  const linters = new Set(parsed.filter(u => u.kind === 'lint').map(u => u.name)).size;
  return [packages && plural(packages, 'package'), linters && plural(linters, 'linter')].filter(Boolean).join(', ');
}

function routeState(route: Route, work: RemoteWork | undefined): RunnerState {
  if (route.outcome === 'running') return work && isActive(work) ? work.state : 'running';
  if (route.outcome === 'busy' || route.outcome === 'lost') return route.units?.length ? 'replaced' : 'unused';
  return route.outcome;
}

function routeView(route: Route, work: RemoteWork | undefined): RouteView {
  const units = route.units ?? [];
  const kind = route.kind === 'lint' ? 'Lint' : 'Test';
  return {
    route,
    state: routeState(route, work),
    ...(work ? { work } : {}),
    what: units.length ? `${kind} · ${countUnits(units)}` : 'No work',
    units: units.map(parseUnit).map(u => `${u.path} (${u.name})`),
  };
}

function activeState(runner: string, work: RemoteWork[], routes: Route[]): LineState | undefined {
  const current = ACTIVE.map(state => work.find(w => w.state === state)).find(Boolean);
  if (current) {
    return { state: current.state, message: current.message, since: current.since, ...(current.queue ? { queue: current.queue } : {}) };
  }
  const running = routes.filter(r => r.outcome === 'running');
  if (running.length === 0) return undefined;
  const started = running.flatMap(r => (r.started ? [Date.parse(r.started)] : []));
  return {
    state: 'running',
    message: `Running on ${runner === 'local' ? 'this machine' : runner}`,
    ...(started.length ? { since: new Date(Math.min(...started)).toISOString() } : {}),
  };
}

function finishedState(work: RemoteWork[], routes: Route[]): RunnerState {
  if (work.some(w => w.state === 'failed') || routes.some(r => r.outcome === 'failed')) return 'failed';
  // A routed runner's connection finishes even when it ran no shard, so only its routes count.
  if (routes.length === 0 || routes.some(r => r.outcome === 'done')) return 'done';
  if (routes.some(r => r.outcome === 'cancelled')) return 'cancelled';
  return routes.some(r => r.units?.length) ? 'replaced' : 'unused';
}

// The wall time of the routes that ran; a whole job's is from the start of the run until it ended.
function finishedDuration(work: RemoteWork[], routes: Route[], runStarted: string | undefined): number | undefined {
  if (routes.length === 0) {
    return runStarted ? Math.max(...work.map(w => Date.parse(w.since))) - Date.parse(runStarted) : undefined;
  }
  const ran = routes.filter(r => r.outcome === 'done' || r.outcome === 'failed');
  const spans = ran.flatMap(r => (r.started && r.finished ? [[Date.parse(r.started), Date.parse(r.finished)]] : []));
  return spans.length ? Math.max(...spans.map(s => s[1])) - Math.min(...spans.map(s => s[0])) : undefined;
}

function finished(work: RemoteWork[], routes: Route[], runStarted: string | undefined): LineState {
  const state = finishedState(work, routes);
  const units = routes.filter(r => r.outcome === 'done' || r.outcome === 'failed').flatMap(r => r.units ?? []);
  const sentence = work.find(w => w.state === 'failed')?.message
    ?? (units.length ? countUnits(units) : routes.length ? undefined : work.at(-1)?.message);
  const duration = finishedDuration(work, routes, runStarted);
  return { state, message: sentence ?? FINISHED_MESSAGES[state], ...(duration === undefined ? {} : { duration }) };
}

function runnerLine(runner: string, work: RemoteWork[], routes: Route[], snapshot: RunPlacement): RunnerLine {
  const name = runner === 'local' ? 'This machine' : runner;
  const usage = sumUsage((work.some(isActive) ? work.filter(isActive) : work).map(w => w.usage));
  const traces = work.flatMap(w => {
    const url = snapshot.remote_traces?.[w.id];
    return url ? [[w.id, url] as const] : [];
  });
  return {
    runner,
    name,
    routes: routes.map(route => routeView(route, work.find(w => w.route === route.id))),
    // Beside routes, a finished connection says nothing they do not.
    work: work.filter(w => !routes.some(r => r.id === w.route) && (routes.length === 0 || isActive(w) || w.state === 'failed')),
    ...(activeState(runner, work, routes) ?? finished(work, routes, snapshot.metadata?.started)),
    ...(usage ? { usage } : {}),
    ai: sumAI(work.map(w => w.ai)),
    traces: Object.fromEntries(traces),
  };
}

/** One line for each runner the run gave work to, this machine included in a routed run. */
export function runnerLines(snapshot: RunPlacement): RunnerLine[] {
  const work = snapshot.status.remote_work ?? [];
  const routes = snapshot.metadata?.routes ?? [];
  const runners = new Set([...work.map(w => w.runner), ...routes.map(targetOf)]);
  return [...runners].map(runner => runnerLine(
    runner,
    work.filter(w => w.runner === runner),
    routes.filter(r => r.target === runner),
    snapshot,
  ));
}

// The rows of local clicky tasks are not tests, so they do not count as something running.
function testsRun(tests: Test[]): boolean {
  return tests.some(t => t.framework !== 'task' && (!!t.running || testsRun(t.children ?? [])));
}

/** The work a live run waits for when nothing runs anywhere yet: a queued or preparing one. */
export function waitingWork(snapshot: Snapshot): RemoteWork | undefined {
  if (!snapshot.status.running) return undefined;
  const active = (snapshot.status.remote_work ?? []).filter(isActive);
  if (active.length === 0 || active.some(w => w.state === 'running')) return undefined;
  const waiting = new Set(active.map(w => w.route));
  if (snapshot.metadata?.routes?.some(r => r.outcome === 'running' && !waiting.has(r.id))) return undefined;
  if (snapshot.lint?.some(l => l.status === 'running') || testsRun(snapshot.tests ?? [])) return undefined;
  return active.find(w => w.state === 'queued') ?? active[0];
}

/** Whether a runner or a routed shard runs tests now, which shows no local task group. */
export function runsTestShards(snapshot: Snapshot): boolean {
  return (snapshot.status.remote_work ?? []).some(w => w.kind === 'test' && w.state === 'running')
    || (snapshot.metadata?.routes ?? []).some(r => r.kind === 'test' && r.outcome === 'running');
}

/** What a screen reader hears when it changes: states and places in line, never times. */
export function announcement(lines: RunnerLine[]): string {
  return lines.map(line => {
    const place = placeInLine(line.queue);
    return `${line.name}: ${STATE_WORDS[line.state]}${place ? `, ${place}` : ''}`;
  }).join('; ');
}
