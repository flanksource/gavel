import { useMutation } from '@tanstack/react-query';
import { Button } from '@flanksource/clicky-ui/components';
import { UiChevronRight, UiRefresh, UiWarningTriangle } from '@flanksource/clicky-ui/icons';
import type { PRItem } from '../types';
import type { FailedCheck } from './prStatus';
import { formatDuration } from './WorkflowView';

export const WORKFLOWS_SECTION_ID = 'pr-workflows';

// failedRunIds lists each workflow run with a failure once: GitHub re-runs
// failed jobs per run, not per job.
export function failedRunIds(failed: FailedCheck[]): number[] {
  return [...new Set(failed.map(check => check.run.databaseId))];
}

async function rerunFailed(pr: PRItem, runIds: number[]) {
  const response = await fetch('/api/prs/rerun-failed', {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ repo: pr.repo, number: pr.number, runIds }),
  });
  if (!response.ok) {
    const body = await response.json().catch(() => null) as { error?: string } | null;
    throw new Error(body?.error || `Re-run failed: HTTP ${response.status}`);
  }
}

// PRAttention leads the overview with the checks that failed, naming the step
// that broke, so the reader sees what blocks the PR without scanning the
// workflow tree. Each row jumps to that tree, where the step's logs expand.
export function PRAttention({ pr, failed, onRerun }: { pr: PRItem; failed: FailedCheck[]; onRerun?: () => void }) {
  const runIds = failedRunIds(failed);
  const rerun = useMutation({ mutationFn: () => rerunFailed(pr, runIds), onSuccess: onRerun });
  if (failed.length === 0) return null;
  const showWorkflows = () => document.getElementById(WORKFLOWS_SECTION_ID)?.scrollIntoView({ behavior: 'smooth', block: 'start' });

  return (
    <section aria-labelledby="pr-attention" className="mt-3 overflow-hidden rounded-lg border border-red-500/30 bg-card">
      <div className="flex items-center gap-2 px-3 py-2">
        <span className="flex size-7 shrink-0 items-center justify-center rounded-md bg-red-500/10 text-red-700 dark:text-red-400">
          <UiWarningTriangle />
        </span>
        <div className="min-w-0 flex-1">
          <h3 id="pr-attention" className="text-sm font-semibold text-foreground">Needs attention</h3>
          <p className="text-xs text-muted-foreground">
            {failed.length} failing check{failed.length === 1 ? '' : 's'}
          </p>
        </div>
        <Button
          type="button"
          size="sm"
          variant="outline"
          className="shrink-0 max-md:min-h-11"
          disabled={rerun.isPending || rerun.isSuccess}
          onClick={() => rerun.mutate()}
          title={`Re-run the failed jobs of ${runIds.length} workflow run${runIds.length === 1 ? '' : 's'} on GitHub`}
        >
          <UiRefresh className={rerun.isPending ? 'animate-spin' : undefined} />
          {rerun.isSuccess ? 'Re-run queued' : 'Re-run failed'}
        </Button>
      </div>
      {rerun.error && (
        <p role="alert" className="border-t border-border px-3 py-2 text-xs text-red-700 dark:text-red-400 [overflow-wrap:anywhere]">
          {rerun.error.message}
        </p>
      )}
      <ul className="divide-y divide-border border-t border-border">
        {failed.map(({ run, job, step }) => {
          const name = job?.name ?? run.name;
          const duration = job?.completedAt ? formatDuration(job.startedAt, job.completedAt) : '';
          return (
            <li key={`${run.databaseId}:${job?.databaseId ?? 'run'}`}>
              <button
                type="button"
                onClick={showWorkflows}
                className="flex min-h-11 w-full items-center gap-2 px-3 py-2 text-left hover:bg-muted"
              >
                <span className="min-w-0 flex-1">
                  <span className="block truncate text-sm font-medium text-foreground">{name}</span>
                  <span className="block truncate text-xs text-red-700 dark:text-red-400">
                    {step ? `Step “${step.name}” failed` : `${run.name} failed`}
                  </span>
                </span>
                {duration && <span className="shrink-0 text-xs tabular-nums text-muted-foreground">{duration}</span>}
                <UiChevronRight className="shrink-0 text-xs text-muted-foreground" />
              </button>
            </li>
          );
        })}
      </ul>
    </section>
  );
}
