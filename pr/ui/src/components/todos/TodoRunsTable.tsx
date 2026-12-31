import { Fragment, useEffect, useRef, useState, type ComponentType, type ReactNode } from 'react';
import { Button } from '@flanksource/clicky-ui/components';
import { UiChevronDown, UiChevronRight, UiCircleFilled, UiError, UiPass, UiStop, UiWarningTriangle, type IconProps } from '@flanksource/clicky-ui/icons';
import type { TodoSessionAttempt } from '../../types';
import { Spinner } from '../../icons/Spinner';
import { timeAgo } from '../../utils';
import { AttemptStopAction, AttemptWorkspaceSummary } from './TodoSessionDetail';
import { ctxBarColor, formatCost, formatDuration, formatTokens } from './TodoSessionTimer';

/** A run being launched, which the server doesn't list yet. */
export interface LaunchingRun {
  id: string;
  ordinal: number;
  step: string;
  status: string;
}

const COLUMNS = ['Run', 'Status', 'Cost', 'Time', 'Model', 'Context', 'Tokens', 'Checks', 'Branch'];

/**
 * Every run of a todo, newest first, one row each with the same figures, and
 * the open run's session directly under its own row. The open session leaves
 * room for the rows after it; a todo's only run fills the pane.
 */
export function TodoRunsTable({ attempts, launching, openId, onOpenChange, onStop, renderDetail }: {
  attempts: TodoSessionAttempt[];
  launching?: LaunchingRun;
  openId?: string;
  onOpenChange: (id: string | undefined) => void;
  onStop: (attempt: TodoSessionAttempt) => Promise<void>;
  renderDetail: (id: string) => ReactNode;
}) {
  const now = useNow(attempts.some(isTicking));
  const picked = useRef<string | undefined>(undefined);
  const openRow = useRef<HTMLTableRowElement>(null);
  // Opening a run closes the one above it, which moves the rows. Only a run the
  // user picked is scrolled to: a new run must not pull the page away.
  useEffect(() => {
    if (openId && picked.current === openId) openRow.current?.scrollIntoView?.({ block: 'start' });
    picked.current = undefined;
  }, [openId]);
  const toggle = (id: string) => {
    const next = id === openId ? undefined : id;
    picked.current = next;
    onOpenChange(next);
  };
  const rowCount = attempts.length + (launching ? 1 : 0);
  const detail = (id: string) => (
    <tr>
      <td colSpan={COLUMNS.length} className="border-b border-border p-0">
        <div data-testid="run-detail" className={`sticky left-0 flex w-[100cqw] flex-col overflow-hidden bg-background ${rowCount > 1 ? 'h-[max(20rem,65cqh)]' : 'h-[max(20rem,calc(100cqh-4.75rem))]'}`}>
          {renderDetail(id)}
        </div>
      </td>
    </tr>
  );

  return (
    <div className="min-h-0 flex-1 overflow-auto [container-type:size]">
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
            <>
              <tr ref={launching.id === openId ? openRow : undefined} className={rowClass(launching.id === openId)}>
                <Cell><RunToggle id={launching.id} ordinal={launching.ordinal} step={launching.step} open={launching.id === openId} onToggle={toggle} /></Cell>
                <Cell><RunStatus status={launching.status} /></Cell>
                {COLUMNS.slice(2).map(label => <Cell key={label}><Absent /></Cell>)}
              </tr>
              {launching.id === openId && detail(launching.id)}
            </>
          )}
          {attempts.map(attempt => {
            const open = attempt.promptRunId === openId;
            return (
              <Fragment key={attempt.promptRunId}>
                <tr
                  ref={open ? openRow : undefined}
                  className={`cursor-pointer ${rowClass(open)}`}
                  onClick={event => {
                    if (!(event.target as HTMLElement).closest('button, a')) toggle(attempt.promptRunId);
                  }}
                >
                  <RunCells attempt={attempt} open={open} now={now} onToggle={toggle} onStop={onStop} />
                </tr>
                {open && detail(attempt.promptRunId)}
              </Fragment>
            );
          })}
        </tbody>
        {attempts.length > 1 && <RunsTotal attempts={attempts} now={now} />}
      </table>
    </div>
  );
}

