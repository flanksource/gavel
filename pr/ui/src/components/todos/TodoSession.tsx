import { Fragment, useCallback, useMemo, useState } from 'react';
import { Button } from '@flanksource/clicky-ui/components';
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { SessionInspector, fetchRemoteSession, questionsFromToolInput, type SessionInspectorTab, type SessionMetadataSummary, type SessionPendingTool, type SessionToolDecision, type SessionUIMessage } from '@flanksource/clicky-ui/ai';
import type { SessionStats, TodoItem, TodoRunOptions, TodoSessionAttempt, TodoSessionDetailResponse } from '../../types';
import { Spinner } from '../../icons/Spinner';
import { approvalAnswer, approvalPendingTools, type ApprovalAnswer } from '../sessions/approvalAnswers';
import { todoQuery } from './format';
import { TodoSessionStart } from './TodoSessionStart';
import { SessionErrorDetails, type SessionError } from './SessionErrorDetails';
import { VerificationFailureStatus } from './VerificationFailureStatus';
import { reusableRunBranch } from './runBranchChoice';
import { TodoRunsTable } from './TodoRunsTable';
import { CopyAllDetailsButton, PENDING_LAUNCH_ID, captainSessionUrl, runSessionUrl, selectAttempt, useTodoSessionDetail } from './TodoSessionDetail';
import type { TodoRunAction } from './run';
import { invalidateTodoCaches, setTodoCaches, todoMutationJSON, useTodoSessionStop } from './todoMutations';
import { sessionStatsQueryOptions, todoQueryKeys } from './todoQueries';
import { setTodoLaunchProgress, todoMutationStream, updateTodoLaunchProgress, useTodoLaunchProgress } from './todoLaunch';

// useSessionStatus polls the session stats endpoint for the high-level agent
// state and any pending tool-permission requests, and exposes a resolver that
// POSTs the user's approve/deny/respond decision. State is server-derived (the
// same source the session timer uses), so the header badge and the approval
// banner stay in sync without re-deriving anything from the event stream.
export function useSessionStatus(dir: string, sessionId: string | undefined, active: boolean) {
  const queryClient = useQueryClient();
  const enabled = active && !!sessionId;
  const options = sessionStatsQueryOptions({ dir, sessionId: sessionId ?? '' });
  const query = useQuery({ ...options, enabled });
  const stats = enabled ? query.data : undefined;
  const approveMutation = useMutation({
    mutationKey: ['todos', 'session', 'approve', { sessionId: sessionId ?? '' }],
    mutationFn: ({ approvalId, action, message, input, scope, grants }: ApprovalAnswer & { approvalId: string }) => todoMutationJSON<{ resolved: boolean }>(
      `/api/todos/session/approve?${todoQuery(dir)}`,
      {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ approvalId, action, message, input, scope, grants }),
      },
      'Session approval update failed',
    ),
    onSuccess: (_data, { approvalId }) => {
      queryClient.setQueryData<SessionStats>(options.queryKey, previous => previous
        ? { ...previous, approvals: (previous.approvals ?? []).filter(item => item.approvalId !== approvalId) }
        : previous);
    },
  });

  const approve = useCallback(
    async (approvalId: string, answer: ApprovalAnswer) => {
      if (!sessionId) throw new Error('Session is unavailable');
      await approveMutation.mutateAsync({ approvalId, ...answer });
    },
    [approveMutation.mutateAsync, sessionId]
  );

  return {
    stats,
    state: stats?.state ?? '',
    error: approveMutation.error?.message || query.error?.message || stats?.error || '',
    inProgress: stats?.inProgress ?? false,
    approvals: stats?.approvals ?? [],
    approve,
    busy: approveMutation.isPending,
  };
}

const UNFINISHED_STATES = new Set(['pending', 'running', 'waiting']);

