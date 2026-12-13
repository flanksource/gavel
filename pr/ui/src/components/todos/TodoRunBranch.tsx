import type { MouseEvent, ReactNode } from 'react';
import { branchRef } from '../../projectRef';
import { buildRoute, emptyRouteState } from '../../routes';
import { Badge } from '@flanksource/clicky-ui/data';
import { UiGitBranch, UiWarningTriangle } from '@flanksource/clicky-ui/icons';
import type { TodoEvent } from '../../types';
import { lineComments, type LineCommentAnchor, type LineCommentPatch } from './lineComments';
import { TodoRunChanges } from './TodoRunChanges';
import { useTodoSessionDetail } from './TodoSessionDetail';
import { latestRunWorkspace, shortSha, type LatestRunWorkspace } from './runWorkspace';
import { TodoWorktreeStatus } from './TodoWorktreeStatus';

function KeptWorktreeWarning({ path, reason, dirty }: { path?: string; reason?: string; dirty: number }) {
  return (
    <div role="alert" className="flex items-start gap-2 border-b border-border bg-amber-500/10 px-3 py-2 text-xs text-amber-700 [[data-theme=dark]_&]:text-amber-300">
      <UiWarningTriangle className="mt-0.5 shrink-0" aria-hidden="true" />
      <span className="min-w-0">
        Worktree kept at <span className="break-all font-mono">{path || 'an unrecorded path'}</span>
        {reason ? `: ${reason}` : ''}
        {dirty > 0 ? ` · ${dirty} uncommitted path${dirty === 1 ? '' : 's'}` : ''}
      </span>
    </div>
  );
}

// BranchLink opens the run's branch on the Projects page, which shows its
// worktree when one is checked out. A plain click routes in place; modified
// clicks keep the href's new-tab behaviour.
function BranchLink({ project, branch, onOpenProject }: { project: string; branch: string; onOpenProject?: TodoRunBranchProps['onOpenProject'] }) {
  const ref = branchRef(branch);
  const open = (event: MouseEvent<HTMLAnchorElement>) => {
    if (!onOpenProject || event.button !== 0 || event.metaKey || event.ctrlKey || event.shiftKey || event.altKey) return;
    event.preventDefault();
    onOpenProject(project, ref);
  };
  return (
    <a href={buildRoute({ ...emptyRouteState(), tab: 'projects', selectedPath: project, projectRef: ref })} onClick={open}
      className="min-w-0 hover:underline" title={`Open ${branch} in Projects`}>
      <Badge variant="outline" size="sm" icon={UiGitBranch} className="cursor-pointer text-primary">{branch}</Badge>
    </a>
  );
}

export interface TodoRunBranchProps {
  dir: string;
  todoRef: string;
  /** The todo's project; with it the branch chip links to that branch on the Projects page. */
  projectName?: string;
  /** Routes that link in place; without it the link is an ordinary page link. */
  onOpenProject?: (project: string, projectRef: string) => void;
  /**
   * Actions for the run's branch (e.g. landing it), rendered as items of the
   * header's wrapping row: an item with `basis-full` takes a full-width line.
   */
  renderActions?: (latest: LatestRunWorkspace) => ReactNode;
  /** The todo's events; with `onPatch`, enables line comments on the run's diffs. */
  events?: TodoEvent[];
  /** Sends a todo PATCH and resolves true once the server accepted it. */
  onPatch?: (patch: LineCommentPatch) => Promise<boolean>;
}

/**
 * The branch the todo's latest run worked on, read from the run's recorded
 * workspace: the branch chip, the agent's own setup…head range, a warning when
 * teardown kept the worktree, and the commits it made. Renders nothing until a
 * run records a worktree or commits.
 */
export function TodoRunBranch({ dir, todoRef, projectName, onOpenProject, renderActions, events, onPatch }: TodoRunBranchProps) {
  const { detail, error } = useTodoSessionDetail(dir, todoRef, !!todoRef);
  const latest = detail ? latestRunWorkspace(detail.attempts) : null;
  if (!latest && !error) return null;
  const worktree = latest?.workspace.worktree;
  const commits = latest?.workspace.commits ?? [];
  const lineCommentsProps = events && onPatch
    ? {
        comments: lineComments(events),
        onCreate: async (anchor: LineCommentAnchor, body: string) => {
          if (!(await onPatch({ lineComment: { anchor, body } }))) throw new Error('The comment was not saved');
        },
        onResolve: async (id: string, resolved: boolean) => {
          if (!(await onPatch({ resolveComment: { id, resolved } }))) throw new Error('The comment could not be updated');
        },
      }
    : undefined;

  return (
    <section className="overflow-hidden rounded-lg border border-border bg-card shadow-sm">
      <div className="flex flex-wrap items-center gap-2 border-b border-border bg-muted/30 px-3 py-2.5">
        <span className="inline-flex h-6 w-6 shrink-0 items-center justify-center rounded-md border border-border bg-background text-muted-foreground">
          <UiGitBranch className="text-xs" />
        </span>
        <span className="text-xs font-semibold uppercase tracking-wide text-muted-foreground">Run branch</span>
        {worktree?.branch && (projectName && !worktree.branchDeleted
          ? <BranchLink project={projectName} branch={worktree.branch} onOpenProject={onOpenProject} />
          : <Badge variant="outline" size="sm" icon={UiGitBranch} clickToCopy>{worktree.branch}</Badge>)}
        {worktree?.setup && worktree.head && (
          <span className="font-mono text-[11px] text-muted-foreground" title={`${worktree.setup}..${worktree.head}`}>
            {`${shortSha(worktree.setup)}…${shortSha(worktree.head)}`}
          </span>
        )}
        {worktree?.branchDeleted && <span className="text-[11px] text-muted-foreground">branch deleted</span>}
        {latest && <span className="text-[11px] text-muted-foreground">Attempt #{latest.attempt.ordinal}</span>}
        <span className="ml-auto text-[11px] tabular-nums text-muted-foreground">{commits.length} {commits.length === 1 ? 'commit' : 'commits'}</span>
        {latest && renderActions?.(latest)}
      </div>
      {error && <div className="whitespace-pre-wrap px-3 py-2 text-xs text-red-600">{error}</div>}
      {worktree && <TodoWorktreeStatus dir={dir} worktree={worktree} />}
      {worktree?.kept && <KeptWorktreeWarning path={worktree.path} reason={worktree.keptReason} dirty={worktree.dirty?.length ?? 0} />}
      {(commits.length > 0 || (worktree?.setup && worktree.head)) && (
        <TodoRunChanges
          dir={dir}
          worktree={worktree}
          commits={commits}
          landing={latest?.attempt.landing}
          attemptId={latest?.attempt.promptRunId}
          lineComments={lineCommentsProps}
        />
      )}
    </section>
  );
}
