import { useEffect, useLayoutEffect, useRef, useState } from 'react';
import { currentAuthMode } from '../../query';
import type { TodoChildDisposition, TodoItem, TodoPriority, TodoRunOptions, TodoSessionAttempt, TodoStatus, TodoVisibility } from '../../types';
import type { TodoDetailView } from '../../routes';
import { openChildrenOf } from './todoFamily';
import type { TodoDetailProps } from './TodoDetail';
import { loadLastTodoRunOptions, normalizeRunOptions, rememberTodoRunOptions, requestStepFor, runRequestRuntime, runSpec, useTodoRun, useTodoRunContext } from './run';
import { loadPromptRunOptions, rememberPromptRunOptions, verificationSpec } from './PromptRunButton';
import type { PhaseRunOptions } from './TodoPhaseButton';
import type { TodoDetailTabKey } from './TodoDetailTabs';
import { selectAttempt, useTodoSessionDetail } from './TodoSessionDetail';
import { verificationAttempts, verificationBadge } from './verificationReport';
import { TodoMutationError, useDeleteTodoMutation, useGithubPushTodoMutation, useTodoSessionStop, useTodoVerificationRun, useTransferTodoMutation, useUpdateTodoMutation } from './todoMutations';
import { useTodoTagCounts, useTodoTagIndex } from './tagQueries';
import { useTodoLaunchProgress, type TodoLaunchProgress } from './todoLaunch';
import { todoVisibleLabels } from './tagResolve';
import type { LineCommentPatch } from './lineComments';
import { postSessionMessage } from '../sessions/sessionChat';

// openRun is the run whose own page the Session tab shows: the one the view names,
// or, before the view names anything, the one a todo was opened by. A run that has
// just been launched has its page before the server lists it.
function openRun(attempts: TodoSessionAttempt[], view: TodoDetailView, launch: TodoLaunchProgress | null, lookupSessionId: string | undefined) {
  if (!view.tab && !view.sessionIds?.length && lookupSessionId) return selectAttempt(attempts, lookupSessionId)?.promptRunId;
  const launchedId = launch?.status === 'admitted' ? launch.promptRunId : undefined;
  return view.sessionIds?.find(id => id === launchedId || attempts.some(attempt => attempt.promptRunId === id));
}

