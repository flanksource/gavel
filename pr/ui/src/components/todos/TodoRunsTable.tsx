import { useEffect, useState, type ComponentType, type ReactNode } from 'react';
import { Button } from '@flanksource/clicky-ui/components';
import { UiChevronRight, UiCircleFilled, UiError, UiPass, UiStop, UiWarningTriangle, type IconProps } from '@flanksource/clicky-ui/icons';
import type { TodoSessionAttempt } from '../../types';
import { Spinner } from '../../icons/Spinner';
import { timeAgo } from '../../utils';
import { AttemptStopAction, AttemptWorkspaceSummary } from './TodoSessionDetail';
import { ctxBarColor, formatCost, formatDuration, formatTokens } from './TodoSessionTimer';

/** A run being launched, which the server doesn't list yet. */
export interface LaunchingRun {
  ordinal: number;
  step: string;
  status: string;
}

const COLUMNS = ['Run', 'Status', 'Cost', 'Time', 'Model', 'Context', 'Tokens', 'Checks', 'Branch'];

/**
 * Every run of a todo, newest first, one row each with the same figures.
 * Choosing a row opens that run's own page. `fill` takes the pane's height, for a
 * table with nothing below it.
 */
export function TodoRunsTable({ attempts, launching, fill, onOpen, onStop }: {
  attempts: TodoSessionAttempt[];
  launching?: LaunchingRun;
  fill: boolean;
  onOpen: (id: string) => void;
  onStop: (attempt: TodoSessionAttempt) => Promise<void>;
}) {
  const now = useNow(attempts.some(isTicking));

  return (
    <div className={fill ? 'min-h-0 flex-1 overflow-auto' : 'shrink-0 overflow-x-auto'}>
      <table aria-label="Runs" className="w-full min-w-[52rem] border-separate border-spacing-0 text-left text-xs">
        <thead>
          <tr>
            {COLUMNS.map(label => (
              <th key={label} scope="col" className="sticky top-0 z-10 h-8 border-b border-border bg-muted px-2 font-medium text-muted-foreground first:pl-3">{label}</th>
            ))}
          </tr>
        </thead>
        <tbody>
          {launching && (
            <tr className="bg-background">
              <Cell><RunName ordinal={launching.ordinal} step={launching.step} /></Cell>
              <Cell><RunStatus status={launching.status} /></Cell>
              {COLUMNS.slice(2).map(label => <Cell key={label}><Absent /></Cell>)}
            </tr>
          )}
          {attempts.map(attempt => (
            <tr
              key={attempt.promptRunId}
              className="cursor-pointer bg-background hover:bg-muted/50"
              onClick={event => {
                if (!(event.target as HTMLElement).closest('button, a')) onOpen(attempt.promptRunId);
              }}
            >
              <RunCells attempt={attempt} now={now} onOpen={onOpen} onStop={onStop} />
            </tr>
          ))}
        </tbody>
        {attempts.length > 1 && <RunsTotal attempts={attempts} now={now} />}
      </table>
    </div>
  );
}

function RunCells({ attempt, now, onOpen, onStop }: {
  attempt: TodoSessionAttempt;
  now: number;
  onOpen: (id: string) => void;
  onStop: (attempt: TodoSessionAttempt) => Promise<void>;
}) {
  const { usage } = attempt;
  const started = attempt.startedAt || attempt.queuedAt;
  const checks = attempt.verification?.summary;
  const reason = failureReason(attempt);
  const contextPercent = usage.contextWindow > 0 ? Math.min(100, usage.contextTokens / usage.contextWindow * 100) : 0;
  return (
    <>
      <Cell>
        <Button
          variant="ghost"
          type="button"
          aria-label={`Open run #${attempt.ordinal} ${attempt.step}`}
          onClick={() => onOpen(attempt.promptRunId)}
          className="-ml-1 inline-flex h-7 items-center gap-1.5 px-1 text-xs"
        >
          <RunName ordinal={attempt.ordinal} step={attempt.step} />
          <UiChevronRight className="size-3.5 shrink-0 text-muted-foreground" aria-hidden="true" />
        </Button>
      </Cell>
      <Cell>
        <span className="inline-flex items-center gap-1">
          <RunStatus status={attempt.stopping ? 'stopping' : attempt.status} />
          <AttemptStopAction attempt={attempt} onStop={onStop} />
        </span>
        {reason && <span className="block max-w-64 truncate text-[11px] text-red-600" title={reason}>{reason.split('\n', 1)[0]}</span>}
      </Cell>
      <Cell className="font-medium tabular-nums">{formatCost(usage.costUsd) || <Absent />}</Cell>
      <Cell>
        <span className="block tabular-nums">{runDurationMs(attempt, now) > 0 ? formatDuration(runDurationMs(attempt, now)) : <Absent />}</span>
        <Secondary title={new Date(started).toLocaleString()}>{timeAgo(started)}</Secondary>
      </Cell>
      <Cell>
        <span className="block max-w-40 truncate" title={attempt.model}>{attempt.model || attempt.provider || <Absent />}</span>
        <Secondary>{[attempt.effort, attempt.runtimeMode].filter(Boolean).join(' · ')}</Secondary>
      </Cell>
      <Cell>
        {contextPercent > 0 ? (
          <span className="inline-flex items-center gap-1.5 tabular-nums" title={`${usage.contextTokens.toLocaleString()} of ${usage.contextWindow.toLocaleString()} context tokens`}>
            <span className="h-1.5 w-10 overflow-hidden rounded-full bg-border">
              <span className={`block h-full rounded-full ${ctxBarColor(contextPercent)}`} style={{ width: `${contextPercent}%` }} />
            </span>
            {Math.round(contextPercent)}%
          </span>
        ) : <Absent />}
      </Cell>
      <Cell>
        {usage.totalTokens > 0 ? (
          <>
            <span className="block tabular-nums">{formatTokens(usage.totalTokens)}</span>
            <Secondary title={tokenBreakdown(usage)}>{formatTokens(usage.inputTokens)} in · {formatTokens(usage.outputTokens)} out</Secondary>
          </>
        ) : <Absent />}
      </Cell>
      <Cell>
        {checks?.total ? (
          <span className={`tabular-nums ${checks.failed + checks.timedout > 0 ? 'text-red-600' : checks.passed === checks.total ? 'text-emerald-600' : ''}`} title={`${checks.passed} of ${checks.total} checks passed`}>
            {checks.passed}/{checks.total}
          </span>
        ) : <Absent />}
      </Cell>
      <Cell><AttemptWorkspaceSummary attempt={attempt} /></Cell>
    </>
  );
}

