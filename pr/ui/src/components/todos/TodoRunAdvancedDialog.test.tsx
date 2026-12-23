import type { ComponentProps, ReactNode } from 'react';
import { Button } from '@flanksource/clicky-ui/components';
import type { PromptRunEditorProps, RuntimePreset } from '@flanksource/clicky-ui/ai';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { act, fireEvent, render, screen, waitFor, within } from '@testing-library/react';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import type { TodoRunOptions } from '../../types';
import { TodoRunAdvancedDialog } from './TodoRunAdvancedDialog';
import { requestStepFor } from './runChoiceStorage';
import { rememberTodoRunOptions } from './run';
import type { RunContext } from './providers';
const preview = vi.hoisted(() => vi.fn());
const editor = vi.hoisted(() => ({ props: undefined as PromptRunEditorProps | undefined }));
const recentOptions = vi.hoisted(() => vi.fn((): TodoRunOptions[] => []));
const lastUsedOptions = vi.hoisted(() => vi.fn((): TodoRunOptions | undefined => undefined));
// contextVersion lets a test force a new `context` object identity on a
// later render — simulating a background run-context query refetch — while
// FIXTURE_CONTEXT's actual data stays put, without changing any props.
const contextVersion = vi.hoisted(() => ({ current: 0 }));
// One context object per version, like react-query's structurally shared data:
// a fresh identity on every render would re-run the dialog's preview effect on
// every render and never settle.
const contextsByVersion = vi.hoisted(() => new Map<number, unknown>());
const approval = vi.hoisted(() => ({ approve: vi.fn(), reset: vi.fn(), busy: false, error: '' }));
const plan = vi.hoisted(() => ({ data: { found: true, content: 'Selected implementation plan' }, isPending: false, error: null }));
vi.mock('./planActions', () => ({ usePlanActions: () => approval }));
vi.mock('./PlanTldr', () => ({ usePlanQuery: () => plan, PlanTldrCallout: () => null }));

// The run dialog's step picker now lists whatever the project's lifecycle
// declares — including a custom, non-built-in step — rather than a hardcoded
// run/plan/triage SegmentedControl. `useTodoRunContext`/`useTodoRunPreview`
// and the localStorage-backed "last used" helpers are stubbed so these tests
// exercise only the picker's own behaviour: which steps it lists, which one it
// preselects, and that the chosen step (not a driver/runMode guess) is what
// reaches the wire.
const STEPS = [
  { name: 'plan', label: 'Plan', prompt: 'plan', readOnly: false },
  { name: 'run', label: 'Run', prompt: 'run', readOnly: false },
  { name: 'verify', label: 'Verify', prompt: 'verify', readOnly: true },
  { name: 'security-review', label: 'Security review', prompt: 'security-review', readOnly: false },
];

const FIXTURE_CONTEXT: RunContext = {
  defaultMode: 'agent',
  defaultProvider: 'anthropic',
  efforts: ['low', 'medium', 'high'],
  tools: [],
  runtimes: [
    { family: 'claude', provider: 'anthropic', catalogPrefix: 'anthropic', modes: [{ mode: 'agent', schema: { type: 'object' } }] },
  ],
  models: [
    { id: 'claude-opus-4-8', provider: 'anthropic', label: 'Claude Opus 4.8', reasoning: true, configured: true },
  ],
  modes: [
    {
      id: 'agent',
      label: 'Claude Agent',
      provider: 'anthropic',
      agent: 'claude',
      defaultModel: 'claude-opus-4-8',
      driver: 'agent',
      mechanisms: [{ value: 'agent', label: 'Agent', driver: 'agent' }],
      models: [{ id: 'claude-opus-4-8', provider: 'anthropic', label: 'Claude Opus 4.8', reasoning: true, configured: true }],
      configured: true,
    },
  ],
  promptDefaults: { 'security-review': { mode: 'agent', model: 'claude-opus-4-8' } },
  runtimePresets: [{ id: 'review-preset', name: 'Review preset', scope: 'context', spec: { model: 'preset-model' } }],
  lifecycle: { steps: STEPS },
  inputSchemas: { run: { type: 'object', properties: { test: { type: 'object' } } } },
  sandboxes: { kinds: [{ kind: 'substrate', description: 'Substrate', capabilities: [], modes: ['api', 'cli', 'agent'], backends: [{ name: 'beta', kind: 'substrate' }] }] },
};

