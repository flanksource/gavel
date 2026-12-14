import { useCallback, useEffect, useMemo, useRef, useState } from 'react';
import { useMutation, useQueryClient } from '@tanstack/react-query';
import { Icon, TaskProgress, taskStatusColor, taskStatusIcon, type TaskControlAction, type TaskSnapshot } from '@flanksource/clicky-ui/data';
import { useTaskRun, useTaskRuns } from '@flanksource/clicky-ui/hooks';
import { Button } from '@flanksource/clicky-ui/components';
import { UiCheck, UiChevronDown, UiChevronUp, UiGitPr } from '@flanksource/clicky-ui/icons';
import { formatDuration } from '@flanksource/clicky-ui/utils';
import { createPortal } from 'react-dom';
import { useIsMobile } from '../useIsMobile';
import { useCommitStatusSlot } from './commitStatusSlot';
import { queryKeys } from '../query';
import {
  projectCommitEntries,
  projectCommitLockedFiles,
  projectCommitTaskControlKey,
  projectCommitTaskKeys,
  requestProjectCommitTaskControl,
  type ProjectCommitTaskControl,
} from './project-commit-tasks';

const COMMIT_CONFIRMATION_MS = 4000;

interface Props {
  recovering?: boolean;
  projectName: string;
  // Absolute path of the linked worktree whose commit runs are shown; omitted
  // for the main checkout, which shows only runs that carry no worktree label.
  worktree?: string;
  preferredRunId?: string;
  onLockedFilesChange: (files: Map<string, number>) => void;
  onFinishedTasksChange?: (tasks: Map<string, string>) => void;
  onErrorChange: (error: string) => void;
  onComplete: () => void;
  onRunChange: (runId: string) => void;
}

