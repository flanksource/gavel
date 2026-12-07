import { useState } from 'react';
import { useQuery } from '@tanstack/react-query';
import { SessionTail, SpecRuntimeBar, type AISpecRuntimeValue } from '@flanksource/clicky-ui/ai';
import { Button, InputField, Modal, SegmentedControl, SplitButton, type SegmentedOption } from '@flanksource/clicky-ui/components';
import { UiGitBranch, UiGitCommit, UiGitMerge, UiGitPr, UiSparkles } from '@flanksource/clicky-ui/icons';
import { useProjectGit } from '../projectGitQueries';
import type { BranchMergeMode, BranchMergeResult, GitWorktree } from '../types';
import { useBranchAIMerge } from './branchAIMerge';
import { BranchCherryPickDialog } from './BranchCherryPickDialog';
import { UncommittedChangesPrompt, type LandIntent } from './UncommittedChangesPrompt';
import { chatModelsQuery, chatRuntimesQuery } from './oneShotQueries';
import { landFailure, useBranchLandMutation, type BranchLandRequest } from './projectGitMutations';
import { useRebaseAction } from './rebaseAction';

export interface BranchLandReasonInput {
  base: string;
  ahead: number;
  dirtyCount: number;
  baseCheckedOut: boolean;
  worktreePath?: string;
}

/**
 * Why the branch cannot be merged into the base branch or turned into a PR
 * yet, mirroring the server's refusals: nothing ahead of the base, uncommitted
 * changes in an unknown worktree, and (merge only) a main checkout that is not
 * on the base branch. Uncommitted changes in a known worktree do not block:
 * landing asks what to do with them first (UncommittedChangesPrompt). An empty
 * string means the action may be attempted.
 */
export function branchLandBlockedReasons({ base, ahead, dirtyCount, baseCheckedOut, worktreePath }: BranchLandReasonInput): { merge: string; pr: string } {
  const common = ahead === 0
    ? `The branch has no commits ahead of ${base}.`
    : dirtyCount > 0 && !worktreePath
      ? `${dirtyCount} uncommitted change${dirtyCount === 1 ? '' : 's'} in the worktree: commit or discard them before landing.`
      : '';
  const merge = common || (baseCheckedOut ? '' : `The main checkout is not on ${base}: check out ${base} there before merging.`);
  return { merge, pr: common };
}

/**
 * The branches besides the base a branch can be merged into: each one checked
 * out in a project checkout, since the merge lands in that checkout's working
 * tree. The branch itself, detached and prunable checkouts are left out.
 */
export function mergeTargets({ worktrees, base, branch }: { worktrees: readonly GitWorktree[]; base: string; branch: string }): { branch: string; path: string }[] {
  return worktrees
    .filter(worktree => !worktree.detached && !worktree.prunable && worktree.branch && worktree.branch !== base && worktree.branch !== branch)
    .map(worktree => ({ branch: worktree.branch, path: worktree.path }))
    .sort((a, b) => a.branch.localeCompare(b.branch));
}

export interface BranchLandActionsProps extends BranchLandReasonInput {
  projectName: string;
  branch: string;
  /** Called once a merge landed; the branch (and its worktree) are gone by then. */
  onMerged?: (result: BranchMergeResult) => void;
}

/** How the merge dialog lands the branch: a plain squash or cherry-pick, or the AI merge prompt. */
type LandMethod = BranchMergeMode | 'ai';

const CONFIRM_LABEL: Record<LandMethod, string> = {
  squash: 'Squash & merge',
  incremental: 'Merge each commit',
  ai: 'Merge with AI',
};

function landMethods(base: string): SegmentedOption<LandMethod>[] {
  return [
    { id: 'squash', label: 'Squash', icon: UiGitMerge, title: `Squash every commit into one commit on ${base}` },
    { id: 'incremental', label: 'Each commit', icon: UiGitCommit, title: `Cherry-pick each commit onto ${base}` },
    { id: 'ai', label: 'With AI', icon: UiSparkles, title: `Rebase onto ${base} in the worktree, resolve conflicts with an agent, then squash into ${base}` },
  ];
}

function landEffect(method: LandMethod, base: string): string {
  if (method === 'squash') return `Squashes every commit into one commit on ${base}.`;
  if (method === 'incremental') return `Cherry-picks each commit onto ${base}.`;
  return `An agent rebases onto ${base} in the worktree, resolves conflicts, then squashes into ${base}.`;
}

/**
 * Lands a project branch. "Merge into <base>" opens a confirmation that picks
 * how — squash (with an optional commit message), each commit, or the AI merge
 * prompt, which rebases in the worktree, resolves conflicts and lands — and
 * says there why landing is refused, if it is. Server refusals render in the
 * dialog, listing conflicting paths with an offer to resolve them with AI; the
 * AI merge's latest message or tool call tails there until it finishes.
 * "Create PR" (draft from the menu) lands through a pull request instead.
 */
