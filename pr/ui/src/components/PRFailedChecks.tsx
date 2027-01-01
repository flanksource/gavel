import { useMutation, useQueryClient } from '@tanstack/react-query';
import { Button } from '@flanksource/clicky-ui/components';
import { ActionError } from '@flanksource/clicky-ui/data';
import { UiChevronRight, UiRefresh, UiWarningTriangle } from '@flanksource/clicky-ui/icons';
import { mutationJSON, queryKeys } from '../query';
import type { Job, PRItem, Step, WorkflowRun } from '../types';
import { formatDuration } from './WorkflowView';

export const WORKFLOWS_SECTION_ID = 'pr-workflows';

export interface FailedCheck {
  run: WorkflowRun;
  job?: Job;
  step?: Step;
}

const isFailure = (conclusion?: string) => ['FAILURE', 'TIMED_OUT', 'STARTUP_FAILURE'].includes(conclusion?.toUpperCase() ?? '');

// failedChecks are the failed jobs of a PR's current workflow runs, each with
// its first failed step, or the run itself when it has no jobs. A stale run is
// an earlier copy whose result may have changed since.
export function failedChecks(runs: Record<string, WorkflowRun> = {}): FailedCheck[] {
  return Object.values(runs).filter(run => !run.stale).flatMap((run): FailedCheck[] => run.jobs?.length
    ? run.jobs.filter(job => isFailure(job.conclusion)).map(job => ({ run, job, step: job.steps?.find(step => isFailure(step.conclusion)) }))
    : isFailure(run.conclusion) ? [{ run }] : []);
}

interface Rerun {
  started: { id: number }[];
  running?: { id: number }[];
}

// PRFailedChecks leads the overview with the checks that failed and the step
// each broke at; a row goes to the workflow list, where the step's logs open.
export function PRFailedChecks({ pr, failed, canRerun, onRerun }: { pr: PRItem; failed: FailedCheck[]; canRerun: boolean; onRerun?: () => void }) {
  const queryClient = useQueryClient();
  const rerun = useMutation({
    mutationFn: () => mutationJSON<Rerun>({ url: '/api/v1/pr/rerun', method: 'POST', body: { id: pr.url }, headers: { Accept: 'application/json' }, context: 'Re-run failed jobs' }),
    onSuccess: () => {
      void queryClient.invalidateQueries({ queryKey: queryKeys.prSnapshot(), exact: true });
      void queryClient.invalidateQueries({ queryKey: queryKeys.prDetail(pr.repo, pr.number), exact: true });
      onRerun?.();
    },
  });
  if (failed.length === 0) return null;
  const waiting = rerun.data?.running?.length ?? 0;

  return (
    <section aria-label="Failed checks" className="mt-3 overflow-hidden rounded-lg border border-red-500/30 bg-card">
      <div className="flex items-center gap-2 px-3 py-2">
        <UiWarningTriangle aria-hidden className="shrink-0 text-red-600" />
        <h3 className="min-w-0 flex-1 text-sm font-semibold">{failed.length} failed {failed.length === 1 ? 'check' : 'checks'}</h3>
        {canRerun && <Button size="sm" variant="outline" className="shrink-0 max-md:min-h-11" loading={rerun.isPending} disabled={rerun.isPending || rerun.isSuccess} onClick={() => rerun.mutate()}>
          <UiRefresh />{rerun.isSuccess ? 'Re-run started' : 'Re-run failed jobs'}
        </Button>}
      </div>
      {waiting > 0 && <p role="status" className="px-3 pb-2 text-xs text-muted-foreground">{waiting} {waiting === 1 ? 'workflow is' : 'workflows are'} still running and could not be re-run yet.</p>}
      {rerun.error && <ActionError error={rerun.error} title="Could not re-run the failed jobs" />}
      <ul className="divide-y divide-border border-t border-border">
        {failed.map(({ run, job, step }) => {
          const duration = job?.completedAt ? formatDuration(job.startedAt, job.completedAt) : '';
          return (
            <li key={`${run.databaseId}:${job?.nativeId || job?.databaseId || 'run'}`}>
              <Button variant="ghost" className="h-auto min-h-11 w-full justify-start gap-2 whitespace-normal rounded-none px-3 py-2 text-left"
                onClick={() => document.getElementById(WORKFLOWS_SECTION_ID)?.scrollIntoView({ block: 'start' })}>
                <span className="min-w-0 flex-1 [overflow-wrap:anywhere]">
                  <span className="block text-sm font-medium">{job?.name ?? run.name}</span>
                  <span className="block text-xs font-normal text-red-700 dark:text-red-400">{step ? `Failed at “${step.name}”` : `${run.name} failed`}</span>
                </span>
                {duration && <span className="shrink-0 text-xs font-normal tabular-nums text-muted-foreground">{duration}</span>}
                <UiChevronRight aria-hidden className="shrink-0 text-muted-foreground" />
              </Button>
            </li>
          );
        })}
      </ul>
    </section>
  );
}
