import type { Job, PRDetail, PRInfo, PRItem, StatusCheck, Step, WorkflowRun } from '../types';
import { isWorkflowFailure } from '../utils';

export interface FailedCheck {
  run: WorkflowRun;
  job?: Job;
  step?: Step;
}

// prChecks counts the current (non-stale) workflow checks: each job of a run,
// or the run itself when GitHub returned no jobs for it. A failed job carries
// its first failed step so callers can name where it broke.
export function prChecks(detail: PRDetail | null): { total: number; failed: FailedCheck[] } {
  let total = 0;
  const failed: FailedCheck[] = [];
  for (const run of Object.values(detail?.runs ?? {})) {
    if (run.stale) continue;
    if (!run.jobs?.length) {
      total++;
      if (isWorkflowFailure(run.conclusion)) failed.push({ run });
      continue;
    }
    for (const job of run.jobs) {
      total++;
      if (!isWorkflowFailure(job.conclusion)) continue;
      failed.push({ run, job, step: job.steps?.find(s => isWorkflowFailure(s.conclusion)) });
    }
  }
  return { total, failed };
}

export function hasMergeConflict(pr: PRItem, info?: PRInfo) {
  return (info?.mergeable || pr.mergeable)?.toUpperCase() === 'CONFLICTING'
    || info?.mergeStateStatus === 'DIRTY'
    || info?.mergeReadiness?.state === 'conflicting';
}

function passed(check: Pick<StatusCheck, 'status' | 'conclusion'>) {
  return check.status.toUpperCase() === 'COMPLETED'
    && ['SUCCESS', 'NEUTRAL', 'SKIPPED'].includes(check.conclusion.toUpperCase());
}

export function isPRGreen(pr: PRItem, detail: PRDetail | null) {
  const info = detail?.pr;
  if (!info || detail.error || detail.runsError || detail.runsLoading || detail.gavelLoading) return false;
  if (info.mergeReadiness && info.mergeReadiness.state !== 'ready') return false;
  if (info.mergeStateStatus && info.mergeStateStatus !== 'CLEAN') return false;
  if (['CHANGES_REQUESTED', 'REVIEW_REQUIRED'].includes(info.reviewDecision || pr.reviewDecision || '')) return false;

  const runs = Object.values(detail.runs ?? {});
  if (runs.some(run => run.stale || !passed(run))) return false;
  if (detail.gavelResults?.some(result => !result.outdated && (
    result.error || result.exitCode || result.testsFailed || result.lintViolations || result.benchRegressions
  ))) return false;

  const checks = info.statusCheckRollup;
  if (checks?.length) return checks.every(passed);
  const summary = pr.checkStatus;
  if (summary) return summary.passed > 0 && !summary.failed && !summary.pending && !summary.running;
  return runs.length > 0 || info.mergeReadiness?.state === 'ready';
}
