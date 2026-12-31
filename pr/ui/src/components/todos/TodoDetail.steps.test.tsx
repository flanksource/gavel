import { Button } from '@flanksource/clicky-ui/components';
import { act, fireEvent, render, screen, waitFor } from '@testing-library/react';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import type { TodoItem, TodoSessionDetailResponse } from '../../types';
import type { RunContext } from './providers';
import { StatefulTodoDetail } from './todoDetailTestHarness';
import type { TodoDetailProps } from './TodoDetail';
import { queryTestWrapper } from './queryTestWrapper';
import type { TodoDetailView } from '../../routes';
import type { ComponentProps } from 'react';
import type { TodoVerification } from './TodoVerification';
import type { TodoRunAdvancedDialog } from './TodoRunAdvancedDialog';
import { readRunChoiceState } from './runChoiceStorage';
import { runUsage } from './runUsageFixture';

const execution = vi.hoisted(() => ({ save: vi.fn(), run: vi.fn(), verify: vi.fn(), reset: vi.fn(), step: 'verify', spec: undefined as Record<string, unknown> | undefined }));
const session = vi.hoisted(() => ({ stop: vi.fn(), detail: undefined as TodoSessionDetailResponse | undefined }));
const advanced = vi.hoisted(() => ({ props: undefined as ComponentProps<typeof TodoRunAdvancedDialog> | undefined }));
const spec = { mode: 'agent', model: 'example-model', effort: 'medium' as const };
const context: RunContext = {
  modes: [{ id: 'agent', label: 'Agent', provider: 'openai', agent: 'codex', defaultModel: spec.model, driver: 'agent', mechanisms: [], models: [{ id: spec.model, label: 'Example', provider: 'openai', reasoning: true }] }],
  defaultMode: 'agent', defaultProvider: 'openai', efforts: ['medium'], tools: [], models: [], runtimes: [],
  lifecycle: { steps: ['plan', 'run', 'verify', 'review-security'].map(name => ({ name, label: name, prompt: name, readOnly: false })) },
};

vi.mock('./run', async importOriginal => ({
  ...(await importOriginal<object>()),
  useTodoRunContext: () => ({ context, loading: false, error: '' }),
  useTodoRun: () => ({ run: execution.run, reset: execution.reset, runBusy: false, runError: '', runMessage: '' }),
}));
vi.mock('./todoMutations', async importOriginal => ({
  ...(await importOriginal<object>()),
  useUpdateTodoMutation: () => ({ isPending: false }),
  useDeleteTodoMutation: () => ({ isPending: false }),
  useTransferTodoMutation: () => ({ isPending: false }),
  useGithubPushTodoMutation: () => ({ isPending: false }),
  useTodoSessionStop: () => ({ isPending: false, mutateAsync: session.stop }),
  useTodoVerificationRun: () => ({ isPending: false, mutateAsync: execution.verify }),
}));
vi.mock('./TodoSessionTimer', async importOriginal => ({ ...(await importOriginal<object>()), useSessionStats: () => ({ stats: null }) }));
vi.mock('./TodoSessionDetail', async importOriginal => ({ ...(await importOriginal<object>()), useTodoSessionDetail: () => ({ detail: session.detail, error: '' }) }));
vi.mock('./tagQueries', () => ({ useTodoTagIndex: () => ({}), useTodoTagCounts: () => ({}) }));
vi.mock('./TodoTag', () => ({ TodoTagField: () => null, TodoTagRow: () => null }));
vi.mock('./TodoTimeline', () => ({ TodoTimeline: () => null }));
vi.mock('./CreateTodoDialog', () => ({ useOpenCreateTodo: () => vi.fn() }));
vi.mock('./TodoRunBranch', () => ({ TodoRunBranch: () => null }));
vi.mock('./TodoSession', () => ({
  TodoSession: ({ sessionTab, openRunId, onSessionTabChange, onOpenRunChange }: {
    sessionTab?: string;
    openRunId?: string;
    onSessionTabChange: (tab: string) => void;
    onOpenRunChange: (id?: string) => void;
  }) => (
    <div>
      <div data-testid="session-view">{`${sessionTab ?? 'default'}|${openRunId ?? ''}`}</div>
      <Button onClick={() => onSessionTabChange('metadata')}>Inspector metadata</Button>
      <Button onClick={() => onOpenRunChange('run-b')}>Open run-b</Button>
      <Button onClick={() => onOpenRunChange(undefined)}>Close run</Button>
    </div>
  ),
}));
vi.mock('./TodoPlan', () => ({ TodoPlan: () => null }));
vi.mock('./TodoVerification', () => ({ TodoVerification: ({ runAction }: ComponentProps<typeof TodoVerification>) => runAction?.(execution.save) ?? null }));
vi.mock('./TodoCompose', () => ({ TodoTitleEditor: () => null, TodoBodyEditor: () => null, TodoCommentBox: () => null }));
vi.mock('./planActions', () => ({ TodoReviewBanner: () => null }));
vi.mock('./TodoPhaseButton', () => ({
  TodoPhaseTicks: () => null,
  TodoPhaseButton: ({ onAdvanced, onRunStep, onReview }: { onAdvanced: (step: string) => void; onRunStep: (step: string) => void; onReview: () => void }) => (
    <div><Button onClick={onReview}>Review plan</Button>{context.lifecycle.steps.map(({ name }) => <div key={name}>
      <Button onClick={() => onAdvanced(name)}>Advanced {name}</Button>
      <Button onClick={() => onRunStep(name)}>Start {name}</Button>
    </div>)}</div>
  ),
}));
vi.mock('./TodoRunAdvancedDialog', () => ({
  TodoRunAdvancedDialog: (props: ComponentProps<typeof TodoRunAdvancedDialog>) => {
    advanced.props = props;
    return props.open && <div data-testid="advanced-step">{props.initialMode}<Button onClick={() => props.onRun({ step: execution.step, spec: execution.spec ?? spec })}>Dispatch selected step</Button></div>;
  },
}));

