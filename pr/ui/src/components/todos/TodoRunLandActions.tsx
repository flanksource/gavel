import { useState } from 'react';
import { useQuery } from '@tanstack/react-query';
import { Button, InputField, SplitButton } from '@flanksource/clicky-ui/components';
import { SessionTail } from '@flanksource/clicky-ui/ai';
import { UiGitMerge, UiGitPr, UiSparkles } from '@flanksource/clicky-ui/icons';
import { useProjectGit } from '../../projectGitQueries';
import { useBranchAIMerge } from '../branchAIMerge';
import type { TodoCommitFile, TodoLandPlan } from '../../types';
import type { LatestRunWorkspace } from './runWorkspace';
import { TodoRunLandingSummary } from './TodoRunLandingSummary';
import { todoQueryKeys } from './todoQueries';
import { useTodoLandMutation, useTodoRemovePRFilesMutation, type TodoLandRequest } from './todoMutations';
import { currentAuthMode, fetchJSON } from '../../query';
import { hostControlsVisible } from '../../hostedUI';

/**
 * Why the run's branch cannot be landed yet, mirroring the server's refusals
 * (todos/land): no run branch, a worktree kept with uncommitted paths, or
 * nothing past setup. Empty when landing may be attempted.
 */
export function landBlockedReason({ workspace }: LatestRunWorkspace): string {
  const worktree = workspace.worktree;
  if (!worktree?.branch) return 'The run worked in the checkout itself, so there is no run branch to land.';
  const dirty = worktree.dirty?.length ?? 0;
  if (worktree.kept && dirty > 0) {
    return `The run's worktree was kept with ${dirty} uncommitted path${dirty === 1 ? '' : 's'}: commit or discard them in ${worktree.path || 'the worktree'} before landing.`;
  }
  if (!worktree.setup || !worktree.head || worktree.setup === worktree.head) return 'The run made no commits to land.';
  return '';
}

/** A file's label in the landing's file list: a rename names both of its paths. */
function fileLabel(file: TodoCommitFile): string {
  return file.previousPath ? `${file.previousPath} → ${file.path}` : file.path;
}

/** The paths the server names a file by: a rename's previous path and its current one. */
function filePaths(file: TodoCommitFile): string[] {
  return file.previousPath ? [file.previousPath, file.path] : [file.path];
}

/** paths with path added, or taken out when it was there. */
function toggled(paths: ReadonlySet<string>, path: string): ReadonlySet<string> {
  const next = new Set(paths);
  if (!next.delete(path)) next.add(path);
  return next;
}

/** How a hosted todo's newest run lands, or landed: its branch's files and open pull request. */
function useLandPlan(dir: string, todoRef: string, enabled: boolean) {
  return useQuery({
    queryKey: todoQueryKeys.landPlan(dir, todoRef),
    queryFn: ({ signal }) => fetchJSON<TodoLandPlan>({
      url: `/api/todos/land/plan?${new URLSearchParams({ dir, ref: todoRef }).toString()}`,
      signal,
      context: 'Could not read how the run lands',
    }),
    enabled,
  });
}

export interface TodoRunLandActionsProps {
  dir: string;
  todoRef: string;
  /** The PR title a hosted landing starts from. */
  todoTitle: string;
  latest: LatestRunWorkspace;
  /** The project the todo's workspace is; a failed merge offers the AI merge prompt only with it. */
  projectName?: string;
}

/**
 * Why a failed merge cannot be handed to the AI merge prompt, which needs the
 * project to prepare a worktree in and the branch its checkout has checked out.
 */
export function aiMergeBlockedReason({ projectName, target, branch }: { projectName?: string; target?: string; branch?: string }): string {
  if (!projectName) return 'The todo\'s workspace is not a registered project.';
  if (!branch) return 'The run has no branch to merge.';
  if (!target) return 'The project\'s checkout is not on a branch.';
  return '';
}

/**
 * Lands the todo's latest run branch — "Merge into current branch" or "Create
 * PR" (draft from the menu) — and, once landed, shows the landing in place of
 * the actions. A hosted run lands only as a PR, whose title starts as the
 * todo's and can be edited, carrying the files left ticked of every file its
 * branch changed; a run whose branch already has an open PR is added to it as
 * it is, and files come out of that PR once landed. Server refusals (409) and a
 * recorded landing whose cleanup failed (500) render inline.
 */
