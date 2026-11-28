import type { FieldOption } from '@flanksource/clicky-ui/components';
import type { PRItem, ProjectGit } from '../../types';

const commitTime = (iso: string) => {
  const ms = Date.parse(iso);
  return ms > 0 ? ms : -Infinity;
};

/**
 * The upstreams Open PR can target: the base, then the project's branches with
 * the most recently committed first, then the open pull requests of the
 * project's repos, newest first. A pull request targets its head branch, so the
 * new PR stacks on it and the branch is rebased onto that head before the push;
 * a branch that is some PR's head is offered once, as that PR. The branch being
 * pushed and its own PR are left out — a PR cannot target itself — but the base
 * always stays: pushing from it opens the PR from a new topic branch.
 */
export function openPRTargetOptions({ git, prs, repos }: { git: ProjectGit; prs: readonly PRItem[]; repos: readonly string[] }): FieldOption[] {
  const current = git.currentBranch;
  const pullRequests = prs
    .filter(pr => pr.state.toLowerCase() === 'open' && repos.includes(pr.repo) && pr.source !== '' && pr.source !== current && pr.source !== git.base)
    .sort((a, b) => b.number - a.number);
  const prHeads = new Set(pullRequests.map(pr => pr.source));
  const branches = git.branches
    .filter(branch => branch.name !== git.base && branch.name !== current && !prHeads.has(branch.name))
    .sort((a, b) => commitTime(b.lastCommitAt) - commitTime(a.lastCommitAt));
  return [
    { value: git.base, label: git.base, description: 'Base branch', group: 'Branches' },
    ...branches.map(branch => ({ value: branch.name, label: branch.name, group: 'Branches' })),
    ...pullRequests.map(pr => ({
      value: pr.source,
      label: `#${pr.number} ${pr.title}`,
      description: `${pr.source} → ${pr.target}${pr.isDraft ? ' · draft' : ''}`,
      group: 'Pull requests',
    })),
  ];
}