function RunCells({ attempt, open, now, onToggle, onStop }: {
  attempt: TodoSessionAttempt;
  open: boolean;
  now: number;
  onToggle: (id: string) => void;
  onStop: (attempt: TodoSessionAttempt) => Promise<void>;
}) {
  const { usage } = attempt;
  const started = attempt.startedAt || attempt.queuedAt;
  const checks = attempt.verification?.summary;
  const contextPercent = usage.contextWindow > 0 ? Math.min(100, usage.contextTokens / usage.contextWindow * 100) : 0;
  return (
    <>
      <Cell><RunToggle id={attempt.promptRunId} ordinal={attempt.ordinal} step={attempt.step} open={open} onToggle={onToggle} /></Cell>
      <Cell>
        <span className="inline-flex items-center gap-1">
          <RunStatus status={attempt.stopping ? 'stopping' : attempt.status} error={attempt.error} />
          <AttemptStopAction attempt={attempt} onStop={onStop} />
        </span>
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

function RunToggle({ id, ordinal, step, open, onToggle }: { id: string; ordinal: number; step: string; open: boolean; onToggle: (id: string) => void }) {
  const Chevron = open ? UiChevronDown : UiChevronRight;
  return (
    <Button
      variant="ghost"
      type="button"
      aria-expanded={open}
      aria-label={`Run #${ordinal} ${step}`}
      onClick={() => onToggle(id)}
      className="-ml-1 inline-flex h-7 items-center gap-1.5 px-1 text-xs"
    >
      <Chevron className="size-3.5 shrink-0 text-muted-foreground" aria-hidden="true" />
      <span className="font-semibold tabular-nums">#{ordinal}</span>
      <span className="font-normal text-muted-foreground">{step}</span>
    </Button>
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

function RunStatus({ status, error }: { status: string; error?: string }) {
  const view = STATUS_VIEW[status] ?? { label: status, tone: 'text-muted-foreground', icon: UiCircleFilled };
  const Icon = view.icon;
  return (
    <span className={`inline-flex items-center gap-1 whitespace-nowrap ${view.tone}`} title={error || undefined}>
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

const rowClass = (open: boolean) => `scroll-mt-8 ${open ? 'bg-accent' : 'bg-background hover:bg-muted/50'}`;

function tokenBreakdown(usage: TodoSessionAttempt['usage']) {
  return [
    `${usage.inputTokens.toLocaleString()} input`,
    `${usage.outputTokens.toLocaleString()} output`,
    usage.reasoningTokens ? `${usage.reasoningTokens.toLocaleString()} reasoning` : '',
    `${usage.cacheReadTokens.toLocaleString()} cache read`,
    `${usage.cacheWriteTokens.toLocaleString()} cache write`,
  ].filter(Boolean).join(' · ');
}

const isTicking = (attempt: TodoSessionAttempt) => !attempt.finishedAt && !!attempt.startedAt && attempt.state === 'running';

/** The run's own time: live while it works, and as the server counted it otherwise. */
function runDurationMs(attempt: TodoSessionAttempt, now: number) {
  return isTicking(attempt) ? Math.max(0, now - Date.parse(attempt.startedAt!) - attempt.usage.waitedMs) : attempt.usage.durationMs;
}

function useNow(ticking: boolean) {
  const [now, setNow] = useState(Date.now);
  useEffect(() => {
    if (!ticking) return;
    setNow(Date.now());
    const timer = setInterval(() => setNow(Date.now()), 1000);
    return () => clearInterval(timer);
  }, [ticking]);
  return now;
}