vi.mock('./run', async importOriginal => ({
  ...(await importOriginal<typeof import('./run')>()),
  useTodoRunContext: () => {
    const version = contextVersion.current;
    if (!contextsByVersion.has(version)) contextsByVersion.set(version, { ...FIXTURE_CONTEXT, __v: version });
    return { context: contextsByVersion.get(version) as RunContext, loading: false, error: '' };
  },
  useTodoRunPreview: () => ({ isPending: false, mutate: preview }),
  lastTodoRunOptions: lastUsedOptions,
  loadRecentAdvancedTodoRunOptions: recentOptions,
  // A reconcile that visibly rewrites effort: the dialog must never route a
  // restore or a submit through it, so any 'reconciled-effort' in a request
  // body is a regression.
  reconcileTodoRunOptions: (_action: string, options: TodoRunOptions) => ({ ...options, spec: { ...options.spec, effort: 'reconciled-effort' } }),
}));

vi.mock('@flanksource/clicky-ui/components', async importOriginal => ({
  rehydrateRefs: (await importOriginal<typeof import('@flanksource/clicky-ui/components')>()).rehydrateRefs,
  Button: ({ children, variant: _variant, size: _size, loading: _loading, ...props }: React.ButtonHTMLAttributes<HTMLButtonElement> & { variant?: string; size?: string; loading?: boolean }) => (
    // oxlint-disable-next-line clicky-ui/prefer-clicky-components -- test mock for the Clicky Button itself.
    <button type="button" {...props}>{children}</button>
  ),
  Field: ({ children }: { children?: ReactNode }) => <div>{children}</div>,
  Modal: ({ children, footer, open }: { children?: ReactNode; footer?: ReactNode; open?: boolean }) => (
    open === false ? null : <div><div>{children}</div><div data-testid="dialog-footer">{footer}</div></div>
  ),
  SegmentedControl: <T extends string>({
    options,
    value,
    onChange,
    'aria-label': ariaLabel,
  }: {
    options: Array<{ id: T; label: string; disabled?: boolean }>;
    value: T;
    onChange: (value: T) => void;
    'aria-label'?: string;
  }) => (
    <div role="group" aria-label={ariaLabel}>
      {options.map(option => (
        // oxlint-disable-next-line clicky-ui/prefer-clicky-components -- test mock for SegmentedControl itself.
        <button
          key={option.id}
          type="button"
          disabled={option.disabled}
          aria-pressed={option.id === value}
          onClick={() => onChange(option.id)}
        >
          {option.label}
        </button>
      ))}
    </div>
  ),
  Tabs: <T extends string>({ tabs, value, onChange }: { tabs: Array<{ id: T; label: string }>; value: T; onChange: (value: T) => void }) => (
    <div>
      {tabs.map(tab => (
        // oxlint-disable-next-line clicky-ui/prefer-clicky-components -- test mock for Tabs itself.
        <button key={tab.id} type="button" aria-pressed={tab.id === value} onClick={() => onChange(tab.id)}>{tab.label}</button>
      ))}
    </div>
  ),
}));

vi.mock('@flanksource/clicky-ui/data', () => ({
  CodeBlock: () => null,
  Markdown: ({ text }: { text: string }) => <div>{text}</div>,
}));

vi.mock('@flanksource/clicky-ui/ai', async importOriginal => ({
  ...(await importOriginal<typeof import('@flanksource/clicky-ui/ai')>()),
  PromptRunEditor: (props: PromptRunEditorProps) => {
    editor.props = props;
    const { value, onChange, presets, children } = props;
    return (
      <div>
        <Button onClick={() => onChange({ ...value, spec: { ...value.spec, model: 'operator-model' } })}>Change model</Button>
        {presets?.map(preset => <Button key={preset.id} onClick={() => onChange({ ...value, presets: [preset.id] })}>{preset.name}</Button>)}
        {children}
      </div>
    );
  },
  promptRuntimeValueToPayload: (value: Record<string, unknown>) => ({ spec: value }),
}));

beforeEach(() => {
  preview.mockReset();
  recentOptions.mockReturnValue([]);
  lastUsedOptions.mockReturnValue(undefined);
  contextVersion.current = 0;
  contextsByVersion.clear();
  localStorage.clear();
  approval.approve.mockReset();
  approval.error = '';
  plan.data = { found: true, content: 'Selected implementation plan' };
});