export function BranchLandActions({ projectName, branch, onMerged, ...reasonInput }: BranchLandActionsProps) {
  const { base } = reasonInput;
  const land = useBranchLandMutation({ projectName, onMerged });
  const worktrees = useProjectGit(projectName).data?.worktrees ?? [];
  const targets = mergeTargets({ worktrees, base, branch });
  const rebaseAction = useRebaseAction();
  const [open, setOpen] = useState(false);
  const [cherryPickOpen, setCherryPickOpen] = useState(false);
  const ai = useBranchAIMerge({ projectName, onMerged });
  const [target, setTarget] = useState(base);
  const [method, setMethod] = useState<LandMethod>('squash');
  const [message, setMessage] = useState('');
  const [runtime, setRuntime] = useState<AISpecRuntimeValue>({});
  const models = useQuery({ ...chatModelsQuery(), enabled: open && method === 'ai' });
  const families = useQuery({ ...chatRuntimesQuery(), enabled: open && method === 'ai' });
  const runtimeError = models.error ?? families.error;
  const runtimeReady = !!models.data && !!families.data && !runtimeError;
  const source = reasonInput.worktreePath ? 'existing' : 'new';
  const sourceLabel = source === 'existing' ? 'Existing worktree' : 'New worktree';
  const reasons = branchLandBlockedReasons(reasonInput);
  // The base needs the primary checkout on it; any other target is offered only
  // because a checkout already has it, so only the branch's own state can block it.
  const mergeReason = target === base ? reasons.merge : reasons.pr;
  const [uncommitted, setUncommitted] = useState<{ intent: LandIntent; proceed: () => void } | null>(null);
  // Landing a worktree with uncommitted files first asks what to do with them.
  const guard = (intent: LandIntent, proceed: () => void) => {
    if (reasonInput.dirtyCount > 0 && reasonInput.worktreePath) setUncommitted({ intent, proceed });
    else proceed();
  };
  const openMerge = (next: string) => guard('merge', () => { setTarget(next); land.reset(); setOpen(true); });
  const aiActive = ai.active;
  const busy = land.isPending || aiActive;
  const submit = (request: BranchLandRequest) => (request.via === 'pr' ? guard('pr', () => land.mutate(request)) : land.mutate(request));
  const failedRequest = land.error && land.variables?.via === 'merge' ? land.variables : undefined;
  const failure = failedRequest ? landFailure(land.error) : undefined;
  const mergeWithAI = (retry?: typeof failedRequest) => {
    land.reset();
    setMethod('ai');
    void ai.start({
      source, branch, base: target, mode: retry?.mode ?? 'squash',
      message: retry ? retry.message ?? '' : message, conflicts: retry ? failure?.conflicts ?? [] : [],
      failure: retry ? failure?.reason : undefined, ahead: reasonInput.ahead,
    }, runtime);
  };
  const confirmDisabled = !!mergeReason || busy || (method === 'ai' && !runtimeReady);
  const confirm = () => {
    if (confirmDisabled) return;
    if (method === 'ai') return mergeWithAI();
    const text = message.trim();
    land.mutate(
      { via: 'merge', branch, mode: method, ...(method === 'squash' && text ? { message: text } : {}), ...(target !== base ? { target } : {}) },
      { onSuccess: () => setOpen(false) },
    );
  };
  const conflicts = failure?.conflicts ?? [];
  const merging = land.isPending && land.variables?.via === 'merge';
  const opening = land.isPending && land.variables?.via === 'pr';
  const opened = land.data?.via === 'pr' ? land.data : null;

  const dialog = open && (
    <Modal
      open
      onClose={() => setOpen(false)}
      title={`Merge ${branch} into ${target}`}
      size="lg"
      footer={
        <div className="flex justify-end gap-2">
          <Button variant="outline" onClick={() => setOpen(false)}>{aiActive ? 'Close' : 'Cancel'}</Button>
          <Button onClick={confirm} disabled={confirmDisabled} loading={merging || aiActive}>
            {method === 'ai' ? <UiSparkles /> : <UiGitMerge />}{CONFIRM_LABEL[method]}
          </Button>
        </div>
      }
    >
      <div className="space-y-3 text-sm text-foreground">
        <SegmentedControl aria-label="Merge method" size="sm" value={method} options={landMethods(target)} onChange={setMethod} />
        <p className="text-muted-foreground">{landEffect(method, target)}</p>
        {method === 'ai' && (runtimeError
          ? <p role="alert" className="text-destructive">{runtimeError.message}</p>
          : runtimeReady
            ? <SpecRuntimeBar
                ariaLabel="AI merge runtime"
                models={models.data}
                families={families.data}
                value={runtime}
                onChange={setRuntime}
                readOnly={busy}
                sections={['permissions', 'commit']}
                fields={[{
                  id: 'source', label: 'Source', title: `Source — ${sourceLabel}`, icon: UiGitBranch, isSet: true,
                  caption: <span className="flex items-center gap-1"><UiGitBranch />Source <span className="font-medium">{sourceLabel}</span></span>,
                  items: [{ label: sourceLabel, title: reasonInput.worktreePath, disabled: true, onSelect: () => {} }],
                }]}
              />
            : <p role="status" className="text-muted-foreground">Loading agent runtimes…</p>)}
        {method !== 'incremental' && (
          <InputField
            aria-label="Squash commit message"
            placeholder="Squash message (optional)"
            value={message}
            disabled={busy}
            onChange={setMessage}
            className="h-8 w-full text-xs"
          />
        )}
        {mergeReason && <p className="text-amber-700 dark:text-amber-400">{mergeReason}</p>}
        {failedRequest && (
          <div role="alert" className="whitespace-pre-wrap text-destructive">
            {land.error?.message}
            {conflicts.length > 0 && <ul className="mt-0.5 list-none font-mono text-xs">{conflicts.map(path => <li key={path}>{path}</li>)}</ul>}
          </div>
        )}
        {failure?.aborted && !aiActive && (
          <div className="flex flex-wrap items-center gap-2">
            <span className="text-xs text-muted-foreground">The target checkout was restored.</span>
            <span className="inline-flex" title={mergeReason || undefined}>
              <Button variant="outline" size="sm" className="h-7 text-xs" disabled={!!mergeReason || busy} onClick={() => mergeWithAI(failedRequest)}>
                <UiSparkles />Send to prompt
              </Button>
            </span>
          </div>
        )}
        {aiActive && (
          <div className="flex items-center gap-2 text-xs">
            {ai.state.status === 'running' && ai.state.sessionId
              ? <SessionTail src={`/api/captain/sessions/${encodeURIComponent(ai.state.sessionId)}`} className="min-w-0 flex-1" />
              : <span className="min-w-0 flex-1 text-muted-foreground">Starting the AI merge…</span>}
            {ai.state.status === 'running' && (
              <Button variant="ghost" size="sm" className="h-6 px-2 text-xs" onClick={() => { void ai.stop(); }}>Stop</Button>
            )}
          </div>
        )}
        {ai.state.status === 'failed' && (
          <div role="alert" className="whitespace-pre-wrap text-destructive">AI merge failed: {ai.state.error}</div>
        )}
      </div>
    </Modal>
  );

  return (
    <span className="flex min-w-0 flex-col items-end gap-1 max-sm:!items-stretch">
      <span className="flex flex-wrap items-center justify-end gap-1.5 max-sm:!justify-start">
        <span className="inline-flex" title={reasons.merge || undefined}>
          <SplitButton
            variant="outline"
            size="sm"
            title="Merge target"
            label={aiActive
              ? <span className="flex items-center gap-1"><UiSparkles />Merging with AI…</span>
              : <span className="flex items-center gap-1"><UiGitMerge />Merge into {base}</span>}
            onClick={() => (aiActive ? setOpen(true) : openMerge(base))}
            items={aiActive ? [] : targets.map(candidate => ({
              label: <span className="flex items-center gap-2"><UiGitMerge />Merge into {candidate.branch}</span>,
              title: candidate.path,
              onSelect: () => openMerge(candidate.branch),
            }))}
          />
        </span>
        <span className="inline-flex" title={reasons.pr || undefined}>
          <SplitButton
            variant="outline"
            size="sm"
            primaryDisabled={!!reasons.pr || busy}
            loading={opening}
            title={reasons.pr || 'Pull request options'}
            label={<span className="flex items-center gap-1"><UiGitPr />Create PR</span>}
            onClick={() => submit({ via: 'pr', branch, draft: false })}
            items={[{
              label: <span className="flex items-center gap-2"><UiGitPr />Create draft PR</span>,
              disabled: !!reasons.pr || busy,
              onSelect: () => submit({ via: 'pr', branch, draft: true }),
            }, {
              label: <span className="flex items-center gap-2"><UiGitCommit />Cherry pick…</span>,
              title: `Pick commits of ${branch} onto an origin or local branch`,
              disabled: busy,
              onSelect: () => setCherryPickOpen(true),
            }, ...(rebaseAction ? [rebaseAction] : [])]}
          />
        </span>
      </span>
      {opened && (
        <span role="status" className="text-[11px] text-muted-foreground">
          Opened <a href={opened.url} target="_blank" rel="noreferrer" className="text-primary underline">#{opened.number}</a> from {opened.topicBranch}
        </span>
      )}
      {land.variables?.via === 'pr' && land.error && (
        <span role="alert" className="max-w-md whitespace-pre-wrap text-right text-[11px] text-red-600 max-sm:!text-left">
          {land.error.message}
        </span>
      )}
      {!open && ai.state.status === 'failed' && (
        <span role="alert" className="max-w-md whitespace-pre-wrap text-right text-[11px] text-red-600 max-sm:!text-left">
          AI merge failed: {ai.state.error}
        </span>
      )}
      {dialog}
      {uncommitted && reasonInput.worktreePath && (
        <UncommittedChangesPrompt
          projectName={projectName}
          worktree={reasonInput.worktreePath}
          branch={branch}
          intent={uncommitted.intent}
          onClose={() => setUncommitted(null)}
          onContinue={() => { setUncommitted(null); uncommitted.proceed(); }}
        />
      )}
      {cherryPickOpen &&<BranchCherryPickDialog projectName={projectName} branch={branch} onClose={() => setCherryPickOpen(false)} />}
    </span>
  );
}
