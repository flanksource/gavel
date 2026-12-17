import { useState } from 'react';
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { SessionTail } from '@flanksource/clicky-ui/ai';
import { Button, DropdownMenu, Modal, SegmentedControl, SplitButton, type DropdownMenuItem, type SegmentedOption } from '@flanksource/clicky-ui/components';
import { UiDotsVertical, UiGitBranch, UiGitMerge, UiRefresh, UiSparkles } from '@flanksource/clicky-ui/icons';
import { fetchJSON, HttpError, mutationJSON, queryKeys } from '../query';
import type { ProjectGit } from '../types';
import type {
  CheckoutSwitchCommit, CheckoutSwitchConflict, CheckoutSwitchPlan, CheckoutSwitchRequest, CheckoutSwitchResolveRequest, CheckoutSwitchResolveRun, CheckoutSwitchResult, CheckoutSync,
} from '../types/checkoutSwitch';
import { invalidateProjectData } from './projectMutations';
import { ProjectStatusView } from './ProjectStatusView';
import { usePromptRun, type PromptRunState } from './promptRun';

export interface CheckoutSyncChoice {
  id: CheckoutSync;
  label: string;
  effect: string;
  // Why this choice is refused, mirroring the server; "" when it may be attempted.
  reason: string;
}

const plural = (n: number, noun: string) => `${n} ${noun}${n === 1 ? '' : 's'}`;

/**
 * The ways the primary checkout can move onto plan.branch, each with the
 * server's refusal for it: uncommitted tracked edits or another worktree
 * holding the branch refuse all of them; a fast-forward needs a branch with no
 * commits its upstream lacks; a promote rebases the current branch onto the
 * upstream and renames it over the branch, so it needs a current branch other
 * than plan.branch; a reset needs every commit it drops to be held by another
 * ref or already landed upstream.
 */
export function checkoutSyncChoices(plan: CheckoutSwitchPlan): CheckoutSyncChoice[] {
  const { branch, upstream } = plan;
  const blocked = plan.dirtyCount > 0
    ? `${plural(plan.dirtyCount, 'tracked file')} in the checkout ${plan.dirtyCount === 1 ? 'has' : 'have'} uncommitted changes: commit or discard them first.`
    : plan.checkedOutIn ? `${branch} is checked out in ${plan.checkedOutIn}.` : '';
  const upstreamReason = !upstream ? `${branch} tracks no upstream.` : !plan.upstreamHead ? `${upstream} no longer exists.` : '';
  const target = upstream ?? 'its upstream';
  const { current } = plan;
  const promoteReason = blocked
    || (current === '' ? 'The checkout is on a detached HEAD, so there is no branch to promote.' : '')
    || (current === branch ? `The checkout is already on ${branch}, so there is nothing to promote.` : '')
    || upstreamReason;
  const promoteEffect = plan.branchOnly.length > 0
    ? `Fetches ${target}, rebases ${current} onto ${branch} (carrying the ${plural(plan.branchOnly.length, 'commit')} only ${branch} holds), then onto ${target}, and makes ${current} the new ${branch}, replacing the old ${branch}. The old ${branch} commits are kept because they are rebased in.`
    : `Fetches ${target}, rebases ${current} onto it and makes ${current} the new ${branch}, replacing the old ${branch}.`;
  return [
    {
      id: 'fast-forward', label: 'Fast-forward', effect: `Fetches ${target}, moves ${branch} up to it and checks ${branch} out.`,
      reason: blocked || upstreamReason || (plan.ahead > 0 ? `${branch} has ${plural(plan.ahead, 'commit')} ${target} lacks, so it cannot fast-forward.` : ''),
    },
    { id: 'promote', label: 'Promote', effect: promoteEffect, reason: promoteReason },
    {
      id: 'reset', label: `Reset to ${target}`, effect: `Fetches ${target}, points ${branch} at it and checks ${branch} out. ${branch}'s own commits stay on the other branches that hold them.`,
      reason: blocked || upstreamReason || (plan.unpreserved.length > 0 ? `Resetting would orphan ${plural(plan.unpreserved.length, 'commit')} no other branch holds.` : ''),
    },
    {
      id: 'none', label: 'Switch only', effect: `Checks ${branch} out as it is, without fetching.`,
      reason: blocked || (plan.current === branch ? `The checkout is already on ${branch}.` : ''),
    },
  ];
}

