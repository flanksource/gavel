import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { act, fireEvent, render, screen, waitFor } from '@testing-library/react';
import type { ReactElement, ReactNode } from 'react';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { SessionChatComposer, type SessionInspectorLoadState } from '@flanksource/clicky-ui/ai';
import type { AgentSession, AgentSessionsResponse } from '../../types';
import { MobileSessionScreen } from './MobileSessionScreen';

type InspectorProps = Record<string, unknown> & {
  composer?: ReactNode;
  onLoadStateChange?: (state: SessionInspectorLoadState) => void;
};

const inspector = vi.hoisted(() => ({ props: null as null | Record<string, unknown> }));

vi.mock('@flanksource/clicky-ui/ai', async importOriginal => ({
  ...await importOriginal<typeof import('@flanksource/clicky-ui/ai')>(),
  SessionInspector: (props: InspectorProps) => {
    inspector.props = props;
    return <div data-testid="inspector">{props.composer}</div>;
  },
}));

function reportLoadState(state: SessionInspectorLoadState) {
  act(() => (inspector.props as InspectorProps).onLoadStateChange!(state));
}

function session(overrides: Partial<AgentSession> = {}): AgentSession {
  return {
    id: 'sess-1',
    title: 'Refactor parser',
    source: 'claude',
    project: 'gavel',
    lifecycleStatus: 'succeeded',
    activityState: 'idle',
    processActive: false,
    lastActivityAt: '2026-10-06T12:00:00Z',
    tokens: { input: 0, output: 0, cacheRead: 0, total: 0 },
    costUsd: 0,
    ...overrides,
  };
}

function query(sessions: AgentSession[]): { data: AgentSessionsResponse; error: null } {
  return { data: { sessions, errors: [] } as AgentSessionsResponse, error: null };
}

function renderScreen(props: Partial<Parameters<typeof MobileSessionScreen>[0]> & { sessions?: AgentSession[] } = {}) {
  const onBack = vi.fn();
  const { sessions = [session()], ...rest } = props;
  const queryClient = new QueryClient({ defaultOptions: { queries: { retry: false }, mutations: { retry: false } } });
  render(
    <QueryClientProvider client={queryClient}>
      <MobileSessionScreen query={query(sessions)} sessionId="sess-1" onBack={onBack} {...rest} />
    </QueryClientProvider>,
  );
  return { onBack };
}

const MESSAGE_URL = '/api/captain/sessions/sess-1/message';
const COMPOSER_PLACEHOLDER = 'Continue this session…';
const LOADING_REASON = 'Loading session…';
const UNREADABLE_REASON = 'This session cannot be read';

// The composer is the inspector's `composer` element; the reason is the prop it
// was given, which clicky-ui's SessionChatComposer turns into a disabled input.
function composerDisabledReason(): string | undefined {
  const composer = inspector.props?.composer as ReactElement<{ disabledReason?: string }>;
  return composer.props.disabledReason;
}

const SESSION_URL = '/api/captain/sessions/sess-1';

type FetchSession = (url: string, init?: RequestInit) => Promise<Response>;
let fetchMock: ReturnType<typeof vi.fn<FetchSession>>;

function jsonResponse(body: unknown, status: number) {
  return new Response(JSON.stringify(body), { status, headers: { 'Content-Type': 'application/json' } });
}

const APPROVALS_URL = '/api/sessions/sess-1/approvals';

// GET /chat is a 404 (no attached chat) and the session has no pending
// approvals unless a test routes them; anything else unrouted throws. Each call
// builds a fresh Response (a body reads once).
function routeFetch(
  routes: Partial<Record<'/chat' | '/message' | '/permission-mode', (init?: RequestInit) => Response>> = {},
  approvals: (url: string, init?: RequestInit) => Response = () => jsonResponse({ approvals: [] }, 200),
) {
  fetchMock.mockImplementation(async (url: string, init?: RequestInit) => {
    if (url.startsWith(APPROVALS_URL)) return approvals(url, init);
    const route = routes[url.replace(SESSION_URL, '') as '/chat'] ?? (url === `${SESSION_URL}/chat` ? () => jsonResponse({ error: 'no live chat' }, 404) : undefined);
    if (!route) throw new Error(`unexpected fetch ${url}`);
    return route(init);
  });
}

