import type React from 'react';
import { act, cleanup, fireEvent, render, screen, waitFor, within } from '@testing-library/react';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import type { RunContext } from './providers';
import type { TodoItem } from '../../types';
import { LIFECYCLE_MOCK_DRAFT } from './lifecycleMock';
import { StatefulTodoDetail } from './todoDetailTestHarness';
import { useSessionStats } from './TodoSessionTimer';
import { queryTestWrapper } from './queryTestWrapper';
import { setAuthMode } from '../../query';

// This test targets only the review/ask guard on Resume/Run/Plan — not full
// TodoDetail coverage — so every tab-gated or unconditionally-rendered sibling
// is stubbed to keep the surface narrow.
vi.mock('./TodoTimeline', () => ({ TodoTimeline: () => null }));
vi.mock('./CreateTodoDialog', () => ({ useOpenCreateTodo: () => vi.fn() }));
vi.mock('./TodoRunBranch', () => ({ TodoRunBranch: () => null }));
vi.mock('./TodoSession', () => ({
  TodoSession: ({ sessionId }: { sessionId?: string }) => <div data-testid="session-viewer">{sessionId}</div>,
}));
vi.mock('./TodoPlan', () => ({ TodoPlan: () => null }));
vi.mock('./TodoVerification', () => ({
  TodoVerification: ({ onInvalidStep }: { onInvalidStep: (invalid: boolean) => void }) => (
    <button type="button" onClick={() => onInvalidStep(true)}>Enter invalid YAML</button>
  ),
}));
vi.mock('./TodoCompose', () => ({
  TodoTitleEditor: () => null,
  TodoBodyEditor: () => null,
  // Posts a fixed comment so the detail's comment delivery can be asserted.
  TodoCommentBox: ({ sendsToSession, onComment }: { sendsToSession?: boolean; onComment: (body: string, reopen: boolean) => Promise<boolean> }) => (
    // oxlint-disable-next-line clicky-ui/prefer-clicky-components -- test mock for the comment box.
    <button type="button" data-sends-to-session={String(!!sendsToSession)} onClick={() => void onComment('Use the staging database instead', false)}>Post comment</button>
  ),
}));
vi.mock('./planActions', async importOriginal => ({ ...(await importOriginal<object>()), TodoReviewBanner: () => null }));

// Only the polling hook is stubbed; the formatters stay real so the running
// strip renders the same elapsed/cost/context strings the session header does.
vi.mock('./TodoSessionTimer', async (importOriginal) => ({
  ...(await importOriginal<object>()),
  useSessionStats: vi.fn(() => ({ stats: null, elapsedMs: 0, error: '' })),
}));

const { toast } = vi.hoisted(() => ({ toast: vi.fn() }));

vi.mock('@flanksource/clicky-ui/components', () => ({
  useToast: () => ({ toast }),
  Button: ({
    children,
    variant: _variant,
    size: _size,
    loading: _loading,
    ...props
  }: React.ButtonHTMLAttributes<HTMLButtonElement> & { variant?: string; size?: string; loading?: boolean }) => (
    // oxlint-disable-next-line clicky-ui/prefer-clicky-components -- test mock for the Clicky Button itself.
    <button type="button" {...props}>
      {children}
    </button>
  ),
  ListMenuItem: ({ children, ...props }: { children?: React.ReactNode }) => <div {...props}>{children}</div>,
  DropdownMenu: ({
    trigger,
    children,
  }: {
    trigger: React.ReactNode;
    children: (close: () => void) => React.ReactNode;
  }) => (
    <div>
      {trigger}
      {children(() => {})}
    </div>
  ),
  // The primary renders as a button and every menu item as a sibling button, so
  // a test can assert on both halves of the split without opening a real menu.
  SplitButton: ({
    label,
    items = [],
    onClick,
    disabled,
    title,
  }: {
    label: React.ReactNode;
    items?: Array<{ label: React.ReactNode; onSelect?: () => void }>;
    onClick?: () => void;
    disabled?: boolean;
    title?: string;
  }) => (
    <div>
      {/* oxlint-disable-next-line clicky-ui/prefer-clicky-components -- test mock for the Clicky SplitButton itself. */}
      <button type="button" onClick={onClick} disabled={disabled} title={title}>
        {label}
      </button>
      {items.map((item, index) => (
        // oxlint-disable-next-line clicky-ui/prefer-clicky-components -- test mock for the Clicky SplitButton itself.
        <button
          // react-doctor-disable-next-line react-doctor/no-array-index-as-key -- test mock renders a static items prop with no ids
          key={index}
          type="button"
          onClick={item.onSelect}
        >
          {item.label}
        </button>
      ))}
    </div>
  ),
  Combobox: () => null,
  Field: ({ children }: { children?: React.ReactNode }) => <div>{children}</div>,
  Modal: ({ children, open }: { children?: React.ReactNode; open?: boolean }) => (open === false ? null : <div>{children}</div>),
  SegmentedControl: <T extends string>({
    options,
    onChange,
  }: {
    options: Array<{ id: T; label: string; disabled?: boolean }>;
    onChange: (value: T) => void;
  }) => (
    <div>
      {options.map(option => (
        // oxlint-disable-next-line clicky-ui/prefer-clicky-components -- test mock for the Clicky SegmentedControl itself.
        <button key={option.id} type="button" disabled={option.disabled} onClick={() => onChange(option.id)}>
          {option.label}
        </button>
      ))}
    </div>
  ),
}));

