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

export interface CheckProgress {
  total: number;
  failed: string[];
  waiting: string[];
  // incomplete checks finished without passing or failing, e.g. cancelled.
  incomplete: string[];
}

function tally(checks: Pick<StatusCheck, 'name' | 'status' | 'conclusion'>[]): CheckProgress {
  const progress: CheckProgress = { total: checks.length, failed: [], waiting: [], incomplete: [] };
  for (const check of checks) {
    if (passed(check)) continue;
    if (check.status.toUpperCase() !== 'COMPLETED') progress.waiting.push(check.name);
    else if (isWorkflowFailure(check.conclusion)) progress.failed.push(check.name);
    else progress.incomplete.push(`${check.name} (${(check.conclusion || 'no result').toLowerCase().replaceAll('_', ' ')})`);
  }
  return progress;
}

// checkProgress covers every check on the PR head, including the external ones
// (review bots, scanners) that have no workflow run. Workflow jobs stand in
// until the PR reports its checks.
export function checkProgress(detail: PRDetail | null): CheckProgress {
  const checks = detail?.pr?.statusCheckRollup;
  if (checks?.length) return tally(checks);
  const runs = Object.values(detail?.runs ?? {}).filter(run => !run.stale);
  return tally(runs.flatMap(run => run.jobs?.length ? run.jobs : [run]));
}

export interface MergeBlocker {
  label: string;
  details?: string;
}

function checkBlocker({ failed, waiting, incomplete }: CheckProgress): MergeBlocker | undefined {
  const describe = (names: string[], one: string, many: string): MergeBlocker =>
    ({ label: names.length === 1 ? one : many, details: names.join('\n') });
  if (failed.length) return describe(failed, `${failed[0]} failed`, `${failed.length} checks failed`);
  if (waiting.length) return describe(waiting, `Waiting on ${waiting[0]}`, `Waiting on ${waiting.length} checks`);
  if (incomplete.length) return describe(incomplete, `${incomplete[0]} didn't pass`, `${incomplete.length} checks didn't pass`);
}

// summaryBlocker judges a PR whose detail lists no checks by its list entry.
function summaryBlocker(pr: PRItem, detail: PRDetail): MergeBlocker | undefined {
  const summary = pr.checkStatus;
  const count = (n: number) => `${n} check${n === 1 ? '' : 's'}`;
  if (summary?.failed) return { label: `${count(summary.failed)} failed` };
  const waiting = summary ? summary.running + summary.pending : 0;
  if (waiting) return { label: `Waiting on ${count(waiting)}` };
  const reported = summary ? summary.passed > 0
    : Object.keys(detail.runs ?? {}).length > 0 || detail.pr?.mergeReadiness?.state === 'ready';
  return reported ? undefined : { label: 'No checks reported' };
}

const mergeStateLabels: Record<string, string> = {
  BEHIND: 'Branch is behind its base',
  BLOCKED: 'Blocked by branch protection',
  UNKNOWN: 'GitHub is still checking mergeability',
};

function requirementBlocker(pr: PRItem, info: PRInfo): MergeBlocker | undefined {
  const review = info.reviewDecision || pr.reviewDecision;
  if (review === 'CHANGES_REQUESTED') return { label: 'Changes requested' };
  if (review === 'REVIEW_REQUIRED') return { label: 'Review required' };
  const readiness = info.mergeReadiness;
  if (readiness && readiness.state !== 'ready') {
    return { label: readiness.reasons?.[0] ?? `Merge is ${readiness.state}`, details: readiness.reasons?.join('\n') };
  }
  const state = info.mergeStateStatus;
  if (state && state !== 'CLEAN') return { label: mergeStateLabels[state] ?? `GitHub reports ${state.toLowerCase().replaceAll('_', ' ')}` };
}

// mergeBlocker is why a PR is not ready to merge, most actionable reason first;
// undefined means every check, review and merge requirement is satisfied.
export function mergeBlocker(pr: PRItem, detail: PRDetail | null): MergeBlocker | undefined {
  if (detail?.error) return { label: "Couldn't load PR details", details: detail.error };
  const info = detail?.pr;
  if (!info) return { label: 'Loading PR details' };
  if (detail.runsError) return { label: "Couldn't load checks", details: detail.runsError };

  const checks = info.statusCheckRollup ?? [];
  const runs = Object.values(detail.runs ?? {});
  const gavelFailed = detail.gavelResults?.some(result => !result.outdated && (
    result.error || result.exitCode || result.testsFailed || result.lintViolations || result.benchRegressions
  ));
  return checkBlocker(tally(checks))
    ?? (detail.runsLoading || detail.gavelLoading ? { label: 'Loading checks' } : undefined)
    ?? (runs.some(run => run.stale) ? { label: 'Workflow results are out of date' } : undefined)
    ?? checkBlocker(tally(runs))
    ?? (gavelFailed ? { label: 'Gavel results have failures' } : undefined)
    ?? requirementBlocker(pr, info)
    ?? (checks.length ? undefined : summaryBlocker(pr, detail));
}