export function TodoRunLandActions({ dir, todoRef, todoTitle, latest, projectName }: TodoRunLandActionsProps) {
  const land = useTodoLandMutation(dir, todoRef);
  const ai = useBranchAIMerge({ projectName: projectName ?? '' });
  const landing = latest.attempt.landing ?? land.data?.landing;
  const hosted = !hostControlsVisible(currentAuthMode());
  // The edited PR title belongs to one todo; until edited (or after switching
  // todos) the title follows the todo's current title.
  const [titleEdit, setTitleEdit] = useState<{ todoRef: string; value: string } | null>(null);
  const title = titleEdit?.todoRef === todoRef ? titleEdit.value : todoTitle;
  const [unticked, setUnticked] = useState<ReadonlySet<string>>(new Set());
  const plan = useLandPlan(dir, todoRef, hosted && (landing ? landing.via === 'pr' : !landBlockedReason(latest)));
  const branchFiles = plan.data?.files ?? [];
  const openPR = plan.data?.pullRequest ?? null;
  const blocked = landBlockedReason(latest) || (hosted ? hostedLandBlockedReason() : '');
  const worktree = latest.workspace.worktree;
  const disabled = !!blocked || land.isPending || ai.active;
  const mergeFailed = !hosted && !!land.error && land.variables?.via === 'merge';
  const git = useProjectGit(projectName ?? '', { enabled: mergeFailed && !!projectName });
  const aiTarget = git.data?.currentBranch;
  const aiBlocked = aiMergeBlockedReason({ projectName, target: aiTarget, branch: worktree?.branch });
  const fixWithAI = () => {
    if (aiBlocked || !worktree?.branch || !aiTarget || !land.error) return;
    const failure = land.error.message;
    land.reset();
    void ai.start({
      branch: worktree.branch, base: aiTarget, source: worktree.path && !worktree.removed ? 'existing' : 'new',
      mode: 'incremental', message: '', conflicts: [], failure, ahead: latest.workspace.commits?.length ?? 0,
    }, {});
  };
  const submit = (request: TodoLandRequest) => land.mutate(hosted && !openPR
    ? {
      ...request,
      title: title.trim(),
      leaveOut: branchFiles.filter(file => unticked.has(file.path)).flatMap(filePaths),
    }
    : request);

  function hostedLandBlockedReason(): string {
    if (plan.isPending) return 'Loading the run\'s files…';
    if (plan.isError) return plan.error.message;
    if (openPR) return '';
    if (!title.trim()) return 'A PR needs a title.';
    if (branchFiles.every(file => unticked.has(file.path))) return 'Tick at least one file to land.';
    return '';
  }

  const alertClass = 'basis-full whitespace-pre-wrap break-words rounded border border-red-500/30 bg-red-500/5 px-2 py-1.5 text-[11px] text-red-600';

  return (
    <>
    <span className="flex min-w-0 flex-col items-end gap-1">
      {landing ? (
        <TodoRunLandingSummary landing={landing} />
      ) : (
        <span className="inline-flex max-w-full flex-wrap items-center gap-1.5" title={blocked || undefined}>
          {hosted && !openPR && (
            <InputField
              aria-label="PR title"
              placeholder="PR title"
              value={title}
              disabled={land.isPending}
              onChange={value => setTitleEdit({ todoRef, value })}
              className="h-8 w-64 max-w-full text-xs"
            />
          )}
          {/* A merge cherry-picks onto the host's checkout; a hosted run lands as a pull request. */}
          {!hosted && (
            <Button
              type="button"
              variant="outline"
              size="sm"
              disabled={disabled}
              loading={land.isPending && land.variables?.via === 'merge'}
              title={blocked || 'Cherry-pick the run\'s commits onto the checked-out branch'}
              onClick={() => submit({ via: 'merge' })}
            >
              <span className="flex items-center gap-1"><UiGitMerge />Merge into current branch</span>
            </Button>
          )}
          {openPR ? (
            <Button
              type="button"
              variant="outline"
              size="sm"
              disabled={disabled}
              loading={land.isPending}
              title={blocked || `The run's commits are already on pull request #${openPR.number}; record the run as landed there`}
              onClick={() => submit({ via: 'pr' })}
            >
              <span className="flex items-center gap-1"><UiGitPr />Add to PR #{openPR.number}</span>
            </Button>
          ) : (
            <SplitButton
              variant="outline"
              size="sm"
              disabled={disabled}
              loading={land.isPending && land.variables?.via === 'pr'}
              title={blocked || 'Pull request options'}
              label={<span className="flex items-center gap-1"><UiGitPr />Create PR</span>}
              onClick={() => submit({ via: 'pr' })}
              items={[{
                label: <span className="flex items-center gap-2"><UiGitPr />Create draft PR</span>,
                onSelect: () => submit({ via: 'pr', draft: true }),
              }]}
            />
          )}
        </span>
      )}
      {hosted && !landing && branchFiles.length > 0 && (openPR ? (
        <span className="flex max-w-md flex-col items-start gap-0.5 text-[11px]">
          <span className="text-muted-foreground">Files in PR #{openPR.number}</span>
          {branchFiles.map(file => <span key={file.path} className="font-mono">{fileLabel(file)}</span>)}
        </span>
      ) : (
        <fieldset className="flex max-w-md flex-col items-start gap-0.5 text-[11px]">
          <legend className="text-muted-foreground">Files in the PR</legend>
          {branchFiles.map(file => (
            <label key={file.path} className="flex items-center gap-1.5 font-mono">
              <input
                type="checkbox"
                aria-label={fileLabel(file)}
                checked={!unticked.has(file.path)}
                disabled={land.isPending}
                onChange={() => setUnticked(current => toggled(current, file.path))}
              />
              <span>{fileLabel(file)}</span>
            </label>
          ))}
        </fieldset>
      ))}
      {hosted && landing && openPR && (
        <RemovePullRequestFiles dir={dir} todoRef={todoRef} pullRequest={openPR} files={branchFiles} />
      )}
    </span>
    {hosted && plan.isError && !landing && <div role="alert" className={alertClass}>{plan.error.message}</div>}
    {land.error && (
      <div role="alert" className={alertClass}>
        {land.error.message}
        {mergeFailed && (
          <div className="mt-1.5 flex items-center gap-2">
            <span className="inline-flex" title={aiBlocked || `Rebase ${worktree?.branch} onto ${aiTarget} with an agent, resolve conflicts and land it`}>
              <Button variant="outline" size="sm" className="h-7 text-xs" disabled={!!aiBlocked || git.isLoading} onClick={fixWithAI}>
                <UiSparkles />Fix with AI
              </Button>
            </span>
            {aiBlocked && !git.isLoading &&<span className="text-muted-foreground">{aiBlocked}</span>}
          </div>
        )}
      </div>
    )}
    {ai.active && (
      <div className="flex basis-full items-center gap-2 text-xs">
        {ai.state.status === 'running' && ai.state.sessionId
          ? <SessionTail src={`/api/v1/sessions/${encodeURIComponent(ai.state.sessionId)}`} className="min-w-0 flex-1" />
          : <span className="min-w-0 flex-1 text-muted-foreground">Starting the AI merge…</span>}
        {ai.state.status === 'running' && <Button variant="ghost" size="sm" className="h-6 px-2 text-xs" onClick={() => { void ai.stop(); }}>Stop</Button>}
      </div>
    )}
    {ai.state.status === 'failed' && <div role="alert" className={alertClass}>AI merge failed: {ai.state.error}</div>}
    </>
  );
}

