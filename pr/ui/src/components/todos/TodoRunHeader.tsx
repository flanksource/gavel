import { Button } from '@flanksource/clicky-ui/components';
import { UiArrowLeft } from '@flanksource/clicky-ui/icons';
import type { TodoSessionAttempt } from '../../types';
import { AttemptStopAction, AttemptWorkspaceSummary } from './TodoSessionDetail';
import { failureReason, isTicking, runDurationMs, RunStatus, useNow } from './TodoRunsTable';
import { formatCost, formatDuration } from './TodoSessionTimer';

/** The top of one run's page: which run of which todo, how it went, and the way back to every run. */
export function TodoRunHeader({ title, attempt, onBack, onStop }: {
  title: string;
  /** Absent while a run that has just been launched is not listed yet. */
  attempt?: TodoSessionAttempt;
  onBack: () => void;
  onStop: (attempt: TodoSessionAttempt) => Promise<void>;
}) {
  const now = useNow(!!attempt && isTicking(attempt));
  const reason = attempt ? failureReason(attempt) : '';
  const duration = attempt ? runDurationMs(attempt, now) : 0;
  return (
    <div className="shrink-0 border-b border-border bg-background px-3 py-2 md:px-4 md:py-3">
      <div className="flex min-w-0 items-center gap-2">
        <Button
          variant="ghost"
          size="icon"
          type="button"
          onClick={onBack}
          title="Back to all runs"
          aria-label="Back to all runs"
          className="inline-flex h-8 w-8 shrink-0 items-center justify-center rounded-md text-muted-foreground hover:bg-muted hover:text-foreground"
        >
          <UiArrowLeft className="text-base" />
        </Button>
        <h1 className="flex min-w-0 flex-1 items-baseline gap-2 text-xl font-semibold leading-8 text-foreground">
          <span className="truncate" title={title}>{title}</span>
          {attempt && <span className="shrink-0 tabular-nums text-muted-foreground">#{attempt.ordinal}</span>}
        </h1>
        {attempt && <AttemptStopAction key={attempt.promptRunId} attempt={attempt} onStop={onStop} />}
      </div>
      <div className="flex min-w-0 flex-wrap items-center gap-x-3 gap-y-1 pl-10 text-xs text-muted-foreground">
        {attempt ? (
          <>
            <span>{attempt.step}</span>
            <RunStatus status={attempt.stopping ? 'stopping' : attempt.status} />
            {duration > 0 && <span className="tabular-nums" title="Run time">{formatDuration(duration)}</span>}
            {attempt.usage.costUsd > 0 && <span className="tabular-nums" title="Run cost">{formatCost(attempt.usage.costUsd)}</span>}
            <AttemptWorkspaceSummary attempt={attempt} />
          </>
        ) : <RunStatus status="starting" />}
      </div>
      {reason && <p className="mt-1 max-h-24 overflow-y-auto whitespace-pre-wrap pl-10 text-xs text-red-600 [overflow-wrap:anywhere]">{reason}</p>}
    </div>
  );
}
