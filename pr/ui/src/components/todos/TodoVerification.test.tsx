import type React from 'react';
import { Button } from '@flanksource/clicky-ui/components';
import { act, cleanup, fireEvent, render, screen, waitFor } from '@testing-library/react';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import type { FixtureEditorProps } from '@flanksource/clicky-ui/data';
import type { TodoItem, TodoSessionAttempt, TodoSessionDetailResponse } from '../../types';
import { TodoVerification } from './TodoVerification';
import { runUsage } from './runUsageFixture';
import { queryTestWrapper } from './queryTestWrapper';
import type { VerificationAttemptEntry } from './verificationReport';

const fixtureEditorCalls = vi.hoisted(() => ({
  props: [] as FixtureEditorProps[],
}));

vi.mock('@flanksource/clicky-ui/data', () => ({
  debugCaptureHeaders: () => ({}),
  FixtureEditor: (props: FixtureEditorProps) => {
    fixtureEditorCalls.props.push(props);
    return <div data-testid="fixture-editor" />;
  },
  VerificationResults: ({ report }: { report: { state: string } | null }) => <div data-testid="results">{report?.state ?? 'none'}</div>,
}));

vi.mock('@flanksource/clicky-ui/components', () => ({
  Combobox: () => null,
  Button: ({
    children,
    loading: _loading,
    ...props
  }: React.ButtonHTMLAttributes<HTMLButtonElement> & { loading?: boolean }) => (
    // oxlint-disable-next-line clicky-ui/prefer-clicky-components -- test mock for the Clicky Button itself.
    <button type="button" {...props}>
      {children}
    </button>
  ),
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
  Field: ({ children }: { children?: React.ReactNode }) => <div>{children}</div>,
  Modal: ({ children, open }: { children?: React.ReactNode; open?: boolean }) => (open === false ? null : <div>{children}</div>),
  SegmentedControl: ({ options, value, onChange, 'aria-label': label }: {
    options: { id: string; label: string }[];
    value: string;
    onChange: (id: string) => void;
    'aria-label'?: string;
  }) => (
    <div role="group" aria-label={label}>
      {options.map(option => (
        // oxlint-disable-next-line clicky-ui/prefer-clicky-components -- test mock for the Clicky SegmentedControl itself.
        <button key={option.id} type="button" aria-pressed={option.id === value} onClick={() => onChange(option.id)}>
          {option.label}
        </button>
      ))}
    </div>
  ),
}));

type YamlEditorProps = { view: string; selectedAttempt: string | null; todoRef: string; value: string; onChange: (value: string) => void; schema: unknown; schemaError?: string; attempts: TodoSessionDetailResponse | null; onSelectAttempt: (promptRunId: string) => void; onInvalidStep?: (invalid: boolean) => void };

const yamlEditorCalls = vi.hoisted(() => ({
  props: [] as YamlEditorProps[],
}));

vi.mock('./VerificationYamlEditor', () => ({
  default: (props: YamlEditorProps) => {
    yamlEditorCalls.props.push(props);
    return <div data-testid="yaml-editor" />;
  },
}));

vi.mock('@flanksource/clicky-ui/icons', async (importOriginal) => ({
  ...(await importOriginal<object>()),
  UiCopy: (props: React.SVGProps<SVGSVGElement>) => <svg {...props} />,
}));

vi.mock('./VerificationAttemptPicker', () => ({
  VerificationAttemptPicker: ({ attempts, shown, loading, onSelect }: { attempts: VerificationAttemptEntry[]; shown: VerificationAttemptEntry | null; loading: boolean; onSelect: (id: string) => void }) => (
    // oxlint-disable-next-line clicky-ui/prefer-clicky-components -- a stand-in for the picker, whose own spec renders it.
    <select aria-label="Attempt" disabled={loading} value={shown?.attempt.promptRunId ?? ''} onChange={event => onSelect(event.target.value)}>
      {attempts.map(({ attempt }) => <option key={attempt.promptRunId}>{attempt.promptRunId}</option>)}
    </select>
  ),
}));

const blankTodo: TodoItem = {
  ref: 'todo-1',
  title: 'Fix fixture editor',
  status: 'pending',
  priority: 'medium',
};