export function TodoSession({
  dir,
  sessionId,
  active,
  todo,
  onChanged,
  onVerification,
  onRun,
  onAdvanced,
  runOptions,
  planOptions,
  onRunOptionsChange,
  onPlanOptionsChange,
  runBusy,
  runDisabled,
  sessionTab,
  onSessionTabChange,
  sessionIds,
  onSessionIdsChange,
}: {
  dir: string;
  sessionId?: string;
  active: boolean;
  todo: TodoItem;
  onChanged?: (todo: TodoItem) => void;
  onVerification?: () => void;
  // onRun/onAdvanced/runBusy/runDisabled back the never-run start hero
  // (TodoSessionStart), wired from the todo detail's run flow.
  onRun?: (options?: TodoRunOptions) => void;
  onAdvanced?: (action: TodoRunAction) => void;
  runOptions?: TodoRunOptions;
  planOptions?: TodoRunOptions;
  onRunOptionsChange?: (options: TodoRunOptions) => void;
  onPlanOptionsChange?: (options: TodoRunOptions) => void;
  runBusy?: boolean;
  runDisabled?: boolean;
  // The inspector's tab and the open run, owned by the todo detail view (routed
  // through the URL on the dashboard). A link can name several runs; the first
  // one listed opens.
  sessionTab?: SessionInspectorTab;
  onSessionTabChange?: (tab: SessionInspectorTab) => void;
  sessionIds?: string[];
  onSessionIdsChange?: (ids: string[]) => void;
}) {
  const queryClient = useQueryClient();
  const inspectorTabProps = {
    ...(sessionTab ? { tab: sessionTab } : {}),
    ...(onSessionTabChange ? { onTabChange: onSessionTabChange } : {}),
  };
  const launch = useTodoLaunchProgress(dir, todo.ref);
  const activeLaunch = launch && launch.status !== 'failed' ? launch : null;
  const { detail, error: detailError } = useTodoSessionDetail(dir, todo.ref, active);
  const attempts = useMemo(() => detail?.attempts ?? [], [detail]);
  const launchAttempt = activeLaunch?.promptRunId ? attempts.find(attempt => attempt.promptRunId === activeLaunch.promptRunId) : undefined;
  // A launch in flight owns the view; otherwise the attempt the todo's session
  // id names, else the newest.
  const attempt = activeLaunch ? launchAttempt : selectAttempt(attempts, sessionId);
  const currentId = activeLaunch ? activeLaunch.promptRunId || PENDING_LAUNCH_ID : attempt?.promptRunId;
  const followedSessionId = activeLaunch ? launchAttempt?.providerSessionId : attempt?.providerSessionId || sessionId;
  // An attempt with no transcript still has its admission session, which the
  // stats endpoint resolves to the run: that is how a verification failure shows.
  const statusSessionId = followedSessionId || (activeLaunch ? launchAttempt : attempt)?.admissionSessionId;
  const { stats, state, error: statusError, inProgress, approvals, approve } = useSessionStatus(dir, statusSessionId, active);
  // The tab lands on the table, so that every run shows. The current run opens by
  // itself only when it is the only one, is still going or was asked for, and
  // then stays open when it finishes, until the user closes it or opens another.
  const [autoOpenId, setAutoOpenId] = useState<string>();
  // A launch stays cached after its run finishes, so it opens only a run that has
  // not been listed yet.
  const launching = !!activeLaunch && !launchAttempt && (!activeLaunch.promptRunId || !!detail);
  const autoOpens = launching || attempts.length === 1 || !!todo.lookupSessionId || (!!attempt && UNFINISHED_STATES.has(attempt.state));
  const [closedFor, setClosedFor] = useState<string>();
  if (currentId && autoOpens && autoOpenId !== currentId) {
    setAutoOpenId(currentId);
    // A launching run closed before it had its own id is still closed under it.
    if (closedFor === PENDING_LAUNCH_ID) setClosedFor(activeLaunch?.promptRunId);
  }
  const [pickedId, setPickedId] = useState<string>();
  const routedId = (sessionIds ?? (pickedId ? [pickedId] : [])).find(id => attempts.some(item => item.promptRunId === id));
  const openId = routedId ?? (autoOpenId === currentId && closedFor !== currentId ? currentId : undefined);
  const openRun = (id: string | undefined) => {
    setClosedFor(id ? undefined : currentId);
    setPickedId(id);
    onSessionIdsChange?.(id ? [id] : []);
  };
  // The blocking-question fallback needs the question's own input, which lives
  // in the transcript: read it from Captain only while the session asks.
  // A question answered from Captain stays the transcript's last word until
  // Captain's turn lands, but the answer endpoint refuses it: never offer it.
  const askOpen = state === 'ask' && !inProgress && !todo.answeredFromCaptain;
  const askSrc = askOpen && approvals.length === 0 && attempt ? captainSessionUrl(attempt.admissionSessionId) : undefined;
  const askQuery = useQuery({
    queryKey: todoQueryKeys.captainSession(askSrc ?? ''),
    queryFn: ({ signal }) => fetchRemoteSession(askSrc!, signal),
    enabled: active && !!askSrc,
  });
  const answerMutation = useMutation({
    mutationKey: ['todos', 'session', 'answer', { dir: dir.trim(), ref: todo.ref }],
    // The session is named by the caller: the launch onMutate records stops this
    // view following it.
    mutationFn: async ({ decision, answeredSessionId }: { decision: SessionToolDecision; answeredSessionId: string }) => {
      const data = await todoMutationStream<{ todo?: TodoItem; status?: string; promptRunId?: string; sessionId?: string }>(
        '/api/todos/answer',
        {
          method: 'POST',
          headers: { 'Content-Type': 'application/json' },
          body: JSON.stringify({
            dir,
            ref: todo.ref,
            sessionId: answeredSessionId,
            answer: decision.message || (decision.allow ? formatDecisionAnswers(decision.answers, decision.event.toolInput) : ''),
            ...(decision.allow ? { answers: decision.answers } : {}),
            rejected: !decision.allow,
          }),
        },
        'Could not resume the agent session',
        resolved => updateTodoLaunchProgress(queryClient, dir, todo.ref, previous => ({ ...previous, status: 'resolved', step: resolved.step, spec: resolved.spec, specYaml: resolved.specYaml })),
      );
      if (!data.todo?.ref) throw new Error('Could not resume the agent session: response did not include the updated todo');
      if (!data.promptRunId) throw new Error('Could not resume the agent session: response did not include the prompt run ID');
      return data;
    },
    onMutate: () => {
      // The resumed run opens by itself, also when it is the one just answered.
      setClosedFor(undefined);
      setPickedId(undefined);
      onSessionIdsChange?.([]);
      setTodoLaunchProgress(queryClient, dir, todo.ref, { status: 'preparing', step: 'resume' });
    },
    onSuccess: async ({ todo: updated, promptRunId, sessionId }, { answeredSessionId }) => {
      if (!updated) throw new Error('Could not resume the agent session: response did not include the updated todo');
      updateTodoLaunchProgress(queryClient, dir, todo.ref, previous => ({ ...previous, status: 'admitted', promptRunId, sessionId }));
      await setTodoCaches(queryClient, dir, updated);
      onChanged?.(updated);
      await Promise.all([
        queryClient.invalidateQueries({ queryKey: todoQueryKeys.sessionStats(dir, answeredSessionId) }),
        queryClient.invalidateQueries({ queryKey: todoQueryKeys.sessionDetail(dir, todo.ref) }),
      ]);
    },
    onError: async error => {
      updateTodoLaunchProgress(queryClient, dir, todo.ref, previous => ({ ...previous, status: 'failed', error: error.message }));
      await invalidateTodoCaches(queryClient, dir, todo.ref);
    },
  });
  const stopMutation = useTodoSessionStop(dir, todo.ref, followedSessionId ?? sessionId);

  const pendingTools = useMemo<SessionPendingTool[]>(() => {
    if (approvals.length > 0) return approvalPendingTools(approvals);
    if (!askOpen) return [];
    const latest = latestQuestionTool(askQuery.data?.messages ?? []);
    if (latest)
      return [{ tool: 'AskUserQuestion', input: latest.input, toolCallId: latest.toolCallId, sessionId: followedSessionId }];
    if (todo.questions?.length) {
      return [
        {
          tool: 'AskUserQuestion',
          sessionId: followedSessionId,
          input: {
            questions: todo.questions.map((question, index) => ({
              id: String(index + 1),
              question: question.text,
              header: question.context,
              options: (question.options ?? []).map((option) => ({
                label: option,
                value: option,
              })),
            })),
          },
        },
      ];
    }
    return [];
  }, [approvals, askOpen, askQuery.data, followedSessionId, todo.questions]);

  // decide routes a clicky-ui SessionViewer decision to whichever endpoint
  // owns it. A decision on a live approval (SessionViewer stamps the matched
  // event's approvalId onto it — see clicky-ui's SessionViewer.mergePendingTools)
  // posts approve/deny/respond to /api/todos/session/approve; the reason
  // textarea on "Reject with comment" already flows through as decision.message,
  // so denying with a reason is just this wire threading it through. A decision
  // with no approvalId is the ask-status blocking-question fallback (parsed
  // from the transcript or from todo.questions, neither of which is a live
  // approval) and still resumes the session via /api/todos/answer.
  const decide = useCallback(
    async (decision: SessionToolDecision) => {
      if (!followedSessionId) throw new Error('Session is unavailable');
      const approvalId = decision.event.approvalId;
      if (approvalId) {
        await approve(approvalId, approvalAnswer(decision, approvals.find(item => item.approvalId === approvalId)));
        return;
      }
      await answerMutation.mutateAsync({ decision, answeredSessionId: followedSessionId });
    },
    [answerMutation.mutateAsync, approvals, approve, followedSessionId]
  );

  const stopAttempt = useCallback(
    (target: TodoSessionAttempt) => stopMutation.mutateAsync(target.promptRunId).then(() => undefined),
    [stopMutation.mutateAsync]
  );

  const launchErrors: SessionError[] = launch?.error ? [{ source: 'Session launch', message: launch.error }] : [];
  if (!sessionId && !activeLaunch && attempts.length === 0) {
    return <><SessionErrorDetails errors={launchErrors} /><TodoSessionStart dir={dir} todo={todo} onRun={onRun} onAdvanced={onAdvanced} runOptions={runOptions} planOptions={planOptions} onRunOptionsChange={onRunOptionsChange} onPlanOptionsChange={onPlanOptionsChange} runBusy={runBusy} runDisabled={runDisabled} branchChoice={todo.pr ? undefined : reusableRunBranch(attempts, todo.events ?? [])} /></>;
  }

  const sessionErrors: SessionError[] = [
    ...launchErrors,
    ...(askQuery.error ? [{ source: 'Session transcript', message: askQuery.error.message }] : []),
    ...(statusError ? [{ source: 'Session status', message: statusError }] : []),
    ...(detailError ? [{ source: 'Session detail', message: detailError }] : []),
    ...(attempt?.outcomeError ? [{ source: 'Session outcome', message: attempt.outcomeError }] : []),
    ...(answerMutation.error ? [{ source: 'Session answer', message: answerMutation.error.message }] : []),
    ...(stopMutation.error ? [{ source: 'Session stop', message: stopMutation.error.message }] : []),
  ];
  const waiting = pendingTools.length > 0 && !!attempt && openId !== attempt.promptRunId ? attempt : undefined;

  // Only the followed session has live stats and can be waiting on the user;
  // any other run is read as it was recorded.
  const renderInspector = (src: string, target: TodoSessionAttempt | undefined) => {
    const followed = target === attempt;
    return (
      <SessionInspector
        src={src}
        className="min-h-0 flex-1 text-xs"
        layout="compact"
        metadata={todoSessionMetadata({ attempt: target, stats: followed ? stats : undefined, sessionId: followed ? followedSessionId : target?.providerSessionId })}
        toolbarActions={<SessionToolbarActions detail={detail} attempt={target} />}
        transcriptProps={{ pendingTools: followed ? pendingTools : [], onPendingToolDecision: decide, showHeader: false, className: 'text-xs' }}
        {...inspectorTabProps}
      />
    );
  };

  return (
    <div className="@container flex min-h-0 flex-1 flex-col overflow-hidden bg-muted/20">
      <SessionErrorDetails errors={sessionErrors} />
      <VerificationFailureStatus stats={stats} onOpen={onVerification} />
      {todo.answeredFromCaptain && state === 'ask' && (
        <p role="status" className="shrink-0 border-b bg-background px-3 py-2 text-xs text-muted-foreground">
          Answered from Captain: the agent's turn continues in Captain's session, so this question can't be answered here.
        </p>
      )}
      {waiting && (
        <p role="status" className="flex shrink-0 items-center gap-2 border-b bg-background px-3 py-1.5 text-xs">
          Run #{waiting.ordinal} is waiting for you.
          <Button variant="outline" size="sm" type="button" onClick={() => openRun(waiting.promptRunId)}>Show it</Button>
        </p>
      )}
      {currentId ? (
        <TodoRunsTable
          attempts={attempts}
          launching={activeLaunch && !launchAttempt ? { id: currentId, ordinal: attempts.length + 1, step: activeLaunch.step, status: 'starting' } : undefined}
          openId={openId}
          onOpenChange={openRun}
          onStop={stopAttempt}
          renderDetail={id => {
            const target = attempts.find(item => item.promptRunId === id);
            return target ? <Fragment key={id}>{renderInspector(runSessionUrl(target), target)}</Fragment> : (
              <p className="flex items-center gap-2 px-3 py-4 text-muted-foreground"><Spinner /> Starting the run…</p>
            );
          }}
        />
      ) : detail && sessionId ? (
        // A session no attempt owns (recorded before attempts were linked) is
        // still Captain's to read by its provider id.
        renderInspector(captainSessionUrl(sessionId), undefined)
      ) : !detailError ? (
        <p className="flex items-center gap-2 px-3 py-4 text-xs text-muted-foreground">
          <Spinner /> Loading attempts…
        </p>
      ) : null}
    </div>
  );
}