interface RemovePullRequestFilesProps {
  dir: string;
  todoRef: string;
  pullRequest: NonNullable<TodoLandPlan['pullRequest']>;
  /** Every file the pull request's branch changed. */
  files: TodoCommitFile[];
}

/**
 * Takes the files ticked out of a landed run's open pull request: the server
 * puts them back on its branch as they were where the branch left its base.
 * At least one file stays in the pull request.
 */
function RemovePullRequestFiles({ dir, todoRef, pullRequest, files }: RemovePullRequestFilesProps) {
  const remove = useTodoRemovePRFilesMutation(dir, todoRef);
  const [choosing, setChoosing] = useState(false);
  const [ticked, setTicked] = useState<ReadonlySet<string>>(new Set());
  if (!choosing) {
    return (
      <Button type="button" variant="outline" size="sm" onClick={() => setChoosing(true)}>
        Remove files from PR #{pullRequest.number}
      </Button>
    );
  }
  const reason = ticked.size === 0
    ? 'Tick the files to take out of the pull request.'
    : files.every(file => ticked.has(file.path)) ? 'A pull request keeps at least one file.' : '';
  return (
    <fieldset className="flex max-w-md flex-col items-start gap-0.5 text-[11px]">
      <legend className="text-muted-foreground">Files to remove from PR #{pullRequest.number}</legend>
      {files.map(file => (
        <label key={file.path} className="flex items-center gap-1.5 font-mono">
          <input
            type="checkbox"
            aria-label={fileLabel(file)}
            checked={ticked.has(file.path)}
            disabled={remove.isPending}
            onChange={() => setTicked(current => toggled(current, file.path))}
          />
          <span>{fileLabel(file)}</span>
        </label>
      ))}
      <Button
        type="button"
        variant="outline"
        size="sm"
        disabled={!!reason}
        loading={remove.isPending}
        title={reason || 'Put the ticked files back as they were where the branch left its base'}
        onClick={() => remove.mutate(files.filter(file => ticked.has(file.path)).flatMap(filePaths), {
          onSuccess: () => {
            setTicked(new Set());
            setChoosing(false);
          },
        })}
      >
        Remove from PR
      </Button>
      {remove.error && (
        <span role="alert" className="max-w-md whitespace-pre-wrap text-[11px] text-red-600">
          {remove.error.message}
        </span>
      )}
    </fieldset>
  );
}