afterEach(() => {
  vi.restoreAllMocks();
  vi.unstubAllGlobals();
});

function setup(props: Partial<ComponentProps<typeof TodoRunAdvancedDialog>> = {}) {
  const onRun = vi.fn();
  const onClose = vi.fn();
  const queryClient = new QueryClient({ defaultOptions: { queries: { retry: false } } });
  const utils = render(
    <TodoRunAdvancedDialog
      open
      onClose={onClose}
      onRun={onRun}
      dir="/workspace"
      refID="todo-1"
      {...props}
    />,
    { wrapper: ({ children }) => <QueryClientProvider client={queryClient}>{children}</QueryClientProvider> },
  );
  return { onRun, onClose, queryClient, ...utils };
}

// The picker's currently-selected option always shares its label with the
// modal footer's submit button (see submitLabel in the component), so picker
// assertions scope to the "Prompt" group and submit-button assertions scope
// to the footer, rather than querying the whole document by button name.
function picker() {
  return within(screen.getByRole('group', { name: 'Prompt' }));
}

function footer() {
  return within(screen.getByTestId('dialog-footer'));
}

describe('TodoRunAdvancedDialog step picker', () => {
  it('lists every lifecycle step the run context declares, including a project-defined custom one', () => {
    setup({ initialMode: 'run' });
    for (const step of STEPS) {
      expect(picker().getByRole('button', { name: step.label })).toBeTruthy();
    }
  });

  it('disables a read-only step so the picker cannot dispatch it', () => {
    setup({ initialMode: 'run' });
    expect((picker().getByRole('button', { name: 'Verify' }) as HTMLButtonElement).disabled).toBe(true);
    expect((picker().getByRole('button', { name: 'Run' }) as HTMLButtonElement).disabled).toBe(false);
  });

  it('preselects the todo-suggested next step when the caller forces none', () => {
    setup({ initialMode: undefined, nextStep: 'security-review' });
    expect(picker().getByRole('button', { name: 'Security review' }).getAttribute('aria-pressed')).toBe('true');
    expect(picker().getByRole('button', { name: 'Run' }).getAttribute('aria-pressed')).toBe('false');
  });

  it('honors an explicit initialMode over the suggested next step', () => {
    setup({ initialMode: 'plan', nextStep: 'security-review' });
    expect(picker().getByRole('button', { name: 'Plan' }).getAttribute('aria-pressed')).toBe('true');
    expect(picker().getByRole('button', { name: 'Security review' }).getAttribute('aria-pressed')).toBe('false');
  });

  it('dispatches the exact custom step the operator picked, not a driver/runMode guess', () => {
    const { onRun } = setup({ initialMode: 'run' });

    fireEvent.click(picker().getByRole('button', { name: 'Security review' }));
    fireEvent.click(footer().getByRole('button', { name: 'Security review' }));

    expect(onRun).toHaveBeenCalledTimes(1);
    const options = onRun.mock.calls[0]![0] as TodoRunOptions;
    expect(requestStepFor(options)).toBe('security-review');
    expect(options).not.toHaveProperty('driver');
    expect(options).not.toHaveProperty('runMode');
  });

  it('previews and submits declared inputs and clears them on a step without inputs', () => {
    const { onRun } = setup({ initialMode: 'run' });
    expect(editor.props?.variablesSchema).toEqual(FIXTURE_CONTEXT.inputSchemas?.run);
    const variables = { test: { focus: 'examples' } };
    act(() => editor.props!.onChange({ ...editor.props!.value, variables }));
    expect(preview.mock.lastCall?.[0].body.spec.variables).toEqual(variables);
    fireEvent.click(footer().getByRole('button', { name: 'Run' }));
    expect(onRun.mock.lastCall?.[0].spec.variables).toEqual(variables);
    fireEvent.click(picker().getByRole('button', { name: 'Plan' }));
    expect(editor.props?.variablesSchema).toEqual({ type: 'object', properties: {} });
    expect(preview.mock.lastCall?.[0].body.spec).not.toHaveProperty('variables');
  });

  it('dispatches a built-in step by name without legacy bookkeeping', () => {
    const { onRun } = setup({ initialMode: 'run' });

    fireEvent.click(picker().getByRole('button', { name: 'Plan' }));
    fireEvent.click(footer().getByRole('button', { name: 'Plan' }));

    expect(onRun).toHaveBeenCalledTimes(1);
    const options = onRun.mock.calls[0]![0] as TodoRunOptions;
    expect(requestStepFor(options)).toBe('plan');
    expect(options).not.toHaveProperty('driver');
    expect(options).not.toHaveProperty('runMode');
  });
});

