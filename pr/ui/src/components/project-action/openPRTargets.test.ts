import { describe, expect, it } from 'vitest';
import type { GitBranchInfo, PRItem, ProjectGit } from '../../types';
import { openPRTargetOptions } from './openPRTargets';

const REPO = 'acme/service';
const OTHER_REPO = 'acme/other';
const DAYS_AGO_2 = '2026-11-25T12:00:00Z';
const HOURS_AGO_3 = '2026-11-27T09:00:00Z';
const GO_ZERO_TIME = '0001-01-01T00:00:00Z';

const branch = (name: string, lastCommitAt: string): GitBranchInfo => ({
  name, head: 'a1', ahead: 1, behind: 0, worktree: '', diff: { commits: 1, files: 1, adds: 1, dels: 0 }, lastCommitAt,
});

const pr = (number: number, source: string, overrides: Partial<PRItem> = {}): PRItem => ({
  number, title: `PR ${number}`, author: 'dev', repo: REPO, source, target: 'main', state: 'OPEN', isDraft: false,
  url: `https://github.com/${REPO}/pull/${number}`, updatedAt: HOURS_AGO_3, ...overrides,
});

const git = (currentBranch: string, branches: GitBranchInfo[]): ProjectGit => ({
  base: 'main', currentBranch, baseCheckedOut: currentBranch === 'main', upstreamAhead: 0, upstreamBehind: 0,
  worktrees: [], branches, computedAt: HOURS_AGO_3, generation: 1,
});

describe('openPRTargetOptions', () => {
  it('offers the base, branches newest first, then open PRs of the project repos targeting their head branch', () => {
    const options = openPRTargetOptions({
      git: git('feat/current', [branch('undated', GO_ZERO_TIME), branch('older', DAYS_AGO_2), branch('feat/current', HOURS_AGO_3), branch('newer', HOURS_AGO_3), branch('feat/stack', DAYS_AGO_2)]),
      prs: [
        pr(7, 'feat/stack', { isDraft: true }),
        pr(9, 'feat/review', { target: 'release' }),
        pr(8, 'feat/current'),
        pr(6, 'feat/merged', { state: 'MERGED' }),
        pr(5, 'feat/elsewhere', { repo: OTHER_REPO }),
      ],
      repos: [REPO],
    });
    expect(options).toEqual([
      { value: 'main', label: 'main', description: 'Base branch', group: 'Branches' },
      { value: 'newer', label: 'newer', group: 'Branches' },
      { value: 'older', label: 'older', group: 'Branches' },
      { value: 'undated', label: 'undated', group: 'Branches' },
      { value: 'feat/review', label: '#9 PR 9', description: 'feat/review → release', group: 'Pull requests' },
      { value: 'feat/stack', label: '#7 PR 7', description: 'feat/stack → main · draft', group: 'Pull requests' },
    ]);
  });

  it('keeps the base when pushing from it, since that opens a PR from a new topic branch', () => {
    expect(openPRTargetOptions({ git: git('main', []), prs: [], repos: [REPO] }).map(option => option.value)).toEqual(['main']);
  });
});
