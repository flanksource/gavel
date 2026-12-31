import type { PRInfo, PRItem, StatusCheck } from '../types';

type CheckStatus = 'Passed' | 'Failed' | 'Pending' | 'Missing';
type Requirement = { name: string; status: string };

export interface MergeBlock {
  conflicts: 'None' | 'Present' | 'Unknown';
  reasons: string[];
  failures: { key: string; name: string }[];
  required: { key: string; name: string; status: CheckStatus }[];
  requirements: Requirement[];
  rulesError?: string;
}

function checkStatus(check: StatusCheck): CheckStatus {
  if (check.status !== 'COMPLETED' || !check.conclusion) return 'Pending';
  return ['SUCCESS', 'NEUTRAL', 'SKIPPED'].includes(check.conclusion) ? 'Passed' : 'Failed';
}

function mergeChecks(info?: PRInfo) {
  const checks = info?.statusCheckRollup ?? [];
  const contexts = new Map<string, Set<number>>();
  function requireCheck(name: string, appId?: number | null) {
    const apps = contexts.get(name) ?? new Set<number>();
    if (appId && appId > 0) apps.add(appId);
    contexts.set(name, apps);
  }
  for (const rule of info?.mergeRules ?? []) {
    if (rule.type !== 'required_status_checks') continue;
    for (const check of rule.parameters?.required_status_checks ?? []) requireCheck(check.context, check.integration_id);
  }
  for (const name of info?.branchProtection?.requiredStatusCheckContexts ?? []) requireCheck(name);
  for (const check of checks) if (check.required) requireCheck(check.name, check.appId);

  const matched = new Set<StatusCheck>();
  const required: MergeBlock['required'] = [];
  for (const [name, apps] of contexts) {
    for (const app of apps.size ? apps : [undefined]) {
      const candidates = checks.filter(c => c.name === name && (!app || app === c.appId));
      candidates.forEach(check => matched.add(check));
      const states = candidates.map(checkStatus);
      const status = states.includes('Failed') ? 'Failed' : states.includes('Pending') ? 'Pending' : states[0] ?? 'Missing';
      required.push({ key: `required:${app ?? 'any'}:${name}`, name, status });
    }
  }
  const failures = checks.filter(check => !matched.has(check) && checkStatus(check) === 'Failed').map(check => ({
    key: `failure:${check.appId}:${check.workflowName}:${check.name}:${check.detailsUrl}`,
    name: check.name,
  }));
  return { required, failures };
}

function branchRequirements(info?: PRInfo): Requirement[] {
  const protection = info?.branchProtection;
  const rules = info?.mergeRules ?? [];
  const reviews = rules.filter(rule => rule.type === 'pull_request').map(rule => rule.parameters);
  const approvals = Math.max(protection?.requiredApprovingReviewCount ?? 0, ...reviews.map(r => r?.required_approving_review_count ?? 0));
  const rows: Requirement[] = [];
  if (approvals || protection?.requiresApprovingReviews) {
    rows.push({ name: 'Approvals', status: info?.reviewDecision === 'APPROVED' ? 'Approved' : approvals ? approvals + ' required' : 'Required' });
  }
  if (reviews.some(r => r?.require_code_owner_review)) rows.push({ name: 'Code owner review', status: 'Required' });
  if (reviews.some(r => r?.require_last_push_approval)) rows.push({ name: 'Last push approval', status: 'Required' });
  if (protection?.requiresStrictStatusChecks || rules.some(r => r.type === 'required_status_checks' && r.parameters?.strict_required_status_checks_policy)) {
    rows.push({ name: 'Up-to-date branch', status: info?.mergeStateStatus === 'BEHIND' ? 'Behind' : 'Required' });
  }
  if (protection?.requiresConversationResolution || reviews.some(r => r?.required_review_thread_resolution)) {
    rows.push({ name: 'Resolve conversations', status: 'Required' });
  }
  if (protection?.requiresCommitSignatures || rules.some(r => r.type === 'required_signatures')) {
    rows.push({ name: 'Signed commits', status: 'Required' });
  }
  return rows;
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
    ...mergeChecks(info),
    requirements: branchRequirements(info),
    rulesError: info?.mergeRulesError,
  };
  if (conflicting) return { label: 'CONFLICTING', reason: 'Resolve merge conflicts before merging', block };
  const reason = block.reasons.join(', ') || 'Merge blocked by branch rules, required checks or reviews';
  const failures = [...block.required.filter(c => c.status === 'Failed'), ...block.failures].map(c => c.name);
  return { label: 'BLOCKED', reason: failures.length ? reason + '. Failed checks: ' + failures.join(', ') : reason, block };
}