/** The conflict a 409 from the switch endpoint reports, or null when the error is not a well-formed promote conflict. */
export function switchConflict(error: unknown): CheckoutSwitchConflict | null {
  if (!(error instanceof HttpError) || error.status !== 409) return null;
  const conflict = (error.body as { conflict?: Partial<CheckoutSwitchConflict> } | null)?.conflict;
  if (!conflict || typeof conflict !== 'object') return null;
  const { step, files, fallback } = conflict;
  if ((step !== 'onto-branch' && step !== 'onto-upstream') || !Array.isArray(files) || (fallback !== '' && fallback !== 'merge')) return null;
  return { step, files, fallback };
}

function conflictHeadline({ conflict, current, branch, upstream }: { conflict: CheckoutSwitchConflict; current: string; branch: string; upstream: string }): string {
  const onto = conflict.step === 'onto-branch' ? branch : upstream;
  const action = conflict.fallback === 'merge' ? `Merging ${onto} into ${current}` : `Rebasing ${current} onto ${onto}`;
  return `${action} conflicted in ${plural(conflict.files.length, 'file')}.`;
}

/** The choice to preselect: the first one the server would accept, else the first. */
export function defaultCheckoutSync(choices: CheckoutSyncChoice[]): CheckoutSync {
  return (choices.find(choice => !choice.reason) ?? choices[0]).id;
}

/**
 * "Switch to <base>…" when the primary checkout is on another branch, or
 * "Sync <base>…" when it is on base but behind its upstream: a dialog that
 * plans the move from the server, offers fast-forward, reset or a plain
 * switch with the reason each is refused, then performs it.
 */