// Markdown is stubbed to keep the heavy renderer out of these tests; `Icon` and
// the rest stay real, because the phase controls render library glyphs.
vi.mock('@flanksource/clicky-ui/data', async (importOriginal) => ({
  ...(await importOriginal<object>()),
  Markdown: ({ text }: { text: string }) => <div>{text}</div>,
}));

vi.mock('@flanksource/clicky-ui/chat', () => ({
  providerIcon: () => (props: React.SVGProps<SVGSVGElement>) => <svg {...props} />,
  ModelSelector: () => null,
  ProviderSelector: () => null,
}));

// Partial mock: only the heavy editor surfaces are stubbed. The phase machine
// reads its glyphs and tones from this module's real Agent Action Icons set, so
// replacing the module wholesale would leave the header with no phases at all.
vi.mock('@flanksource/clicky-ui/ai', async (importOriginal) => ({
  ...(await importOriginal<object>()),
  effortOptionsForModel: (_model: unknown, fallback: string[]) => fallback,
  PromptRunEditor: () => null,
  RuntimeBar: ({ ariaLabel }: { ariaLabel?: string }) => <button type="button" aria-label={ariaLabel}>Runtime</button>,
  promptRuntimeValueToPayload: (value: unknown) => value,
  reconcileModelCapabilities: (value: unknown) => value,
}));

vi.mock('@flanksource/clicky-ui/icons', async (importOriginal) => ({
  ...(await importOriginal<object>()),
}));

const RUN_CONTEXT: RunContext = {
  defaultMode: 'cmux',
  defaultProvider: 'anthropic',
  efforts: ['low', 'medium', 'high', 'xhigh'],
  tools: [],
  lifecycle: { steps: [
    { name: 'plan', label: 'Plan', prompt: 'plan', readOnly: false },
    { name: 'run', label: 'Run', prompt: 'run', readOnly: false },
    { name: 'verify', label: 'Verify', prompt: 'verify', readOnly: false },
  ] },
  runtimes: [
    { family: 'claude', provider: 'anthropic', catalogPrefix: 'anthropic', modes: [{ mode: 'cmux', schema: { type: 'object' } }] },
  ],
  models: [
    { id: 'claude-sonnet-5', provider: 'anthropic', label: 'Sonnet 5', reasoning: true, configured: true, runtime: { model: 'claude-sonnet-5' } },
  ],
  modes: [
    {
      id: 'cmux',
      label: 'Claude cmux',
      provider: 'anthropic',
      agent: 'claude',
      defaultModel: 'claude-sonnet-5',
      driver: 'cmux',
      mechanisms: [{ value: 'cmux', label: 'cmux (TUI)', driver: 'cmux' }],
      models: [{ id: 'claude-sonnet-5', provider: 'anthropic', label: 'Claude Sonnet 5', reasoning: true, configured: true }],
      configured: true,
    },
  ],
};

const RESOLVE_MESSAGE = 'Resolve the pending plan review or question first';

const baseTodo: TodoItem = {
  ref: 'todo-1',
  title: 'Ship the feature',
  status: 'pending',
  priority: 'medium',
  sessionId: 'session-1',
  lifecycle: LIFECYCLE_MOCK_DRAFT,
};

