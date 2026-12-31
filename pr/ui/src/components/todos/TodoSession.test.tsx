import type React from 'react';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { act, fireEvent, render, renderHook, screen, waitFor } from '@testing-library/react';
import { afterEach, describe, expect, it, vi } from 'vitest';
import type { SessionMetadataSummary, SessionPendingTool, SessionToolDecision } from '@flanksource/clicky-ui/ai';
import type { TodoItem, TodoSessionAttempt } from '../../types';
import { TodoSession, useSessionStatus } from './TodoSession';
import { SessionErrorDetails } from './SessionErrorDetails';
import { queryTestWrapper } from './queryTestWrapper';
import { todoQueryKeys } from './todoQueries';
import { runUsage } from './runUsageFixture';

interface InspectorDouble {
  src?: string;
  layout?: string;
  metadata?: SessionMetadataSummary;
  toolbarActions?: React.ReactNode;
  transcriptProps?: { pendingTools?: SessionPendingTool[]; onPendingToolDecision?: (decision: SessionToolDecision) => Promise<void> };
}

// The inspector itself is clicky-ui's (it fetches its `src`); the double exposes
// what TodoSession hands it and drives its callbacks the way the real transcript
// does.
vi.mock('@flanksource/clicky-ui/ai', async (importOriginal) => ({
  ...(await importOriginal<object>()),
  SessionInspector: (props: InspectorDouble) => {
    const decide = (decision: SessionToolDecision) => void props.transcriptProps?.onPendingToolDecision?.(decision);
    return (
      <div
        data-testid="session-inspector"
        data-src={props.src}
        data-pending={JSON.stringify(props.transcriptProps?.pendingTools ?? [])}
        data-layout={props.layout}
        data-provider={props.metadata?.provider}
        data-mode={props.metadata?.executionMode}
        data-model={props.metadata?.model}
        data-effort={props.metadata?.reasoningEffort}
        data-context={props.metadata?.context?.freePercent}
        data-cost={props.metadata?.cost?.inputCost}
      >
        {props.toolbarActions}
        {/* oxlint-disable-next-line clicky-ui/prefer-clicky-components -- test control for the transcript decision callback. */}
        <button type="button" onClick={() => decide({ event: { id: 'question-1', kind: 'tool', tool: 'AskUserQuestion' }, allow: true, message: 'Proceed' })}>Answer question</button>
        {/* A decision whose event carries an approvalId is a live tool-approval
            (clicky-ui's SessionViewer stamps this on from the matched pending
            tool) — "Reject with comment" wires the reason textarea's value
            straight into decision.message. */}
        {/* oxlint-disable-next-line clicky-ui/prefer-clicky-components -- test control for the transcript decision callback. */}
        <button type="button" onClick={() => decide({ event: { id: 'tool-2', kind: 'tool', tool: 'Bash', approvalId: 'approval-9' }, allow: false, message: 'Looks risky' })}>Deny with reason</button>
        {/* oxlint-disable-next-line clicky-ui/prefer-clicky-components -- test control for the transcript decision callback. */}
        <button type="button" onClick={() => decide({ event: { id: 'tool-3', kind: 'tool', tool: 'AskUserQuestion', approvalId: 'approval-9' }, allow: false, answers: { location: 'Inline' } })}>Reject answered question</button>
        {/* Typed approvals (clicky-ui's per-kind controls): each button emits the
            decision fields that control sends. */}
        {/* oxlint-disable-next-line clicky-ui/prefer-clicky-components -- test control for the transcript decision callback. */}
        <button type="button" onClick={() => decide({ event: { id: 'tool-4', kind: 'tool', tool: 'exec_command', approvalId: 'approval-9' }, allow: false, interrupt: true, message: 'stop the turn' })}>Cancel approval</button>
        {/* oxlint-disable-next-line clicky-ui/prefer-clicky-components -- test control for the transcript decision callback. */}
        <button type="button" onClick={() => decide({ event: { id: 'tool-5', kind: 'tool', tool: 'request_permissions', approvalId: 'approval-9' }, allow: true, scope: 'turn', grants: { filesystem: { writableRoots: ['/repo/.git'] } } })}>Grant for turn</button>
        {/* oxlint-disable-next-line clicky-ui/prefer-clicky-components -- test control for the transcript decision callback. */}
        <button type="button" onClick={() => decide({ event: { id: 'tool-6', kind: 'tool', tool: 'Elicitation', approvalId: 'approval-9' }, allow: true, content: { repo: 'flanksource/gavel' } })}>Submit form</button>
        {/* oxlint-disable-next-line clicky-ui/prefer-clicky-components -- test control for the transcript decision callback. */}
        <button type="button" onClick={() => decide({ event: { id: 'tool-7', kind: 'tool', tool: 'exec_command', approvalId: 'approval-9' }, allow: true, scope: 'session' })}>Approve for session</button>
      </div>
    );
  },
}));

