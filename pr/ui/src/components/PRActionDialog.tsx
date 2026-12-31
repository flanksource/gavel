import { useState, useSyncExternalStore, type ReactNode } from 'react';
import { createPortal } from 'react-dom';
import { useIsMutating, useMutation, useQueryClient } from '@tanstack/react-query';
import { Button, Modal, SegmentedControl, Switch, useToast, zIndex, type HostedModalProps, type ModalFormDefinition, type SegmentedOption } from '@flanksource/clicky-ui/components';
import { SessionTailDialog } from './sessions/SessionTailDialog';
import { UiGitGraph, UiGitMerge, UiGitPr, UiRocket, UiSparkles } from '@flanksource/clicky-ui/icons';
import { MergeChecklist } from './MergeChecklist';
import { HttpError, mutationJSON, queryKeys } from '../query';
import { usePromptRun } from './promptRun';
import { PRCommitList } from './PRCommitList';
import { defaultMergeMessage, prActionFormKey, prActionMutationKey, readPRActionDraft, type MergeMessageSource, type MergeMethod, type PendingPRAction, type PRActionAvailability } from './prActionDraft';

type Draft = ReturnType<typeof readPRActionDraft>;
type UpdateBranchConflict = { error: string; rebase?: Record<string, unknown>; rebaseBlocked?: string };
type RebaseRefusal = { error: string; detail?: string; rebase?: Record<string, unknown>; rebaseBlocked?: string };
const titles = { merge: 'Merge pull request', approve: 'Approve pull request', ready: 'Mark ready for review', draft: 'Mark as draft', 'disable-auto-merge': 'Disable auto-merge', 'update-branch': 'Update branch' } as const;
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
  const mergeBlock = useSyncExternalStore(subscribe, () => availability?.mergeBlock);
  const anchor = useSyncExternalStore(subscribe, () => availability?.anchor ?? null);
  const queryClient = useQueryClient();
  const { toast } = useToast();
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
  const mergeDisabled = pending.type === 'merge' && !!mergeBlock && (!pending.auto || mergeBlock.conflicts === 'Present');
  const copy = actionCopy(draft, initialDraft.autoMergeOn === true);

  function confirm() {
    if (busy || mergeDisabled || availability?.disabled || queryClient.isMutating({ mutationKey, exact: true }) > 0) return;
    setDismissedError(undefined);
    void submit({
      draft,
      request: async () => {
        try {
          const result = await action.mutateAsync(draft);
          if (result?.warning) toast({ message: result.warning, tone: 'warning', durationMs: 0 });
          return { status: 'success', value: undefined };
        } catch (error) {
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
          <div className="flex flex-wrap items-center justify-end gap-2">
            {rebaseRefused && (
              <div className="mr-auto flex flex-wrap gap-2">
                <Button size="sm" variant="outline" disabled={busy} onClick={() => chooseMethod('squash')}><UiGitPr />Squash and merge</Button>
                <Button size="sm" variant="outline" disabled={busy} onClick={() => chooseMethod('merge')}><UiGitGraph />Create a merge commit</Button>
                {rebaseRefusal.rebase && (
                  <Button size="sm" variant="outline" disabled={busy} onClick={() => { void rebase.start(rebaseRefusal.rebase!); }}>
                    <UiSparkles />Send to rebase prompt
                  </Button>
                )}
              </div>
            )}
            <Button variant="outline" onClick={close}>{rebase.active ? 'Close' : 'Cancel'}</Button>
            {conflict?.rebase && !rebase.active ? (
              <Button disabled={busy} onClick={() => { void rebase.start(conflict.rebase!); }}>
                <UiSparkles />Rebase with AI
              </Button>
            ) : (
              <Button onClick={confirm} disabled={busy || mergeDisabled || !!conflict || rebaseRefused}>{copy.label}</Button>
            )}
          </div>
        }
      >
        <div className="space-y-3 text-sm text-foreground">
          <p>{copy.description}</p>
          {rebase.active && (
            <div className="flex items-center gap-2 text-xs">
              {rebase.state.status === 'running' && rebase.state.sessionId
                ? <SessionTailDialog sessionId={rebase.state.sessionId} />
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
              <SegmentedControl aria-label="Merge method" size="sm" value={pending.method}
                options={draft.provider === 'gitlab' ? methods.filter(method => method.id !== 'rebase') : methods} onChange={chooseMethod} />
              {draft.provider !== 'gitlab' && (
                <Switch checked={pending.auto} disabled={busy || (!!mergeBlock && pending.auto)} onChange={auto => setDraft({ ...draft, pending: { ...pending, auto } })}
                  label={<span className="inline-flex items-center gap-1.5 text-sm"><UiRocket className="text-xs" />Auto-merge</span>} />
              )}
              {mergeBlock && <MergeChecklist block={mergeBlock} />}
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

function sendAction({ pending, repo, number, nodeId, headSha, url, comment, commitTitle, commitBody }: Draft): Promise<{ warning?: string }> {
  const method = 'POST';
  switch (pending.type) {
    case 'approve':
      // A pull request from a git connection (Azure DevOps) is approved by repo and number, without
      // the GraphQL node ID a GitHub one needs.
      return mutationJSON({ url: '/api/prs/approve', method, body: { repo, number, nodeId: nodeId || undefined, body: comment.trim() }, context: titles.approve });
    case 'ready':
    case 'draft':
      return mutationJSON({ url: '/api/prs/draft', method, body: { repo, number, draft: pending.type === 'draft' }, context: titles[pending.type] });
    case 'disable-auto-merge':
      return mutationJSON({ url: '/api/prs/disable-auto-merge', method, body: { repo, number }, context: titles[pending.type] });
    case 'update-branch':
      return mutationJSON({ url: '/api/prs/update-branch', method, body: { repo, number, nodeId, headSha: headSha || undefined }, context: 'Update pull request branch' });
    case 'merge': {
      const message = pending.method === 'rebase' ? {} : { commitTitle: commitTitle.trim() || undefined, commitBody: commitBody.trim() || undefined };
      return mutationJSON({ url: '/api/prs/merge', method, body: { url, method: pending.method, auto: pending.auto, headSha: headSha || undefined, ...message }, context: titles.merge });
    }
  }
}

function actionCopy({ pending, repo, number, base, provider }: Draft, autoMergeOn: boolean) {
  const ref = `${repo}#${number}`;
  switch (pending.type) {
    case 'merge':
      return {
        label: !pending.auto ? 'Merge' : autoMergeOn ? 'Update auto-merge' : 'Enable auto-merge',
        // Azure DevOps auto-completes a pull request once its branch policies pass.
        description: pending.auto
          ? `${provider === 'azuredevops' ? 'Once its branch policies pass' : 'Once all required checks pass'}, ${ref} merges: it ${effects[pending.method]} ${base}.`
          : `Merge ${ref}: it ${effects[pending.method]} ${base}. This cannot be undone.`,
      };
    case 'approve':
      return { label: 'Approve', description: `Submit an approving review on ${ref}.` };
    case 'ready':
      return { label: titles.ready, description: `Mark ${ref} ready for review. GitHub may notify its reviewers and code owners.` };
    case 'draft':
      return { label: titles.draft, description: `Convert ${ref} to a draft. It can't be merged until it is marked ready for review.` };
    case 'disable-auto-merge':
      return { label: titles[pending.type], description: `Stop ${ref} from merging on its own once all required checks pass. It stays open until someone merges it.` };
    case 'update-branch':
      return { label: 'Update branch', description: `Rebase the head branch of ${ref} onto ${base} to bring it up to date. This rewrites the PR's commits without adding a merge commit.` };
  }
}