function RunsTotal({ attempts, now }: { attempts: TodoSessionAttempt[]; now: number }) {
  const sum = (read: (attempt: TodoSessionAttempt) => number) => attempts.reduce((total, attempt) => total + read(attempt), 0);
  const cell = 'sticky bottom-0 z-10 h-9 border-t border-border bg-muted px-2 font-semibold tabular-nums first:pl-3';
  return (
    <tfoot>
      <tr>
        <th scope="row" colSpan={2} className={cell}>Total of {attempts.length} runs</th>
        <td className={cell}>{formatCost(sum(attempt => attempt.usage.costUsd)) || <Absent />}</td>
        <td className={cell}>{formatDuration(sum(attempt => runDurationMs(attempt, now)))}</td>
        <td className={cell} colSpan={2} />
        <td className={cell}>{formatTokens(sum(attempt => attempt.usage.totalTokens))}</td>
        <td className={cell} colSpan={2} />
      </tr>
    </tfoot>
  );
}

function RunName({ ordinal, step }: { ordinal: number; step: string }) {
  return (
    <>
      <span className="font-semibold tabular-nums">#{ordinal}</span>
      <span className="font-normal text-muted-foreground">{step}</span>
    </>
  );
}

const STATUS_VIEW: Record<string, { label: string; tone: string; icon: ComponentType<IconProps> }> = {
  completed: { label: 'Completed', tone: 'text-emerald-600', icon: UiPass },
  failed: { label: 'Failed', tone: 'text-red-600', icon: UiError },
  zombie: { label: 'Lost', tone: 'text-red-600', icon: UiError },
  cancelled: { label: 'Cancelled', tone: 'text-muted-foreground', icon: UiStop },
  ask: { label: 'Needs you', tone: 'text-amber-600', icon: UiWarningTriangle },
  running: { label: 'Running', tone: 'text-sky-600', icon: Spinner },
  planning: { label: 'Planning', tone: 'text-sky-600', icon: Spinner },
  starting: { label: 'Starting', tone: 'text-sky-600', icon: Spinner },
  stopping: { label: 'Stopping', tone: 'text-muted-foreground', icon: Spinner },
};

export function RunStatus({ status }: { status: string }) {
  const view = STATUS_VIEW[status] ?? { label: status, tone: 'text-muted-foreground', icon: UiCircleFilled };
  const Icon = view.icon;
  return (
    <span className={`inline-flex items-center gap-1 whitespace-nowrap ${view.tone}`}>
      <Icon className="size-3.5 shrink-0" />
      {view.label}
    </span>
  );
}

function Cell({ className = '', children }: { className?: string; children?: ReactNode }) {
  return <td className={`h-11 whitespace-nowrap border-b border-border px-2 align-middle first:pl-3 ${className}`}>{children}</td>;
}

function Secondary({ title, children }: { title?: string; children: ReactNode }) {
  return <span className="block text-[10px] text-muted-foreground" title={title}>{children}</span>;
}

function Absent() {
  return <span className="text-muted-foreground/60">–</span>;
}

/** Why a run failed; empty for a run that did not. */
export function failureReason(attempt: TodoSessionAttempt) {
  return attempt.status === 'failed' || attempt.status === 'zombie' ? attempt.error?.trim() ?? '' : '';
}

function tokenBreakdown(usage: TodoSessionAttempt['usage']) {
  return [
    `${usage.inputTokens.toLocaleString()} input`,
    `${usage.outputTokens.toLocaleString()} output`,
    usage.reasoningTokens ? `${usage.reasoningTokens.toLocaleString()} reasoning` : '',
    `${usage.cacheReadTokens.toLocaleString()} cache read`,
    `${usage.cacheWriteTokens.toLocaleString()} cache write`,
  ].filter(Boolean).join(' · ');
}

export const isTicking = (attempt: TodoSessionAttempt) => !attempt.finishedAt && !!attempt.startedAt && attempt.state === 'running';

/** The run's own time: live while it works, and as the server counted it otherwise. */
export function runDurationMs(attempt: TodoSessionAttempt, now: number) {
  return isTicking(attempt) ? Math.max(0, now - Date.parse(attempt.startedAt!) - attempt.usage.waitedMs) : attempt.usage.durationMs;
}

export function useNow(ticking: boolean) {
  const [now, setNow] = useState(Date.now);
  useEffect(() => {
    if (!ticking) return;
    setNow(Date.now());
    const timer = setInterval(() => setNow(Date.now()), 1000);
    return () => clearInterval(timer);
  }, [ticking]);
  return now;
}