async function renderDetail(todo: TodoItem, { mobile = false } = {}) {
  if (mobile) {
    const matchMedia = window.matchMedia;
    vi.spyOn(window, 'matchMedia').mockImplementation(query => ({
      ...matchMedia(query),
      matches: query === '(max-width: 767px)',
    }));
  }
  render(
    <StatefulTodoDetail
      todo={todo}
      loading={false}
      dir="/repo"
      onChanged={() => {}}
      onDeleted={() => {}}
    />,
    { wrapper: queryTestWrapper() },
  );
  // Flush the run-context fetch each TodoRunActionButton kicks off on mount so
  // its state settles before assertions run (and before the next test's stubs
  // replace the global fetch).
  await act(async () => {});
}

beforeEach(() => {
  vi.stubGlobal('fetch', vi.fn(async () => ({ ok: true, json: async () => RUN_CONTEXT }) as Response));
  const store: Record<string, string> = {};
  vi.stubGlobal('localStorage', {
    getItem: vi.fn((key: string) => store[key] ?? null),
    setItem: vi.fn((key: string, value: string) => {
      store[key] = String(value);
    }),
    removeItem: vi.fn((key: string) => {
      delete store[key];
    }),
    clear: vi.fn(() => {
      for (const key of Object.keys(store)) delete store[key];
    }),
  });
  vi.mocked(useSessionStats).mockReturnValue({ stats: null } as ReturnType<typeof useSessionStats>);
});

afterEach(() => {
  vi.unstubAllGlobals();
  vi.restoreAllMocks();
});

