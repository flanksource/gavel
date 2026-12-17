import { describe, expect, it } from 'vitest';
import type { PRDetail, PRItem, StatusCheck } from '../types';
import { checkProgress, mergeBlocker } from './prStatus';

const pr: PRItem = {
  number: 7, title: 'Test PR', author: 'octocat', repo: 'acme/widget', source: 'feature', target: 'main',
  state: 'OPEN', isDraft: false, url: 'https://github.com/acme/widget/pull/7', updatedAt: '2026-01-01T00:00:00Z',
};
const check = (name: string, status: string, conclusion = ''): StatusCheck => ({ name, status, conclusion });
const passing = check('CI', 'COMPLETED', 'SUCCESS');
const withChecks = (...statusCheckRollup: StatusCheck[]) =>
  ({ pr: { nodeId: 'PR_7', state: 'OPEN', statusCheckRollup } }) as unknown as PRDetail;

describe('checkProgress', () => {
  it('sorts every reported check, including ones outside GitHub Actions', () => {
    expect(checkProgress(withChecks(
      passing, check('Docs', 'COMPLETED', 'SKIPPED'), check('Scanner', 'COMPLETED', 'FAILURE'),
      check('Deploy', 'COMPLETED', 'CANCELLED'), check('Reviewer', 'IN_PROGRESS'), check('Required', 'QUEUED'),
    ))).toEqual({ total: 6, failed: ['Scanner'], waiting: ['Reviewer', 'Required'], incomplete: ['Deploy (cancelled)'] });
  });

  it('falls back to workflow jobs when no checks are reported', () => {
    const job = (databaseId: number, name: string, status: string, conclusion: string) => ({ databaseId, name, status, conclusion });
    expect(checkProgress({ runs: {
      ci: { databaseId: 1, name: 'CI', status: 'in_progress', conclusion: '', jobs: [job(2, 'Lint', 'completed', 'failure'), job(3, 'Test', 'in_progress', '')] },
      docs: { databaseId: 4, name: 'Docs', status: 'completed', conclusion: 'success' },
      old: { databaseId: 5, name: 'Old', status: 'completed', conclusion: 'failure', stale: 'unavailable' },
    } })).toEqual({ total: 3, failed: ['Lint'], waiting: ['Test'], incomplete: [] });
  });
});

describe('mergeBlocker', () => {
  const info = (overrides: Record<string, unknown>) => ({ pr: { ...withChecks(passing).pr!, ...overrides } }) as PRDetail;
  const gavel = (overrides: Record<string, unknown>) => ({ ...withChecks(passing), gavelResults: [overrides] }) as unknown as PRDetail;

  it.each<[string | undefined, PRDetail | null]>([
    [undefined, withChecks(passing)],
    ['Loading PR details', null],
    ['Loading checks', { ...withChecks(passing), runsLoading: true } as PRDetail],
    ["Couldn't load checks", { ...withChecks(passing), runsError: 'boom' } as PRDetail],
    ['Waiting on Reviewer', info({ mergeStateStatus: 'UNSTABLE', statusCheckRollup: [passing, check('Reviewer', 'IN_PROGRESS')] })],
    ['Waiting on 2 checks', withChecks(check('A', 'QUEUED'), check('B', 'PENDING'))],
    ['Scanner failed', withChecks(check('Scanner', 'COMPLETED', 'FAILURE'), check('Reviewer', 'IN_PROGRESS'))],
    ['2 checks failed', withChecks(check('A', 'COMPLETED', 'FAILURE'), check('B', 'COMPLETED', 'TIMED_OUT'))],
    ["Deploy (cancelled) didn't pass", withChecks(check('Deploy', 'COMPLETED', 'CANCELLED'))],
    ['Gavel results have failures', gavel({ testsFailed: 1 })],
    [undefined, gavel({ testsFailed: 1, outdated: true })],
    ['Changes requested', info({ reviewDecision: 'CHANGES_REQUESTED' })],
    ['Review required', info({ reviewDecision: 'REVIEW_REQUIRED' })],
    ['Needs a second approver', info({ mergeReadiness: { state: 'pending', reasons: ['Needs a second approver'] } })],
    ['Branch is behind its base', info({ mergeStateStatus: 'BEHIND' })],
    ['GitHub reports unstable', info({ mergeStateStatus: 'UNSTABLE' })],
    [undefined, info({ mergeStateStatus: 'CLEAN' })],
    ['No checks reported', withChecks()],
  ])('returns %s', (reason, detail) => {
    expect(mergeBlocker(pr, detail)?.label).toBe(reason);
  });

  it('names every check in the details when the label only counts them', () => {
    expect(mergeBlocker(pr, withChecks(check('A', 'QUEUED'), check('B', 'PENDING')))).toEqual({
      label: 'Waiting on 2 checks', details: 'A\nB',
    });
  });

  it('uses the list summary when the detail reports no checks', () => {
    const summary = (running: number) => ({ ...pr, checkStatus: { passed: 2, failed: 0, running, pending: 0 } });
    expect(mergeBlocker(summary(0), withChecks())).toBeUndefined();
    expect(mergeBlocker(summary(1), withChecks())?.label).toBe('Waiting on 1 check');
  });
});