describe('TodoRunAdvancedDialog substrate workspaces', () => {
  it('hands the host sandbox catalog to the editor so its runtime bar lists the substrate backends', () => {
    setup({ initialMode: 'run' });
    expect(editor.props?.sandboxCatalog).toEqual(FIXTURE_CONTEXT.sandboxes);
  });

  it('dispatches the workspace the operator picked as the spec sandbox', () => {
    const { onRun } = setup({ initialMode: 'run' });
    act(() => editor.props!.onChange({ ...editor.props!.value, spec: { mode: 'agent', sandbox: { mode: 'substrate', backend: 'beta' } } }));
    fireEvent.click(footer().getByRole('button', { name: 'Run' }));
    expect((onRun.mock.calls[0]![0] as TodoRunOptions).spec?.sandbox).toEqual({ mode: 'substrate', backend: 'beta' });
  });
});

describe('TodoRunAdvancedDialog runtime presets', () => {
  it('persists a bar preset in the database, returns its canonical id and refreshes both catalogs', async () => {
    const draft: RuntimePreset = { id: 'draft', name: 'Review defaults', scope: 'surface', spec: { mode: 'api', effort: 'high' }, presets: [] };
    const saved = { ...draft, id: 'database-preset' };
    const fetchMock = vi.fn()
      .mockResolvedValueOnce(new Response(JSON.stringify({ presets: [], profiles: [], sources: [{ kind: 'db', id: 'db', writable: true, records: ['preset'] }] })))
      .mockResolvedValueOnce(new Response(JSON.stringify(saved)));
    vi.stubGlobal('fetch', fetchMock);
    const { queryClient } = setup({ initialMode: 'plan' });
    const invalidate = vi.spyOn(queryClient, 'invalidateQueries');
    expect(editor.props?.onCreatePreset).toBeTypeOf('function');
    const result = await editor.props!.onCreatePreset!(draft);
    expect(result).toEqual(saved);
    expect(fetchMock.mock.calls.map(([url, options]) => [url, options?.method ?? 'GET', options?.body ? JSON.parse(options.body) : undefined])).toEqual([
      ['/api/settings/runtime-presets?scope=global', 'GET', undefined],
      ['/api/settings/runtime-presets?scope=global', 'POST', { target: 'db', name: draft.name, scope: draft.scope, spec: draft.spec, presets: [] }],
    ]);
    expect(invalidate.mock.calls).toEqual([[{ queryKey: ['settings', 'runtime-presets'] }], [{ queryKey: ['todos', 'run-context'] }]]);
  });

  it('previews and submits a sparse step without promoting catalog metadata into a model override', () => {
    const { onRun } = setup({ initialMode: 'plan' });
    fireEvent.click(footer().getByRole('button', { name: 'Plan' }));
    expect(JSON.parse(JSON.stringify(preview.mock.lastCall?.[0].body))).toEqual({ ref: 'todo-1', step: 'plan', spec: {} });
    expect(JSON.parse(JSON.stringify(onRun.mock.lastCall?.[0]))).toEqual({ step: 'plan', spec: {} });
  });

  it('shows preflight warnings, replaces them on preview changes and clears them on success or error', () => {
    const consoleError = vi.spyOn(console, 'error');
    preview.mockImplementation(({ body }, callbacks) => callbacks.onSuccess({
      prompt: '', specYaml: '', count: 1,
      warnings: body.presets ? [] : ['permissions.plugins is unsupported', 'permissions.plugins is unsupported'],
    }));
    setup({ initialMode: 'plan' });
    expect(screen.getAllByText('permissions.plugins is unsupported')).toHaveLength(2);
    expect(consoleError).not.toHaveBeenCalled();
    expect((footer().getByRole('button', { name: 'Plan' }) as HTMLButtonElement).disabled).toBe(false);
    fireEvent.click(screen.getByRole('button', { name: 'Review preset' }));
    expect(screen.queryByText('permissions.plugins is unsupported')).toBeNull();
    preview.mockImplementation((_request, callbacks) => callbacks.onSuccess({ prompt: '', specYaml: '', count: 1, warnings: ['permissions.skills is unsupported'] }));
    fireEvent.click(screen.getByRole('button', { name: 'Change model' }));
    expect(screen.getByText('permissions.skills is unsupported')).toBeTruthy();
    preview.mockImplementation((_request, callbacks) => callbacks.onError(new Error('judge prompt is missing')));
    fireEvent.click(picker().getByRole('button', { name: 'Run' }));
    expect(screen.queryByText('permissions.skills is unsupported')).toBeNull();
    expect(screen.getByText('judge prompt is missing')).toBeTruthy();
  });

  it('restores the saved presets and resume choice from recent advanced options', () => {
    recentOptions.mockReturnValue([{ step: 'plan', presets: ['saved-preset'], spec: { mode: 'cmux' }, resume: true }]);
    const { onRun } = setup({ initialMode: 'plan' });
    fireEvent.click(screen.getByRole('button', { name: 'Review preset' }));
    fireEvent.click(screen.getByRole('button', { name: /^1\./ }));
    fireEvent.click(footer().getByRole('button', { name: 'Plan' }));
    expect(JSON.parse(JSON.stringify(onRun.mock.lastCall?.[0]))).toEqual({ step: 'plan', presets: ['saved-preset'], spec: { mode: 'cmux' }, resume: true });
  });

  it('offers resume for cmux presets resolved by preview without sending inherited mode', () => {
    preview.mockImplementation(({ body }, callbacks) => callbacks.onSuccess({
      prompt: '', specYaml: '', model: 'resolved-model', runtimeMode: body.presets?.includes('review-preset') ? 'cmux' : 'agent', count: 1,
    }));
    const { onRun } = setup({ initialMode: 'plan' });
    fireEvent.click(screen.getByRole('button', { name: 'Review preset' }));
    expect(screen.getByText('resolved-model · cmux')).toBeTruthy();
    fireEvent.click(screen.getByRole('checkbox', { name: 'Resume session' }));
    fireEvent.click(footer().getByRole('button', { name: 'Plan' }));
    expect(JSON.parse(JSON.stringify(onRun.mock.lastCall?.[0]))).toEqual({ step: 'plan', presets: ['review-preset'], spec: {}, resume: true });
  });

  it.each(['plan', 'verify', 'security-review'])('previews and submits %s with presets and no seeded model override', step => {
    const { onRun } = setup({ initialMode: step });
    fireEvent.click(screen.getByRole('button', { name: 'Review preset' }));
    fireEvent.click(footer().getByRole('button', { name: STEPS.find(entry => entry.name === step)!.label }));
    expect(JSON.parse(JSON.stringify(preview.mock.lastCall?.[0].body))).toEqual({ ref: 'todo-1', step, presets: ['review-preset'], spec: {} });
    expect(JSON.parse(JSON.stringify(onRun.mock.lastCall?.[0]))).toEqual({ step, presets: ['review-preset'], spec: {} });
  });

  it.each(['before', 'after'])('retains a model edited %s selecting presets', when => {
    const { onRun } = setup({ initialMode: 'plan' });
    if (when === 'before') fireEvent.click(screen.getByRole('button', { name: 'Change model' }));
    fireEvent.click(screen.getByRole('button', { name: 'Review preset' }));
    if (when === 'after') fireEvent.click(screen.getByRole('button', { name: 'Change model' }));
    fireEvent.click(footer().getByRole('button', { name: 'Plan' }));
    expect(JSON.parse(JSON.stringify(onRun.mock.lastCall?.[0]))).toEqual({ step: 'plan', presets: ['review-preset'], spec: { model: 'operator-model' } });
  });
});

