import { lazy, Suspense, useState, type ReactNode } from 'react';
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { compactAISpecRuntime, SpecRuntimeBar, type AISpecRuntimeValue } from '@flanksource/clicky-ui/ai';
import { Button, Combobox, DropdownMenu, Modal, SplitButton, type DropdownMenuItem } from '@flanksource/clicky-ui/components';
import { ActionError, AnsiHtml } from '@flanksource/clicky-ui/data';
import { UiCog, UiDotsVertical, UiGitMerge, UiSparkles, UiWarningTriangle } from '@flanksource/clicky-ui/icons';
import { HttpError, mutationJSON, queryKeys } from '../query';
import { useProjectRebaseContext } from '../projectGitQueries';
import { chatModelsQuery, chatRuntimesQuery } from './oneShotQueries';
import type { RebaseOperation, RebaseStart, RebaseStrategy } from '../types/branchRebase';
import { projectDiffQueryKey } from './projectMutations';
import { usePromptRun } from './promptRun';
import { SessionDialogButton, SessionTailDialog } from './sessions/SessionTailDialog';
import { promptCatalogQuery, runnablePromptName, scopeQueryFor } from './prompts/promptCatalog';
import { useIsMobile } from '../useIsMobile';
import { RebaseRecoveryContext } from './rebaseAction';

// Monaco loads only once someone opens the conflict editor.
const RebaseConflictResolver = lazy(() => import('./RebaseConflictResolver').then(m => ({ default: m.RebaseConflictResolver })));

export const BRANCH_REBASE_PROMPT = 'branch-rebase';

interface RebaseParts {
  // The Rebase… entry point, as an option for the PR split buttons' menus.
  action: DropdownMenuItem;
  // Inline on mobile, floating on desktop.
  status: ReactNode;
}

interface Props {
  projectName: string;
  worktree?: string;
  branch?: string;
  generation?: number;
  children: (parts: RebaseParts) => ReactNode;
}