describe('TodoDetail Resume/Run/Plan guard', () => {
  it('shows the linked PR as a header badge only, leaving status and actions to the overview', async () => {
    const pr = { number: 27, url: 'https://github.com/acme/service/pull/27' };
    await renderDetail({ ...baseTodo, pr });
    fireEvent.click(screen.getByText('Session').closest('button')!);
    const heading = screen.getByRole('heading', { name: baseTodo.title });
    expect(within(heading.parentElement!).getByRole('link', { name: 'PR #27' }).getAttribute('href')).toBe(pr.url);
    expect(screen.queryByRole('button', { name: 'PR status and actions' })).toBeNull();
    expect(vi.mocked(fetch).mock.calls.some(([input]) => String(input).startsWith('/api/prs/linked'))).toBe(false);
  });
  it('adopts the admitted Captain session id as soon as a run starts', async () => {
    const admissionSession = '11111111-1111-4111-8111-111111111111';
    const runReason = 'Work landed but the definition of done has not been checked.';
    const onChanged = vi.fn();
    vi.stubGlobal('fetch', vi.fn(async (input: RequestInfo | URL, init?: RequestInit) => {
      const url = String(input);
      if (url.startsWith('/api/todos/run?') && init?.method === 'POST') {
        // /api/todos/run streams launch progress over SSE (see
        // todoLaunch.ts's todoMutationStream): a plain JSON Response is
        // rejected as "expected a launch progress stream" before the
        // `admitted` payload below is ever read.
        const admitted = {
          status: 'started',
          ref: baseTodo.ref,
          dir: '/repo',
          agent: 'claude',
          mode: 'cmux',
          promptRunId: 'run-1',
          sessionId: admissionSession,
          timeout: '30m0s',
          message: 'Todo run started',
        };
        return new Response(
          `event: resolved\ndata: ${JSON.stringify({ spec: {}, specYaml: '{}\n', step: 'run' })}\n\nevent: admitted\ndata: ${JSON.stringify(admitted)}\n\n`,
          { headers: { 'Content-Type': 'text/event-stream' } },
        );
      }
      return { ok: true, json: async () => RUN_CONTEXT } as Response;
    }));

    // The server names `run` as `next` (a lifecycle a client machine would
    // never derive without a plan) — the primary control has to take that at
    // face value rather than recomputing it from status/hasPlan itself.
    render(
      <StatefulTodoDetail
        todo={{
          ...baseTodo,
          sessionId: undefined,
          lifecycle: {
            steps: [{ name: 'run', label: 'Run', applicable: true, suggested: true, done: false, lastRun: null }],
            next: 'run',
            reason: runReason,
          },
        }}
        loading={false}
        dir="/repo"
        onChanged={onChanged}
        onDeleted={() => {}}
      />,
      { wrapper: queryTestWrapper() },
    );
    await act(async () => {});
    await waitFor(() => expect((screen.getByTitle(runReason) as HTMLButtonElement).disabled).toBe(false));
    fireEvent.click(screen.getByTitle(runReason));

    await waitFor(() => expect(onChanged).toHaveBeenCalledWith(expect.objectContaining({
      status: 'in_progress',
      sessionId: admissionSession,
    })));
    // The launch is confirmed by toast, not by a line under the header.
    expect(toast).toHaveBeenCalledWith(expect.objectContaining({ message: 'Todo run started', tone: 'success' }));
    expect(screen.queryByText('Todo run started')).toBeNull();
  });

  // The header's one primary control renders whatever step the server names
  // as `next`, with its own label and `reason` as the tooltip — nothing here
  // is recomputed from status/hasPlan/verification the way the deleted
  // client-side phase machine used to.
  it('follows lifecycle.next for the primary action and its label/reason', async () => {
    await renderDetail({
      ...baseTodo,
      lifecycle: {
        steps: [
          { name: 'plan', label: 'Plan', applicable: true, suggested: false, done: true, lastRun: null },
          { name: 'verify', label: 'Verify', applicable: true, suggested: true, done: false, lastRun: null },
        ],
        next: 'verify',
        reason: 'Work landed but the definition of done has not been checked.',
      },
    });

    expect(screen.getByTitle('Work landed but the definition of done has not been checked.').textContent).toContain('Verify');
    await waitFor(() => expect((screen.getByTitle('Work landed but the definition of done has not been checked.') as HTMLButtonElement).disabled).toBe(false));
  });

  // next: null outside review/ask (e.g. a verified todo with nothing left to
  // run) renders as an inert, honestly-disabled primary rather than falling
  // back to a guessed phase.
  it('renders an inert primary when the server names no next step', async () => {
    await renderDetail({
      ...baseTodo,
      status: 'verified',
      lifecycle: {
        steps: [
          { name: 'plan', label: 'Plan', applicable: true, suggested: false, done: true, lastRun: null },
          { name: 'run', label: 'Run', applicable: true, suggested: false, done: true, lastRun: null },
          { name: 'verify', label: 'Verify', applicable: true, suggested: false, done: true, lastRun: null },
        ],
        next: null,
        reason: 'Done. Nothing left to run.',
      },
    });

    const doneButton = screen.getByTitle('Done. Nothing left to run.');
    expect((doneButton as HTMLButtonElement).disabled).toBe(true);
  });

  it('renders a deep-link database error with a menubar back action', () => {
    render(
      <StatefulTodoDetail
        todo={null}
        loading={false}
        loadError="todo reference abc123 is ambiguous"
        dir=""
        onChanged={() => {}}
        onDeleted={() => {}}
        onBack={() => {}}
      />,
      { wrapper: queryTestWrapper() },
    );

    expect(screen.getByRole('alert').textContent).toContain('todo reference abc123 is ambiguous');
    expect(screen.getByRole('button', { name: 'Back to todos' })).toBeTruthy();
  });

  // The split layout mounts the detail pane before a todo is selected, with no
  // dir; an unscoped taxonomy request falls back to the server's own workdir,
  // which is not a registered project, and 404s.
  it('loads the label taxonomy only once a todo is loaded', async () => {
    const props = { loading: true, onChanged: () => {}, onDeleted: () => {} };
    const { rerender } = render(<StatefulTodoDetail todo={null} dir="" {...props} />, { wrapper: queryTestWrapper() });
    await act(async () => {});
    const labelRequests = () => vi.mocked(fetch).mock.calls.map(([url]) => String(url)).filter(url => url.startsWith('/api/todos/labels'));
    expect(labelRequests()).toEqual([]);

    rerender(<StatefulTodoDetail todo={baseTodo} dir="/repo" {...props} loading={false} />);
    await waitFor(() => expect(labelRequests()).toEqual(['/api/todos/labels/batch']));
    const request = vi.mocked(fetch).mock.calls.find(([url]) => url === '/api/todos/labels/batch');
    expect(JSON.parse(String(request?.[1]?.body))).toEqual({ dirs: ['/repo'] });
  });

  it('opens the exact historical Session tab resolved from a session UUID', async () => {
    const historicalSession = '019f5b29-7890-7c11-8e7a-838e5d373e39';
    await renderDetail({
      ...baseTodo,
      sessionId: '019f5b2e-75b7-7de2-911b-de8b70266479',
      lookupSessionId: historicalSession,
    });

    expect(screen.getByTestId('session-viewer').textContent).toBe(historicalSession);
  });

  it('disables mobile run actions while step YAML is invalid', async () => {
    await renderDetail({ ...baseTodo, status: 'pending' }, { mobile: true });
    fireEvent.click(screen.getByText('Definition of done'));
    fireEvent.click(await screen.findByText('Enter invalid YAML'));
    for (const label of ['Resume session', 'Run todo', 'Plan todo', 'Advanced run']) {
      expect(screen.getByText(label).closest('button')).toHaveProperty('disabled', true);
    }
  });

  it('keeps Resume, Run, and Plan enabled in the mobile menu for a pending todo', async () => {
    await renderDetail({ ...baseTodo, status: 'pending' }, { mobile: true });

    for (const label of ['Resume session', 'Run todo', 'Plan todo']) {
      const item = screen.getByText(label).closest('button');
      expect(item).not.toBeNull();
      expect((item as HTMLButtonElement).disabled).toBe(false);
    }
    expect(screen.queryByText(RESOLVE_MESSAGE)).toBeNull();
  });

  it('disables Resume, Run, and Plan in the mobile menu while a todo awaits plan review', async () => {
    await renderDetail({ ...baseTodo, status: 'review' }, { mobile: true });

    for (const label of ['Resume session', 'Run todo', 'Plan todo']) {
      const item = screen.getByText(label).closest('button');
      expect((item as HTMLButtonElement).disabled).toBe(true);
    }
    expect(screen.getAllByText(RESOLVE_MESSAGE).length).toBeGreaterThan(0);
  });

  it('disables Resume, Run, and Plan in the mobile menu while a todo awaits an answer', async () => {
    await renderDetail({ ...baseTodo, status: 'ask' }, { mobile: true });

    for (const label of ['Resume session', 'Run todo', 'Plan todo']) {
      const item = screen.getByText(label).closest('button');
      expect((item as HTMLButtonElement).disabled).toBe(true);
    }
    expect(screen.getAllByText(RESOLVE_MESSAGE).length).toBeGreaterThan(0);
  });

  // While a session is live the header offers Stop and nothing else — not the
  // review/ask copy, and not a phase to start on top of the running one.
  it('offers Stop, not a phase, while a session is live', async () => {
    vi.mocked(useSessionStats).mockReturnValue({ stats: { inProgress: true, found: true } } as ReturnType<typeof useSessionStats>);

    await renderDetail({ ...baseTodo, status: 'in_progress' });

    expect(screen.getAllByText('Stop').length).toBeGreaterThan(0);
    expect(screen.queryByText(RESOLVE_MESSAGE)).toBeNull();
  });

  // The attempt list decides whether Stop is real. With nothing interruptible
  // the control is disabled and says so, rather than claiming — as the header
  // used to — that session interrupt is unimplemented. It is implemented.
  it('disables Stop when no attempt reports it can be interrupted', async () => {
    vi.mocked(useSessionStats).mockReturnValue({ stats: { inProgress: true, found: true } } as ReturnType<typeof useSessionStats>);

    await renderDetail({ ...baseTodo, status: 'in_progress' });

    const stop = screen.getAllByText('Stop')[0].closest('button');
    expect((stop as HTMLButtonElement).disabled).toBe(true);
    expect(stop?.getAttribute('title')).toBe('This run cannot be interrupted');
    expect(screen.queryByText('Session interrupt is not supported yet')).toBeNull();
  });
});