export function useTodoDetail({ todo, dir, onChanged, onDeleted, workspaces = [], onTransferred, view, onViewChange, childTodos = [], invalidStep }: TodoDetailProps) {
  const shown = useRef<{ dir: string; ref: string } | null>(null);
  const ref = todo?.ref;
  useLayoutEffect(() => {
    shown.current = ref ? { dir, ref } : null;
    return () => { shown.current = null; };
  }, [dir, ref]);
  const isCurrentTodo = () => shown.current?.dir === dir && shown.current.ref === ref;
  const [advancedMode, setAdvancedMode] = useState<string | null>(null);
  const [archivePrompt, setArchivePrompt] = useState<{ openChildren: TodoItem[]; serverMessage?: string } | null>(null);
  const [runSelections, setRunSelections] = useState<PhaseRunOptions>({});
  const [verifySelection, setVerifySelection] = useState<TodoRunOptions | null>(null);
  const [error, setError] = useState('');
  // A todo opened by one of its session ids (/todos/{sessionId}) lands on that
  // session unless the view names a tab.
  const tab: TodoDetailTabKey = view.tab ?? (todo?.lookupSessionId ? 'session' : 'overview');
  const setTab = (next: TodoDetailTabKey) => onViewChange({ ...view, tab: next });
  const [editingTitle, setEditingTitle] = useState(false);
  const [editingBody, setEditingBody] = useState(false);
  const [draftTitle, setDraftTitle] = useState('');
  const [draftBody, setDraftBody] = useState('');
  const [copyState, setCopyState] = useState<'idle' | 'copied' | 'error'>('idle');
  const { runBusy, runError, reset: resetRun, run } = useTodoRun(dir);
  const launch = useTodoLaunchProgress(dir, todo?.ref ?? '');
  const { context: runContext, error: runContextError } = useTodoRunContext({ dir, enabled: !!todo && !!dir.trim() });
  const updateTodo = useUpdateTodoMutation(dir, `Failed to update todo ${todo?.ref || ''}`.trim());
  const deleteTodo = useDeleteTodoMutation(dir);
  const transferTodo = useTransferTodoMutation();
  const githubPushTodo = useGithubPushTodoMutation(dir);
  const busy = updateTodo.isPending || deleteTodo.isPending || transferTodo.isPending || githubPushTodo.isPending;
  // Projects this todo can move to: every configured workspace except its own.
  const transferTargets = workspaces.filter(ws => !!ws.dir && ws.dir !== dir);
  const closed = todo?.status === 'completed';
  const archived = !!todo?.archivedAt;
  const body = todo?.body?.trim() ?? '';
  const events = todo?.events ?? [];
  const { detail: verificationDetail, error: verificationError } = useTodoSessionDetail(
    dir,
    todo?.ref ?? '',
    !!todo?.ref,
  );
  const sessionAttemptCount = verificationDetail?.attempts.length ?? 0;
  const verification = verificationBadge(verificationAttempts(verificationDetail));
  const verificationRun = useTodoVerificationRun(dir, todo?.ref ?? '');
  const sessionStop = useTodoSessionStop(dir, todo?.ref ?? '', todo?.sessionId);
  // Cancellation capability comes from the run owner, independently of the
  // execution session's process metadata.
  const stoppableAttempt = (verificationDetail?.attempts ?? []).find(attempt => attempt.canStop);
  const fullTodoId = todo ? todoFullId(todo) : '';
  const visibleLabels = todo ? todoVisibleLabels(todo) : [];
  // The split layout mounts this pane before a todo is selected, with no dir;
  // the taxonomy is scoped to the todo's workspace, so wait for the todo.
  const tagIndex = useTodoTagIndex(dir, !!todo);
  // Same cached query as the index, so the picker can lead with the tags this
  // project actually uses without a second request.
  const tagCounts = useTodoTagCounts(dir, !!todo);
  const viewSessionId = launch?.status === 'admitted' && launch.promptRunId
    ? launch.promptRunId
    : todo?.lookupSessionId || todo?.sessionId;
  const openRunId = tab === 'session' ? openRun(verificationDetail?.attempts ?? [], view, launch, todo?.lookupSessionId) : undefined;
  const viewingHistoricalSession = !!todo?.lookupSessionId && todo.lookupSessionId !== todo.sessionId;
  const headerSessionStats = todo?.sessionSummary;
  const sessionInProgress = !!todo && !!todo.sessionId && (headerSessionStats?.inProgress || (!headerSessionStats?.found && todo.status === 'in_progress'));
  // A todo awaiting a human decision (plan review or a blocking question) must
  // route through TodoReviewBanner's approve/reject/answer flow, not have its
  // review/ask state silently bypassed by re-triggering a run from here.
  const awaitingHumanAction = todo?.status === 'review' || todo?.status === 'ask';
  const phaseOptions: PhaseRunOptions = {
    ...runSelections,
    verify: verifySelection ?? undefined,
  };
  // The running attempt names its own step, so the strip can say "Verify" rather
  // than a generic "Running" when a check is what is in flight.
  const runningPhaseLabel = stoppableAttempt?.step
    ? todo?.lifecycle?.steps.find(entry => entry.name === stoppableAttempt.step)?.label ?? stoppableAttempt.step
    : undefined;

  function changePhaseOptions(name: string, options: TodoRunOptions) {
    if (!runContext) return;
    if (name === 'verify') {
      const remembered = rememberPromptRunOptions('verification', options, runContext);
      setVerifySelection({ ...remembered, hostedModel: options.hostedModel });
      return;
    }
    const remembered = rememberTodoRunOptions(name, options);
    setRunSelections(previous => ({ ...previous, [name]: remembered }));
  }

  useEffect(() => {
    setError('');
    resetRun();
    setAdvancedMode(null);
    setArchivePrompt(null);
    setEditingTitle(false);
    setEditingBody(false);
    setCopyState('idle');
  }, [todo?.ref, todo?.lookupSessionId, resetRun]);

  useEffect(() => {
    if (!todo || !runContext) {
      setRunSelections({});
      setVerifySelection(null);
      return;
    }
    setRunSelections(Object.fromEntries(runContext.lifecycle.steps
      .filter(({ name }) => name !== 'verify')
      .map(({ name }) => [name, loadLastTodoRunOptions(name, runContext)])));
    setVerifySelection(loadPromptRunOptions('verification', runContext));
  }, [todo?.ref, runContext]);

  useEffect(() => {
    if (copyState === 'idle') return;
    const timeout = window.setTimeout(() => setCopyState('idle'), 1600);
    return () => window.clearTimeout(timeout);
  }, [copyState]);

  // patch sends a partial update (status, priority, title, body, and/or comment)
  // and adopts the server's returned todo so the view reflects server-side effects
  // (labels, state, rewritten body, new comment). Resolves true on success.
  async function patch(payload: {
    status?: TodoStatus;
    priority?: TodoPriority;
    title?: string;
    body?: string;
    comment?: string;
    // The complete replacement label set. TodoTagField builds it, reserved
    // lifecycle labels included, because the API replaces the whole set.
    labels?: string[];
    // A todo ref makes it a child of that todo; the empty string detaches it.
    parent?: string;
    pr?: TodoItem['pr'];
    clearPR?: boolean;
    visibility?: TodoVisibility;
    // false unarchives; archiving is a DELETE, which settles open children.
    archived?: false;
  } & LineCommentPatch): Promise<boolean> {
    if (!todo || busy) return false;
    setError('');
    try {
      const data = await updateTodo.mutateAsync({
        ref: todo.ref,
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ ref: todo.ref, ...payload }),
      });
      onChanged(data);
      return true;
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Failed to update todo');
      return false;
    }
  }

  // comment records a comment on the todo and, while its session is running,
  // delivers the same text to that session. A failed delivery keeps the saved
  // comment (the draft clears) and reports the delivery error.
  async function comment(text: string, reopen: boolean): Promise<boolean> {
    if (!(await patch(reopen ? { status: 'pending', comment: text } : { comment: text }))) return false;
    if (!sessionInProgress || !todo?.sessionId) return true;
    try {
      await postSessionMessage({ sessionId: todo.sessionId, text });
    } catch (err) {
      setError(`Comment saved, but sending it to session ${todo.sessionId} failed: ${err instanceof Error ? err.message : String(err)}`);
    }
    return true;
  }

  function startEditTitle() {
    if (!todo) return;
    setDraftTitle(todo.title);
    setEditingTitle(true);
  }

  function startEditBody() {
    if (!todo) return;
    setDraftBody(todo.body ?? '');
    setTab('overview');
    setEditingBody(true);
  }

  async function saveTitle() {
    const title = draftTitle.trim();
    if (!title) return;
    if (await patch({ title })) setEditingTitle(false);
  }

  async function saveBody() {
    if (await patch({ body: draftBody })) setEditingBody(false);
  }

  async function transferTo(toDir: string) {
    if (!todo || busy || !toDir || !onTransferred) return;
    setError('');
    try {
      const { todo: moved } = await transferTodo.mutateAsync({ ref: todo.ref, fromDir: dir, toDir });
      onTransferred(toDir, moved);
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Failed to move todo');
    }
  }

  // A todo that was already pushed comes back as a 409 rather than silently
  // opening a duplicate; the retry rewrites that issue from the todo as it
  // stands now, overwriting whatever the issue body says.
  async function pushToGithub(update = false) {
    if (!todo || (busy && !update)) return;
    setError('');
    try {
      const { url } = await githubPushTodo.mutateAsync({ ref: todo.ref, update });
      window.open(url, '_blank', 'noopener');
    } catch (err) {
      if (!update && err instanceof TodoMutationError && err.status === 409) {
        if (window.confirm('This todo is already linked to a GitHub issue.\n\n'
          + "Rewrite that issue with the todo's current title, body, plan and verification?")) {
          await pushToGithub(true);
        }
        return;
      }
      setError(err instanceof Error ? err.message : 'Failed to push todo to GitHub');
    }
  }

  // Archiving a parent with open children needs the person's say on what
  // happens to them. The loaded list says when there are any; when it cannot
  // (still loading, failed) the request goes without a choice and the server's
  // 409 raises the same prompt.
  async function sendArchive(children?: TodoChildDisposition) {
    if (!todo) return;
    setError('');
    try {
      await deleteTodo.mutateAsync({ ref: todo.ref, children });
      onDeleted();
    } catch (err) {
      if (!children && err instanceof TodoMutationError && err.status === 409) {
        setArchivePrompt({ openChildren: [], serverMessage: err.message });
        return;
      }
      setError(err instanceof Error ? err.message : 'Failed to archive todo');
    }
  }

  async function archiveTodo() {
    if (!todo || busy) return;
    const open = openChildrenOf(childTodos);
    if (open.length > 0) {
      setArchivePrompt({ openChildren: open });
      return;
    }
    if (!window.confirm('Archive this todo?')) return;
    await sendArchive();
  }

  // Unarchiving brings the todo back with the status it had when archived.
  async function unarchiveTodo() {
    await patch({ archived: false });
  }

  async function chooseArchiveChildren(children: TodoChildDisposition) {
    setArchivePrompt(null);
    await sendArchive(children);
  }

  async function copyFullId() {
    if (!fullTodoId) return;
    try {
      if (navigator.clipboard?.writeText) {
        await navigator.clipboard.writeText(fullTodoId);
      } else {
        const textarea = document.createElement('textarea');
        textarea.value = fullTodoId;
        textarea.style.position = 'fixed';
        textarea.style.opacity = '0';
        document.body.appendChild(textarea);
        textarea.focus();
        textarea.select();
        document.execCommand('copy');
        document.body.removeChild(textarea);
      }
      setCopyState('copied');
    } catch {
      setCopyState('error');
    }
  }

  // Enter a lifecycle step. All post to the same /api/todos/run endpoint,
  // naming the step; verify's mutation invalidates the attempt list too, so
  // the Verification tab it switches to shows the fresh evidence immediately.
  async function runPhase(name: string, options = phaseOptions[name] ?? loadLastTodoRunOptions(name, runContext)) {
    if (!todo || invalidStep || !isCurrentTodo()) return;
    if (name === 'verify') {
      if (verificationRun.isPending) return;
      setError('');
      try {
        await verificationRun.mutateAsync(runRequestRuntime({
          ref: todo.ref,
          presets: options.presets,
          runtimeProfile: options.runtimeProfile,
          spec: verificationSpec(runSpec(options)),
        }, currentAuthMode(), options.hostedModel));
        if (isCurrentTodo()) setTab('verification');
      } catch (err) {
        if (isCurrentTodo()) setError(err instanceof Error ? err.message : 'Verification run failed');
      }
      return;
    }
    await runTodo({ ...options, step: name });
  }

  // The advanced dialog dispatches exactly what the operator set. Remembering
  // reconciles its copy against the catalog for the quick-run buttons, but that
  // copy must not replace the request (it would swap an effort nobody chose).
  function submitAdvanced(options: TodoRunOptions) {
    if (!runContext || invalidStep) return;
    const step = requestStepFor(options);
    const dispatched = step === 'verify'
      ? { step, presets: options.presets, spec: verificationSpec(runSpec(options)) }
      : normalizeRunOptions(step, options);
    if (step === 'verify') setVerifySelection(rememberPromptRunOptions('verification', dispatched, runContext));
    else setRunSelections(previous => ({ ...previous, [step]: rememberTodoRunOptions(step, dispatched, true) }));
    setAdvancedMode(null);
    void runPhase(step, dispatched);
  }

  async function stopRun() {
    if (!stoppableAttempt) return;
    setError('');
    try {
      await sessionStop.mutateAsync(stoppableAttempt.promptRunId);
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Could not stop the attempt');
    }
  }

  async function runTodo(options?: TodoRunOptions) {
    if (!todo || invalidStep) return;
    // A fresh run's attempt becomes the inspector's selection, so drop any
    // attempts picked earlier.
    onViewChange({ tab: 'session', ...(view.sessionTab ? { sessionTab: view.sessionTab } : {}) });
    const result = await run(todo.ref, options);
    if (result?.status === 'started') {
      onChanged({
        ...todo,
        status: 'in_progress',
        lastRun: new Date().toISOString(),
        // Adopt the run's session id so the Session tab follows the new run.
        sessionId: result.sessionId || todo.sessionId,
      });
    }
  }

  return {
    advancedMode, setAdvancedMode, runSelections, setRunSelections, error: error || runContextError, tab, setTab,
    editingTitle, setEditingTitle, editingBody, setEditingBody, draftTitle, setDraftTitle,
    draftBody, setDraftBody, copyState, runBusy, runError, runContext,
    busy, transferTargets, closed, body, events, verificationDetail, verificationError,
    verification, sessionAttemptCount, verificationRun, sessionStop, stoppableAttempt, fullTodoId, visibleLabels,
    tagIndex, tagCounts, viewSessionId, openRunId, viewingHistoricalSession, sessionInProgress,
    awaitingHumanAction, phaseOptions, runningPhaseLabel, changePhaseOptions, patch, comment,
    startEditTitle, startEditBody, saveTitle, saveBody, transferTo, pushToGithub,
    archived, archiveTodo, unarchiveTodo, archivePrompt, chooseArchiveChildren, cancelArchive: () => setArchivePrompt(null),
    copyFullId, runPhase, stopRun, runTodo, submitAdvanced, isCurrentTodo,
  };
}

function todoFullId(todo: TodoItem): string {
  return todo.id || todo.ref;
}
