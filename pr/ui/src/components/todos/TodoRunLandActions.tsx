import { useState } from 'react';
import { useQuery } from '@tanstack/react-query';
import { Button, InputField, SplitButton } from '@flanksource/clicky-ui/components';
import { UiGitMerge, UiGitPr } from '@flanksource/clicky-ui/icons';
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
export function TodoRunLandActions({ dir, todoRef, todoTitle, latest }: TodoRunLandActionsProps) {
  const land = useTodoLandMutation(dir, todoRef);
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
  const disabled = !!blocked || land.isPending;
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

  return (
    <span className="flex min-w-0 flex-col items-end gap-1">
      {landing ? (
        <TodoRunLandingSummary landing={landing} />
      ) : (
        <span className="inline-flex items-center gap-1.5" title={blocked || undefined}>
          {hosted && !openPR && (
            <InputField
              aria-label="PR title"
              placeholder="PR title"
              value={title}
              disabled={land.isPending}
              onChange={value => setTitleEdit({ todoRef, value })}
              className="h-8 w-64 text-xs"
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
      {hosted && plan.isError && !landing && (
        <span role="alert" className="max-w-md whitespace-pre-wrap text-right text-[11px] text-red-600">
          {plan.error.message}
        </span>
      )}
      {land.error && (
        <span role="alert" className="max-w-md whitespace-pre-wrap text-right text-[11px] text-red-600">
          {land.error.message}
        </span>
      )}
    </span>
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
