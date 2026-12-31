import type React from 'react';
import { Button } from '@flanksource/clicky-ui/components';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { act, fireEvent, render, screen, waitFor } from '@testing-library/react';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import type { FixtureEditorProps } from '@flanksource/clicky-ui/data';
import type { TodoItem, TodoSessionDetailResponse } from '../../types';
import { TodoVerification } from './TodoVerification';
import { queryTestWrapper } from './queryTestWrapper';
import { todoQueryKeys } from './todoQueries';
import { setAuthMode } from '../../query';
import { runUsage } from './runUsageFixture';

const fixtureEditorCalls = vi.hoisted(() => ({
  props: [] as FixtureEditorProps[],
}));

vi.mock('@flanksource/clicky-ui/data', () => ({
  debugCaptureHeaders: () => ({}),
  FixtureEditor: (props: FixtureEditorProps) => {
    fixtureEditorCalls.props.push(props);
    return <div data-testid="fixture-editor" />;
  },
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

type YamlEditorProps = { todoRef: string; value: string; onChange: (value: string) => void; schema: unknown; schemaError?: string };

const yamlEditorCalls = vi.hoisted(() => ({
  props: [] as YamlEditorProps[],
}));

vi.mock('./VerificationYamlEditor', () => ({
  default: (props: YamlEditorProps) => {
    yamlEditorCalls.props.push(props);
    return <div data-testid="yaml-editor" />;
  },
}));

vi.mock('@flanksource/clicky-ui/chat', () => ({
  ModelSelector: () => null,
  providerIcon: () => (props: React.SVGProps<SVGSVGElement>) => <svg {...props} />,
}));

vi.mock('@flanksource/clicky-ui/ai', () => ({
  effortOptionsForModel: (_model: unknown, fallback: string[]) => fallback,
  familiesFromRuntimeCatalog: () => [{
    id: 'codex',
    label: 'Codex',
    provider: 'openai',
    modes: [{ id: 'agent', label: 'Agent', defaultModel: 'gpt-5.6-sol' }],
  }],
  promptRuntimeValueToPayload: (value: unknown) => ({ spec: value }),
  reconcileModelCapabilities: (value: unknown) => value,
  runtimeSpecFields: () => [],
  RuntimeBar: ({ ariaLabel }: { ariaLabel?: string }) => <Button type="button" aria-label={ariaLabel}>Runtime</Button>,
  SpecRuntimeEditor: () => <div>Verification runtime editor</div>,
  OrderedPresetSelect: () => null,
  workspacesFromSandboxCatalog: () => [],
}));

vi.mock('@flanksource/clicky-ui/icons', async (importOriginal) => ({
  ...(await importOriginal<object>()),
  UiBeaker: (props: React.SVGProps<SVGSVGElement>) => <svg {...props} />,
  UiCopy: (props: React.SVGProps<SVGSVGElement>) => <svg {...props} />,
}));

vi.mock('./AcceptanceCriteria', () => ({
  AcceptanceCriteria: () => <div data-testid="acceptance-criteria" />,
}));

vi.mock('./TodoVerificationAttempts', () => ({
  TodoVerificationAttempts: ({ detail }: { detail: TodoSessionDetailResponse | null }) => (
    <div data-testid="verification-attempts">{detail ? `${detail.attempts.length} attempts` : 'loading'}</div>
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
const verificationRunContext = {
  defaultMode: 'agent',
  defaultProvider: 'openai',
  efforts: ['low', 'medium', 'high'],
  tools: [],
  lifecycle: { steps: [{ name: 'verify', label: 'Verify', prompt: 'verify', readOnly: false }] },
  runtimes: [{
    family: 'codex',
    provider: 'openai',
    catalogPrefix: 'openai',
    modes: [{ mode: 'agent', schema: { type: 'object' }, defaultModel: 'gpt-5.6-sol' }],
  }],
  models: [{
    id: 'gpt-5.6-sol',
    provider: 'openai',
    label: 'GPT-5.6 Sol',
    reasoning: true,
    configured: true,
    runtime: { model: 'gpt-5.6-sol' },
  }],
  modes: [{
    id: 'agent',
    label: 'Codex Agent',
    provider: 'openai',
    agent: 'codex',
    defaultModel: 'gpt-5.6-sol',
    driver: 'agent',
    mechanisms: [{ value: 'agent', label: 'Agent', driver: 'agent' }],
    models: [{ id: 'gpt-5.6-sol', provider: 'openai', label: 'GPT-5.6 Sol', reasoning: true, configured: true }],
    configured: true,
  }],
};

function mockSchemaFetch() {
  const fetchMock = vi.fn(async (input: RequestInfo | URL) => {
    if (String(input) === '/api/todos/run/context?dir=%2Fworkspace') {
      return {
        ok: true,
        json: async () => verificationRunContext,
        text: async (): Promise<string> => '',
      };
    }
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

  it('saves the edited YAML document with its format', async () => {
    const edited = 'kind: Fixture\nsteps:\n  - exec: make test\n';
    const fetchMock = vi.fn(async (input: RequestInfo | URL, _init?: RequestInit) => {
      const url = String(input);
      const body: unknown = url.startsWith('/api/todos/verification/fixture')
        ? { ...yamlTodo, verificationYaml: edited }
        : url.startsWith('/api/todos/run/context') ? verificationRunContext : { document: documentSchema };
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

  it('saves a dirty fixture before running the shared verification endpoint', async () => {
    const updatedTodo = { ...todo, verificationMarkdown: '### command: smoke' };
    const onChanged = vi.fn();
    const client = new QueryClient({ defaultOptions: { queries: { retry: false } } });
    const invalidateQueries = vi.spyOn(client, 'invalidateQueries');
    const fetchMock = vi.fn(async (input: RequestInfo | URL, init?: RequestInit) => {
      const url = String(input);
      if (url === '/api/todos/verification/schema') {
        return { ok: true, json: async () => ({ fences: {} }), text: async (): Promise<string> => '' };
      }
      if (url === '/api/todos/run/context?dir=%2Fworkspace') {
        return { ok: true, json: async () => verificationRunContext, text: async (): Promise<string> => '' };
      }
      if (url.startsWith('/api/todos/verification/fixture')) {
        expect(init?.method).toBe('POST');
        return { ok: true, json: async () => updatedTodo, text: async (): Promise<string> => '' };
      }
      if (url.startsWith('/api/todos/run?')) {
        expect(init?.method).toBe('POST');
        return {
          ok: true,
          json: async () => ({
            status: 'started',
            ref: 'todo-1',
            dir: '/workspace',
            step: 'verify',
            timeout: '0s',
            commit: false,
            message: 'Verification started',
          }),
          text: async (): Promise<string> => '',
        };
      }
      throw new Error(`unexpected fetch ${url}`);
    });
    vi.stubGlobal('fetch', fetchMock);
    localStorage.setItem(
      'gavel.pr-ui.promptRunChoices.v2',
      JSON.stringify({
        verification: {
          last: { spec: { mode: 'agent', model: 'gpt-5.6-sol', effort: 'high' } },
          recent: [],
        },
      }),
    );

    const attempts: TodoSessionDetailResponse = {
      attempts: [
        {
          promptRunId: 'run-1',
          ordinal: 1, usage: runUsage(),
          step: 'verify',
          requested: {},
          resolved: {},
          status: 'succeeded',
          processActive: false,
          state: 'succeeded',
          phase: 'done',
          queuedAt: '2026-07-30T09:00:00Z',
          admissionSessionId: 'admission-1',
          createdAt: '2026-07-30T09:00:00Z',
          updatedAt: '2026-07-30T09:01:00Z',
          resultJson: { definitionOfDone: { ran: true, passed: true } },
          verification: null,
        },
      ],
    };
    render(<TodoVerification dir="/workspace" todo={todo} onChanged={onChanged} attempts={attempts} />, {
      wrapper: ({ children }) => <QueryClientProvider client={client}>{children}</QueryClientProvider>,
    });
    await waitFor(() => expect(fixtureEditorCalls.props.at(-1)).toBeDefined());
    act(() => fixtureEditorCalls.props.at(-1)?.onChange('### command: smoke'));
    fireEvent.click(screen.getByRole('button', { name: /^run verification$/i }));

    // onChanged fires once, from the fixture save — the shared /api/todos/run
    // endpoint answers a bare run status, not an updated todo, so the attempt
    // list (invalidated below) is the only place a fresh verdict shows up.
    await waitFor(() => expect(onChanged).toHaveBeenCalledTimes(1));
    expect(screen.queryByText('Verification passed')).toBeNull();
    expect(screen.getByTestId('verification-attempts').textContent).toBe('1 attempts');
    const mutationURLs = fetchMock.mock.calls
      .map(call => String(call[0]))
      .filter(url => url.startsWith('/api/todos/verification/fixture') || url.startsWith('/api/todos/run?'));
    expect(mutationURLs[0]).toContain('/api/todos/verification/fixture');
    expect(mutationURLs[1]).toContain('/api/todos/run?');
    const saveCall = fetchMock.mock.calls.find(call => String(call[0]).startsWith('/api/todos/verification/fixture'));
    expect(JSON.parse(String(saveCall?.[1]?.body))).toEqual({ ref: 'todo-1', fixture: '### command: smoke', format: 'markdown' });
    const runCall = fetchMock.mock.calls.find(call => String(call[0]).startsWith('/api/todos/run?'));
    expect(JSON.parse(String(runCall?.[1]?.body))).toMatchObject({
      ref: 'todo-1',
      step: 'verify',
      spec: { model: 'gpt-5.6-sol', effort: 'high' },
    });
    await act(async () => {
      fireEvent.click(screen.getByRole('button', { name: 'Advanced' }));
    });
    expect(screen.getByText('Verification runtime editor')).toBeTruthy();
    expect(onChanged).toHaveBeenCalledTimes(1);
    // The literal listingKey('todos'): importing cacheListings here loads clicky-ui's real hooks entry ahead
    // of this file's '@flanksource/clicky-ui/data' mock and the editor mock is then never used.
    expect(invalidateQueries).toHaveBeenCalledWith({ queryKey: ['cache-resource', '/api/cache-data', 'todos'] });
    expect(invalidateQueries).toHaveBeenCalledWith({
      queryKey: todoQueryKeys.sessionDetail('/workspace', 'todo-1'),
    });
    expect(client.getQueryState(todoQueryKeys.verificationSchema())?.isInvalidated).toBe(false);
  });

  // The shared /api/todos/run endpoint rejects a verify step with nothing to
  // check as an HTTP error rather than a soft 200 — there is no prompt run to
  // record, so the banner is the only place this can be seen.
  it('runs a hosted organization\'s verification with no runtime of its own', async () => {
    setAuthMode('clerk', vi.fn());
    try {
      const fetchMock = vi.fn(async (input: RequestInfo | URL) => {
        const url = String(input);
        if (url === '/api/todos/verification/schema') return { ok: true, json: async () => ({ fences: {} }), text: async (): Promise<string> => '' };
        if (url === '/api/todos/run/context?dir=%2Fworkspace') return { ok: true, json: async () => verificationRunContext, text: async (): Promise<string> => '' };
        if (url.startsWith('/api/todos/run?')) {
          return { ok: true, json: async () => ({ status: 'started', ref: 'todo-1', dir: '/workspace', step: 'verify', timeout: '0s', commit: false }), text: async (): Promise<string> => '' };
        }
        throw new Error(`unexpected fetch ${url}`);
      });
      vi.stubGlobal('fetch', fetchMock);
      localStorage.setItem('gavel.pr-ui.promptRunChoices.v2', JSON.stringify({
        verification: { last: { spec: { mode: 'agent', model: 'gpt-5.6-sol', effort: 'high' } }, recent: [] },
      }));
      render(<TodoVerification dir="/workspace" todo={todo} onChanged={() => {}} attempts={null} />, { wrapper: queryTestWrapper() });
      const run = await screen.findByRole('button', { name: /^run verification$/i });
      await waitFor(() => expect((run as HTMLButtonElement).disabled).toBe(false));
      fireEvent.click(run);

      await waitFor(() => expect(fetchMock.mock.calls.some(call => String(call[0]).startsWith('/api/todos/run?'))).toBe(true));
      const runCall = fetchMock.mock.calls.find(call => String(call[0]).startsWith('/api/todos/run?')) as unknown as [string, RequestInit];
      const body = JSON.parse(String(runCall[1].body));
      expect(body.step).toBe('verify');
      expect(body.spec).toEqual({ effort: 'high' });
    } finally {
      setAuthMode('none', vi.fn());
    }
  });

  it('surfaces a pre-execution verification error in the banner', async () => {
    const fetchMock = vi.fn(async (input: RequestInfo | URL) => {
      const url = String(input);
      if (url === '/api/todos/verification/schema') {
        return { ok: true, json: async () => ({ fences: {} }), text: async (): Promise<string> => '' };
      }
      if (url === '/api/todos/run/context?dir=%2Fworkspace') {
        return { ok: true, json: async () => verificationRunContext, text: async (): Promise<string> => '' };
      }
      if (url.startsWith('/api/todos/run?')) {
        return {
          ok: false,
          status: 422,
          json: async () => ({ error: 'no verification fixture, acceptance criteria, or configured checks' }),
          text: async () => JSON.stringify({ error: 'no verification fixture, acceptance criteria, or configured checks' }),
        };
      }
      throw new Error(`unexpected fetch ${url}`);
    });
    vi.stubGlobal('fetch', fetchMock);

    render(<TodoVerification dir="/workspace" todo={todo} onChanged={() => {}} attempts={{ attempts: [] }} />, {
      wrapper: queryTestWrapper(),
    });
    await waitFor(() => expect(fixtureEditorCalls.props.at(-1)).toBeDefined());
    fireEvent.click(screen.getByRole('button', { name: /^run verification$/i }));

    expect(await screen.findByText(/verification run failed.*no verification fixture/i)).toBeTruthy();
  });

  it('surfaces verification request failures with action context', async () => {
    vi.stubGlobal('fetch', vi.fn(async (input: RequestInfo | URL) => {
      const url = String(input);
      if (url === '/api/todos/verification/schema') {
        return { ok: true, json: async () => ({ fences: {} }), text: async (): Promise<string> => '' };
      }
      if (url === '/api/todos/run/context?dir=%2Fworkspace') {
        return { ok: true, json: async () => verificationRunContext, text: async (): Promise<string> => '' };
      }
      if (url.startsWith('/api/todos/run?')) {
        return {
          ok: false,
          status: 409,
          json: async () => ({ error: 'verification is already running' }),
          text: async () => JSON.stringify({ error: 'verification is already running' }),
        };
      }
      throw new Error(`unexpected fetch ${url}`);
    }));
    render(<TodoVerification dir="/workspace" todo={todo} onChanged={() => {}} attempts={{ attempts: [] }} />, {
      wrapper: queryTestWrapper(),
    });
    await waitFor(() => expect(fixtureEditorCalls.props.at(-1)).toBeDefined());

    fireEvent.click(screen.getByRole('button', { name: /^run verification$/i }));

    expect(await screen.findByText(/verification run failed.*verification is already running/i)).toBeTruthy();
  });
});