describe('TodoDetail comments', () => {
  const COMMENT = 'Use the staging database instead';
  const MESSAGE_URL = `/api/v1/sessions/${baseTodo.sessionId}/message`;
  const json = (body: unknown) => new Response(JSON.stringify(body), { status: 200, headers: { 'Content-Type': 'application/json' } });

  function stubCommentFetch(todo: TodoItem) {
    const fetchMock = vi.fn(async (input: RequestInfo | URL, init?: RequestInit) => {
      const url = String(input);
      if (url.startsWith('/api/todos/item?') && init?.method === 'PATCH') return json(todo);
      if (url === MESSAGE_URL && init?.method === 'POST') {
        return json({ channel: 'claude-socket', messageId: 'msg-1', status: 'sent', capabilities: { interrupt: true, steer: true, followUp: true, resume: false } });
      }
      return json(RUN_CONTEXT);
    });
    vi.stubGlobal('fetch', fetchMock);
    return fetchMock;
  }

  const isPatch = ([input, init]: Parameters<typeof fetch>) => String(input).startsWith('/api/todos/item?') && init?.method === 'PATCH';

  it('records the comment, then sends it to the running session', async () => {
    // An in-progress todo with no session summary reads as running.
    const todo = { ...baseTodo, status: 'in_progress' as const };
    const fetchMock = stubCommentFetch(todo);
    await renderDetail(todo);
    const box = screen.getByRole('button', { name: 'Post comment' });
    expect(box.dataset.sendsToSession).toBe('true');

    fireEvent.click(box);

    await waitFor(() => expect(fetchMock.mock.calls.some(([input]) => String(input) === MESSAGE_URL)).toBe(true));
    const patchIndex = fetchMock.mock.calls.findIndex(isPatch);
    const messageIndex = fetchMock.mock.calls.findIndex(([input]) => String(input) === MESSAGE_URL);
    expect(JSON.parse(String(fetchMock.mock.calls[patchIndex][1]?.body))).toEqual({ ref: baseTodo.ref, comment: COMMENT });
    expect(JSON.parse(String(fetchMock.mock.calls[messageIndex][1]?.body))).toEqual({ text: COMMENT });
    expect(patchIndex).toBeLessThan(messageIndex);
  });

  it('only records the comment when no session is running', async () => {
    const todo: TodoItem = {
      ...baseTodo,
      sessionSummary: { found: true, inProgress: false, state: 'completed', durationMs: 1_000, costUsd: 0, updatedAt: '2026-11-27T10:00:00Z' },
    };
    const fetchMock = stubCommentFetch(todo);
    await renderDetail(todo);
    const box = screen.getByRole('button', { name: 'Post comment' });
    expect(box.dataset.sendsToSession).toBe('false');

    fireEvent.click(box);

    await waitFor(() => expect(fetchMock.mock.calls.some(isPatch)).toBe(true));
    await act(async () => {});
    expect(fetchMock.mock.calls.some(([input]) => String(input).includes('/api/v1/sessions/'))).toBe(false);
  });
});