describe('TodoRunAdvancedDialog last used', () => {
  it('opens with an empty spec even when a last-used entry exists', () => {
    // Real storage, read by the quick-run loader the dialog used to seed from.
    rememberTodoRunOptions('plan', { step: 'plan', presets: ['review-preset'], spec: { mode: 'cmux', model: 'claude-opus-4-8', effort: 'high' } });
    lastUsedOptions.mockReturnValue({ step: 'plan', presets: ['review-preset'], spec: { mode: 'cmux', model: 'claude-opus-4-8' }, resume: true });
    const { onRun } = setup({ initialMode: 'plan' });
    fireEvent.click(footer().getByRole('button', { name: 'Plan' }));
    expect(JSON.parse(JSON.stringify(preview.mock.lastCall?.[0].body))).toEqual({ ref: 'todo-1', step: 'plan', spec: {} });
    expect(JSON.parse(JSON.stringify(onRun.mock.lastCall?.[0]))).toEqual({ step: 'plan', spec: {} });
  });

  it('restores the remembered spec, presets and resume from "Last used"', () => {
    lastUsedOptions.mockReturnValue({ step: 'plan', presets: ['review-preset'], spec: { mode: 'cmux', model: 'claude-opus-4-8' }, resume: true });
    const { onRun } = setup({ initialMode: 'plan' });
    fireEvent.click(screen.getByRole('button', { name: /^Last used/ }));
    fireEvent.click(footer().getByRole('button', { name: 'Plan' }));
    expect(JSON.parse(JSON.stringify(onRun.mock.lastCall?.[0]))).toEqual({
      step: 'plan', presets: ['review-preset'], spec: { mode: 'cmux', model: 'claude-opus-4-8' }, resume: true,
    });
  });

  it('does not offer "Last used" when nothing has been run for the step yet', () => {
    setup({ initialMode: 'plan' });
    expect(screen.queryByRole('button', { name: /^Last used/ })).toBeNull();
  });

  it('hides a recent-advanced entry equal to the last-used entry', () => {
    const duplicate: TodoRunOptions = { step: 'plan', spec: { model: 'claude-opus-4-8' } };
    lastUsedOptions.mockReturnValue(duplicate);
    recentOptions.mockReturnValue([duplicate, { step: 'plan', spec: { model: 'other-model' } }]);
    setup({ initialMode: 'plan' });
    expect(screen.getAllByRole('button', { name: /^\d+\./ })).toHaveLength(1);
    expect(screen.getByRole('button', { name: /^1\./ }).textContent).toContain('other-model');
  });

  it('offers the verification prompt history as "Last used" for the verify step', () => {
    // Written directly: remembering goes through this file's effort-rewriting reconcile mock.
    localStorage.setItem('gavel.pr-ui.promptRunChoices.v2', JSON.stringify({ verification: { last: { step: 'verify', spec: { model: 'claude-opus-4-8', effort: 'high' } } } }));
    const { onRun } = setup({ initialMode: 'verify' });
    fireEvent.click(screen.getByRole('button', { name: /^Last used/ }));
    fireEvent.click(footer().getByRole('button', { name: 'Verify' }));
    expect(JSON.parse(JSON.stringify(onRun.mock.lastCall?.[0]))).toEqual({
      step: 'verify', spec: { model: 'claude-opus-4-8', effort: 'high' },
    });
  });

  it('keeps an explicit edit when the run context refetches', () => {
    const { onRun, rerender } = setup({ initialMode: 'plan' });
    fireEvent.click(screen.getByRole('button', { name: 'Change model' }));
    contextVersion.current += 1;
    rerender(
      <TodoRunAdvancedDialog open onClose={() => {}} onRun={onRun} dir="/workspace" refID="todo-1" initialMode="plan" />,
    );
    fireEvent.click(footer().getByRole('button', { name: 'Plan' }));
    expect(JSON.parse(JSON.stringify(onRun.mock.lastCall?.[0]))).toEqual({ step: 'plan', spec: { model: 'operator-model' } });
  });
});