function todoSessionMetadata({ attempt, stats, sessionId }: { attempt: TodoSessionAttempt | undefined; stats: SessionStats | undefined; sessionId: string | undefined }): SessionMetadataSummary {
  const provider = attempt?.provider;
  const executionMode = attempt?.runtimeMode;
  const model = stats?.model || attempt?.model;
  const reasoningEffort = stats?.effort || attempt?.effort;
  const context = stats?.contextWindow ? stats : attempt?.usage;
  const contextPercent = context?.contextWindow ? Math.min(100, Math.max(0, context.contextTokens / context.contextWindow * 100)) : undefined;
  // A run's own figures, not its session's: a session can hold several runs.
  const usage = attempt?.usage ?? (stats ? { ...stats, cacheWriteTokens: stats.cacheCreationTokens } : undefined);
  return {
    ...(sessionId ? { sessionId } : {}),
    ...(provider ? { provider } : {}),
    ...(executionMode ? { executionMode } : {}),
    ...(model ? { model } : {}),
    ...(reasoningEffort ? { reasoningEffort } : {}),
    ...(contextPercent !== undefined ? { context: { usedTokens: context?.contextTokens, windowTokens: context?.contextWindow, freePercent: 100 - contextPercent } } : {}),
    ...(usage?.totalTokens ? { usage: { inputTokens: usage.inputTokens, outputTokens: usage.outputTokens, cacheReadTokens: usage.cacheReadTokens, cacheWriteTokens: usage.cacheWriteTokens, totalTokens: usage.totalTokens } } : {}),
    ...(usage?.costUsd ? { cost: { inputCost: usage.costUsd } } : {}),
  };
}