export function ProjectCommitTasks({
  recovering = false,
  projectName,
  worktree,
  preferredRunId,
  onLockedFilesChange,
  onFinishedTasksChange,
  onErrorChange,
  onComplete,
  onRunChange,
}: Props) {
  const mobile = useIsMobile();
  const [expandedRun, setExpandedRun] = useState('');
  const [watchedRun, setWatchedRun] = useState('');
  const [settledRun, setSettledRun] = useState('');
  const slot = useCommitStatusSlot();
  const queryClient = useQueryClient();
  const labels = useMemo(() => ({ project: projectName, ...(worktree ? { worktree } : {}) }), [projectName, worktree]);
  const listed = useTaskRuns({
    basePath: '/api/v1',
    kind: 'gavel-commit',
    labels,
    enabled: !preferredRunId,
  });
  const runsStatus = listed.status;
  // A label filter can only require a label, not its absence, so the main
  // checkout drops the runs the queue labelled with a worktree here. The same
  // check keeps a listing fetched for the previous ref off screen while a new
  // one is still loading.
  const runs = useMemo(
    () => listed.runs.filter(run => (run.labels?.worktree ?? '') === (worktree ?? '')),
    [listed.runs, worktree],
  );
  const runId = preferredRunId || runs[0]?.id || '';
  const { snapshots, isComplete, status: runStatus } = useTaskRun({
    id: runId,
    basePath: '/api/v1',
    enabled: runId !== '',
  });
  const completionReported = useRef('');
  const pendingControls = useRef(new Set<string>());
  const controlMutation = useMutation({
    mutationFn: requestProjectCommitTaskControl,
    onSuccess: async (followRunId, request) => {
      if (followRunId !== request.runId) onRunChange(followRunId);
      await queryClient.invalidateQueries({ queryKey: queryKeys.projectStatusScope(projectName) });
    },
  });

  const ownership = useMemo(() => {
    try {
      return { locked: projectCommitLockedFiles(snapshots), error: '' };
    } catch (cause) {
      return {
        locked: new Map<string, number>(),
        error: cause instanceof Error ? cause.message : 'Commit task metadata is invalid.',
      };
    }
  }, [snapshots]);

  useEffect(() => {
    if (!preferredRunId) queryClient.setQueryData(projectCommitTaskKeys.runs(projectName, worktree), runs);
  }, [preferredRunId, projectName, queryClient, runs, worktree]);
  useEffect(() => {
    if (runId) queryClient.setQueryData(projectCommitTaskKeys.run(projectName, runId), snapshots);
  }, [projectName, queryClient, runId, snapshots]);

  const controlError = controlMutation.error instanceof Error ? controlMutation.error.message : '';
  const runsError = runsStatus.startsWith('connection lost') ? `Commit task list ${runsStatus}.` : '';
  const runError = runStatus.startsWith('connection lost') ? `Commit task stream ${runStatus}.` : '';
  const reportedError = ownership.error || controlError || runError || runsError;

  const group = snapshots.find(snapshot => snapshot.type === 'group');
  const succeeded = isComplete && !reportedError && group?.status === 'success';
  const confirming = mobile && succeeded && watchedRun === runId && settledRun !== runId;
  useEffect(() => {
    if (runId && !isComplete) setWatchedRun(runId);
  }, [isComplete, runId]);
  useEffect(() => {
    if (!confirming) return;
    const timer = setTimeout(() => setSettledRun(runId), COMMIT_CONFIRMATION_MS);
    return () => clearTimeout(timer);
  }, [confirming, runId]);
  useEffect(() => onLockedFilesChange(ownership.locked), [onLockedFilesChange, ownership.locked]);
  useEffect(() => {
    onFinishedTasksChange?.(new Map(snapshots
      .filter(task => task.type === 'task' && task.status !== 'pending' && task.status !== 'running')
      .map(task => [task.id, task.status])));
  }, [onFinishedTasksChange, snapshots]);
  useEffect(() => onErrorChange(reportedError), [onErrorChange, reportedError]);
  useEffect(() => {
    if (!preferredRunId || !runId || !isComplete || completionReported.current === runId) return;
    completionReported.current = runId;
    onComplete();
  }, [isComplete, onComplete, preferredRunId, runId]);

  const control = useCallback(async (request: ProjectCommitTaskControl) => {
    const key = projectCommitTaskControlKey(request);
    if (pendingControls.current.has(key)) return;
    pendingControls.current.add(key);
    controlMutation.reset();
    try {
      await controlMutation.mutateAsync(request);
    } catch {
      // React Query retains the error for the visible task-panel alert.
    } finally {
      pendingControls.current.delete(key);
    }
  }, [controlMutation.mutateAsync, controlMutation.reset]);
  const controlGroup = (action: TaskControlAction) => {
    void control({ projectName, runId, action });
  };
  const controlTask = (action: TaskControlAction, task: TaskSnapshot) => {
    void control({ projectName, runId, taskId: task.id, action });
  };

  if (!runId || snapshots.length === 0) {
    if (!reportedError) return null;
    return (
      <section aria-label="Commit tasks" className="shrink-0 border-b border-border px-4 py-3">
        <div role="alert" className="text-xs text-red-600 dark:text-red-400">{reportedError}</div>
      </section>
    );
  }
  const collapsed = mobile && succeeded;
  const failed = mobile && isComplete && group?.status === 'failed';
  // On a wide screen a successful run reads as one line until it is opened; a
  // run in flight keeps its live progress and a failed one its retry controls.
  const summarized = !mobile && succeeded;
  const expanded = (!collapsed && !summarized && !failed) || expandedRun === runId;
  const toggleExpanded = () => setExpandedRun(expanded ? '' : runId);
  const prs = pushedPRs(snapshots);
  const actionLabel = failed && projectCommitEntries(group.details)?.some(entry => entry.action === 'open-pr') ? 'Open PR' : 'commit';
  const chip = collapsed && (
    <Button variant="ghost" size="icon" type="button" className="size-8 shrink-0 text-green-700 dark:text-green-400" aria-expanded={expanded}
      aria-label={expanded ? 'Hide commit details' : 'Show commit details'} title={expanded ? 'Hide commit details' : 'Commit complete · show details'}
      onClick={toggleExpanded}>
      <UiCheck />
    </Button>
  );
  const chipOnly = collapsed && !confirming && !expanded && slot;
  return (
    <>
      {chip && slot && createPortal(chip, slot)}
      {!chipOnly && (
        <section aria-label="Commit tasks" className={`shrink-0 border-b border-border bg-muted/30 ${failed ? 'max-h-[45%] overflow-auto px-3' : collapsed ? 'px-3 py-1' : summarized ? 'px-4 py-1.5' : 'px-4 py-3'}`}>
          {failed && <Button variant="ghost" aria-expanded={expanded} onClick={toggleExpanded} className="min-h-11 w-full justify-start px-0">
            <Icon icon={taskStatusIcon(group.status)} className="text-destructive" />
            Previous {actionLabel} failed
            <Icon icon={expanded ? UiChevronUp : UiChevronDown} className="ml-auto" />
          </Button>}
          {failed && expanded && group.controls?.includes('retry') && <div className="mb-2 flex flex-wrap items-center gap-2">
            <Button variant="outline" className="min-h-11" disabled={recovering || controlMutation.isPending} onClick={() => controlGroup('retry')}>Retry {actionLabel}</Button>
            {recovering && <span className="text-xs text-muted-foreground">Finish recovery before retrying.</span>}
          </div>}
          {summarized && <CommitRunSummary snapshots={snapshots} expanded={expanded} onToggle={toggleExpanded} />}
          {confirming && <div role="status" className="flex items-center gap-1.5 text-xs font-medium text-green-700 dark:text-green-400"><UiCheck />Commit complete</div>}
          {chip && !slot && !confirming && <div className="flex items-center justify-between text-xs"><span className="text-muted-foreground">Commit complete</span>{chip}</div>}
          {reportedError && <div role="alert" className="mb-2 text-xs text-red-600 dark:text-red-400">{reportedError}</div>}
          {!summarized && prs.length > 0 && <div className="mb-2 flex flex-wrap items-center gap-3"><PRLinks prs={prs} /></div>}
          {!ownership.error && expanded && !confirming && (
            <TaskProgress
              className={summarized ? 'mt-1.5' : undefined}
              snapshots={snapshots}
              compact
              onControl={failed || (recovering && isComplete) ? undefined : controlGroup}
              onTaskControl={failed || (recovering && isComplete) ? undefined : controlTask}
              metricsBaseUrl="/api/v1/tasks/metrics/"
            />
          )}
        </section>
      )}
    </>
  );
}