beforeEach(() => {
  inspector.props = null;
  fetchMock = vi.fn<FetchSession>();
  routeFetch();
  vi.stubGlobal('fetch', fetchMock);
});

afterEach(() => {
  vi.unstubAllGlobals();
});

describe('MobileSessionScreen', () => {
  it('shows the title behind a back button and inspects the Captain session compactly', () => {
    const { onBack } = renderScreen();

    expect(screen.getByText('Refactor parser')).toBeTruthy();
    fireEvent.click(screen.getByRole('button', { name: 'Back to sessions' }));
    expect(onBack).toHaveBeenCalledOnce();
    expect(inspector.props).toMatchObject({ layout: 'compact', follow: false });
    expect(inspector.props?.session).toMatchObject({
      currentSessionId: 'sess-1',
      sessions: [{ id: 'sess-1', src: '/api/captain/sessions/sess-1' }],
    });
  });

  it("offers the session's sub-sessions through the inspector's menu", () => {
    const sub = session({ id: 'sub-1', parentId: 'sess-1', title: 'Helper' });
    renderScreen({ sessions: [session(), sub] });

    expect(inspector.props?.session).toMatchObject({
      currentSessionId: 'sess-1',
      sessions: [{ id: 'sess-1' }, { id: 'sub-1', parentId: 'sess-1', src: '/api/captain/sessions/sub-1' }],
    });
  });

  it('follows a live session', () => {
    renderScreen({ sessions: [session({ processActive: true, activityState: 'thinking' })] });

    expect(inspector.props).toMatchObject({ follow: true });
  });

  it('always hands the composer to the inspector slot, disabled with the reason until the session has loaded', () => {
    renderScreen();

    expect(composerDisabledReason()).toBe(LOADING_REASON);
    // A disabled composer shows its reason in place of the placeholder.
    expect(screen.getByTestId('inspector').contains(screen.getByPlaceholderText(LOADING_REASON))).toBe(true);

    reportLoadState({ status: 'loading' });
    expect(composerDisabledReason()).toBe(LOADING_REASON);

    reportLoadState({ status: 'ready' });
    expect(composerDisabledReason()).toBeUndefined();
    expect(screen.getByTestId('inspector').contains(screen.getByPlaceholderText(COMPOSER_PLACEHOLDER))).toBe(true);
  });

  it('adds no wrapper chrome of its own around the composer: the inspector slot pins and pads it', () => {
    renderScreen();

    expect(inspector.props?.composer).toMatchObject({ type: SessionChatComposer });
    expect(screen.queryByRole('status')).toBeNull();
  });

  describe('pending approvals', () => {
    const APPROVAL = 'approval-1';
    const pending = { approvalId: APPROVAL, sessionId: 'sess-1', toolUseId: 'toolu_1', tool: 'Bash', input: { command: 'git stash drop stash@{0}' }, kind: 'tool' };
    type Props = {
      transcriptProps?: { pendingTools?: unknown[]; onPendingToolDecision?: (decision: { event: { approvalId?: string }; allow: boolean; message?: string }) => Promise<void> };
      onResolveApproval?: (id: string, action: 'approve' | 'deny', message?: string) => Promise<void>;
    };
    const answers = () => fetchMock.mock.calls
      .filter(([url, init]) => url === `${APPROVALS_URL}/${APPROVAL}` && init?.method === 'POST')
      .map(([, init]) => JSON.parse(String(init?.body)));

    beforeEach(() => routeFetch({}, (url) => url === APPROVALS_URL
      ? jsonResponse({ approvals: [pending] }, 200)
      : jsonResponse({ resolved: true, approvalId: APPROVAL, state: 'approved' }, 200)));

    it("matches each pending request to its transcript row by the tool call", async () => {
      renderScreen();

      await waitFor(() => expect((inspector.props as Props).transcriptProps?.pendingTools).toEqual([
        { tool: 'Bash', input: pending.input, toolCallId: 'toolu_1', approvalId: APPROVAL, sessionId: 'sess-1', kind: 'tool' },
      ]));
    });

    it('answers from the Approvals tab and from the transcript row through the session approval endpoint', async () => {
      renderScreen();
      await waitFor(() => expect((inspector.props as Props).transcriptProps?.pendingTools).toHaveLength(1));

      await act(() => (inspector.props as Props).onResolveApproval!(APPROVAL, 'approve'));
      await act(() => (inspector.props as Props).transcriptProps!.onPendingToolDecision!({ event: { approvalId: APPROVAL }, allow: false, message: 'keep the stash' }));

      expect(answers()).toEqual([{ action: 'approve' }, { action: 'deny', message: 'keep the stash' }]);
    });
  });

  it.each(['sess-1', 'provider-id', 'transcript-id'])('posts from the %s link to the canonical session and follows the run', async (sessionId) => {
    routeFetch({
      '/message': () => jsonResponse({
        runId: 'run-1',
        messageId: 'm-1',
        status: 'running',
        capabilities: { interrupt: true, steer: false, followUp: true, resume: true },
      }, 202),
    });
    const next = fetchMock.getMockImplementation()!;
    fetchMock.mockImplementation((url: string, init?: RequestInit) => url === `/api/captain/sessions/${sessionId}?view=resume` && sessionId !== 'sess-1'
      ? Promise.resolve(jsonResponse({ id: 'sess-1' }, 200))
      : next(url, init));
    renderScreen({ sessionId });
    await waitFor(() => expect(inspector.props?.session).toMatchObject({ currentSessionId: 'sess-1' }));
    reportLoadState({ status: 'ready' });

    const input = screen.getByPlaceholderText(COMPOSER_PLACEHOLDER);
    fireEvent.change(input, { target: { value: 'run the tests' } });
    fireEvent.keyDown(input, { key: 'Enter' });

    await waitFor(() => expect(inspector.props).toMatchObject({ follow: true }));
    const [, init] = fetchMock.mock.calls.find(([url]) => url === MESSAGE_URL) as [string, RequestInit];
    expect(JSON.parse(init.body as string)).toMatchObject({ text: 'run the tests' });
  });

  it('shows the live chat queue and a permission-mode picker that posts the chosen {mode}', async () => {
    const capabilities = { interrupt: true, steer: true, followUp: true, resume: false, setPermissionMode: true };
    routeFetch({
      '/chat': () => jsonResponse({
        runId: 'run-9',
        capabilities,
        state: { runId: 'run-9', status: 'running', turn: 1, capabilities, queued: [{ messageId: 'q-1', text: 'then run the linter' }] },
        permissionMode: 'default',
        permissionModes: ['default', 'plan'],
      }, 200),
      '/permission-mode': () => jsonResponse({ runId: 'run-9', permissionMode: 'plan' }, 202),
    });
    renderScreen({ sessions: [session({ processActive: true })] });
    reportLoadState({ status: 'ready' });

    expect(await screen.findByText('Queued: then run the linter')).toBeTruthy();
    fireEvent.click(screen.getByRole('button', { name: /^Permission mode: / }));
    fireEvent.click(await screen.findByRole('menuitem', { name: /^Plan/ }));

    await waitFor(() => expect(fetchMock.mock.calls.some(([url]) => url === `${SESSION_URL}/permission-mode`)).toBe(true));
    const [, init] = fetchMock.mock.calls.find(([url]) => url === `${SESSION_URL}/permission-mode`) as [string, RequestInit];
    expect(JSON.parse(init.body as string)).toEqual({ mode: 'plan' });
  });

  it('shows no permission picker when no chat is attached to the session', async () => {
    renderScreen({ sessions: [session({ processActive: true })] });
    reportLoadState({ status: 'ready' });
    await waitFor(() => expect(fetchMock.mock.calls.some(([url]) => url === `${SESSION_URL}/chat`)).toBe(true));

    expect(screen.queryByRole('button', { name: /^Permission mode: / })).toBeNull();
    expect(screen.queryByText(/^Queued:/)).toBeNull();
  });

  it('shows the server rejection in the composer', async () => {
    routeFetch({ '/message': () => new Response('session id is ambiguous', { status: 409 }) });
    renderScreen();
    reportLoadState({ status: 'ready' });

    const input = screen.getByPlaceholderText(COMPOSER_PLACEHOLDER);
    fireEvent.change(input, { target: { value: 'hello' } });
    fireEvent.keyDown(input, { key: 'Enter' });

    expect(await screen.findByText('Send session message: session id is ambiguous')).toBeTruthy();
  });

  it('asks how to recreate a removed worktree above the composer and resends on the chosen recovery', async () => {
    const refusal = 'session worktree /repo/wt was removed and cannot be recreated: branch shell/1 no longer exists in /repo';
    const sent: unknown[] = [];
    routeFetch({
      '/message': init => {
        sent.push(JSON.parse(init?.body as string));
        return sent.length === 1
          ? jsonResponse({ error: refusal, worktree: { path: '/repo/wt', branch: 'shell/1', head: 'abc1234def', recoveries: ['new', 'head'] } }, 409)
          : jsonResponse({ runId: 'run-1', messageId: 'm-1', status: 'running', capabilities: { interrupt: true, steer: false, followUp: true, resume: true } }, 202);
      },
    });
    renderScreen();
    reportLoadState({ status: 'ready' });

    const input = screen.getByPlaceholderText(COMPOSER_PLACEHOLDER);
    fireEvent.change(input, { target: { value: 'hello' } });
    fireEvent.keyDown(input, { key: 'Enter' });
    fireEvent.click(await screen.findByRole('button', { name: 'New worktree from HEAD' }));

    await waitFor(() => expect(inspector.props).toMatchObject({ follow: true }));
    expect(sent).toMatchObject([{ text: 'hello' }, { text: 'hello', worktree: 'new' }]);
    expect(screen.queryByRole('button', { name: 'New worktree from HEAD' })).toBeNull();
  });

  it('keeps the inspector and the composer mounted, disabled with the reason, when the session cannot be read', () => {
    renderScreen();

    reportLoadState({ status: 'error', error: new Error('Failed to load session (HTTP 404): session sess-1 has no transcript') });

    expect(screen.getByTestId('inspector').contains(screen.getByPlaceholderText(UNREADABLE_REASON))).toBe(true);
    expect(composerDisabledReason()).toBe(UNREADABLE_REASON);
    expect(fetchMock.mock.calls.some(([url]) => url === MESSAGE_URL)).toBe(false);
  });

  it('disables the composer again, keeping it mounted, when the follow stream later reports an error', () => {
    renderScreen();
    reportLoadState({ status: 'ready' });
    expect(composerDisabledReason()).toBeUndefined();

    reportLoadState({ status: 'error', error: new Error('stream failed') });

    expect(screen.getByPlaceholderText(UNREADABLE_REASON)).toBeTruthy();
    expect(composerDisabledReason()).toBe(UNREADABLE_REASON);
  });

  it('loads a session outside the recent list by id, with a way back', () => {
    const { onBack } = renderScreen({ sessions: [], sessionId: 'older' });

    expect(screen.getByTestId('inspector')).toBeTruthy();
    expect(inspector.props?.src).toContain('older');
    fireEvent.click(screen.getByRole('button', { name: 'Back to sessions' }));
    expect(onBack).toHaveBeenCalledOnce();
  });

  it('shows the load error instead of an empty screen', () => {
    renderScreen({ query: { data: undefined, error: new Error('Load agent sessions: HTTP 500') } });

    expect(screen.getByRole('alert').textContent).toContain('Load agent sessions: HTTP 500');
  });
});