export function ProjectRebase({ projectName, worktree, branch, generation, children }: Props) {
  const client = useQueryClient();
  const mobile = useIsMobile();
  const [open, setOpen] = useState(false);
  const [confirmation, setConfirmation] = useState<{ id: string; action: 'abort' | 'agent' } | null>(null);
  const [advancedOpen, setAdvancedOpen] = useState(false);
  const [resolving, setResolving] = useState<{ id: string; path: string } | null>(null);
  const [notice, setNotice] = useState('');
  const [target, setTarget] = useState('refs/remotes/origin/main');
  const url = `/api/projects/${encodeURIComponent(projectName)}/branch/rebase`;
  const context = useProjectRebaseContext({ projectName, worktree, generation });
  const refresh = () => Promise.all([
    client.invalidateQueries({ queryKey: ['projects', projectName, 'rebase'] }),
    client.invalidateQueries({ queryKey: queryKeys.projectGit(projectName) }),
    client.invalidateQueries({ queryKey: queryKeys.projectGitSummary() }),
    client.invalidateQueries({ queryKey: queryKeys.projectStatusScope(projectName) }),
    client.invalidateQueries({ queryKey: projectDiffQueryKey(projectName) }),
  ]);
  const mutation = useMutation({
    onMutate: () => setNotice(''),
    mutationFn: ({ action, operation, start }: { action?: 'abort' | 'continue'; operation?: RebaseOperation; start?: RebaseStart }) => mutationJSON<RebaseOperation>({
      url: action ? `${url}/${action}` : url, method: 'POST', context: action ? `${action === 'abort' ? 'Abort' : 'Continue'} ${strategyNoun(operation?.strategy)}` : start?.strategy === 'merge' ? 'Merge into branch' : 'Rebase branch',
      body: { worktree, branch: context.data?.branch, expectedHead: context.data?.head, ...start, ...(operation && { operation: operation.id }) },
    }),
    onSuccess: result => setNotice(result.stashKept
      ? `${strategyNoun(result.strategy, true)} of ${result.branch} retired: it was no longer in progress. Saved edits are kept in stash ${result.stashSha.slice(0, 8)} (gavel-rebase:${result.id}).`
      : `${strategyNoun(result.strategy, true)} ${result.phase === 'aborted' ? 'aborted' : 'complete'}.${result.stashSha ? ' Saved edits restored.' : ''}`),
    onSettled: refresh,
  });
  const ai = usePromptRun({ prompt: BRANCH_REBASE_PROMPT, label: 'rebase run', onSuccess: () => { mutation.reset(); setNotice('Recovery complete.'); }, onSettled: () => { void refresh(); } });
  const body = mutation.error instanceof HttpError ? mutation.error.body as { operation?: RebaseOperation } | null : null;
  const operation = context.data?.operation ?? body?.operation;
  const busy = mutation.isPending || ai.active || context.isPlaceholderData;
  const reason = !worktree ? 'Select a checked-out branch to rebase.' : !branch && !operation ? 'Detached worktrees cannot start a rebase.' : '';
  const error = mutation.error?.message || context.error?.message || operation?.error;
  const active = operation && operation.phase !== 'done' && operation.phase !== 'aborted';
  const send = (runtime: AISpecRuntimeValue = {}) => {
    if (!operation || !context.data?.executable) return;
    setConfirmation(null);
    void ai.start({ gavelExecutable: context.data.executable, worktree: operation.worktree, operation: operation.id, branch: operation.branch, target: operation.target, targetSha: operation.targetSha, phase: operation.phase, error: operation.error, conflicts: operation.conflicts, stashSha: operation.stashSha }, { spec: compactAISpecRuntime(runtime) });
  };
  const openDialog = () => { mutation.reset(); setOpen(true); void context.refetch(); };
  const startDisabled = busy || !context.data?.branch || context.isFetching || !!context.error;
  const begin = (start: RebaseStart) => {
    setAdvancedOpen(false);
    mutation.mutate({ start }, { onSettled: () => setOpen(false) });
  };
  const targetLabel = context.data?.targets.find(item => item.ref === target)?.label ?? target;
  const disabled = !!reason || busy || !!active;
  // Git has the rebase (or merge) stopped on conflicts the user can resolve here.
  const paused = active && operation.phase === 'rebase';
  const continueOperation = () => mutation.mutate({ action: 'continue', operation });
  const resolve = paused ? (path: string) => setResolving({ id: operation.id, path }) : undefined;
  const recovery = active ? { id: operation.id, branch: operation.branch, conflicts: operation.conflicts, resolve, busy } : null;
  const noun = strategyNoun(operation?.strategy);
  const canAbort = active && !operation.phase.startsWith('restore');
  const abortLabel = `Abort ${noun}…`;
  const confirmAbort = canAbort ? () => setConfirmation({ id: operation.id, action: 'abort' }) : undefined;

  const action: DropdownMenuItem = { label: <span className="flex items-center gap-2"><UiGitMerge />Rebase…</span>, title: reason || undefined, disabled, onSelect: openDialog };

  const showStatus = (notice && !active) || error || active || ai.active || ai.state.status === 'failed';
  const status = <>
    {showStatus && <section aria-label="Rebase status" className={mobile
      ? 'max-h-[55%] shrink-0 space-y-2 overflow-auto border-b border-border bg-card px-3 py-2 text-sm [overflow-wrap:anywhere]'
      : 'absolute bottom-4 right-4 z-30 flex max-h-[60%] w-[40rem] max-w-[calc(100%-2rem)] min-w-0 flex-col gap-1.5 overflow-auto rounded-md border border-border bg-card px-3 py-2 text-xs shadow-lg'}>
      {notice && !active && <span role="status">{notice}</span>}
      {error && !(mobile && paused) && <RebaseFailure error={error} operation={operation} />}
      {active && <div className="flex min-w-0 flex-wrap items-center gap-2">
        {paused ? <PausedSummary operation={operation} /> : <span>{strategyNoun(operation.strategy, true)} of {operation.branch} · {operation.phase}</span>}
        {!error && !(mobile && paused) && <ConflictPaths paths={operation.conflicts} />}
        {resolve && <Button size="sm" className="max-md:min-h-11 max-md:w-full max-md:text-sm" disabled={busy} loading={mutation.isPending}
          onClick={() => operation.conflicts.length ? resolve(operation.conflicts[0]!) : continueOperation()}>
          {operation.conflicts.length ? 'Resolve conflicts…' : `Continue ${noun}`}
        </Button>}
        <Button variant="outline" size="sm" className="max-md:min-h-11 max-md:flex-1 max-md:text-sm" disabled={busy || !context.data?.executable}
          onClick={() => setConfirmation({ id: operation.id, action: 'agent' })}><UiSparkles />Resolve with AI</Button>
        {mobile && error && paused && <GitDetails error={error} />}
        {confirmAbort && (mobile
          ? <DropdownMenu menuLabel="Recovery actions" trigger={<Button variant="outline" size="icon" className="size-11" aria-label="Recovery actions" disabled={busy}><UiDotsVertical /></Button>}
              items={[{ label: <span className="flex min-h-9 items-center text-destructive">{abortLabel}</span>, onSelect: confirmAbort, disabled: busy }]} />
          : <Button variant="outline" size="sm" disabled={busy} onClick={confirmAbort}>{abortLabel}</Button>)}
      </div>}
      {mobile && paused && mutation.isError && (mutation.variables.action === 'abort' || !operation.conflicts.length) &&
        <p role="alert" className="text-destructive">Could not {mutation.variables.action ?? 'start'} the {noun}. See Details for Git output.</p>}
      {ai.active && <span className="flex min-w-0 flex-1 items-center gap-2">
        {ai.state.status === 'running' && ai.state.sessionId ? <SessionTailDialog sessionId={ai.state.sessionId} /> : 'Starting the rebase prompt…'}
        {ai.state.status === 'running' && <Button variant="ghost" size="sm" className="max-md:min-h-11" onClick={() => { void ai.stop(); }}>Stop</Button>}
      </span>}
      {ai.state.status === 'failed' && <ActionError error={ai.state.error} title="Rebase prompt failed" actions={ai.state.sessionId ? <SessionDialogButton sessionId={ai.state.sessionId} /> : undefined} />}
    </section>}
    <Modal open={open} onClose={() => { if (!mutation.isPending) setOpen(false); }} title="Rebase branch" size="md" footer={<>
      <Button variant="ghost" disabled={busy} onClick={() => setOpen(false)}>Cancel</Button>
      <SplitButton label="Rebase" title="Rebase options" disabled={startDisabled} loading={mutation.isPending} onClick={() => begin({ target, strategy: 'rebase' })} items={[
        { label: <span className="flex items-center gap-2"><UiGitMerge />Merge {targetLabel} in</span>, onSelect: () => begin({ target, strategy: 'merge' }) },
        { label: <span className="flex items-center gap-2"><UiCog />Advanced…</span>, onSelect: () => setAdvancedOpen(true) },
      ]} />
    </>}>
      <div className="flex flex-col gap-3 text-sm">
        <p>Rebase <strong>{context.data?.branch}</strong> in <span className="break-all font-mono">{worktree}</span>.</p>
        <p>{context.data?.dirtyCount ?? 0} uncommitted files will be stashed and restored, including untracked files.</p>
        <label className="flex flex-col gap-1">Rebase from
          <Combobox ariaLabel="Rebase from" value={target} onChange={setTarget} options={(context.data?.targets ?? []).map(item => ({ value: item.ref, label: item.label }))} allowCustomValue={false} required />
        </label>
        <p className="text-muted-foreground">origin/main is fetched before rebasing. Local branches use their current local commit.</p>
        {context.error && <p role="alert" className="text-destructive">{context.error.message}</p>}
      </div>
    </Modal>
    {advancedOpen && <RebaseAdvancedDialog
      branch={context.data?.branch ?? ''}
      targets={context.data?.targets ?? []}
      initialTarget={target}
      busy={startDisabled}
      onClose={() => setAdvancedOpen(false)}
      onStart={start => { setTarget(start.target); begin(start); }}
    />}
    {paused && resolving?.id === operation.id && <Suspense fallback={<span role="status">Loading conflict editor…</span>}>
      <RebaseConflictResolver key={operation.id} initialPath={resolving.path} projectName={projectName} operation={operation} busy={busy} onClose={() => setResolving(null)} onResolved={refresh} onContinue={continueOperation} continueError={mutation.variables?.action === 'continue' ? mutation.error : null} />
    </Suspense>}
    {active && confirmation?.id === operation.id && confirmation.action === 'agent' && <RebaseRuntimeDialog projectName={projectName} operation={operation} busy={busy || !context.data?.executable} onClose={() => setConfirmation(null)} onSend={send} />}
    {canAbort && confirmation?.id === operation.id && confirmation.action === 'abort' &&
      <Modal open title={`Abort ${noun}?`} onClose={() => setConfirmation(null)} size="sm" footer={<>
        <Button className="max-md:min-h-11" variant="ghost" onClick={() => setConfirmation(null)}>Cancel</Button>
        <Button className="max-md:min-h-11" variant="destructive" disabled={busy} onClick={() => {
          setConfirmation(null);
          mutation.mutate({ action: 'abort', operation });
        }}>Abort {noun}</Button>
      </>}>
        <p>Aborting the {noun} of <strong className="break-all">{operation.branch}</strong> will discard conflict resolutions made during this operation.</p>
        {operation.stashSha && <p className="mt-2">Gavel will try to restore your earlier edits from stash <code>{operation.stashSha.slice(0, 8)}</code>. If restoration fails, the stash is kept.</p>}
      </Modal>}
  </>;

  return <RebaseRecoveryContext.Provider value={recovery}>{children({ action, status })}</RebaseRecoveryContext.Provider>;
}