export function CheckoutSwitch({ projectName, git, items = [], branch: selected = '' }: {
  projectName: string;
  git: ProjectGit;
  // Operations on the selected branch, offered in the button's menu; with
  // nothing to switch or sync they get a menu button of their own.
  items?: DropdownMenuItem[];
  branch?: string;
}) {
  const client = useQueryClient();
  const [open, setOpen] = useState(false);
  const [diffPath, setDiffPath] = useState('');
  const [picked, setPicked] = useState<CheckoutSync | null>(null);
  const [notice, setNotice] = useState('');
  const branch = git.base;
  const url = `/api/projects/${encodeURIComponent(projectName)}/checkout/switch`;
  const plan = useQuery<CheckoutSwitchPlan>({
    queryKey: ['projects', projectName, 'checkout-switch', branch, git.generation],
    queryFn: ({ signal }) => fetchJSON({ url: `${url}?branch=${encodeURIComponent(branch)}`, signal, context: `Plan switching to ${branch}` }),
    enabled: open, retry: false,
  });
  const [conflict, setConflict] = useState<CheckoutSwitchConflict | null>(null);
  const refresh = () => Promise.all([
    client.invalidateQueries({ queryKey: queryKeys.projectGit(projectName) }),
    client.invalidateQueries({ queryKey: queryKeys.projectGitSummary() }),
    client.invalidateQueries({ queryKey: ['projects', projectName, 'rebase'] }),
    invalidateProjectData(client, projectName),
  ]);
  const mutation = useMutation({
    mutationFn: (body: CheckoutSwitchRequest) => mutationJSON<CheckoutSwitchResult>({ url, method: 'POST', body, context: `Switch to ${branch}` }),
    onSuccess: result => {
      setConflict(null);
      setNotice(`On ${result.branch} at ${result.head.slice(0, 7)}${result.previousBranchHead !== result.head ? ` (was ${result.previousBranchHead.slice(0, 7)})` : ''}; left ${result.previousBranch || 'a detached HEAD'}.`);
      setOpen(false);
    },
    onError: error => setConflict(switchConflict(error)),
    onSettled: async (_result, error) => {
      await refresh();
      if (error && !switchConflict(error)) await plan.refetch();
    },
  });
  // The resolve POST only launches the run (its 202 has no session yet); the run's own stream names the session.
  const run = usePromptRun({
    label: 'conflict resolution',
    onSuccess: () => {
      setConflict(null);
      setNotice(`${branch} now points at the agent's result.`);
      setOpen(false);
    },
    onSettled: () => { void refresh(); },
  });
  const resolve = useMutation({
    mutationFn: (body: CheckoutSwitchResolveRequest) => mutationJSON<CheckoutSwitchResolveRun>({ url: `${url}/resolve`, method: 'POST', body, context: `Resolve the conflict switching to ${branch}` }),
    onSuccess: ({ runId }) => run.follow(runId),
  });
  if (git.baseCheckedOut && git.upstreamBehind === 0) {
    return <>
      {items.length > 0 && <DropdownMenu align="left" menuLabel={`Actions for ${selected}`} items={items} trigger={
        <Button variant="outline" size="sm" className="h-7 gap-1 px-2 text-xs" aria-label={`Actions for ${selected}`}><UiGitBranch />{selected}<UiDotsVertical /></Button>
      } />}
      {notice && <span role="status" className="text-xs text-muted-foreground">{notice}</span>}
    </>;
  }

  const choices = plan.data ? checkoutSyncChoices(plan.data) : [];
  const sync = picked ?? (choices.length > 0 ? defaultCheckoutSync(choices) : 'fast-forward');
  const choice = choices.find(candidate => candidate.id === sync);
  const label = git.baseCheckedOut ? `Sync ${branch}…` : `Switch to ${branch}…`;
  const options: SegmentedOption<CheckoutSync>[] = choices.map(({ id, label: text, reason }) => ({ id, label: text, title: reason || undefined }));
  const openSwitch = () => {
    setDiffPath('');
    if (!run.active) { mutation.reset(); resolve.reset(); setConflict(null); setPicked(null); }
    setOpen(true);
  };
  const busy = mutation.isPending || resolve.isPending;
  const dirty = plan.data && plan.data.dirtyCount > 0 && !conflict;
  const close = () => setOpen(false);
  const confirm = () => {
    if (!plan.data || !choice || choice.reason) return;
    mutation.mutate({ branch, expectedHead: plan.data.head, sync });
  };
  const mergeInstead = () => {
    if (plan.data) mutation.mutate({ branch, expectedHead: plan.data.head, sync: 'promote', fallback: 'merge' });
  };
  const resolveWithAgent = () => {
    if (plan.data) resolve.mutate({ branch, expectedHead: plan.data.head });
  };

  return (
    <>
      {items.length > 0 ? (
        <SplitButton variant="outline" size="sm" title={`Actions for ${selected}`} onClick={openSwitch} items={items}
          label={<span className="flex items-center gap-1 text-xs">{git.baseCheckedOut ? <UiRefresh /> : <UiGitBranch />}{label}</span>} />
      ) : (
        <Button variant="outline" size="sm" className="h-7 gap-1 px-2 text-xs" onClick={openSwitch}>
          {git.baseCheckedOut ? <UiRefresh /> : <UiGitBranch />}{label}
        </Button>
      )}
      {open && (
        <Modal open onClose={() => { if (!busy) close(); }} title={git.baseCheckedOut ? `Sync ${branch}` : `Switch the main checkout to ${branch}`} size={dirty ? 'full' : 'md'} footer={
          <div className="flex justify-end gap-2">
            <Button variant="outline" disabled={busy} onClick={close}>{conflict ? 'Close' : 'Cancel'}</Button>
            {!conflict && !dirty && <Button disabled={!choice || !!choice.reason || plan.isFetching || plan.isError} loading={mutation.isPending} onClick={confirm}>{choice?.label ?? 'Switch'}</Button>}
          </div>
        }>
          <div className="flex flex-col gap-3 text-sm">
            {plan.isPending && <p className="text-muted-foreground">Reading {branch}…</p>}
            {plan.error && <p role="alert" className="text-destructive">{plan.error.message}</p>}
            {plan.data && <CheckoutSwitchSummary plan={plan.data} />}
            {dirty && plan.data ? (
              <>
                <p>Review {plural(plan.data.dirtyCount, 'tracked file')} before switching. Stage files to commit, or choose <strong>Discard changes</strong> from a file’s menu.</p>
                <div className="h-[55dvh] min-w-0 overflow-hidden rounded border border-border">
                  <ProjectStatusView project={{ name: projectName, dir: plan.data.repo, repos: [] }}
                    diffPath={diffPath} onDiffPathChange={setDiffPath} onCheckoutChange={plan.refetch} />
                </div>
              </>
            ) : plan.data && conflict ? (
              <CheckoutSwitchConflictPanel
                conflict={conflict} plan={plan.data} merging={mutation.isPending} run={run.state} resolving={resolve.isPending}
                error={run.state.status === 'failed' ? run.state.error : resolve.error?.message}
                onMerge={mergeInstead} onResolve={resolveWithAgent} onStop={() => { void run.stop(); }}
              />
            ) : (
              <>
                {choices.length > 0 && <SegmentedControl aria-label="How to switch" size="sm" value={sync} options={options} onChange={setPicked} />}
                {choice && <p className="text-muted-foreground">{choice.effect}</p>}
                {choice?.reason && <p className="text-amber-700 dark:text-amber-400">{choice.reason}</p>}
                {plan.data && sync === 'promote' && plan.data.branchOnly.length > 0 && (
                  <CommitList title={`Rebased in from ${branch}:`} commits={plan.data.branchOnly} />
                )}
                {plan.data && plan.data.unpreserved.length > 0 && <CommitList title={`Commits only ${branch} holds:`} commits={plan.data.unpreserved} />}
                {mutation.error && <p role="alert" className="whitespace-pre-wrap text-destructive">{mutation.error.message}</p>}
              </>
            )}
          </div>
        </Modal>
      )}
      {notice && <span role="status" className="text-xs text-muted-foreground">{notice}</span>}
    </>
  );
}