describe('TodoDetail verification badge', () => {
  function stubAttempts(attempts: Record<string, unknown>[]) {
    vi.stubGlobal(
      'fetch',
      vi.fn(async (input: RequestInfo | URL) => {
        if (String(input).startsWith('/api/todos/session/detail')) {
          // A real Response: fetchTodoSessionDetail clones it before parsing.
          return new Response(JSON.stringify({ attempts, diagnostics: [], attemptsOnly: true }), {
            status: 200,
            headers: { 'Content-Type': 'application/json' },
          });
        }
        return { ok: true, json: async () => RUN_CONTEXT } as Response;
      }),
    );
  }

  function attempt(ordinal: number, passed: boolean) {
    return {
      promptRunId: `run-${ordinal}`,
      ordinal,
      step: 'verify',
      requested: {},
      resolved: {},
      status: 'succeeded',
      processActive: false,
      state: 'succeeded',
      phase: 'finished',
      queuedAt: `2026-07-30T09:0${ordinal}:00Z`,
      startedAt: `2026-07-30T09:0${ordinal}:00Z`,
      admissionSessionId: `admission-${ordinal}`,
      createdAt: `2026-07-30T09:0${ordinal}:00Z`,
      updatedAt: `2026-07-30T09:0${ordinal}:30Z`,
      verification: {
        kind: 'todo',
        ran: true,
        passed,
        state: passed ? 'passed' : 'failed',
        summary: { total: 1, passed: passed ? 1 : 0, failed: passed ? 0 : 1, warned: 0, skipped: 0, pending: 0, running: 0, timedout: 0 },
      },
    };
  }

  function verificationTab(): HTMLElement {
    const tab = screen.getByText('Definition of done').closest('button');
    if (!tab) throw new Error('Definition of done tab not rendered');
    return tab;
  }

  // The badge used to count acceptance criteria, so a todo whose last check
  // failed looked identical to one that had never run.
  it('counts attempts and tints red when the latest one failed', async () => {
    stubAttempts([attempt(1, true), attempt(2, false)]);

    await renderDetail({
      ...baseTodo,
      criteria: [
        { text: 'Criterion one', done: true },
        { text: 'Criterion two', done: false },
        { text: 'Criterion three', done: false },
      ],
    });

    await waitFor(() => expect(verificationTab().querySelector('span:last-of-type')?.textContent).toBe('2'));
    const tab = verificationTab();
    expect(tab.querySelector('[data-markdown-kind="badge"]')?.getAttribute('data-markdown-tone')).toBe('danger');
    expect(tab.getAttribute('title')).toBe('Latest verification failed — 1 of 2 attempts failed');
  });

  it('keeps the badge neutral once the latest attempt passes', async () => {
    stubAttempts([attempt(1, false), attempt(2, true)]);

    await renderDetail(baseTodo);

    await waitFor(() => expect(verificationTab().querySelector('span:last-of-type')?.textContent).toBe('2'));
    const tab = verificationTab();
    expect(tab.querySelector('[data-markdown-kind="badge"]')?.getAttribute('data-markdown-tone')).toBe('neutral');
    expect(tab.getAttribute('title')).toBe('Latest verification passed — 1 of 2 attempts failed');
  });

  it('polls the attempt list alone, with no session selector', async () => {
    stubAttempts([]);
    await renderDetail(baseTodo);

    const detailCalls = vi.mocked(fetch).mock.calls.map((call) => String(call[0])).filter((url) => url.startsWith('/api/todos/session/detail'));
    expect(detailCalls.length).toBeGreaterThan(0);
    expect(detailCalls.every((url) => new URLSearchParams(url.split('?')[1]).get('ref') === baseTodo.ref && !url.includes('sessionId='))).toBe(true);
    // A todo that has never been verified carries no badge at all.
    expect(verificationTab().querySelector('span:last-of-type')).toBeNull();
  });

  it('counts every attempt on the Session tab, runs and checks alike', async () => {
    stubAttempts([attempt(1, true), { ...attempt(2, false), step: 'run', verification: null }, attempt(3, true)]);

    await renderDetail(baseTodo);

    const sessionTab = () => screen.getByText('Session').closest('button')!;
    await waitFor(() => expect(sessionTab().querySelector('span:last-of-type')?.textContent).toBe('3'));
    expect(sessionTab().getAttribute('title')).toBe('3 attempts');
  });
});

