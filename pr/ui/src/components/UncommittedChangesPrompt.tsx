import { useEffect, useState } from 'react';
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { Button, Modal, SegmentedControl, type SegmentedOption } from '@flanksource/clicky-ui/components';
import { useTaskRun } from '@flanksource/clicky-ui/hooks';
import { UiEyeClosed, UiGitCommit, UiMinus } from '@flanksource/clicky-ui/icons';
import { fetchJSON, mutationJSON, queryKeys } from '../query';
import { projectApiUrl } from './projectApiUrl';
import { ProjectGitLockPrompt, useProjectGitLockRequest } from './ProjectGitLockPrompt';
import { projectDiffQueryKey } from './projectMutations';
import type { ProjectFileStatus, ProjectStatusResponse } from './ProjectStatusView';

/** What happens to one uncommitted file before landing. */
export type UncommittedChoice = 'commit' | 'ignore' | 'leave';

/** Landing the branch next: a merge refuses a dirty worktree, a PR can leave files behind. */
export type LandIntent = 'merge' | 'pr';

const CHOICES: SegmentedOption<UncommittedChoice>[] = [
  { id: 'commit', label: 'Commit', icon: UiGitCommit, title: 'Stage it and commit it onto the branch' },
  { id: 'ignore', label: 'Ignore', icon: UiEyeClosed, title: 'Add it to .gitignore' },
  { id: 'leave', label: 'Leave', icon: UiMinus, title: 'Leave it uncommitted; the PR carries only committed work' },
];

/**
 * The plan the prompt applies: files to add to .gitignore, files to stage and
 * commit, and whether files are left out. A merge cannot leave any behind,
 * since landing removes the worktree they sit in.
 */
export function uncommittedPlan({ files, choices, intent }: {
  files: readonly ProjectFileStatus[];
  choices: Readonly<Record<string, UncommittedChoice>>;
  intent: LandIntent;
}): { ignore: string[]; commit: string[]; leave: string[]; blocked: string } {
  const plan = { ignore: [] as string[], commit: [] as string[], leave: [] as string[] };
  for (const file of files) plan[choices[file.path] ?? defaultChoice(file)].push(file.path);
  const conflicted = files.filter(file => file.state === 'conflict' && (choices[file.path] ?? defaultChoice(file)) === 'commit');
  const blocked = conflicted.length > 0
    ? `Resolve the conflicts in ${conflicted.map(file => file.path).join(', ')} before committing them.`
    : intent === 'merge' && plan.leave.length > 0
      ? 'Merging removes the worktree, so every uncommitted file must be committed or ignored first.'
      : '';
  return { ...plan, blocked };
}

function defaultChoice(file: ProjectFileStatus): UncommittedChoice {
  return file.state === 'untracked' ? 'ignore' : 'commit';
}

/**
 * Asks what to do with the worktree's uncommitted files before landing the
 * branch: commit each one, add it to .gitignore, or (for a PR) leave it out.
 * Applying ignores the chosen files, stages and commits the rest through the
 * commit queue, then continues the landing once nothing that blocks it is left.
 */
