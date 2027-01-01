// What a sandbox run went through, as its header shows it: three stages (queued, its sandbox, its
// job) with the events that led to each.
import { formatSeconds, kindLabels, runStatus, seconds, type RunEvent, type SandboxRun } from './RunsView';

export type StageState = 'done' | 'failed' | 'warning' | 'active' | 'pending';

// StageEvent is an event and how long the run stayed in it: until the next event, or until now
// for the last event of an active run.
export interface StageEvent {
  event: RunEvent;
  seconds?: number;
  live: boolean;
  // slow marks an event that took a good part of the run's time.
  slow: boolean;
}

export interface RunStage {
  id: 'queued' | 'sandbox' | 'job';
  title: string;
  detail?: string;
  state: StageState;
  // event is what gavel recorded when the run reached the stage, if anything.
  event?: RunEvent;
  // before led to the stage; after is what was still reported once the run had ended.
  before: StageEvent[];
  after: StageEvent[];
}

const endings = ['succeeded', 'failed', 'cancelled'];
const slowSeconds = 30;
const slowShare = 0.2;

function capitalize(text: string): string {
  return text.charAt(0).toUpperCase() + text.slice(1);
}

function endState(run: SandboxRun): StageState {
  if (run.status === 'succeeded') return 'done';
  return run.status === 'failed' ? 'failed' : 'warning';
}

export function runStages(run: SandboxRun, now: number): RunStage[] {
  const events = run.events ?? [];
  const ended = endings.includes(run.status);
  const active = !ended && !run.lost;
  const gavel = (kinds: string[]) => events.findIndex(e => e.source === 'gavel' && kinds.includes(e.kind));
  const queuedAt = gavel(['queued']);
  const runningAt = gavel(['running']);
  const endedAt = ended ? gavel([run.status]) : -1;

  // finishedAt comes first: a run gavel lost track of is failed long after it is said to have ended.
  const until = run.finishedAt ?? events[endedAt]?.at;
  const total = events.length ? seconds(events[0].at, active ? now : until ?? events.at(-1)!.at) : 0;
  const stageEvent = (event: RunEvent, i: number): StageEvent => {
    const live = active && i === events.length - 1;
    const until = live ? now : events[i + 1]?.at;
    const took = until === undefined ? undefined : seconds(event.at, until);
    return { event, seconds: took, live, slow: !live && took !== undefined && took >= slowSeconds && took >= total * slowShare };
  };
  const all = events.map(stageEvent);
  const between = (from: number, to: number) => all.slice(from, to).filter((_, i) => from + i !== queuedAt && from + i !== endedAt);

  // A run of before runs had events is known only by how it ended, not by whether its job ran.
  const started = runningAt >= 0 || run.status === 'running' || run.status === 'succeeded' || (run.status === 'failed' && run.exitCode !== undefined);
  const unrecorded = ended && !started && queuedAt < 0;
  const ran = started || unrecorded;
  const jobName = run.kind === 'agent' ? 'Agent' : kindLabels[run.kind] ?? run.kind;
  const end = endedAt >= 0 ? endedAt : events.length;
  const queued: RunStage = {
    id: 'queued', title: 'Queued', state: run.status === 'queued' && active ? 'active' : 'done',
    detail: run.status === 'queued' && active ? `waiting for ${formatSeconds(seconds(run.createdAt, now))}` : undefined,
    event: events[queuedAt], before: [], after: [],
  };

  if (!ran) {
    const title = ended || run.lost ? capitalize(runStatus(run)) : 'Sandbox';
    return [queued, {
      id: 'sandbox', title: title.startsWith('Failed to') ? `Sandbox ${runStatus(run)}` : title,
      state: run.lost ? 'warning' : ended ? endState(run) : 'pending',
      detail: run.status === 'provisioning' && active ? runStatus(run) : ended && total ? `after ${formatSeconds(total)}` : undefined,
      event: events[endedAt], before: between(0, end), after: between(end, events.length),
    }, { id: 'job', title: jobName, detail: ended || run.lost ? 'did not run' : undefined, state: 'pending', before: [], after: [] }];
  }

  const readyAt = runningAt >= 0 ? events[runningAt].at : undefined;
  const provisioned = events[gavel(['provisioning'])] ?? events[queuedAt];
  const sandbox: RunStage = {
    id: 'sandbox', title: unrecorded ? 'Sandbox' : 'Sandbox ready', state: unrecorded ? 'pending' : 'done',
    detail: unrecorded ? 'not recorded' : readyAt && provisioned ? `took ${formatSeconds(seconds(provisioned.at, readyAt))}` : undefined,
    before: runningAt >= 0 ? between(0, runningAt) : [], after: [],
  };
  const from = readyAt ?? run.startedAt;
  const ranFor = from && until ? formatSeconds(seconds(from, until)) : undefined;
  const exit = run.status === 'failed' && run.exitCode !== undefined ? `exit code ${run.exitCode}` : '';
  const limit = run.timeoutSeconds ? `stops at ${formatSeconds(run.timeoutSeconds)}` : undefined;
  return [queued, sandbox, {
    id: 'job',
    title: run.lost ? `${jobName} lost` : active ? 'Finish' : `${jobName} ${run.status}`,
    state: run.lost ? 'warning' : active ? 'pending' : endState(run),
    detail: run.lost ? undefined : active ? limit
      : [ranFor && `${run.status === 'succeeded' ? 'ran for' : 'after'} ${ranFor}`, exit].filter(Boolean).join(', ') || undefined,
    event: events[endedAt],
    before: between(Math.max(0, runningAt), end), after: between(end, events.length),
  }];
}