const todo: TodoItem = {
  ref: 'example-todo', title: 'Review lifecycle routing', status: 'pending', priority: 'medium',
  lifecycle: { steps: context.lifecycle.steps.map(({ name, label }) => ({ name, label, applicable: true, suggested: name === 'verify', done: false, lastRun: null })), next: 'verify', reason: 'Verify the result' },
};

beforeEach(() => {
  execution.run.mockReset();
  execution.verify.mockReset();
  execution.save.mockReset().mockResolvedValue(true);
  execution.step = 'verify';
  execution.spec = undefined;
  session.stop.mockReset();
  session.detail = undefined;
  const values = new Map<string, string>();
  vi.stubGlobal('localStorage', { getItem: (key: string) => values.get(key) ?? null, setItem: (key: string, value: string) => values.set(key, value) });
});
afterEach(() => vi.unstubAllGlobals());

async function openDetail(initialView: TodoDetailView = {}, onViewChange?: TodoDetailProps['onViewChange']) {
  render(<StatefulTodoDetail todo={todo} loading={false} dir="/repo" onChanged={() => {}} onDeleted={() => {}} initialView={initialView} onViewChange={onViewChange} />, { wrapper: queryTestWrapper() });
  await act(async () => {});
}

describe('TodoDetail routed view', () => {
  it('opens the selected plan from the header and carries approval into the run dialog', async () => {
    const onViewChange = vi.fn();
    const onChanged = vi.fn();
    render(<StatefulTodoDetail todo={{ ...todo, status: 'review', hasPlan: true }} loading={false} dir="/repo" onChanged={onChanged} onDeleted={() => {}} initialView={{ tab: 'session' }} onViewChange={onViewChange} />, { wrapper: queryTestWrapper() });
    await act(async () => {});
    fireEvent.click(screen.getByRole('button', { name: 'Review plan' }));
    expect(onViewChange).toHaveBeenCalledWith({ tab: 'plan' }, undefined);
    fireEvent.click(screen.getByRole('button', { name: 'Advanced run' }));
    expect(advanced.props?.reviewRequired).toBe(true);
    expect(advanced.props?.onChanged).toBe(onChanged);
    act(() => advanced.props?.onLaunch?.());
    expect(onViewChange).toHaveBeenLastCalledWith({ tab: 'session' }, undefined);
    expect(execution.run).not.toHaveBeenCalled();
  });

  it('reports a detail tab click as a pushed view change', async () => {
    const onViewChange = vi.fn();
    await openDetail({}, onViewChange);

    fireEvent.click(screen.getByRole('button', { name: 'Session' }));

    expect(onViewChange).toHaveBeenCalledWith({ tab: 'session' }, undefined);
    expect(screen.getByTestId('session-view').textContent).toBe('default|');
  });

  it('gives an open run the whole pane, and brings the todo back when it closes', async () => {
    const onViewChange = vi.fn();
    session.detail = { attempts: ['run-b', 'run-a'].map(promptRunId => ({ promptRunId, step: 'run', verification: null })) } as never;
    const view: TodoDetailView = { tab: 'session', sessionTab: 'costs', sessionIds: ['run-a'] };
    await openDetail(view, onViewChange);
    expect(screen.getByTestId('session-view').textContent).toBe('costs|run-a');
    expect(screen.queryByRole('button', { name: 'Overview' })).toBeNull();

    fireEvent.click(screen.getByRole('button', { name: 'Inspector metadata' }));
    expect(onViewChange).toHaveBeenLastCalledWith({ ...view, sessionTab: 'metadata' }, undefined);
    fireEvent.click(screen.getByRole('button', { name: 'Open run-b' }));
    expect(onViewChange).toHaveBeenLastCalledWith({ ...view, sessionTab: 'metadata', sessionIds: ['run-b'] }, undefined);

    fireEvent.click(screen.getByRole('button', { name: 'Close run' }));
    expect(onViewChange).toHaveBeenLastCalledWith({ ...view, sessionTab: 'metadata', sessionIds: [] }, undefined);
    expect(screen.getByRole('button', { name: 'Overview' })).toBeTruthy();
  });

  it('shows the todo when the view names a run it does not have', async () => {
    session.detail = { attempts: [{ promptRunId: 'run-a', step: 'run', verification: null }] } as never;
    await openDetail({ tab: 'session', sessionIds: ['run-gone'] });
    expect(screen.getByTestId('session-view').textContent).toBe('default|');
    expect(screen.getByRole('button', { name: 'Overview' })).toBeTruthy();
  });

  it('opens the Session tab for a new run and drops earlier attempt picks', async () => {
    const onViewChange = vi.fn();
    await openDetail({ tab: 'plan', sessionTab: 'raw', sessionIds: ['run-a'] }, onViewChange);

    fireEvent.click(screen.getByRole('button', { name: 'Start plan' }));

    await waitFor(() => expect(onViewChange).toHaveBeenCalledWith({ tab: 'session', sessionTab: 'raw' }, undefined));
  });

  it('leaves the run control to the Definition of done tab, which saves its edits before a verification only', async () => {
    execution.verify.mockResolvedValue({});
    await openDetail({ tab: 'verification' });
    fireEvent.click(screen.getByRole('button', { name: 'Start verify' }));
    await waitFor(() => expect(execution.verify).toHaveBeenCalledTimes(1));
    expect(execution.save).toHaveBeenCalledTimes(1);

    execution.save.mockResolvedValue(false);
    fireEvent.click(screen.getByRole('button', { name: 'Start verify' }));
    await act(async () => { fireEvent.click(screen.getByRole('button', { name: 'Advanced verify' })); });
    expect([execution.save.mock.calls.length, execution.verify.mock.calls.length, screen.queryByTestId('advanced-step')]).toEqual([3, 1, null]);

    await act(async () => { fireEvent.click(screen.getByRole('button', { name: 'Advanced run' })); });
    expect([execution.save.mock.calls.length, !!screen.getByTestId('advanced-step')]).toEqual([3, true]);
  });

  it('leaves the newly selected todo alone when verification of the previous one finishes', async () => {
    let finish!: () => void;
    execution.verify.mockReturnValue(new Promise<void>(resolve => { finish = resolve; }));
    const props = { loading: false, dir: '/repo', onChanged: vi.fn(), onDeleted: vi.fn(), onViewChange: vi.fn() };
    const { rerender } = render(<StatefulTodoDetail {...props} todo={todo} />, { wrapper: queryTestWrapper() });
    fireEvent.click(await screen.findByRole('button', { name: 'Start verify' }));
    await waitFor(() => expect(execution.verify).toHaveBeenCalledOnce());
    rerender(<StatefulTodoDetail {...props} todo={{ ...todo, ref: 'next-todo' }} />);
    await act(async () => finish());
    expect(props.onViewChange).not.toHaveBeenCalled();
  });

  it('lands on the Verification tab after dispatching a verification', async () => {
    const onViewChange = vi.fn();
    execution.verify.mockResolvedValue({});
    await openDetail({ tab: 'plan' }, onViewChange);

    fireEvent.click(screen.getByRole('button', { name: 'Start verify' }));

    await waitFor(() => expect(onViewChange).toHaveBeenCalledWith({ tab: 'verification' }, undefined));
  });
});