describe('TodoRunAdvancedDialog branch choice', () => {
  const branchChoice = { branch: 'shell/1', unresolved: 2 };

  it('offers continuing on the branch, preselected, or a new branch beside the run options', () => {
    setup({ initialMode: 'run', branchChoice });
    expect((screen.getByRole('radio', { name: 'Continue on shell/1 · 2 unresolved comments' }) as HTMLInputElement).checked).toBe(true);
    expect((screen.getByRole('radio', { name: 'New branch' }) as HTMLInputElement).checked).toBe(false);
  });

  it('sends reuseBranch true by default and false once "New branch" is picked, in the preview and the run', () => {
    const { onRun } = setup({ initialMode: 'run', branchChoice });
    expect(preview.mock.lastCall?.[0].body.reuseBranch).toBe(true);
    fireEvent.click(footer().getByRole('button', { name: 'Run' }));
    expect(JSON.parse(JSON.stringify(onRun.mock.lastCall?.[0])).reuseBranch).toBe(true);

    fireEvent.click(screen.getByRole('radio', { name: 'New branch' }));
    expect(preview.mock.lastCall?.[0].body.reuseBranch).toBe(false);
    fireEvent.click(footer().getByRole('button', { name: 'Run' }));
    expect(JSON.parse(JSON.stringify(onRun.mock.lastCall?.[0]))).toEqual({ step: 'run', spec: {}, reuseBranch: false });
  });

  it('shows no choice and sends no reuseBranch when there is no reusable branch', () => {
    const { onRun } = setup({ initialMode: 'run', branchChoice: null });
    expect(screen.queryByRole('radio')).toBeNull();
    fireEvent.click(footer().getByRole('button', { name: 'Run' }));
    expect(JSON.parse(JSON.stringify(onRun.mock.lastCall?.[0]))).toEqual({ step: 'run', spec: {} });
  });

  it('offers the choice for the run step only', () => {
    setup({ initialMode: 'plan', branchChoice });
    expect(screen.queryByRole('radio')).toBeNull();
    expect(preview.mock.lastCall?.[0].body.reuseBranch).toBeUndefined();
  });
});