export function UncommittedChangesPrompt({ projectName, worktree, branch, intent, onContinue, onClose }: {
  projectName: string;
  worktree: string;
  branch: string;
  intent: LandIntent;
  onContinue: () => void;
  onClose: () => void;
}) {
  const client = useQueryClient();
  const gitLock = useProjectGitLockRequest();
  const [choices, setChoices] = useState<Record<string, UncommittedChoice>>({});
  const [commitRun, setCommitRun] = useState('');
  const status = useQuery({
    queryKey: queryKeys.projectStatus(projectName, false, worktree),
    queryFn: ({ signal }) => fetchJSON<ProjectStatusResponse>({
      url: projectApiUrl({ projectName, resource: 'status', worktree }),
      signal,
      context: `Load the uncommitted files of ${branch}`,
    }),
  });
  const run = useTaskRun({ id: commitRun, basePath: '/api/v1', enabled: commitRun !== '' });
  const committing = commitRun !== '' && !run.isComplete;
  const commitFailed = commitRun !== '' && run.isComplete && run.snapshots.find(snapshot => snapshot.type === 'group')?.status !== 'success';
  const refresh = () => Promise.all([
    client.invalidateQueries({ queryKey: queryKeys.projectStatusScope(projectName) }),
    client.invalidateQueries({ queryKey: queryKeys.projectGit(projectName) }),
    client.invalidateQueries({ queryKey: queryKeys.projectGitSummary() }),
    client.invalidateQueries({ queryKey: queryKeys.agentSessions() }),
    client.invalidateQueries({ queryKey: projectDiffQueryKey(projectName) }),
  ]);
  const files = status.data?.files ?? [];
  const plan = uncommittedPlan({ files, choices, intent });
  const apply = useMutation({
    mutationFn: async () => {
      for (const path of plan.ignore) {
        await mutationJSON({ url: projectApiUrl({ projectName, resource: 'ignore', worktree }), method: 'POST', body: { path }, context: `Could not ignore ${path}` });
      }
      if (plan.commit.length === 0) return '';
      await mutationJSON({
        ...gitLock.request(), url: projectApiUrl({ projectName, resource: 'stage', worktree }), method: 'POST',
        body: { paths: plan.commit, unstage: false }, context: `Could not stage ${plan.commit.length} file${plan.commit.length === 1 ? '' : 's'}`,
      });
      const queued = await mutationJSON<{ runId?: string }>({
        ...gitLock.request(), url: `/api/projects/${encodeURIComponent(projectName)}/commit-queue`, method: 'POST',
        body: { action: 'commit', files: plan.commit, worktree }, context: `Could not queue the commit of ${branch}`,
      });
      if (!queued.runId) throw new Error(`Could not queue the commit of ${branch}: the response has no run id`);
      return queued.runId;
    },
    onSuccess: runId => setCommitRun(runId),
    onSettled: refresh,
  });
  // A finished commit changes the worktree: refetch so the prompt sees what is left.
  useEffect(() => {
    if (commitRun !== '' && run.isComplete) void refresh();
    // react-doctor-disable-next-line react-hooks/exhaustive-deps -- refresh is rebuilt every render; this runs once per finished commit run
  }, [commitRun, run.isComplete]);
  const leftOnly = files.length > 0 && plan.ignore.length === 0 && plan.commit.length === 0;
  const clean = status.isSuccess && files.length === 0;
  const busy = apply.isPending || committing;
  const continueLabel = intent === 'merge' ? 'Continue to merge' : 'Continue to PR';

  return (
    <>
      <Modal
        open
        onClose={() => { if (!busy) onClose(); }}
        title={`Uncommitted changes in ${branch}`}
        size="lg"
        footer={
          <div className="flex justify-end gap-2">
            <Button variant="outline" disabled={busy} onClick={onClose}>Cancel</Button>
            {clean || (leftOnly && intent === 'pr')
              ? <Button onClick={onContinue}>{continueLabel}{leftOnly ? ` without ${files.length} file${files.length === 1 ? '' : 's'}` : ''}</Button>
              : <Button disabled={busy || !!plan.blocked || files.length === 0} loading={busy} onClick={() => apply.mutate()}>
                  {applyLabel(plan)}
                </Button>}
          </div>
        }
      >
        <div className="space-y-3 text-sm text-foreground">
          <p className="text-muted-foreground">
            {intent === 'merge'
              ? `${worktree} has uncommitted files. Merging lands only committed work and then removes the worktree, so decide what happens to each file first.`
              : `${worktree} has uncommitted files. The PR carries only committed work; commit, ignore or leave each file.`}
          </p>
          {status.error
            ? <p role="alert" className="text-destructive">{status.error.message}</p>
            : status.isPending
              ? <p role="status" className="text-muted-foreground">Loading the uncommitted files…</p>
              : clean
                ? <p role="status">The worktree is clean now.</p>
                : (
                  <ul aria-label="Uncommitted files" className="max-h-80 divide-y divide-border overflow-y-auto rounded border border-border">
                    {files.map(file => (
                      <li key={file.path} className="flex items-center gap-2 px-3 py-1.5">
                        <span className="min-w-0 flex-1 truncate font-mono text-xs" title={file.path}>{file.path}</span>
                        <span className="shrink-0 text-[11px] text-muted-foreground">{file.state}</span>
                        <SegmentedControl
                          aria-label={`What to do with ${file.path}`}
                          size="sm"
                          value={choices[file.path] ?? defaultChoice(file)}
                          options={intent === 'merge' ? CHOICES.filter(choice => choice.id !== 'leave') : CHOICES}
                          onChange={choice => setChoices(current => ({ ...current, [file.path]: choice }))}
                        />
                      </li>
                    ))}
                  </ul>
                )}
          {plan.blocked && !clean && <p className="text-amber-700 dark:text-amber-400">{plan.blocked}</p>}
          {apply.error && <p role="alert" className="whitespace-pre-wrap text-destructive">{apply.error.message}</p>}
          {committing && <p role="status" className="text-muted-foreground">Committing {plan.commit.length || 'the staged'} file{plan.commit.length === 1 ? '' : 's'}…</p>}
          {commitFailed && <p role="alert" className="text-destructive">The commit failed; see the commit run on the project page.</p>}
        </div>
      </Modal>
      <ProjectGitLockPrompt owner={gitLock.owner} enabled={busy} />
    </>
  );
}

function applyLabel(plan: { ignore: string[]; commit: string[] }): string {
  const parts = [
    plan.commit.length > 0 && `commit ${plan.commit.length}`,
    plan.ignore.length > 0 && `ignore ${plan.ignore.length}`,
  ].filter(Boolean);
  const text = parts.join(', ');
  return text ? text.charAt(0).toUpperCase() + text.slice(1) : 'Apply';
}