describe('TodoDetail stop control', () => {
  it.each([
    { processActive: false, canStop: true },
    { processActive: true, canStop: true },
    { processActive: false, canStop: false },
    { processActive: true, canStop: false },
  ])('uses canStop=$canStop when processActive=$processActive', async ({ processActive, canStop }) => {
    const attempt = {
      promptRunId: 'active-run', admissionSessionId: 'admission-session', ordinal: 1, usage: runUsage(), step: 'run',
      requested: {}, resolved: {}, state: 'running', status: 'running', phase: 'generate',
      queuedAt: '2026-10-05T09:24:56Z', createdAt: '2026-10-05T09:24:56Z', updatedAt: '2026-10-05T09:24:56Z',
      verification: null, processActive, canStop,
    };
    session.detail = { attempts: [attempt] };
    render(<StatefulTodoDetail todo={{ ...todo, status: 'in_progress', sessionId: 'provider-session' }} loading={false} dir="/repo" onChanged={() => {}} onDeleted={() => {}} initialView={{ tab: 'session' }} />, { wrapper: queryTestWrapper() });
    await act(async () => {});

    const stop = screen.getByRole<HTMLButtonElement>('button', { name: 'Stop' });
    expect(stop.disabled).toBe(!canStop);
    fireEvent.click(stop);
    if (canStop) {
      await waitFor(() => expect(session.stop).toHaveBeenCalledWith(attempt.promptRunId));
    } else {
      expect(session.stop).not.toHaveBeenCalled();
    }
  });
});