describe('TodoDetail visibility', () => {
  afterEach(() => setAuthMode('none', vi.fn()));

  it('lets a hosted org member share a private todo with the organization', async () => {
    setAuthMode('clerk', vi.fn());
    await renderDetail({ ...baseTodo, visibility: 'private' });
    expect(screen.getByRole('button', { name: 'Update todo visibility' }).textContent).toMatch(/private/i);
    fireEvent.click(screen.getByRole('button', { name: /Public: everyone in the organization/ }));
    await waitFor(() => {
      const patched = vi.mocked(fetch).mock.calls.find(([input, init]) => String(input).startsWith('/api/todos/item') && init?.method === 'PATCH');
      expect(patched).toBeTruthy();
      expect(JSON.parse(String(patched![1]!.body))).toMatchObject({ ref: baseTodo.ref, visibility: 'public' });
    });
  });

  it('shows no visibility on a local dashboard', async () => {
    await renderDetail(baseTodo);
    expect(screen.queryByRole('button', { name: 'Update todo visibility' })).toBeNull();
  });
});

describe('TodoDetail hosted runs', () => {
  afterEach(() => setAuthMode('none', vi.fn()));

  it('offers a hosted org no model or advanced run options', async () => {
    await renderDetail(baseTodo);
    expect(screen.queryAllByRole('button', { name: /Advanced/ }).length).toBeGreaterThan(0);

    cleanup();
    setAuthMode('clerk', vi.fn());
    await renderDetail(baseTodo);
    expect(screen.queryAllByRole('button', { name: /Advanced/ })).toEqual([]);
    expect(screen.queryByRole('button', { name: 'Model' })).toBeNull();
  });
});
