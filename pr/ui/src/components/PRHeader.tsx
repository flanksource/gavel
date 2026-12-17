import type { ReactNode } from 'react';
import { UiGitMerge } from '@flanksource/clicky-ui/icons';
import type { PRItem, PRDetail, Project } from '../types';
import { reviewColor, stateColor } from '../utils';
import { buildRoute, emptyRouteState } from '../routes';
import { branchRef } from '../projectRef';
import { Avatar } from './Avatar';
import { RelativeTime } from './RelativeTime';
import { checkProgress, hasMergeConflict } from './prStatus';

// prBranchHref links a PR branch to the project checking out its repo: the
// repo's default branch is the main checkout, any other branch its ?ref=br:
// view. Undefined when no local project tracks the repo.
function prBranchHref({ pr, projects, branch }: { pr: PRItem; projects: Project[]; branch: string }): string | undefined {
  const project = projects.find(item => item.repos.includes(pr.repo));
  if (!project) return undefined;
  const projectRef = branch === pr.repoDefaultBranch ? '' : branchRef(branch);
  return buildRoute({ ...emptyRouteState(), tab: 'projects', selectedPath: project.name, projectRef });
}

function BranchLink({ pr, projects, branch }: { pr: PRItem; projects: Project[]; branch: string }) {
  const href = prBranchHref({ pr, projects, branch });
  const className = 'text-cyan-600 font-mono text-xs';
  return href
    ? <a href={href} className={`${className} hover:underline`} title={`Open ${branch} in the project`}>{branch}</a>
    : <span className={className}>{branch}</span>;
}

interface Props {
  pr: PRItem;
  detail: PRDetail | null;
  projects: Project[];
  narrow: boolean;
  action: ReactNode;
}

export function PRHeader({ pr, detail, projects, narrow, action }: Props) {
  const info = detail?.pr;
  const authorAvatarUrl = pr.authorAvatarUrl || info?.author?.avatarUrl;
  return (
    <div className="[overflow-wrap:anywhere]">
      <div className="flex flex-wrap items-start gap-3 mb-2">
        <div className="flex min-w-0 flex-[1_1_20rem] items-start gap-2">
          <Avatar
            src={pr.repoAvatarUrl}
            alt={pr.repo}
            size={narrow ? 24 : 36}
            rounded="md"
            href={`https://github.com/${pr.repo}`}
            title={pr.repo}
          />
          <div className="min-w-0 flex-1">
            <h2 className="text-base font-semibold text-foreground">{pr.title}</h2>
            <div className="mt-1 flex flex-wrap items-center gap-x-2 gap-y-1 text-xs text-muted-foreground">
              <a href={pr.url} target="_blank" rel="noopener" className="text-blue-600 hover:underline">
                {pr.repo}#{pr.number}
              </a>
              <span className="inline-flex min-w-0 items-center gap-1">
                <Avatar src={authorAvatarUrl} alt={pr.author} size={16} href={`https://github.com/${pr.author}`} title={pr.author} />
                <a href={`https://github.com/${pr.author}`} target="_blank" rel="noopener" className="hover:text-blue-600 hover:underline">
                  @{pr.author}
                </a>
              </span>
              <span className="whitespace-nowrap"><RelativeTime iso={pr.updatedAt} /></span>
            </div>
          </div>
        </div>
        {!narrow && action}
      </div>
      <div className="mb-2 flex flex-wrap items-center gap-x-4 gap-y-1 text-sm">
        <div className="min-w-0">
          <BranchLink pr={pr} projects={projects} branch={pr.source} />{' '}
          <span className="inline-block max-w-full align-top">
            <span className="mr-1 text-muted-foreground">→</span>
            <BranchLink pr={pr} projects={projects} branch={pr.target} />
          </span>
        </div>
        <PRStatus pr={pr} detail={detail} />
      </div>
    </div>
  );
}

const CHIP = 'inline-flex items-center gap-1 rounded-full px-2 py-0.5 text-xs font-medium';

function PRStatus({ pr, detail }: Pick<Props, 'pr' | 'detail'>) {
  const info = detail?.pr;
  const review = info?.reviewDecision || pr.reviewDecision;
  const mergeable = hasMergeConflict(pr, info) ? 'CONFLICTING' : info?.mergeable || pr.mergeable;
  const checks = checkProgress(detail);
  const draft = info?.isDraft ?? pr.isDraft;
  const state = info?.state || pr.state;

  return (
    <div className="flex flex-wrap items-center gap-1.5">
      <span className={`${CHIP} bg-muted ${stateColor(state, draft)}`}>{draft ? 'Draft' : titleCase(state)}</span>
      {review && <span className={`${CHIP} bg-muted ${reviewColor(review)}`}>{titleCase(review)}</span>}
      {mergeable && (
        <span className={`${CHIP} ${mergeable === 'MERGEABLE' ? 'bg-muted text-muted-foreground' : mergeable === 'CONFLICTING' ? 'bg-red-500/10 text-red-700 dark:text-red-400' : 'bg-yellow-500/10 text-yellow-700'}`}>
          {mergeable === 'CONFLICTING' && <UiGitMerge />}
          {mergeable === 'MERGEABLE' ? 'No conflicts' : titleCase(mergeable)}
        </span>
      )}
      {checks.failed.length > 0 && (
        <span className={`${CHIP} bg-red-500/10 text-red-700 dark:text-red-400`} title={checks.failed.join('\n')}>
          {checks.failed.length} of {checks.total} check{checks.total === 1 ? '' : 's'} failing
        </span>
      )}
      {checks.waiting.length > 0 && (
        <span className={`${CHIP} bg-yellow-500/10 text-yellow-700 dark:text-yellow-400`} title={checks.waiting.join('\n')}>
          {checks.waiting.length} of {checks.total} check{checks.total === 1 ? '' : 's'} pending
        </span>
      )}
    </div>
  );
}

function titleCase(value: string): string {
  const words = value.replace(/_/g, ' ').toLowerCase();
  return words.charAt(0).toUpperCase() + words.slice(1);
}