vi.mock('@flanksource/clicky-ui/components', () => ({
  Button: ({
    children,
    variant: _variant,
    size: _size,
    ...props
  }: React.ButtonHTMLAttributes<HTMLButtonElement> & { variant?: string; size?: string }) => (
    // oxlint-disable-next-line clicky-ui/prefer-clicky-components -- test mock for the Clicky Button itself.
    <button type="button" {...props}>
      {children}
    </button>
  ),
  DropdownMenu: ({ trigger, children }: {
    trigger: React.ReactNode;
    children: (close: () => void) => React.ReactNode;
  }) => <div>{trigger}{children(() => {})}</div>,
}));

vi.mock('@flanksource/clicky-ui/icons', async (importOriginal) => {
  const Icon = (props: React.SVGProps<SVGSVGElement>) => <svg {...props} />;
  return {
    ...(await importOriginal<object>()),
    UiCancel: Icon,
    UiCheck: Icon,
    UiChevronDown: Icon,
    UiChevronRight: Icon,
    UiCircleFilled: Icon,
    UiComment: Icon,
    UiCopy: Icon,
    UiError: Icon,
    UiLightbulb: Icon,
    UiPass: Icon,
    UiShield: Icon,
    UiStop: Icon,
    UiWarningTriangle: Icon,
  };
});

afterEach(() => {
  vi.unstubAllGlobals();
  vi.restoreAllMocks();
});

describe('session errors', () => {
  it('keeps the complete backend error from a failed stats request', async () => {
    const fetchMock = vi.fn().mockResolvedValue({
      ok: false,
      status: 500,
      statusText: 'Internal Server Error',
      text: async () => JSON.stringify({
        error: 'captain session conflict: provider session ID "session-1" is ambiguous',
        matches: ['captain-1', 'captain-2'],
      }),
    });
    vi.stubGlobal('fetch', fetchMock);

    const { result, unmount } = renderHook(() => useSessionStatus('/repo', 'session-1', true), {
      wrapper: queryTestWrapper(),
    });

    await waitFor(() => expect(result.current.error).toContain('HTTP 500 Internal Server Error'));
    expect(result.current.error).toContain('provider session ID "session-1" is ambiguous');
    expect(result.current.error).toContain('"captain-1"');
    expect(result.current.error).toContain('"captain-2"');
    unmount();
  });

  it('updates the exact session stats cache after approving a pending tool', async () => {
    const client = new QueryClient({ defaultOptions: { queries: { retry: false } } });
    const statsKey = todoQueryKeys.sessionStats('/repo', 'session-1');
    const approveFetch = vi.fn()
      .mockResolvedValueOnce({
        ok: true,
        json: async () => ({
          found: true,
          state: 'approval',
          inProgress: true,
          approvals: [{ approvalId: 'approval-1', sessionId: 'session-1', tool: 'Bash', input: {}, toolUseId: 'tool-1' }],
        }),
      })
      .mockResolvedValueOnce({ ok: true, json: async () => ({ resolved: true }) });
    vi.stubGlobal('fetch', approveFetch);

    const { result } = renderHook(() => useSessionStatus('/repo', 'session-1', true), {
      wrapper: ({ children }) => <QueryClientProvider client={client}>{children}</QueryClientProvider>,
    });
    await waitFor(() => expect(result.current.approvals[0]?.approvalId).toBe('approval-1'));

    await act(() => result.current.approve('approval-1', { action: 'approve' }));

    expect(client.getQueryData<{ approvals?: unknown[] }>(statsKey)?.approvals).toEqual([]);
    const [, init] = approveFetch.mock.calls[1] as [string, RequestInit];
    expect(JSON.parse(init.body as string)).toEqual({ approvalId: 'approval-1', action: 'approve' });
  });

  it('prefixes approval failures with the session action context', async () => {
    vi.stubGlobal('fetch', vi.fn()
      .mockResolvedValueOnce({ ok: true, json: async () => ({ found: true, state: 'approval', inProgress: true }) })
      .mockResolvedValueOnce({
        ok: false,
        status: 409,
        json: async () => ({ error: 'approval is no longer pending' }),
        text: async () => JSON.stringify({ error: 'approval is no longer pending' }),
      }));
    const { result } = renderHook(() => useSessionStatus('/repo', 'session-1', true), {
      wrapper: queryTestWrapper(),
    });
    await waitFor(() => expect(result.current.state).toBe('approval'));

    await expect(result.current.approve('approval-1', { action: 'deny' })).rejects.toThrow(/session approval update failed.*approval is no longer pending/i);
  });

  it('reveals and copies every labeled session error', async () => {
    const writeText = vi.fn().mockResolvedValue(undefined);
    Object.defineProperty(navigator, 'clipboard', {
      configurable: true,
      value: { writeText },
    });
    render(<SessionErrorDetails errors={[
      { source: 'Session stream', message: 'stream failed\nprovider session ID is ambiguous' },
      { source: 'Session status', message: 'HTTP 500 Internal Server Error\nsecond backend detail' },
    ]} />);

    expect(screen.queryByText('provider session ID is ambiguous')).toBeNull();
    fireEvent.click(screen.getByRole('button', { name: 'Show details' }));
    expect(screen.getByText(/provider session ID is ambiguous/)).toBeTruthy();
    expect(screen.getByText(/second backend detail/)).toBeTruthy();

    fireEvent.click(screen.getByRole('button', { name: 'Copy error details' }));
    await waitFor(() => expect(writeText).toHaveBeenCalledWith([
      'Session stream',
      'stream failed\nprovider session ID is ambiguous',
      '',
      'Session status',
      'HTTP 500 Internal Server Error\nsecond backend detail',
    ].join('\n')));
  });

  it('uses the DOM copy path when clipboard permission is denied', async () => {
    const writeText = vi.fn().mockRejectedValue(new Error('clipboard permission denied'));
    const execCommand = vi.fn().mockReturnValue(true);
    Object.defineProperty(navigator, 'clipboard', {
      configurable: true,
      value: { writeText },
    });
    Object.defineProperty(document, 'execCommand', {
      configurable: true,
      value: execCommand,
    });
    render(<SessionErrorDetails errors={[
      { source: 'Session status', message: 'HTTP 500 Internal Server Error' },
    ]} />);

    fireEvent.click(screen.getByRole('button', { name: 'Show details' }));
    fireEvent.click(screen.getByRole('button', { name: 'Copy error details' }));

    await waitFor(() => expect(execCommand).toHaveBeenCalledWith('copy'));
    // The label changes only after copyText resolves and React renders, a step after execCommand.
    await waitFor(() => expect(screen.getByRole('button', { name: 'Copy error details' }).textContent).toContain('Copied'));
  });
});