/** The PR a commit task pushed to, as `gavel commit --push` reported it on the task's details. */
export interface PushedPR {
  number: number;
  url: string;
  title?: string;
  created?: boolean;
}

/** Every PR the run's tasks pushed to, in task order, each once. */
export function pushedPRs(snapshots: readonly TaskSnapshot[]): PushedPR[] {
  const seen = new Map<string, PushedPR>();
  for (const task of snapshots) {
    if (task.type !== 'task') continue;
    const pr = (task.details as { pr?: Partial<PushedPR> } | undefined)?.pr;
    if (!pr) continue;
    if (typeof pr.number !== 'number' || typeof pr.url !== 'string' || pr.url === '') {
      throw new Error(`commit task ${task.id} reported a malformed PR: ${JSON.stringify(pr)}`);
    }
    seen.set(pr.url, pr as PushedPR);
  }
  return [...seen.values()];
}

function PRLinks({ prs }: { prs: readonly PushedPR[] }) {
  return (
    <>
      {prs.map(pr => (
        <a key={pr.url} href={pr.url} target="_blank" rel="noreferrer" data-commit-run-pr=""
          title={`${pr.created ? 'Opened' : 'Pushed to'} ${pr.title ? `"${pr.title}"` : `PR #${pr.number}`}`}
          className="inline-flex shrink-0 items-center gap-1 text-xs font-medium text-primary hover:underline">
          <UiGitPr />PR #{pr.number}
        </a>
      ))}
    </>
  );
}

/** A finished commit run on one line: its outcome, its steps, how long it took, the PR it opened, and a toggle for the full progress. */
function CommitRunSummary({ snapshots, expanded, onToggle }: { snapshots: TaskSnapshot[]; expanded: boolean; onToggle: () => void }) {
  const group = snapshots.find(snapshot => snapshot.type === 'group');
  if (!group) throw new Error('commit run has no group snapshot');
  const tasks = snapshots.filter(snapshot => snapshot.type === 'task');
  const done = tasks.filter(task => task.status !== 'running' && task.status !== 'pending').length;
  const elapsed = group.startedAt && group.finishedAt ? Date.parse(group.finishedAt) - Date.parse(group.startedAt) : undefined;
  return (
    <div className="flex w-full min-w-0 items-center gap-3">
    <Button type="button" variant="ghost" aria-expanded={expanded} onClick={onToggle} data-commit-run-summary=""
      title={expanded ? 'Hide commit details' : 'Show commit details'}
      className="h-auto min-w-0 flex-1 justify-start gap-2 p-0 text-left text-xs font-normal hover:text-foreground">
      <Icon icon={expanded ? UiChevronUp : UiChevronDown} className="shrink-0 text-muted-foreground" />
      <Icon icon={taskStatusIcon(group.status)} className={`shrink-0 ${taskStatusColor(group.status)}`} />
      <span className="shrink-0 font-medium text-foreground">{group.name}</span>
      <span className="flex min-w-0 flex-1 items-center gap-2 truncate text-muted-foreground">
        {tasks.map(task => (
          <span key={task.id} className="inline-flex min-w-0 items-center gap-0.5" title={task.error || task.status}>
            <Icon icon={taskStatusIcon(task.status)} className={`shrink-0 ${taskStatusColor(task.status)}`} />
            <span className="truncate">{task.name}</span>
          </span>
        ))}
      </span>
      {tasks.length > 0 && <span className="shrink-0 tabular-nums text-muted-foreground">{done}/{tasks.length}</span>}
      {elapsed !== undefined && <span className="shrink-0 tabular-nums text-muted-foreground">{formatDuration(elapsed)}</span>}
    </Button>
    <PRLinks prs={pushedPRs(snapshots)} />
    </div>
  );
}