function CommitList({ title, commits }: { title: string; commits: CheckoutSwitchCommit[] }) {
  return (
    <div>
      <p>{title}</p>
      <ul className="mt-0.5 list-none font-mono text-xs">
        {commits.map(commit => <li key={commit.sha} className="truncate" title={commit.subject}>{commit.sha.slice(0, 8)} {commit.subject}</li>)}
      </ul>
    </div>
  );
}

// What a conflicted promote left behind (nothing) and the two ways forward: a
// merge, which can resolve what a rebase could not, or an agent run that
// resolves the conflict and then makes the current branch the new base.
function CheckoutSwitchConflictPanel({ conflict, plan, merging, run, resolving, error, onMerge, onResolve, onStop }: {
  conflict: CheckoutSwitchConflict;
  plan: CheckoutSwitchPlan;
  merging: boolean;
  run: PromptRunState;
  resolving: boolean;
  // Why the last resolve attempt failed: the launch POST or the run itself.
  error: string | undefined;
  onMerge: () => void;
  onResolve: () => void;
  onStop: () => void;
}) {
  if (!plan.upstream) throw new Error(`A promote conflict was reported for ${plan.branch}, which tracks no upstream`);
  const headline = conflictHeadline({ conflict, current: plan.current, branch: plan.branch, upstream: plan.upstream });
  return (
    <div className="flex flex-col gap-2">
      <p role="alert" className="font-medium text-amber-700 dark:text-amber-400">{headline}</p>
      <ul className="max-h-32 list-none overflow-auto rounded border border-border p-1.5 font-mono text-xs">
        {conflict.files.map(file => <li key={file} className="break-all">{file}</li>)}
      </ul>
      {run.status === 'running' ? (
        <>
          <p className="text-muted-foreground">An agent is resolving the conflict. Gavel makes {plan.current} the new {plan.branch} when the run succeeds.</p>
          <div className="flex items-center gap-2 text-xs">
            {run.sessionId
              ? <SessionTail src={`/api/v1/sessions/${encodeURIComponent(run.sessionId)}`} className="min-w-0 flex-1" />
              : <span className="min-w-0 flex-1 text-muted-foreground">Starting agent…</span>}
            <Button variant="ghost" size="sm" className="h-6 px-2 text-xs" onClick={onStop}>Stop</Button>
          </div>
        </>
      ) : (
        <>
          <p className="text-muted-foreground">Nothing in the checkout changed: it is still on {plan.current} at {plan.head.slice(0, 7)}.</p>
          {conflict.fallback === 'merge' && <p className="text-muted-foreground">Merging conflicted too.</p>}
          <div className="flex flex-wrap gap-2">
            {conflict.fallback !== 'merge' && (
              <Button variant="outline" size="sm" loading={merging} disabled={resolving} onClick={onMerge}><UiGitMerge />Merge instead</Button>
            )}
            <Button size="sm" loading={resolving} disabled={merging} onClick={onResolve}><UiSparkles />Resolve with agent</Button>
          </div>
          {error && <p role="alert" className="whitespace-pre-wrap text-destructive">{error}</p>}
        </>
      )}
    </div>
  );
}

function CheckoutSwitchSummary({ plan }: { plan: CheckoutSwitchPlan }) {
  const where = plan.current ? <>on <strong>{plan.current}</strong></> : 'detached';
  return (
    <div className="flex flex-col gap-1">
      <p>The main checkout <span className="break-all font-mono">{plan.repo}</span> is {where}.</p>
      {plan.upstream && plan.upstreamHead && (
        <p className="text-muted-foreground">
          {plan.branch} is {plural(plan.ahead, 'commit')} ahead of {plan.upstream} and {plan.behind} behind, as of the last fetch.
        </p>
      )}
    </div>
  );
}
