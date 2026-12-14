import { useState, useSyncExternalStore, type ReactNode } from 'react';
import { createPortal } from 'react-dom';
import { skipToken, useIsMutating, useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import type { PRDetail, PRInfo } from '../types';
import { SessionTail } from '@flanksource/clicky-ui/ai';
import { Button, Modal, SegmentedControl, zIndex, type HostedModalProps, type ModalFormDefinition, type SegmentedOption } from '@flanksource/clicky-ui/components';
import { UiGitGraph, UiGitMerge, UiGitPr, UiRocket, UiSparkles } from '@flanksource/clicky-ui/icons';
import { HttpError, mutationJSON, queryKeys } from '../query';
import { usePromptRun } from './promptRun';
import { PRCommitList } from './PRCommitList';
import { defaultMergeMessage, prActionFormKey, prActionMutationKey, readPRActionDraft, type MergeMessageSource, type MergeMethod, type PendingPRAction, type PRActionAvailability } from './prActionDraft';

type Draft = ReturnType<typeof readPRActionDraft>;
type UpdateBranchConflict = { error: string; rebase?: Record<string, unknown>; rebaseBlocked?: string };
type RebaseRefusal = { error: string; detail?: string; rebase?: Record<string, unknown>; rebaseBlocked?: string };
const titles = { merge: 'Merge pull request', approve: 'Approve pull request', 'update-branch': 'Update branch' } as const;
const unstableMessage = 'GitHub only waits for required checks and reviews. Auto-merge is unavailable while this PR is unstable. Wait for checks to pass before merging manually.';

function mergeGuidance(info?: PRInfo) {
  if (info?.autoMerge) return 'Auto-merge is already enabled.';
  if (info?.mergeStateStatus === 'CLEAN') return 'Ready to merge. GitHub has no remaining requirements to wait for.';
  if (info?.mergeStateStatus !== 'UNSTABLE') return;
  const required = info.branchProtection?.requiredStatusCheckContexts;
  const checks = info.statusCheckRollup?.filter(check =>
    check.status !== 'COMPLETED' || !['SUCCESS', 'NEUTRAL', 'SKIPPED'].includes(check.conclusion)
  ) ?? [];
  return [unstableMessage, ...checks.map(check => {
    const kind = required?.includes(check.name) ? 'required, ' : '';
    return `${check.name} (${kind}${(check.conclusion || check.status).toLowerCase().replaceAll('_', ' ')})`;
  })].join('\n');
}
const methods: SegmentedOption<MergeMethod>[] = [
  { id: 'rebase', label: 'Rebase', icon: UiGitMerge, title: 'Rebase and merge' },
  { id: 'squash', label: 'Squash', icon: UiGitPr, title: 'Squash and merge' },
  { id: 'merge', label: 'Merge commit', icon: UiGitGraph, title: 'Create a merge commit' },
];
const effects: Record<MergeMethod, string> = {
  rebase: 'replays its commits onto',
  squash: 'squashes its commits into one commit on',
  merge: 'adds a merge commit to',
};

export const prActionForms = Object.fromEntries(Object.entries(titles).map(([type, title]) => [
  prActionFormKey(type as PendingPRAction['type']),
  { title, Form: PRActionDialog, recovery: {
    serialize: readPRActionDraft,
    restore: (saved: unknown) => {
      const draft = readPRActionDraft(saved);
      if (draft.pending.type !== type) throw new Error('Saved PR action does not match its form');
      return draft;
    },
  } } satisfies ModalFormDefinition,
]));

function PRActionDialog({ initialDraft, modalProps, submit }: HostedModalProps) {
  const [draft, setDraft] = useState(() => readPRActionDraft(initialDraft));
  const [conflict, setConflict] = useState<UpdateBranchConflict | null>(null);
  const [rebaseHidden, setRebaseHidden] = useState(false);
  const [rebaseRefusal, setRebaseRefusal] = useState<RebaseRefusal | null>(null);
  // The provider's error belongs to the attempt that failed; picking another
  // merge method starts a new attempt, so that error stops showing.
  const [dismissedError, setDismissedError] = useState<ReactNode>();
  const availability = initialDraft.availability as PRActionAvailability | undefined;
  const mergeSource = initialDraft.mergeSource as MergeMessageSource | undefined;
  const onChanged = initialDraft.onChanged as (() => void) | undefined;
  function subscribe(listener: () => void) {
    availability?.changes.addEventListener('change', listener);
    return () => availability?.changes.removeEventListener('change', listener);
  }
  const disabled = useSyncExternalStore(subscribe, () => availability?.disabled ?? false);
  const anchor = useSyncExternalStore(subscribe, () => availability?.anchor ?? null);
  const queryClient = useQueryClient();
  const mutationKey = prActionMutationKey(draft.repo, draft.number);
  const mutations = useIsMutating({ mutationKey, exact: true });
  const action = useMutation({ mutationKey, mutationFn: sendAction, retry: false });
  const refresh = () => Promise.all([
    queryClient.invalidateQueries({ queryKey: queryKeys.prSnapshot(), exact: true }),
    queryClient.invalidateQueries({ queryKey: queryKeys.prDetail(draft.repo, draft.number), exact: true }),
  ]);
  const notify = () => { if (availability?.anchor?.isConnected) onChanged?.(); };
  const rebase = usePromptRun({
    prompt: 'pr-rebase',
    label: 'AI rebase',
    onSuccess: () => { modalProps.onClose(); notify(); },
    onSettled: () => { void refresh(); },
  });
  const busy = disabled || mutations > 0 || rebase.active;
  const { pending } = draft;
  const { data } = useQuery<PRDetail>({ queryKey: queryKeys.prDetail(draft.repo, draft.number), queryFn: skipToken });
  const info = data?.pr ?? (initialDraft.info as PRInfo | undefined);
  const githubMerge = pending.type === 'merge' && !draft.azure;
  const headChanged = githubMerge && !!draft.headSha && !!info?.headRefOid && draft.headSha !== info.headRefOid;
  const guidance = githubMerge && (headChanged ? 'Head changed. Close and reopen the dialog to review the latest commits.' : mergeGuidance(info));
  const copy = actionCopy(draft);

  function confirm(auto = false) {
    if (headChanged || (auto && guidance)) return;
    if (busy || availability?.disabled || queryClient.isMutating({ mutationKey, exact: true }) > 0) return;
    const submission = pending.type === 'merge' ? { ...draft, pending: { ...pending, auto } } : draft;
    setDismissedError(undefined);
    void submit({
      draft: submission,
      request: async () => {
        try {
          await action.mutateAsync(submission);
          return { status: 'success', value: undefined };
        } catch (error) {
          if (auto && error instanceof HttpError && error.status === 422 && /in unstable status/i.test(error.message)) {
            notify();
            return { status: 'rejected', error: unstableMessage };
          }
          const next = draft.pending.type === 'update-branch' ? updateBranchConflict(error) : null;
          setConflict(next);
          if (next) return { status: 'rejected', error: next.error };
          const refusal = draft.pending.type === 'merge' ? rebaseNotAllowed(error) : null;
          setRebaseRefusal(refusal);
          if (refusal) return { status: 'rejected', error: refusal.error };
          if (error instanceof HttpError && error.status < 500) return { status: 'rejected', error: error.message };
          return { status: 'unknown', error: error instanceof Error ? error.message : 'Could not update pull request' };
        }
      },
      onSuccess: async () => { await refresh(); notify(); },
    });
  }

  function close() {
    if (rebase.active) setRebaseHidden(true);
    else modalProps.onClose();
  }

  function chooseMethod(method: MergeMethod) {
    if (pending.type !== 'merge' || method === pending.method) return;
    const message = mergeSource ? defaultMergeMessage(method, mergeSource) : { title: draft.commitTitle, body: draft.commitBody };
    setDraft({ ...draft, pending: { ...pending, method }, commitTitle: message.title, commitBody: message.body });
    setRebaseRefusal(null);
    setDismissedError(modalProps.error);
  }

  const rebaseRefused = !!rebaseRefusal && pending.type === 'merge' && pending.method === 'rebase';
  const confirmDisabled = busy || !!conflict || rebaseRefused || headChanged;
  const error = conflict ? (
    <div className="space-y-1">
      <p>{conflict.error}</p>
      <p className="text-muted-foreground">
        {conflict.rebase
          ? 'An agent can rebase the branch in a fresh worktree, resolve the conflicts, verify there are no merge commits, then force-push it.'
          : `AI rebase unavailable: ${conflict.rebaseBlocked || 'the server did not say why'}`}
      </p>
    </div>
  ) : rebaseRefused ? (
    <div className="space-y-2">
      <p>{rebaseRefusal.error}</p>
      {rebaseRefusal.detail && <p className="text-xs text-muted-foreground">{rebaseRefusal.detail}</p>}
      <div className="flex flex-wrap gap-2">
        <Button size="sm" variant="outline" onClick={() => chooseMethod('squash')}><UiGitPr />Squash and merge instead</Button>
        <Button size="sm" variant="outline" onClick={() => chooseMethod('merge')}><UiGitGraph />Create a merge commit instead</Button>
        {rebaseRefusal.rebase && (
          <Button size="sm" variant="outline" disabled={busy} onClick={() => { void rebase.start(rebaseRefusal.rebase!); }}>
            <UiSparkles />Send to rebase prompt
          </Button>
        )}
      </div>
      {rebaseRefusal.rebaseBlocked && (
        <p className="text-xs text-muted-foreground">Rebase prompt unavailable: {rebaseRefusal.rebaseBlocked}</p>
      )}
    </div>
  ) : modalProps.error === dismissedError ? undefined : modalProps.error;

  const rebaseIndicator = rebaseHidden && (
    <Button variant="outline" size="sm" className="h-7 shrink-0 gap-1 px-2 text-xs"
      onClick={() => setRebaseHidden(false)} title={`Show the AI rebase for ${draft.repo}#${draft.number}`}>
      <UiSparkles />{rebase.active ? 'Rebasing…' : 'AI rebase failed'}
    </Button>
  );

  return (
    <>
      <Modal
        {...modalProps}
        onClose={close}
        minimized={modalProps.minimized || rebaseHidden}
        error={error}
        size="lg"
        footer={
          <div className="flex flex-wrap justify-end gap-2">
            <Button variant="outline" onClick={close}>{rebase.active ? 'Close' : 'Cancel'}</Button>
            {githubMerge && (
              <Button variant="secondary" disabled={confirmDisabled || !!guidance} onClick={() => confirm(true)}
                title={guidance || 'Merge automatically once all required checks pass'}>
                <UiRocket />Auto-merge
              </Button>
            )}
            {conflict?.rebase && !rebase.active ? (
              <Button disabled={busy} onClick={() => { void rebase.start(conflict.rebase!); }}>
                <UiSparkles />Rebase with AI
              </Button>
            ) : (
              <Button onClick={() => confirm()} disabled={confirmDisabled}>{copy.label}</Button>
            )}
          </div>
        }
      >
        <div className="space-y-3 text-sm text-foreground">
          <p>{copy.description}</p>
          {guidance && (
            <div className="space-y-2 rounded-md bg-muted p-3">
              <p role="status" className="max-h-40 overflow-auto whitespace-pre-line break-words">{guidance}</p>
              {!headChanged && info?.mergeStateStatus === 'UNSTABLE' && onChanged && anchor?.isConnected && (
                <Button size="sm" variant="outline" disabled={busy} onClick={notify}>Refresh checks</Button>
              )}
            </div>
          )}
          {rebase.active && (
            <div className="flex items-center gap-2 text-xs">
              {rebase.state.status === 'running' && rebase.state.sessionId
                ? <SessionTail src={`/api/captain/sessions/${encodeURIComponent(rebase.state.sessionId)}`} className="min-w-0 flex-1" />
                : <span className="min-w-0 flex-1 text-muted-foreground">Starting the AI rebase…</span>}
              {rebase.state.status === 'running' && (
                <Button variant="ghost" size="sm" className="h-6 px-2 text-xs" onClick={() => { void rebase.stop(); }}>Stop</Button>
              )}
            </div>
          )}
          {rebase.state.status === 'failed' && (
            <div role="alert" className="whitespace-pre-wrap text-sm text-destructive">AI rebase failed: {rebase.state.error}</div>
          )}
          {pending.type === 'merge' && (
            <div className="space-y-2">
              <SegmentedControl aria-label="Merge method" size="sm" value={pending.method} options={methods} onChange={chooseMethod} />
              {pending.method !== 'rebase' && (
                <div className="space-y-1.5">
                  <input className="w-full rounded-md border border-border bg-background px-2 py-1.5 text-sm font-medium"
                    value={draft.commitTitle} placeholder="Commit title" aria-label="Commit title" disabled={busy}
                    onChange={event => setDraft({ ...draft, commitTitle: event.currentTarget.value })} />
                  <textarea className="h-28 w-full resize-y rounded-md border border-border bg-background px-2 py-1.5 font-mono text-xs"
                    value={draft.commitBody} placeholder="Commit message" aria-label="Commit message" disabled={busy}
                    onChange={event => setDraft({ ...draft, commitBody: event.currentTarget.value })} />
                </div>
              )}
              {mergeSource && mergeSource.commits.length > 0 && (
                <div className="space-y-1">
                  <p className="text-xs font-medium text-muted-foreground">
                    {mergeSource.commits.length} {mergeSource.commits.length === 1 ? 'commit' : 'commits'} into {draft.base}
                  </p>
                  <div className="max-h-64 overflow-auto rounded-md border border-border">
                    <PRCommitList commits={mergeSource.commits} repo={draft.repo} diffMaxHeightClassName="max-h-[320px]" />
                  </div>
                </div>
              )}
            </div>
          )}
          {pending.type === 'approve' && (
            <textarea className="h-20 w-full resize-none rounded-md border border-border bg-background px-2 py-1.5 text-sm"
              value={draft.comment} placeholder="Optional approval comment" aria-label="Approval comment"
              onChange={event => setDraft({ ...draft, comment: event.currentTarget.value })} autoFocus />
          )}
        </div>
      </Modal>
      {rebaseIndicator && (anchor ? createPortal(rebaseIndicator, anchor) : createPortal(
        <div className="fixed bottom-4 right-4" style={{ zIndex: zIndex.popover }}>{rebaseIndicator}</div>, document.body,
      ))}
    </>
  );
}

function updateBranchConflict(error: unknown): UpdateBranchConflict | null {
  if (!(error instanceof HttpError) || error.status !== 409 || typeof error.body !== 'object' || error.body === null) return null;
  const body = error.body as Partial<UpdateBranchConflict> & { conflict?: boolean };
  return body.conflict ? { error: body.error ?? error.message, rebase: body.rebase, rebaseBlocked: body.rebaseBlocked } : null;
}

function rebaseNotAllowed(error: unknown): RebaseRefusal | null {
  if (!(error instanceof HttpError) || error.status !== 409 || typeof error.body !== 'object' || error.body === null) return null;
  const body = error.body as Partial<RebaseRefusal> & { rebaseNotAllowed?: boolean };
  return body.rebaseNotAllowed ? { error: body.error ?? error.message, detail: body.detail, rebase: body.rebase, rebaseBlocked: body.rebaseBlocked } : null;
}

function sendAction({ pending, repo, number, nodeId, headSha, url, comment, commitTitle, commitBody }: Draft) {
  const method = 'POST';
  switch (pending.type) {
    case 'approve':
      return mutationJSON({ url: '/api/prs/approve', method, body: { repo, number, nodeId, body: comment.trim() }, context: titles.approve });
    case 'update-branch':
      return mutationJSON({ url: '/api/prs/update-branch', method, body: { repo, number, nodeId, headSha: headSha || undefined }, context: 'Update pull request branch' });
    case 'merge': {
      const message = pending.method === 'rebase' ? {} : { commitTitle: commitTitle.trim() || undefined, commitBody: commitBody.trim() || undefined };
      return mutationJSON({ url: '/api/prs/merge', method, body: { url, method: pending.method, auto: pending.auto, headSha: headSha || undefined, ...message }, context: titles.merge });
    }
  }
}

function actionCopy({ pending, repo, number, base }: Draft) {
  const ref = `${repo}#${number}`;
  switch (pending.type) {
    case 'merge':
      return {
        label: 'Merge',
        description: `Merge ${ref}: it ${effects[pending.method]} ${base}. This cannot be undone.`,
      };
    case 'approve':
      return { label: 'Approve', description: `Submit an approving review on ${ref}.` };
    case 'update-branch':
      return { label: 'Update branch', description: `Rebase the head branch of ${ref} onto ${base} to bring it up to date. This rewrites the PR's commits without adding a merge commit.` };
  }
}