describe('TodoDetail named step dispatch', () => {
  it.each(['plan', 'verify', 'review-security'])('opens Advanced %s on that exact step', async step => {
    await openDetail();
    fireEvent.click(screen.getByRole('button', { name: `Advanced ${step}` }));
    expect(screen.getByTestId('advanced-step').textContent).toBe(`${step}Dispatch selected step`);
  });

  it('dispatches verification through the verification mutation', async () => {
    await openDetail();
    fireEvent.click(screen.getByRole('button', { name: 'Advanced verify' }));
    fireEvent.click(screen.getByRole('button', { name: 'Dispatch selected step' }));
    await waitFor(() => expect(execution.verify).toHaveBeenCalledWith({ ref: todo.ref, spec: expect.objectContaining(spec) }));
    expect(execution.run).not.toHaveBeenCalled();
  });

  // The catalog only offers `medium` for this model, so reconciling the request
  // would rewrite `high`; the advanced dialog's choice must reach the server as set.
  it('dispatches an advanced verification runtime exactly as set, without reconciling its effort', async () => {
    const chosen = { mode: 'agent', model: 'example-model', effort: 'high' };
    execution.spec = chosen;
    await openDetail();
    fireEvent.click(screen.getByRole('button', { name: 'Advanced verify' }));
    fireEvent.click(screen.getByRole('button', { name: 'Dispatch selected step' }));
    await waitFor(() => expect(execution.verify).toHaveBeenCalledWith({ ref: todo.ref, spec: chosen }));
  });

  it('remembers and dispatches the selected step after changing the dialog from run to plan', async () => {
    execution.step = 'plan';
    await openDetail();
    fireEvent.click(screen.getByRole('button', { name: 'Advanced run' }));
    fireEvent.click(screen.getByRole('button', { name: 'Dispatch selected step' }));
    await waitFor(() => expect(execution.run).toHaveBeenCalledWith(todo.ref, { step: 'plan', spec }));
    expect(readRunChoiceState().last.plan).toEqual({ step: 'plan', spec });
    expect(readRunChoiceState().last.run).toBeUndefined();
  });

  // The edited prompt was rendered for this todo. The advanced dispatch sends it
  // once; a later quick run of the same step, on this or any other todo, must
  // render its own prompt instead of replaying the remembered one.
  it('dispatches an edited prompt once without replaying it on the next quick run', async () => {
    const editedPrompt = { user: '## Review lifecycle routing\n\nEdited prompt body' };
    execution.step = 'plan';
    execution.spec = { ...spec, prompt: editedPrompt };
    await openDetail();
    fireEvent.click(screen.getByRole('button', { name: 'Advanced plan' }));
    fireEvent.click(screen.getByRole('button', { name: 'Dispatch selected step' }));
    await waitFor(() => expect(execution.run).toHaveBeenCalledWith(todo.ref, { step: 'plan', spec: { ...spec, prompt: editedPrompt } }));
    expect(readRunChoiceState().last.plan).toEqual({ step: 'plan', spec });
    fireEvent.click(screen.getByRole('button', { name: 'Start plan' }));
    await waitFor(() => expect(execution.run).toHaveBeenLastCalledWith(todo.ref, { step: 'plan', spec }));
  });

  // A step the operator has never configured dispatches by name with an empty
  // spec: the catalog's default mode/model are display defaults, and copying
  // them into the request would outrank the runtime the step's own prompt
  // frontmatter pins (see run.test.ts, "displays a prompt runtime while leaving
  // the request sparse").
  it('runs a custom lifecycle step by name without seeding a runtime it was never given', async () => {
    await openDetail();
    fireEvent.click(screen.getByRole('button', { name: 'Start review-security' }));
    await waitFor(() => expect(execution.run).toHaveBeenCalledWith(todo.ref, { step: 'review-security', spec: {} }));
  });
});