function PausedSummary({ operation }: { operation: RebaseOperation }) {
  const target = operation.target.replace(/^refs\/(heads|remotes)\//, '');
  const count = operation.conflicts.length;
  return <div role="status" className="w-full [overflow-wrap:anywhere]">
    <div className="flex flex-wrap items-center gap-x-2 font-semibold">
      <UiWarningTriangle className="text-amber-600" />{strategyNoun(operation.strategy, true)} paused
      <span className="text-xs font-medium text-muted-foreground">{count ? `${count} conflict${count === 1 ? '' : 's'} remaining` : 'No conflicts left'}</span>
    </div>
    <div>{operation.strategy === 'merge' ? `${target} into ${operation.branch}` : `${operation.branch} onto ${target}`}</div>
    {operation.stashSha && <span className="text-xs text-muted-foreground">Saved edits in stash {operation.stashSha.slice(0, 8)}</span>}
  </div>;
}

function GitDetails({ error }: { error: string }) {
  const [open, setOpen] = useState(false);
  return <>
    <Button variant="ghost" className="min-h-11 px-2" onClick={() => setOpen(true)}>Details</Button>
    {open && <Modal open title="Git output" onClose={() => setOpen(false)}>
      <AnsiHtml text={error} className="whitespace-pre-wrap break-all rounded bg-black p-3 font-mono text-xs text-gray-100" />
    </Modal>}
  </>;
}

// strategyNoun names an operation in status text; operations recorded before
// strategies existed are rebases.
function strategyNoun(strategy: RebaseStrategy | undefined, capitalized = false) {
  const noun = strategy === 'merge' ? 'merge' : 'rebase';
  return capitalized ? noun[0]!.toUpperCase() + noun.slice(1) : noun;
}

// RebaseAdvancedDialog chooses how the branch is brought up to date: rebase
// onto the target (optionally keeping merge commits) or merge the target in
// (optionally always recording a merge commit).
function RebaseAdvancedDialog({ branch, targets, initialTarget, busy, onClose, onStart }: {
  branch: string;
  targets: { ref: string; label: string }[];
  initialTarget: string;
  busy: boolean;
  onClose: () => void;
  onStart: (start: RebaseStart) => void;
}) {
  const [target, setTarget] = useState(initialTarget);
  const [strategy, setStrategy] = useState<RebaseStrategy>('rebase');
  const [rebaseMerges, setRebaseMerges] = useState(false);
  const [noFastForward, setNoFastForward] = useState(false);
  const start: RebaseStart = strategy === 'merge'
    ? { target, strategy, ...(noFastForward && { noFastForward }) }
    : { target, strategy, ...(rebaseMerges && { rebaseMerges }) };
  return (
    <Modal open onClose={onClose} title="Advanced update options" size="md" footer={<>
      <Button variant="ghost" onClick={onClose}>Cancel</Button>
      <Button disabled={busy || !target} onClick={() => onStart(start)}>{strategy === 'merge' ? 'Merge' : 'Rebase'}</Button>
    </>}>
      <div className="flex flex-col gap-3 text-sm">
        <label className="flex flex-col gap-1">Target
          <Combobox ariaLabel="Target" value={target} onChange={setTarget} options={targets.map(item => ({ value: item.ref, label: item.label }))} allowCustomValue={false} required />
        </label>
        <fieldset className="flex flex-col gap-1.5">
          <legend className="mb-1 font-medium">Strategy</legend>
          <label className="flex items-center gap-1.5"><input type="radio" name="rebase-strategy" checked={strategy === 'rebase'} onChange={() => setStrategy('rebase')} />Rebase {branch} onto the target</label>
          {strategy === 'rebase' && <label className="ml-5 flex items-center gap-1.5 text-muted-foreground"><input type="checkbox" checked={rebaseMerges} onChange={event => setRebaseMerges(event.currentTarget.checked)} />Keep merge commits (--rebase-merges)</label>}
          <label className="flex items-center gap-1.5"><input type="radio" name="rebase-strategy" checked={strategy === 'merge'} onChange={() => setStrategy('merge')} />Merge the target into {branch}</label>
          {strategy === 'merge' && <label className="ml-5 flex items-center gap-1.5 text-muted-foreground"><input type="checkbox" checked={noFastForward} onChange={event => setNoFastForward(event.currentTarget.checked)} />Always create a merge commit (--no-ff)</label>}
        </fieldset>
        <p className="text-xs text-muted-foreground">Uncommitted files are stashed first and restored afterwards, either way.</p>
      </div>
    </Modal>
  );
}

// Picks the Captain runtime (mode, model, effort…) layered over the branch-rebase
// prompt's frontmatter; unset fields inherit it.
function RebaseRuntimeDialog({ projectName, operation, busy, onClose, onSend }: { projectName: string; operation: RebaseOperation; busy: boolean; onClose: () => void; onSend: (runtime: AISpecRuntimeValue) => void }) {
  const [runtime, setRuntime] = useState<AISpecRuntimeValue>({});
  const models = useQuery(chatModelsQuery());
  const families = useQuery(chatRuntimesQuery());
  const catalog = useQuery(promptCatalogQuery(scopeQueryFor(projectName)));
  const entry = catalog.data?.find(item => runnablePromptName(item) === BRANCH_REBASE_PROMPT);
  const catalogError = models.error ?? families.error ?? catalog.error ??
    (entry?.parseError ? new Error(entry.parseError) : catalog.data && !entry ? new Error('Missing branch-rebase prompt') : null);
  return (
    <Modal open onClose={onClose} title="Resolve with AI" size="md" footer={<>
      <Button className="max-md:min-h-11" variant="ghost" onClick={onClose}>Cancel</Button>
      <Button className="max-md:min-h-11" disabled={busy || !models.data || !families.data || !entry || !!catalogError} onClick={() => onSend(runtime)}>Start agent</Button>
    </>}>
      <div className="flex flex-col gap-2 text-sm">
        <p>The agent can edit files, stage resolutions and continue the {strategyNoun(operation.strategy)} of <strong className="break-all">{operation.branch}</strong>. It will not push changes.</p>
        {catalogError ? <ActionError error={catalogError} title="Could not load agent runtimes" /> : models.data && families.data && entry
          ? <SpecRuntimeBar ariaLabel="Rebase prompt runtime" models={models.data} families={families.data} value={runtime} effectiveMode={entry.effective.mode} effectiveModel={entry.effective.model} onChange={setRuntime} readOnly={busy} />
          : <p role="status" className="text-muted-foreground">Loading agent runtimes…</p>}
        <p className="text-xs text-muted-foreground">Unset options inherit the branch-rebase prompt's runtime.</p>
      </div>
    </Modal>
  );
}

function ConflictPaths({ paths }: { paths: string[] }) {
  if (paths.length === 0) return null;
  return (
    <ul className="flex min-w-0 flex-wrap gap-x-3 gap-y-0.5 font-mono">
      {paths.map(path => <li key={path} className="max-w-full truncate" title={path}>{path}</li>)}
    </ul>
  );
}

// Git's stderr runs to dozens of lines; the first names the failure and the
// rest is evidence, so it sits behind a toggle in a bounded terminal panel.
function RebaseFailure({ error, operation }: { error: string; operation?: RebaseOperation }) {
  const [details, setDetails] = useState(false);
  const summary = error.split('\n')[0];
  return (
    <div role="alert" className="flex min-w-0 flex-col gap-1 rounded-md border border-destructive/30 bg-destructive/5 px-2 py-1.5">
      <div className="flex min-w-0 items-center gap-1.5 text-destructive">
        <UiWarningTriangle className="shrink-0" />
        <span data-testid="rebase-error-summary" className="min-w-0 flex-1 truncate" title={summary}>{summary}</span>
        {error !== summary && <Button variant="ghost" size="sm" className="h-6 shrink-0 px-1.5 text-xs" aria-expanded={details} onClick={() => setDetails(open => !open)}>Details</Button>}
      </div>
      {operation?.phase === 'restore-conflict' && <p className="text-muted-foreground">Your saved edits conflict with the rebased branch; stash {operation.stashSha.slice(0, 8)} is kept</p>}
      {operation && <ConflictPaths paths={operation.conflicts} />}
      {details && <div data-testid="rebase-error-details" className="max-h-48 overflow-auto rounded bg-black">
        <AnsiHtml text={error} className="whitespace-pre-wrap break-words px-2 py-1.5 text-[11px] leading-relaxed text-gray-100" />
      </div>}
    </div>
  );
}