// The markdown editor is the explicit choice: a todo authored in markdown.
const todo: TodoItem = { ...blankTodo, verificationFormat: 'markdown', verificationMarkdown: 'Notes' };

const yamlDocument = 'kind: Fixture\nsteps:\n  - exec: "true"\n';
const yamlTodo: TodoItem = {
  ...blankTodo,
  verificationFormat: 'yaml',
  verificationYaml: yamlDocument,
  verificationMarkdown: '```yaml fixture\n' + yamlDocument + '```',
};

const documentSchema = { type: 'object' as const, properties: { steps: { type: 'array' } } };
const testSchema = { type: 'object' as const, properties: { paths: { type: 'array' } } };
const lintSchema = { type: 'object' as const, properties: { files: { type: 'array' } } };
function mockSchemaFetch() {
  const fetchMock = vi.fn(async (_input: RequestInfo | URL) => {
    return {
      ok: true,
      json: async () => ({
        document: documentSchema,
        fences: {
          test: { schema: testSchema, aliases: ['yaml test'] },
          lint: { schema: lintSchema, aliases: ['yaml lint'] },
        },
      }),
      text: async (): Promise<string> => '',
    };
  });
  vi.stubGlobal('fetch', fetchMock);
  return fetchMock;
}

describe('TodoVerification', () => {
  beforeEach(() => {
    fixtureEditorCalls.props.length = 0;
    yamlEditorCalls.props.length = 0;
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
    mockSchemaFetch();
  });

  afterEach(() => {
    vi.unstubAllGlobals();
  });

  it('opens a todo without verification in the YAML editor, seeded and with the document schema', async () => {
    render(<TodoVerification dir="/workspace" todo={blankTodo} onChanged={() => {}} attempts={null} />, {
      wrapper: queryTestWrapper(),
    });

    await waitFor(() => expect(yamlEditorCalls.props.at(-1)?.schema).toEqual(documentSchema));
    expect(yamlEditorCalls.props.at(-1)?.value).toBe('kind: Fixture\nsteps: []\n');
    expect(fixtureEditorCalls.props).toHaveLength(0);
    expect(screen.getByRole('button', { name: 'Save' })).toHaveProperty('disabled', true);
    expect(screen.queryByRole('button', { name: /add from body/i })).toBeNull();
  });

  const attempt = (ordinal: number, over: Partial<TodoSessionAttempt> = {}): TodoSessionAttempt => ({
    promptRunId: `run-${ordinal}`, ordinal, usage: runUsage(), step: 'verify', requested: {}, resolved: {}, status: 'succeeded', processActive: false, state: 'succeeded', phase: 'done',
    queuedAt: `2026-07-30T09:0${ordinal}:00Z`, admissionSessionId: '', createdAt: `2026-07-30T09:0${ordinal}:00Z`, updatedAt: '',
    verification: { kind: 'fixture', ran: true, passed: ordinal === 1, state: ordinal === 1 ? 'passed' : 'failed', summary: { total: 1, passed: 0, failed: 1, warned: 0, skipped: 0, pending: 0, running: 0, timedout: 0 } },
    ...over,
  });
  const picker = () => screen.getByLabelText<HTMLSelectElement>('Attempt');

  it('shows the steps the newest attempt until one is picked, in the toolbar or on a step', async () => {
    const show = (...attempts: TodoSessionAttempt[]) => <TodoVerification dir="/workspace" todo={yamlTodo} onChanged={() => {}} attempts={{ attempts }} />;
    const { rerender } = render(show(attempt(1), attempt(2)), { wrapper: queryTestWrapper() });
    await waitFor(() => expect(yamlEditorCalls.props.at(-1)?.attempts?.attempts).toHaveLength(2));
    const selected = () => [picker().value, yamlEditorCalls.props.at(-1)?.selectedAttempt];
    expect(selected()).toEqual(['run-2', null]);

    rerender(show(attempt(1), attempt(2), attempt(3)));
    expect(selected()).toEqual(['run-3', null]);
    fireEvent.change(picker(), { target: { value: 'run-1' } });
    rerender(show(attempt(1), attempt(2), attempt(3), attempt(4)));
    expect(selected()).toEqual(['run-1', 'run-1']);
    act(() => yamlEditorCalls.props.at(-1)?.onSelectAttempt('run-2'));
    expect(selected()).toEqual(['run-2', 'run-2']);
    act(() => yamlEditorCalls.props.at(-1)?.onSelectAttempt('run-4'));
    expect(selected()).toEqual(['run-4', null]);
  });

  it('says why the attempt shown, or the list of them, went wrong', () => {
    const wrong = attempt(1, { error: 'agent exited' });
    wrong.verification = { ...wrong.verification!, reason: 'no checks configured' };
    render(<TodoVerification dir="/workspace" todo={yamlTodo} onChanged={() => {}} attempts={{ attempts: [wrong] }} attemptsError="session detail unavailable" />, { wrapper: queryTestWrapper() });
    expect(screen.getAllByRole('alert').map(alert => alert.textContent)).toEqual(['session detail unavailable', 'agent exited', 'no checks configured']);
    cleanup();

    render(<TodoVerification dir="/workspace" todo={yamlTodo} onChanged={() => {}} attempts={{ attempts: [{ ...wrong, error: 'no checks configured' }] }} />, { wrapper: queryTestWrapper() });
    expect(screen.getAllByRole('alert').map(alert => alert.textContent)).toEqual(['no checks configured']);
  });

  it('shows a Markdown definition, which has no step rows, the results of the attempt below it', async () => {
    render(<TodoVerification dir="/workspace" todo={todo} onChanged={() => {}} attempts={{ attempts: [attempt(1), attempt(2)] }} />, { wrapper: queryTestWrapper() });
    expect(screen.getByTestId('results').textContent).toBe('failed');
    fireEvent.change(picker(), { target: { value: 'run-1' } });
    expect(screen.getByTestId('results').textContent).toBe('passed');
  });

  it('turns between the form and the whole file, keeping unsaved edits', async () => {
    const confirm = vi.fn(() => false);
    vi.stubGlobal('confirm', confirm);
    render(<TodoVerification dir="/workspace" todo={yamlTodo} onChanged={() => {}} attempts={null} />, { wrapper: queryTestWrapper() });
    await waitFor(() => expect(yamlEditorCalls.props.at(-1)?.view).toBe('form'));
    act(() => yamlEditorCalls.props.at(-1)?.onChange('kind: Fixture\nsteps: []\n# edited\n'));
    fireEvent.click(screen.getByRole('button', { name: 'YAML' }));
    expect([yamlEditorCalls.props.at(-1)?.view, yamlEditorCalls.props.at(-1)?.value, confirm.mock.calls.length]).toEqual(['yaml', 'kind: Fixture\nsteps: []\n# edited\n', 0]);
    expect(screen.queryByTestId('results')).toBeNull();
  });

  it('saves the edited YAML document with its format', async () => {
    const edited = 'kind: Fixture\nsteps:\n  - exec: make test\n';
    const fetchMock = vi.fn(async (input: RequestInfo | URL, _init?: RequestInit) => {
      const url = String(input);
      const body: unknown = url.startsWith('/api/todos/verification/fixture')
        ? { ...yamlTodo, verificationYaml: edited }
        : { document: documentSchema };
      return { ok: true, json: async () => body, text: async (): Promise<string> => '' };
    });
    vi.stubGlobal('fetch', fetchMock);
    const onChanged = vi.fn();
    render(<TodoVerification dir="/workspace" todo={yamlTodo} onChanged={onChanged} attempts={null} />, {
      wrapper: queryTestWrapper(),
    });
    await waitFor(() => expect(yamlEditorCalls.props.at(-1)?.value).toBe(yamlDocument));

    act(() => yamlEditorCalls.props.at(-1)?.onChange(edited));
    fireEvent.click(screen.getByRole('button', { name: 'Save' }));

    await waitFor(() => expect(onChanged).toHaveBeenCalledTimes(1));
    const saveCall = fetchMock.mock.calls.find(([input]) => String(input).startsWith('/api/todos/verification/fixture'));
    expect(JSON.parse(String(saveCall?.[1]?.body))).toEqual({ ref: 'todo-1', fixture: edited, format: 'yaml' });
  });

  it('switches an untouched fixture to markdown, and asks before discarding an edited one', async () => {
    const confirm = vi.fn(() => false);
    vi.stubGlobal('confirm', confirm);
    render(<TodoVerification dir="/workspace" todo={yamlTodo} onChanged={() => {}} attempts={null} />, {
      wrapper: queryTestWrapper(),
    });
    await waitFor(() => expect(yamlEditorCalls.props.at(-1)).toBeDefined());

    act(() => yamlEditorCalls.props.at(-1)?.onChange('kind: Fixture\nsteps: []\n# edited\n'));
    fireEvent.click(screen.getByRole('button', { name: 'Markdown' }));
    expect(confirm).toHaveBeenCalledTimes(1);
    expect(screen.queryByTestId('fixture-editor')).toBeNull();

    act(() => yamlEditorCalls.props.at(-1)?.onChange(yamlDocument));
    fireEvent.click(screen.getByRole('button', { name: 'Markdown' }));
    expect(confirm).toHaveBeenCalledTimes(1);
    expect(fixtureEditorCalls.props.at(-1)?.value).toBe('');
    expect(screen.getByRole('button', { name: /add from body/i })).toBeTruthy();
  });

  it('passes the Gavel fixture fence types to the editor menu', async () => {
    render(
      <TodoVerification
        dir="/workspace"
        todo={todo}
        onChanged={() => {}}
        attempts={null}
      />,
      { wrapper: queryTestWrapper() },
    );

    await waitFor(() => {
      expect(fixtureEditorCalls.props.at(-1)?.allowedFences).toEqual([
        { info: 'yaml test', label: 'test', description: 'Gavel test options' },
        { info: 'yaml lint', label: 'lint', description: 'Gavel lint options' },
        { info: 'ai', label: 'ai', description: 'Reviewer instructions' },
        { info: 'exec', label: 'exec', description: 'Shell command or script' },
        { info: 'bash', label: 'bash', description: 'Bash command block' },
        { info: 'yaml pull_request', label: 'pull_request', description: 'Pull request status checks' },
      ]);
    });
  });

  it('passes fixture schemas from the schema endpoint to the editor', async () => {
    render(
      <TodoVerification
        dir="/workspace"
        todo={todo}
        onChanged={() => {}}
        attempts={null}
      />,
      { wrapper: queryTestWrapper() },
    );

    await waitFor(() => {
      expect(fixtureEditorCalls.props.at(-1)?.schemas).toEqual({
        test: testSchema,
        'yaml test': testSchema,
        lint: lintSchema,
        'yaml lint': lintSchema,
      });
    });
  });

  it('reuses the cached verification schema after remount', async () => {
    const fetchMock = mockSchemaFetch();
    const wrapper = queryTestWrapper();
    const first = render(
      <TodoVerification dir="/workspace" todo={todo} onChanged={() => {}} attempts={null} />,
      { wrapper },
    );
    await waitFor(() => expect(fixtureEditorCalls.props.at(-1)?.schemas?.test).toEqual(testSchema));
    first.unmount();

    render(
      <TodoVerification dir="/workspace" todo={todo} onChanged={() => {}} attempts={null} />,
      { wrapper },
    );
    await waitFor(() => expect(fixtureEditorCalls.props.at(-1)?.schemas?.test).toEqual(testSchema));

    expect(fetchMock.mock.calls.filter(([input]) => String(input) === '/api/todos/verification/schema')).toHaveLength(1);
  });

  it('puts its actions in the header when given a place there, and in the toolbar otherwise', async () => {
    const slot = document.createElement('div');
    const runAction = () => <Button>Verify</Button>;
    const show = (actionsSlot: HTMLElement | null) => <TodoVerification dir="/workspace" todo={todo} onChanged={() => {}} attempts={null} actionsSlot={actionsSlot} runAction={runAction} />;
    const { container, rerender } = render(show(slot), { wrapper: queryTestWrapper() });
    expect([...slot.querySelectorAll('button')].map(button => button.textContent)).toEqual(['Add from body', 'Save', 'Verify']);
    expect(container.textContent).not.toContain('Verify');
    rerender(show(null));
    expect([slot.childElementCount, screen.getAllByRole('button', { name: 'Verify' }).length]).toEqual([0, 1]);
  });

  it('neither saves nor runs while a step is not valid YAML, and asks before leaving it', async () => {
    const confirm = vi.fn(() => false);
    vi.stubGlobal('confirm', confirm);
    vi.stubGlobal('fetch', vi.fn(async () => ({ ok: true, json: async () => ({ fences: {} }), text: async () => '' })));
    let save: () => Promise<boolean> = async () => true;
    const onInvalidStep = vi.fn();
    render(<TodoVerification dir="/workspace" todo={{ ...todo, verificationFormat: 'yaml', verificationYaml: 'kind: Fixture' }} onChanged={() => {}} attempts={null} onInvalidStep={onInvalidStep} runAction={given => { save = given; return null; }} />, { wrapper: queryTestWrapper() });
    await screen.findByTestId('yaml-editor');
    act(() => yamlEditorCalls.props.at(-1)?.onInvalidStep?.(true));
    let saved;
    await act(async () => { saved = await save(); });
    expect([saved, screen.getByRole('alert').textContent]).toEqual([false, 'Not saved or run: a step’s YAML is not valid yet.']);
    fireEvent.click(screen.getByRole('button', { name: 'Markdown' }));
    expect([confirm.mock.calls.length, screen.queryByTestId('yaml-editor') !== null]).toEqual([1, true]);
    act(() => yamlEditorCalls.props.at(-1)?.onInvalidStep?.(false));
    expect(onInvalidStep.mock.calls).toEqual([[true], [false]]);
    await act(async () => { saved = await save(); });
    expect([saved, screen.queryByRole('alert')]).toEqual([true, null]);
  });

  it('refuses verification if step YAML becomes invalid during the save', async () => {
    let complete!: (response: Response) => void;
    const pending = new Promise<Response>(resolve => { complete = resolve; });
    vi.stubGlobal('fetch', vi.fn((input: RequestInfo | URL) => String(input).startsWith('/api/todos/verification/fixture')
      ? pending : Promise.resolve(Response.json({ fences: {} }))));
    let save!: () => Promise<boolean>;
    const item = { ...todo, verificationFormat: 'yaml' as const, verificationYaml: 'kind: Fixture' };
    render(<TodoVerification dir="/workspace" todo={item} onChanged={() => {}} attempts={null} runAction={given => { save = given; return null; }} />, { wrapper: queryTestWrapper() });
    await screen.findByTestId('yaml-editor');
    act(() => yamlEditorCalls.props.at(-1)!.onChange(yamlDocument));
    let saving!: Promise<boolean>;
    await act(async () => { saving = save(); });
    act(() => yamlEditorCalls.props.at(-1)!.onInvalidStep!(true));
    await act(async () => {
      complete(Response.json({ ...item, verificationYaml: yamlDocument }));
      expect(await saving).toBe(false);
    });
    expect(screen.getByRole('alert').textContent).toContain('Not saved or run');
  });

  it('saves unsaved edits before a run, and says when it could not', async () => {
    let ok = true;
    const saves: string[] = [];
    vi.stubGlobal('fetch', vi.fn(async (input: RequestInfo | URL, init?: RequestInit) => {
      if (!String(input).startsWith('/api/todos/verification/fixture')) return { ok: true, json: async () => ({ fences: {} }), text: async (): Promise<string> => '' };
      saves.push(JSON.parse(String(init?.body)).fixture);
      const body = ok ? { ...todo, verificationMarkdown: saves.at(-1) } : { error: 'version conflict' };
      return { ok, status: ok ? 200 : 409, json: async () => body, text: async () => JSON.stringify(body) };
    }));
    let save: () => Promise<boolean> = async () => false;
    render(<TodoVerification dir="/workspace" todo={todo} onChanged={() => {}} attempts={null} runAction={given => { save = given; return null; }} />, { wrapper: queryTestWrapper() });
    const saved = async () => { let result; await act(async () => { result = await save(); }); return result; };
    expect([await saved(), saves]).toEqual([true, []]);

    act(() => fixtureEditorCalls.props.at(-1)?.onChange('### command: smoke'));
    expect([await saved(), saves]).toEqual([true, ['### command: smoke']]);
    ok = false;
    expect(await saved()).toBe(false);
    expect(await screen.findByText(/Definition of done save failed.*version conflict/)).toBeTruthy();
  });
});