function SessionToolbarActions({ detail, attempt }: { detail: TodoSessionDetailResponse | null; attempt: TodoSessionAttempt | undefined }) {
  return detail ? <CopyAllDetailsButton detail={detail} attempt={attempt} compact /> : null;
}

function latestQuestionTool(messages: SessionUIMessage[]): { input?: Record<string, unknown>; toolCallId?: string } | undefined {
  for (let index = messages.length - 1; index >= 0; index--) {
    const parts = messages[index]!.parts;
    for (let partIndex = parts.length - 1; partIndex >= 0; partIndex--) {
      const part = parts[partIndex]!;
      if (part.toolName !== 'AskUserQuestion') continue;
      const input = typeof part.input === 'object' && part.input !== null && !Array.isArray(part.input) ? (part.input as Record<string, unknown>) : undefined;
      return { input, toolCallId: part.toolCallId };
    }
  }
  return undefined;
}

function formatDecisionAnswers(answers?: Record<string, string | string[]>, input?: Record<string, unknown>): string {
  if (!answers) return '';
  const questions = new Map(questionsFromToolInput(input).map(question => [question.id, question.text]));
  return Object.entries(answers)
    .map(([id, answer]) => `${questions.get(id) ?? id}: ${Array.isArray(answer) ? answer.join(', ') : answer}`)
    .join('\n');
}
