import type { PRInfo, PRItem } from '../types';

export interface MergeBlock {
  conflicts: 'None' | 'Present' | 'Unknown';
  reasons: string[];
  failures: string[];
}

export function prMergeStatus(pr: PRItem, info?: PRInfo): { label: string; reason?: string; block?: MergeBlock } {
  const mergeable = (info?.mergeable || pr.mergeable || '').toUpperCase();
  const readiness = info?.mergeReadiness;
  const conflicting = mergeable === 'CONFLICTING' || info?.mergeStateStatus === 'DIRTY' || readiness?.state === 'conflicting';
  const blocked = info?.mergeStateStatus === 'BLOCKED' || readiness?.state === 'blocked';
  if (!conflicting && !blocked) return { label: mergeable };

  const block: MergeBlock = {
    conflicts: conflicting ? 'Present' : mergeable === 'MERGEABLE' ? 'None' : 'Unknown',
    reasons: readiness?.reasons ?? [],
    failures: info?.statusCheckRollup?.filter(check => check.conclusion === 'FAILURE').map(check => check.name) ?? [],
  };
  if (conflicting) return { label: 'CONFLICTING', reason: 'Resolve merge conflicts before merging', block };
  const reason = block.reasons.join(', ') || 'Merge blocked by branch rules, required checks or reviews';
  return { label: 'BLOCKED', reason: block.failures.length ? reason + '. Failed checks: ' + block.failures.join(', ') : reason, block };
}