describe('TodoSession', () => {
  const todo: TodoItem = {
    ref: 'todo-1',
    title: 'Answer the agent',
    status: 'ask',
    priority: 'medium',
    sessionId: 'session-1',
    questions: [{ text: 'Proceed?' }],
  };

  function attempt(ordinal: number, overrides: Partial<TodoSessionAttempt> = {}): TodoSessionAttempt {
    return {
      promptRunId: `run-${ordinal}`,
      ordinal, usage: runUsage(),
      step: 'implement',
      requested: {},
      resolved: {},
      status: 'completed',
      processActive: false,
      state: 'succeeded',
      phase: 'finished',
      queuedAt: '2026-08-02T10:00:00Z',
      admissionSessionId: `admission-${ordinal}`,
      createdAt: '2026-08-02T10:00:00Z',
      updatedAt: '2026-08-02T10:01:00Z',
      verification: null,
      ...overrides,
    };
  }

  // The attempt the todo's session id names: live, stoppable, and followed
  // through its provider session.
  const current = attempt(2, {
    status: 'running', processActive: true, state: 'running', phase: 'generate',
    executionSessionId: 'exec-2', providerSessionId: 'session-1', canStop: true,
    provider: 'anthropic', runtimeMode: 'agent', model: 'claude-opus-5', effort: 'high',
  });
  const older = attempt(1, { providerSessionId: 'provider-older' });

  const sessionStats = {
    found: true,
    state: 'ask',
    inProgress: false,
    durationMs: 0,
    inputTokens: 0,
    outputTokens: 0,
    cacheReadTokens: 0,
    cacheCreationTokens: 0,
    totalTokens: 0,
    contextTokens: 0,
    contextWindow: 0,
    turns: 0,
    compactions: 0,
    costUsd: 0,
  };

  type Route = (url: string, init?: RequestInit) => Response | undefined;

  function stubServer(route: Route, attempts: TodoSessionAttempt[] = [current, older]) {
    const fetchMock = vi.fn(async (input: RequestInfo | URL, init?: RequestInit) => {
      const url = String(input);
      const routed = route(url, init);
      if (routed) return routed;
      if (url.startsWith('/api/todos/session/detail')) return Response.json({ attempts });
      throw new Error(`unexpected fetch ${url}`);
    });
    vi.stubGlobal('fetch', fetchMock);
    return fetchMock;
  }

  // A working session: nothing is asked, so the transcript is never read here.
  const statsRoute = (stats: Record<string, unknown>): Route => url => url.includes('/session/stats') ? Response.json({ ...sessionStats, state: 'working', inProgress: true, ...stats }) : undefined;

  function renderSession(props: Partial<React.ComponentProps<typeof TodoSession>> = {}, client = new QueryClient({ defaultOptions: { queries: { retry: false } } })) {
    const invalidateQueries = vi.spyOn(client, 'invalidateQueries');
    const onChanged = vi.fn();
    render(<TodoSession dir="/repo" sessionId="session-1" active todo={todo} onChanged={onChanged} {...props} />, {
      wrapper: ({ children }) => <QueryClientProvider client={client}>{children}</QueryClientProvider>,
    });
    return { client, invalidateQueries, onChanged };
  }

  const row = (ordinal: number) => screen.getByRole('button', { name: new RegExp(`^Run #${ordinal} `) }).closest('tr')!;
  const cells = (tableRow: HTMLElement) => [...tableRow.querySelectorAll('th, td')].map(cell => cell.textContent);
  const toggle = (ordinal: number) => fireEvent.click(screen.getByRole('button', { name: new RegExp(`^Run #${ordinal} `) }));

  const spent = {
    finishedAt: '2026-08-02T10:10:00Z', startedAt: '2026-08-02T10:00:00Z', provider: 'anthropic', runtimeMode: 'agent', model: 'claude-opus-5', effort: 'high',
  };
  const threeRuns = [
    attempt(3, { ...spent, providerSessionId: 'session-1', usage: runUsage({ costUsd: 1.25, durationMs: 60_000, totalTokens: 2_000, inputTokens: 1_500, outputTokens: 500, contextTokens: 50_000, contextWindow: 200_000 }) }),
    attempt(2, { ...spent, status: 'failed', usage: runUsage({ costUsd: 2, durationMs: 120_000, totalTokens: 1_000, contextTokens: 180_000, contextWindow: 200_000 }) }),
    attempt(1, { ...spent, usage: runUsage({ costUsd: 4.5, durationMs: 180_000, totalTokens: 500, contextTokens: 20_000, contextWindow: 200_000 }) }),
  ];

  it('shows the same figures for every run, and their total', async () => {
    stubServer(statsRoute({ state: 'completed', inProgress: false }), threeRuns);
    renderSession();

    await screen.findByRole('table', { name: 'Runs' });
    const figures = [3, 2, 1].map(ordinal => cells(row(ordinal)));
    expect(figures.map(([, status, cost, time, model, context, tokens]) => [status, cost, time?.slice(0, 6), model, context, tokens?.slice(0, 4)])).toEqual([
      ['Completed', '$1.25', '1m 00s', 'claude-opus-5high · agent', '25%', '2.0k'],
      ['Failed', '$2.00', '2m 00s', 'claude-opus-5high · agent', '90%', '1.0k'],
      ['Completed', '$4.50', '3m 00s', 'claude-opus-5high · agent', '10%', '5000'],
    ]);
    expect(cells(screen.getByRole('rowheader', { name: 'Total of 3 runs' }).closest('tr')!)).toEqual(['Total of 3 runs', '$7.75', '6m 00s', '', '3.5k', '']);
  });

  it('leaves the time a resumed run waited out of its live clock', async () => {
    const startedAt = new Date(Date.now() - 3_600_000).toISOString();
    stubServer(statsRoute({}), [
      attempt(2, { ...spent, finishedAt: undefined, state: 'running', status: 'running', startedAt, usage: runUsage({ durationMs: 60_000, waitedMs: 3_540_000 }) }), threeRuns[2]!,
    ]);
    renderSession();

    await screen.findByRole('table', { name: 'Runs' });
    expect(cells(row(2))[3]).toMatch(/^1m 0\ds/);
  });

  it('opens a run directly under its own row, one at a time', async () => {
    stubServer(statsRoute({ state: 'completed', inProgress: false }), threeRuns);
    renderSession();

    await screen.findByRole('table', { name: 'Runs' });
    const openUnder = (ordinal: number) => row(ordinal).nextElementSibling?.querySelector('[data-testid=session-inspector]')?.getAttribute('data-src');
    expect(screen.queryByTestId('session-inspector')).toBeNull();

    toggle(3);
    expect(openUnder(3)).toBe('/api/v1/sessions/admission-3?run=run-3');

    toggle(1);
    expect(openUnder(1)).toBe('/api/v1/sessions/admission-1?run=run-1');
    expect(screen.getAllByTestId('session-inspector')).toHaveLength(1);
    expect(screen.getByTestId('session-inspector').getAttribute('data-cost')).toBe('4.5');

    toggle(1);
    expect(screen.queryByTestId('session-inspector')).toBeNull();
  });

  it('opens a run that is still going by itself, and keeps it open when it finishes', async () => {
    let attempts = [current, older];
    stubServer(url => url.startsWith('/api/todos/session/detail') ? Response.json({ attempts }) : statsRoute({})(url));
    const { client } = renderSession();
    expect((await screen.findByTestId('session-inspector')).getAttribute('data-src')).toBe('/api/v1/sessions/admission-2?run=run-2');

    attempts = [{ ...current, state: 'succeeded', status: 'completed' }, older];
    await act(() => client.invalidateQueries({ queryKey: todoQueryKeys.sessionDetail('/repo', 'todo-1') }));
    await waitFor(() => expect(row(2).textContent).toContain('Completed'));
    expect(screen.getByTestId('session-inspector').getAttribute('data-src')).toBe('/api/v1/sessions/admission-2?run=run-2');
  });

  it('routes the open run to ?sessions=', async () => {
    stubServer(statsRoute({}));
    const onSessionIdsChange = vi.fn();
    renderSession({ sessionIds: ['run-1'], onSessionIdsChange });

    const inspector = await screen.findByTestId('session-inspector');
    expect(inspector.getAttribute('data-src')).toBe('/api/v1/sessions/admission-1?run=run-1');
    toggle(2);
    expect(onSessionIdsChange).toHaveBeenLastCalledWith(['run-2']);
    toggle(1);
    expect(onSessionIdsChange).toHaveBeenLastCalledWith([]);
  });

  it('keeps a question with the run that asked it, and points to it from another run', async () => {
    stubServer(url => {
      if (url.includes('/session/stats')) return Response.json(sessionStats);
      return url === '/api/v1/sessions/admission-2' ? Response.json({ id: 'admission-2', messages: [] }) : undefined;
    });
    renderSession();
    const pending = () => JSON.parse(screen.getByTestId('session-inspector').getAttribute('data-pending') ?? '[]');
    await waitFor(() => expect(pending()).toHaveLength(1));

    toggle(1);
    expect(pending()).toEqual([]);
    expect(screen.getByRole('status').textContent).toContain('Run #2 is waiting for you');
    fireEvent.click(screen.getByRole('button', { name: 'Show it' }));
    expect(pending()).toHaveLength(1);
  });

  it('uses the compact inspector with the attempt runtime identity and live context', async () => {
    stubServer(statsRoute({ agent: 'claude', model: 'claude-opus-5', effort: 'high', contextTokens: 14_000, contextWindow: 100_000 }));
    renderSession();

    const inspector = await screen.findByTestId('session-inspector');
    await waitFor(() => expect(inspector.getAttribute('data-context')).toBe('86'));
    expect(inspector.getAttribute('data-layout')).toBe('compact');
    expect(inspector.getAttribute('data-provider')).toBe('anthropic');
    expect(inspector.getAttribute('data-mode')).toBe('agent');
    expect(inspector.getAttribute('data-model')).toBe('claude-opus-5');
    expect(inspector.getAttribute('data-effort')).toBe('high');
    expect(screen.getByRole('button', { name: 'Copy all session details' })).toBeTruthy();
  });

  it('offers the blocking question read from the Captain transcript while the session asks', async () => {
    const question = { questions: [{ id: 'q1', question: 'Which location?', options: [{ label: 'Inline' }] }] };
    const fetchMock = stubServer(url => {
      if (url.includes('/session/stats')) return Response.json(sessionStats);
      if (url === '/api/v1/sessions/admission-2') return Response.json({
        id: 'admission-2',
        messages: [{ id: 'm1', role: 'assistant', parts: [{ type: 'tool', toolName: 'AskUserQuestion', toolCallId: 'call-7', input: question }] }],
      });
      return undefined;
    });
    renderSession();

    const inspector = await screen.findByTestId('session-inspector');
    await waitFor(() => expect(JSON.parse(inspector.getAttribute('data-pending') ?? '[]')).toEqual([
      { tool: 'AskUserQuestion', input: question, toolCallId: 'call-7', sessionId: 'session-1' },
    ]));
    expect(fetchMock.mock.calls.map(call => String(call[0]))).toContain('/api/v1/sessions/admission-2');
  });

  it('offers no answer to a question already answered from Captain and says where the turn continues', async () => {
    const fetchMock = stubServer(url => url.includes('/session/stats') ? Response.json(sessionStats) : undefined);
    renderSession({ todo: { ...todo, status: 'in_progress', answeredFromCaptain: true } });

    const inspector = await screen.findByTestId('session-inspector');
    await waitFor(() => expect(fetchMock.mock.calls.map(call => String(call[0]))).toContainEqual(expect.stringContaining('/session/stats')));
    expect(JSON.parse(inspector.getAttribute('data-pending') ?? '[]')).toEqual([]);
    expect(screen.getByRole('status').textContent).toContain('Answered from Captain');
    expect(fetchMock.mock.calls.map(call => String(call[0]))).not.toContain('/api/v1/sessions/admission-2');
  });

  it('surfaces a failed launch error in the session error details', async () => {
    stubServer(() => undefined, []);
    const client = new QueryClient({ defaultOptions: { queries: { retry: false } } });
    const launchError = 'admission rejected: model unavailable';
    client.setQueryData(todoQueryKeys.launch('/repo', 'todo-1'), { status: 'failed', step: 'run', error: launchError });
    renderSession({ sessionId: undefined, todo: { ...todo, sessionId: undefined } }, client);

    fireEvent.click(screen.getByRole('button', { name: 'Show details' }));
    expect(screen.getByRole('alert').textContent).toContain(`Session launch\n${launchError}`);
    expect(screen.queryByText('Resolved spec')).toBeNull();
  });

  it('surfaces an attempt whose outcome could not be persisted in the session error details', async () => {
    const outcomeError = 'persist TODO attempt: persist Captain plan revision: save Captain plan: plan hook plan-tldr failed';
    const unpersisted = { ...current, status: 'failed', state: 'succeeded', processActive: false, error: outcomeError, outcomeError };
    stubServer(statsRoute({ state: 'idle', inProgress: false }), [unpersisted, older]);
    renderSession();

    fireEvent.click(await screen.findByRole('button', { name: 'Show details' }));
    expect(screen.getByRole('alert').textContent).toContain(`Session outcome\n${outcomeError}`);
  });

  it('shows a launch session before a never-run todo has a session ID', async () => {
    stubServer(() => undefined, []);
    const client = new QueryClient({ defaultOptions: { queries: { retry: false } } });
    client.setQueryData(todoQueryKeys.launch('/repo', 'todo-1'), { status: 'preparing', step: 'run', requestedSpec: { model: 'gpt-5.5' } });
    renderSession({ sessionId: undefined, todo: { ...todo, sessionId: undefined } }, client);

    expect(row(1).textContent).toContain('Starting');
    expect(screen.getByTestId('run-detail').textContent).toContain('Starting the run');
  });

  it('lands on the table when the launched run has since finished', async () => {
    stubServer(statsRoute({}), threeRuns);
    const client = new QueryClient({ defaultOptions: { queries: { retry: false } } });
    client.setQueryData(todoQueryKeys.launch('/repo', 'todo-1'), { status: 'admitted', step: 'run', promptRunId: 'run-3' });
    renderSession({}, client);
    await screen.findByRole('button', { name: /^Run #3 / });
    expect(screen.queryByTestId('run-detail')).toBeNull();
  });

  it('keeps a launching run closed once it is admitted', async () => {
    const admitted = attempt(3, { promptRunId: 'run-new', status: 'running', state: 'running' });
    let attempts = [older];
    stubServer(url => url.startsWith('/api/todos/session/detail') ? Response.json({ attempts }) : statsRoute({})(url));
    const client = new QueryClient({ defaultOptions: { queries: { retry: false } } });
    const launchKey = todoQueryKeys.launch('/repo', 'todo-1');
    client.setQueryData(launchKey, { status: 'preparing', step: 'run' });
    renderSession({}, client);
    await screen.findByRole('button', { name: /^Run #2 / });
    toggle(2);
    expect(screen.queryByTestId('run-detail')).toBeNull();

    attempts = [admitted, older];
    act(() => { client.setQueryData(launchKey, { status: 'admitted', step: 'run', promptRunId: 'run-new' }); });
    await act(() => client.invalidateQueries({ queryKey: todoQueryKeys.sessionDetail('/repo', 'todo-1') }));
    await screen.findByRole('button', { name: /^Run #3 / });
    expect(screen.queryByTestId('run-detail')).toBeNull();
  });

  // An API-mode attempt that failed before the provider reported a session
  // leaves the todo without a session id; its admission session still holds
  // the spec, prompt and error, so the attempt is inspected rather than the
  // never-run start form shown.
  it('inspects an attempt that failed before the provider reported a session', async () => {
    const failed = attempt(1, { status: 'failed', state: 'failed', provider: 'anthropic', runtimeMode: 'api', model: 'claude-haiku-5-5' });
    stubServer(() => undefined, [failed]);
    renderSession({ sessionId: undefined, todo: { ...todo, status: 'failed', sessionId: undefined, attempts: 1 } });

    const inspector = await screen.findByTestId('session-inspector');
    expect(inspector.getAttribute('data-src')).toBe('/api/v1/sessions/admission-1?run=run-1');
    expect(row(1).textContent).toContain('Failed');
  });

  it('reads a session no attempt owns straight from Captain by its provider id', async () => {
    stubServer(statsRoute({}), []);
    renderSession();

    const inspector = await screen.findByTestId('session-inspector');
    expect(inspector.getAttribute('data-src')).toBe('/api/v1/sessions/session-1');
  });

  it('answers the followed session, projects the answered todo into caches and invalidates its session reads', async () => {
    const answered = { ...todo, status: 'in_progress' as const, questions: [] };
    let answerBody: Record<string, unknown> | undefined;
    stubServer((url, init) => {
      if (url.includes('/session/stats')) return Response.json({ ...sessionStats, state: 'working', inProgress: true });
      if (url !== '/api/todos/answer') return undefined;
      answerBody = JSON.parse(init?.body as string);
      return new Response(
        `event: resolved\ndata: ${JSON.stringify({ spec: {}, specYaml: '{}\n', step: 'run' })}\n\nevent: admitted\ndata: ${JSON.stringify({ todo: answered, status: 'resumed', promptRunId: 'prompt-new', sessionId: 'session-1' })}\n\n`,
        { headers: { 'Content-Type': 'text/event-stream' } },
      );
    });
    const { invalidateQueries, onChanged } = renderSession();

    fireEvent.click(await screen.findByRole('button', { name: 'Answer question' }));

    await waitFor(() => expect(onChanged).toHaveBeenCalledWith(answered));
    expect(answerBody).toMatchObject({ dir: '/repo', ref: 'todo-1', sessionId: 'session-1' });
    expect(invalidateQueries).toHaveBeenCalledWith({ queryKey: todoQueryKeys.sessionStats('/repo', 'session-1') });
    expect(invalidateQueries).toHaveBeenCalledWith({ queryKey: todoQueryKeys.sessionDetail('/repo', 'todo-1') });
  });

  it('keeps the answered run open when the answer resumes it in place', async () => {
    stubServer(url => {
      if (url.includes('/session/stats')) return Response.json({ ...sessionStats, state: 'working', inProgress: true });
      if (url !== '/api/todos/answer') return undefined;
      return new Response(
        `event: resolved\ndata: ${JSON.stringify({ spec: {}, specYaml: '{}\n', step: 'run' })}\n\nevent: admitted\ndata: ${JSON.stringify({ todo, status: 'resumed', promptRunId: 'run-3', sessionId: 'session-1' })}\n\n`,
        { headers: { 'Content-Type': 'text/event-stream' } },
      );
    }, [attempt(3, { ...spent, finishedAt: undefined, state: 'waiting', status: 'ask', providerSessionId: 'session-1' }), threeRuns[1]!, threeRuns[2]!]);
    const { onChanged } = renderSession();

    fireEvent.click(await screen.findByRole('button', { name: 'Answer question' }));

    await waitFor(() => expect(onChanged).toHaveBeenCalled());
    await waitFor(() => expect(screen.getByRole('button', { name: /^Run #3 / }).getAttribute('aria-expanded')).toBe('true'));
  });

  it('denies a pending approval with a reason, posting the new approve/deny/respond body', async () => {
    const fetchMock = stubServer((url, init) => {
      if (url.includes('/session/stats')) return Response.json({ ...sessionStats, state: 'approval' });
      if (!url.includes('/session/approve')) return undefined;
      expect(JSON.parse(init?.body as string)).toEqual({ approvalId: 'approval-9', action: 'deny', message: 'Looks risky' });
      return Response.json({ resolved: true });
    });
    renderSession();

    fireEvent.click(await screen.findByRole('button', { name: 'Deny with reason' }));

    await waitFor(() => expect(fetchMock).toHaveBeenCalledWith(
      expect.stringContaining('/session/approve'),
      expect.objectContaining({ method: 'POST' }),
    ));
  });

  it('routes a rejected question to denial even when a stale answer map is present', async () => {
    const fetchMock = stubServer((url, init) => {
      if (url.includes('/session/stats')) return Response.json({ ...sessionStats, state: 'approval' });
      if (!url.includes('/session/approve')) return undefined;
      expect(JSON.parse(init?.body as string)).toEqual({ approvalId: 'approval-9', action: 'deny' });
      return Response.json({ resolved: true });
    });
    renderSession();

    fireEvent.click(await screen.findByRole('button', { name: 'Reject answered question' }));

    await waitFor(() => expect(fetchMock).toHaveBeenCalledWith(
      expect.stringContaining('/session/approve'), expect.objectContaining({ method: 'POST' }),
    ));
  });

  describe('typed approvals', () => {
    const request = {
      tool: 'exec_command', toolUseId: 'appr_1', kind: 'command' as const, escalates: true, interruptible: true,
      supportedScopes: ['request' as const, 'session' as const],
      command: { command: 'git rebase --continue', cwd: '/repo' },
    };

    function stubApprovals(approvals: unknown[], onApprove: (body: unknown) => void = () => {}) {
      return stubServer((url, init) => {
        if (url.includes('/session/stats')) return Response.json({ ...sessionStats, state: 'approval', approvals });
        if (!url.includes('/session/approve')) return undefined;
        onApprove(JSON.parse(init?.body as string));
        return Response.json({ resolved: true });
      });
    }

    async function posted(click: string, approvals: unknown[] = [{ approvalId: 'approval-9', sessionId: 'session-1', tool: 'exec_command', kind: 'command', request }]) {
      let body: unknown;
      stubApprovals(approvals, sent => { body = sent; });
      renderSession();
      fireEvent.click(await screen.findByRole('button', { name: click }));
      await waitFor(() => expect(body).toBeDefined());
      return body;
    }

    it('hands the approval kind and request to the transcript as a typed pending tool', async () => {
      stubApprovals([{ approvalId: 'approval-9', sessionId: 'session-1', toolUseId: 'appr_1', tool: 'exec_command', kind: 'command', request }]);
      renderSession();

      const inspector = await screen.findByTestId('session-inspector');
      await waitFor(() => expect(JSON.parse(inspector.getAttribute('data-pending') ?? '[]')).toEqual([{
        tool: 'exec_command', toolCallId: 'appr_1', approvalId: 'approval-9', sessionId: 'session-1', kind: 'command', request,
      }]));
    });

    it('hands an approval with no kind or request over as the old pending tool shape', async () => {
      stubApprovals([{ approvalId: 'approval-9', sessionId: 'session-1', toolUseId: 'toolu_1', tool: 'Bash', input: { command: 'ls' } }]);
      renderSession();

      const inspector = await screen.findByTestId('session-inspector');
      await waitFor(() => expect(JSON.parse(inspector.getAttribute('data-pending') ?? '[]')).toEqual([{
        tool: 'Bash', input: { command: 'ls' }, toolCallId: 'toolu_1', approvalId: 'approval-9', sessionId: 'session-1',
      }]));
    });

    it('posts Cancel as the cancel action, keeping the message', async () => {
      expect(await posted('Cancel approval')).toEqual({ approvalId: 'approval-9', action: 'cancel', message: 'stop the turn' });
    });

    it('posts a granted subset with its scope as an approve', async () => {
      expect(await posted('Grant for turn')).toEqual({
        approvalId: 'approval-9', action: 'approve', scope: 'turn',
        grants: { filesystem: { writableRoots: ['/repo/.git'] } },
      });
    });

    it('posts an approval scope', async () => {
      expect(await posted('Approve for session')).toEqual({ approvalId: 'approval-9', action: 'approve', scope: 'session' });
    });

    it('posts form content as the input of a respond', async () => {
      expect(await posted('Submit form')).toEqual({
        approvalId: 'approval-9', action: 'respond', input: { repo: 'flanksource/gavel' },
      });
    });
  });

  it('stops the attempt from its row and invalidates the attempt and session caches', async () => {
    stubServer(url => {
      if (url.includes('/session/stats')) return Response.json({ ...sessionStats, state: 'working', inProgress: true });
      if (url.includes('/session/stop')) return Response.json({ status: 'stopping', promptRunId: 'run-2' });
      return undefined;
    });
    const { invalidateQueries } = renderSession();

    fireEvent.click(await screen.findByRole('button', { name: 'Stop attempt #2' }));

    await waitFor(() => expect(invalidateQueries).toHaveBeenCalledWith({ queryKey: todoQueryKeys.sessionDetail('/repo', 'todo-1') }));
    expect(invalidateQueries).toHaveBeenCalledWith({ queryKey: todoQueryKeys.sessionStats('/repo', 'session-1') });
    expect(screen.queryByRole('button', { name: 'Stop attempt #1' })).toBeNull();
  });
});