describe('TodoRunAdvancedDialog plan approval', () => {
  it('shows the selected plan and approves without launching', async () => {
    const onChanged = vi.fn();
    const onLaunch = vi.fn();
    const result = { todo: { ref: 'todo-1', status: 'pending' } };
    approval.approve.mockResolvedValue(result);
    const { onClose, onRun } = setup({ initialMode: 'run', reviewRequired: true, onChanged, onLaunch });
    expect(screen.getByText('Selected implementation plan')).toBeTruthy();
    expect(footer().queryByRole('button', { name: 'Run' })).toBeNull();
    fireEvent.click(footer().getByRole('button', { name: 'Approve' }));
    await waitFor(() => expect(onChanged).toHaveBeenCalledWith(result.todo));
    expect(approval.approve).toHaveBeenCalledWith('todo-1', { run: false, options: undefined });
    expect(onClose).toHaveBeenCalledTimes(1);
    expect(onRun).not.toHaveBeenCalled();
    expect(onLaunch).not.toHaveBeenCalled();
  });

  it('approves and launches once using the chosen runtime and presets', async () => {
    const onLaunch = vi.fn();
    approval.approve.mockResolvedValue({ todo: { ref: 'todo-1', status: 'in_progress' } });
    const { onRun, onClose } = setup({ initialMode: 'run', reviewRequired: true, onLaunch, branchChoice: { branch: 'review/implementation', unresolved: 1 } });
    fireEvent.click(screen.getByRole('button', { name: 'Change model' }));
    fireEvent.click(screen.getByRole('button', { name: 'Review preset' }));
    fireEvent.click(footer().getByRole('button', { name: 'Approve & Run' }));
    await waitFor(() => expect(onLaunch).toHaveBeenCalledTimes(1));
    expect(JSON.parse(JSON.stringify(approval.approve.mock.lastCall))).toEqual(['todo-1', { run: true, options: { step: 'run', presets: ['review-preset'], spec: { model: 'operator-model' }, reuseBranch: true } }]);
    expect(onClose).toHaveBeenCalledTimes(1);
    expect(onRun).not.toHaveBeenCalled();
  });

  it('keeps the dialog open and surfaces a rejected approval', async () => {
    approval.error = 'Plan revision changed; review it again';
    approval.approve.mockResolvedValue(null);
    const { onClose, onRun } = setup({ initialMode: 'run', reviewRequired: true });
    fireEvent.click(footer().getByRole('button', { name: 'Approve & Run' }));
    await waitFor(() => expect(approval.approve).toHaveBeenCalledTimes(1));
    expect(screen.getByRole('alert').textContent).toContain(approval.error);
    expect(onClose).not.toHaveBeenCalled();
    expect(onRun).not.toHaveBeenCalled();
  });

  it('requires a readable plan before approval, while allowing a new planning run', () => {
    plan.data = { found: false, content: '' };
    const { onRun } = setup({ initialMode: 'run', reviewRequired: true });
    expect(footer().getByRole<HTMLButtonElement>('button', { name: 'Approve & Run' }).disabled).toBe(true);
    expect(screen.getByRole('alert').textContent).toContain('selected plan');
    fireEvent.click(picker().getByRole('button', { name: 'Plan' }));
    fireEvent.click(footer().getByRole('button', { name: 'Plan' }));
    expect(onRun).toHaveBeenCalledWith(expect.objectContaining({ step: 'plan' }));
    expect(approval.approve).not.toHaveBeenCalled();
  });
});
