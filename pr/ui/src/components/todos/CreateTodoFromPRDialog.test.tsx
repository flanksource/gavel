import type React from 'react';
import { createContext, useContext, useState } from 'react';
import { act, fireEvent, render as rtlRender, screen, waitFor, type RenderOptions } from '@testing-library/react';
import { afterEach, describe, expect, it, vi } from 'vitest';
import { setAuthMode } from '../../query';
import type { PRDetail, PRItem, Project } from '../../types';
import { CreateTodoFromPRDialog as PRTodoForm } from './CreateTodoFromPRDialog';
import { queryTestWrapper, queryToastTestWrapper } from './queryTestWrapper';
import { Button, ModalProvider, useModal } from '@flanksource/clicky-ui/components';
import { prTodoForms } from './HostedPRTodoDialog';
import { newPRTodoFormKey } from './prTodoDraft';
import { CREATE_RUNTIME, CREATE_RUNTIME_CONTEXT } from './createRuntimeTestHelpers';

const viewport = vi.hoisted(() => ({ mobile: false }));
vi.mock('../../useIsMobile', () => ({ useIsMobile: () => viewport.mobile }));

vi.mock('./run', async importOriginal => ({
  ...await importOriginal<typeof import('./run')>(),
  useTodoRunContext: () => ({ context: CREATE_RUNTIME_CONTEXT, loading: false, error: '' }),
}));
interface TitleRun {
  prompt?: string;
  onSuccess?: (summary: { success: boolean; structuredOutput?: Record<string, unknown> }) => void;
}
const titleRun = vi.hoisted(() => ({
  start: vi.fn(),
  state: { status: 'idle' } as { status: string; error?: string },
  options: {} as TitleRun,
}));
vi.mock('../promptRun', () => ({
  usePromptRun: (options: TitleRun) => {
    titleRun.options = options;
    return { state: titleRun.state, active: titleRun.state.status === 'running', start: titleRun.start };
  },
}));
vi.mock('./TodoRunActionButton', async () =>({ TodoRunRuntimeBar: (await import('./createRuntimeTestHelpers')).CreateRuntimeBarStub }));

function render(ui: React.ReactElement, options?: RenderOptions) {
  return rtlRender(ui, { wrapper: queryTestWrapper(), ...options });
}

function CreateTodoFromPRDialog({ open, onClose, onCreated, ...props }: Omit<React.ComponentProps<typeof PRTodoForm>, 'hosted' | 'onResult'> & {
  open: boolean;
  onClose: () => void;
  onCreated?: () => void;
}) {
  const [error, setError] = useState<string>();
  return <PRTodoForm {...props} hosted={{
    initialDraft: {},
    modalProps: { open, onClose, title: 'New todo from PR', error },
    submit: async ({ request, onSuccess }) => {
      const result = await request(() => {});
      if (result.status === 'success') await onSuccess?.(result.value);
      else setError(result.error);
    },
  }} onResult={() => onCreated?.()} />;
}

interface Selection {
  isSelected: (key: string) => boolean;
  toggle: (key: string) => void;
}

const SelectionContext = createContext<Selection | null>(null);

vi.mock('@flanksource/clicky-ui/components', async importOriginal => ({
  ...await importOriginal<typeof import('@flanksource/clicky-ui/components')>(),
  // oxlint-disable-next-line clicky-ui/prefer-clicky-components -- test mock for the Clicky Button itself.
  Button: ({ children, loading: _loading, ...props }: React.ButtonHTMLAttributes<HTMLButtonElement> & { loading?: boolean }) => <button {...props}>{children}</button>,
  Combobox: ({
    options,
    value,
    onChange,
  }: {
    options: Array<{ value: string; label: string }>;
    value: string[];
    onChange: (value: string[]) => void;
  }) => (
    // oxlint-disable-next-line clicky-ui/prefer-clicky-components -- test mock for the Clicky Combobox itself.
    <select
      multiple
      value={value}
      onChange={event => onChange(Array.from(event.currentTarget.selectedOptions, option => option.value))}
    >
      {options.map(option => <option key={option.value} value={option.value}>{option.label}</option>)}
    </select>
  ),
  Field: ({ label, helper, children }: { label: string; helper?: React.ReactNode; children: React.ReactNode }) => <><label>{label}{children}</label>{helper}</>,
  ListMenu: ({ children, selection }: { children: React.ReactNode; selection: Selection }) => (
    <SelectionContext.Provider value={selection}>{children}</SelectionContext.Provider>
  ),
  ListMenuHeader: ({ children }: { children: React.ReactNode }) => <div>{children}</div>,
  ListMenuItem: ({ children, itemKey, onClick }: { children: React.ReactNode; itemKey: string; onClick?: () => void }) => {
    const selection = useContext(SelectionContext);
    if (!selection) throw new Error('ListMenuItem requires selection context');
    return (
      <div>
        <input
          type="checkbox"
          aria-label={`Include ${itemKey}`}
          checked={selection.isSelected(itemKey)}
          onChange={() => selection.toggle(itemKey)}
        />
        {/* oxlint-disable-next-line clicky-ui/prefer-clicky-components -- test mock for the Clicky ListMenuItem itself. */}
        <button type="button" onClick={onClick}>{children}</button>
      </div>
    );
  },
  Modal: ({ open, minimized, title, children, footer, error }: { open: boolean; minimized?: boolean; title: string; children: React.ReactNode; footer?: React.ReactNode; error?: React.ReactNode }) => open && !minimized ? <section aria-label={title}>{children}{error && <div role="alert">{error}</div>}{footer}</section> : null,
  // oxlint-disable-next-line clicky-ui/prefer-clicky-components -- test mock for the Clicky Select itself.
  Select: (props: React.SelectHTMLAttributes<HTMLSelectElement>) => <select {...props} />,
  SplitPane: ({ left, right }: { left: React.ReactNode; right: React.ReactNode }) => <div>{left}{right}</div>,
  useListMenuSelection: ({
    selectedKeys,
    onSelectionChange,
  }: {
    keys: string[];
    selectedKeys: string[];
    onSelectionChange: (keys: string[]) => void;
  }) => ({
    isSelected: (key: string) => selectedKeys.includes(key),
    toggle: (key: string) => onSelectionChange(
      selectedKeys.includes(key)
        ? selectedKeys.filter(selected => selected !== key)
        : [...selectedKeys, key],
    ),
  }),
}));

vi.mock('@flanksource/clicky-ui/icons', async importOriginal => ({
  ...await importOriginal<typeof import('@flanksource/clicky-ui/icons')>(),
  UiBeaker: () => <span />,
  UiComment: () => <span />,
  UiError: () => <span />,
  UiGitMerge: () => <span />,
  UiLinkExternal: () => <span />,
  UiPass: () => <span />,
  UiWarningTriangle: () => <span />,
}));

vi.mock('../Markdown', () => ({
  Markdown: ({ text }: { text: string }) => <span>{text}</span>,
}));

vi.mock('../Avatar', () => ({
  Avatar: () => <span />,
}));

vi.mock('./newTodoSteps', () => ({
  useNewTodoSteps: () => ({ data: [{ name: 'triage.new', label: 'Triage new', prompt: 'triage-new', auxiliary: true }], isPending: false, error: null }),
}));

afterEach(() => {
  viewport.mobile = false;
  titleRun.start.mockReset();
  titleRun.state = { status: 'idle' };
  setAuthMode('none');
  window.sessionStorage.clear();
  vi.unstubAllGlobals();
  vi.restoreAllMocks();
});

const pr: PRItem = {
  number: 17,
  title: 'Keep PR failure context',
  author: 'octocat',
  repo: 'acme/widget',
  source: 'failure-details',
  target: 'main',
  state: 'OPEN',
  isDraft: false,
  url: 'https://github.com/acme/widget/pull/17',
  updatedAt: '2026-07-26T12:00:00Z',
  checkStatus: {
    passed: 0,
    failed: 1,
    running: 0,
    pending: 0,
    failures: [{
      name: 'unit-tests',
      failedSteps: ['Run tests'],
      logTail: 'check log must stay out of the body',
    }],
  },
};

const detail: PRDetail = {
  gavelResults: [{
    artifactId: 101,
    artifactUrl: 'https://example.test/artifacts/101',
    testsPassed: 10,
    testsFailed: 1,
    testsSkipped: 0,
    testsTotal: 11,
    lintViolations: 1,
    lintLinters: 1,
    hasBench: false,
    failures: [{
      suite: ['storage'],
      name: 'saves records',
      file: 'pkg/store/save_test.go',
      line: 41,
      failed: true,
      message: 'expected record to persist',
      stderr: 'stderr: persistence failed',
    }],
    lint: [{
      linter: 'golangci-lint',
      success: false,
      duration: 0,
      violations: [{
        rule: { method: 'errcheck' },
        file: 'pkg/store/save.go',
        line: 23,
        message: 'return value is not checked',
      }],
    }],
  }],
  comments: [{
    id: 901,
    body: 'Please keep the public API stable.\n\n## Verification\n\nSee the linked review.',
    author: 'reviewer',
    url: 'https://github.com/acme/widget/pull/17#discussion_r901',
    createdAt: '2026-07-26T12:30:00Z',
  }],
};

const workspaces: Project[] = [{
  name: 'gavel',
  dir: '/work/gavel',
  repos: ['acme/widget'],
}];

function createdResponse() {
  return {
    ok: true,
    json: async () => ({
      todo: {
        ref: 'todo/123',
        title: 'Address feedback on acme/widget#17',
        status: 'pending',
        priority: 'medium',
        criteria: [],
      },
    }),
  } as Response;
}

describe('CreateTodoFromPRDialog title suggestion', () => {
  const dialog = (props: { pr?: PRItem; detail?: PRDetail | null } = {}) =>
    <CreateTodoFromPRDialog open onClose={vi.fn()} pr={pr} detail={detail} workspaces={workspaces} {...props} />;
  const title = () => screen.getByLabelText<HTMLInputElement>('Title').value;
  const suggest = (structuredOutput?: Record<string, unknown>) =>
    act(() => titleRun.options.onSuccess?.({ success: true, structuredOutput }));

  it('asks once the detail arrives, from the preselected signals, and fills in the answer', () => {
    const { rerender } = render(dialog({ detail: null }));
    expect(titleRun.start).not.toHaveBeenCalled();
    rerender(dialog());
    rerender(dialog({ detail: { ...detail } }));
    expect(titleRun.options.prompt).toBe('todos-pr-title');
    expect(titleRun.start.mock.calls).toEqual([[{
      prTitle: 'Keep PR failure context',
      signals: [
        'Test `storage › saves records` passes\nexpected record to persist',
        'Resolve golangci-lint (errcheck) violation at pkg/store/save.go:23\nreturn value is not checked',
        'CI check "unit-tests" passes\ncheck log must stay out of the body',
      ],
    }]]);
    expect(title()).toBe('Address feedback on acme/widget#17');
    suggest({ title: ' Persist saved records ' });
    expect(title()).toBe('Persist saved records');
  });

  it('waits for failures before choosing signals from a PR with comments and no check summary', () => {
    const item = { ...pr, checkStatus: undefined };
    const { rerender } = render(dialog({ pr: item, detail: { comments: detail.comments } }));
    expect(titleRun.start).not.toHaveBeenCalled();
    rerender(dialog({ pr: item, detail: { comments: detail.comments, gavelResults: detail.gavelResults } }));
    expect(titleRun.start).toHaveBeenCalledExactlyOnceWith({
      prTitle: item.title,
      signals: [
        'Test `storage › saves records` passes\nexpected record to persist',
        'Resolve golangci-lint (errcheck) violation at pkg/store/save.go:23\nreturn value is not checked',
      ],
    });
  });

  it('keeps the default title when detail loading fails', () => {
    render(dialog({ detail: { ...detail, error: 'Connection lost' } }));
    expect(titleRun.start).not.toHaveBeenCalled();
    expect(title()).toBe('Address feedback on acme/widget#17');
  });

  it('asks from the review comments when the PR has nothing else', () => {
    render(dialog({ pr: { ...pr, checkStatus: undefined }, detail: { comments: detail.comments, gavelResults: [] } }));
    const [{ signals }] = titleRun.start.mock.calls[0] as [{ signals: string[] }];
    expect(signals).toHaveLength(1);
    expect(signals[0]).toContain('Please keep the public API stable.');
  });

  it('keeps a title the user typed or took from a preset', () => {
    render(dialog());
    fireEvent.change(screen.getByLabelText('Title'), { target: { value: 'My title' } });
    suggest({ title: 'Persist saved records' });
    expect(title()).toBe('My title');
    fireEvent.click(screen.getByRole('button', { name: 'Fix failing tests' }));
    suggest({ title: 'Persist saved records' });
    expect(title()).toBe('Fix failing tests in acme/widget#17');
  });

  it('shows progress and failures without losing the default title', () => {
    titleRun.state = { status: 'running' };
    const { rerender } = render(dialog());
    expect(screen.getByText('Suggesting a title…')).toBeTruthy();
    titleRun.state = { status: 'failed', error: 'no API key for openai' };
    rerender(dialog());
    expect(screen.getByText('no API key for openai')).toBeTruthy();
    titleRun.state = { status: 'idle' };
    suggest({});
    expect(screen.getByText('The title suggestion returned no title.')).toBeTruthy();
    expect(title()).toBe('Address feedback on acme/widget#17');
  });

  it('does not ask on a hosted dashboard, which runs no library prompts', () => {
    setAuthMode('clerk');
    render(dialog());
    expect(titleRun.start).not.toHaveBeenCalled();
  });
});

describe('CreateTodoFromPRDialog', () => {
  it('recovers the submitted PR todo draft after reload without creating another todo', async () => {
    const fetchMock = vi.fn(() => new Promise<Response>(() => {}));
    vi.stubGlobal('fetch', fetchMock);
    const modal = <HostedTestDialog />;
    const first = render(modal, { wrapper: queryToastTestWrapper() });
    fireEvent.click(screen.getByRole('button', { name: 'New todo' }));
    fireEvent.change(screen.getByLabelText('Title'), { target: { value: 'Repair the failing check' } });
    fireEvent.change(screen.getByLabelText('Notes'), { target: { value: 'Keep the public API stable.' } });
    fireEvent.click(screen.getByRole('button', { name: 'Add todo' }));
    expect(screen.getByRole('status').textContent).toContain('Submitting');
    await waitFor(() => expect(fetchMock).toHaveBeenCalledOnce());
    first.unmount();
    render(modal, { wrapper: queryToastTestWrapper() });
    fireEvent.click(screen.getByRole('button', { name: 'Restore draft' }));
    expect(screen.getByLabelText<HTMLInputElement>('Title').value).toBe('Repair the failing check');
    expect(screen.getByLabelText<HTMLTextAreaElement>('Notes').value).toBe('Keep the public API stable.');
    expect(screen.getByText(/Submission outcome unknown/)).toBeTruthy();
    expect(fetchMock).toHaveBeenCalledOnce();
  });

  it('offers recovery for the saved PR todo without another create', async () => {
    const fetchMock = vi.fn(async () => ({ ok: true, json: async () => ({ todo: { ref: 'saved-pr', title: 'Repair parser' }, run: { status: 'failed', error: 'Admission unavailable' } }) }));
    vi.stubGlobal('fetch', fetchMock);
    render(<HostedTestDialog />, { wrapper: queryToastTestWrapper() });
    fireEvent.click(screen.getByRole('button', { name: 'New todo' }));
    fireEvent.change(screen.getByLabelText('Run after creation'), { target: { value: 'triage.new' } });
    fireEvent.click(screen.getByRole('button', { name: 'Add todo' }));
    expect(await screen.findByRole('button', { name: 'Retry triage.new' })).toBeTruthy();
    expect(screen.queryByRole('button', { name: 'Create another' })).toBeNull();
    expect(fetchMock).toHaveBeenCalledOnce();
  });

  it('reports a successful creation with a link without reopening the form', async () => {
    vi.stubGlobal('fetch', vi.fn(async () => createdResponse()));
    render(<HostedTestDialog />, { wrapper: queryToastTestWrapper() });
    fireEvent.click(screen.getByRole('button', { name: 'New todo' }));
    fireEvent.click(screen.getByRole('button', { name: 'Add todo' }));
    expect((await screen.findByRole('link', { name: 'Open todo' })).getAttribute('href')).toBe('/todos/todo/123');
    expect(screen.queryByLabelText('Title')).toBeNull();
  });
  it('defaults run after creation to None and posts the chosen step instead of a triage flag', async () => {
    const fetchMock = vi.fn(async () => createdResponse());
    vi.stubGlobal('fetch', fetchMock);
    render(<CreateTodoFromPRDialog open onClose={vi.fn()} pr={pr} detail={detail} workspaces={workspaces} />);
    const select = screen.getByLabelText<HTMLSelectElement>('Run after creation');
    expect(select.value).toBe('');
    expect(Array.from(select.options, option => option.textContent)).toEqual(['None', 'Triage new']);
    fireEvent.change(select, { target: { value: 'triage.new' } });
    fireEvent.click(screen.getByRole('button', { name: 'triage.new runtime' }));
    fireEvent.click(screen.getByRole('button', { name: 'Add todo' }));
    await waitFor(() => expect(fetchMock).toHaveBeenCalledOnce());
    const body = JSON.parse((fetchMock.mock.calls[0] as unknown as [string, RequestInit])[1].body as string);
    expect(body.step).toBe('triage.new');
    expect(body.spec).toEqual(CREATE_RUNTIME);
    expect('triage' in body).toBe(false);
  });
  it('creates and selects a project without losing the todo draft', async () => {
    const onProjectsChanged = vi.fn();
    const fetchMock = vi.fn(async (input: RequestInfo | URL, _init?: RequestInit) => {
      if (input === '/api/projects') {
        return { ok: true, text: async () => '' } as Response;
      }
      return createdResponse();
    });
    vi.stubGlobal('fetch', fetchMock);
    render(
      <CreateTodoFromPRDialog
        open
        onClose={vi.fn()}
        pr={pr}
        detail={detail}
        workspaces={[]}
        onProjectsChanged={onProjectsChanged}
      />,
    );

    const addTodo = screen.getByRole('button', { name: 'Add todo' });
    expect((addTodo as HTMLButtonElement).disabled).toBe(true);
    expect((screen.getByRole('button', { name: 'New project' }) as HTMLButtonElement).disabled).toBe(false);
    expect((screen.getByLabelText('Workspace') as HTMLSelectElement).value).toBe('');
    expect(screen.getByRole('option', { name: 'No workspace selected' })).toBeTruthy();

    fireEvent.change(screen.getByLabelText('Title'), { target: { value: 'Keep the draft title' } });
    fireEvent.change(screen.getByLabelText('Notes'), { target: { value: 'Keep the public API stable.' } });
    fireEvent.change(screen.getByLabelText('Priority'), { target: { value: 'high' } });
    fireEvent.change(screen.getByLabelText('Status'), { target: { value: 'review' } });
    fireEvent.click(screen.getByLabelText('Include lint:0:golangci-lint:0:pkg/store/save.go:23:errcheck'));
    fireEvent.click(screen.getByRole('button', { name: /^saves records/ }));
    fireEvent.click(screen.getByRole('button', { name: 'New project' }));

    expect((screen.getByLabelText('Name') as HTMLInputElement).value).toBe('widget');
    expect((screen.getByLabelText('Directory') as HTMLInputElement).value).toBe('');
    expect(Array.from((screen.getByLabelText('Repos') as HTMLSelectElement).selectedOptions, option => option.value)).toEqual(['acme/widget']);

    fireEvent.click(screen.getByRole('button', { name: 'Save' }));
    expect(await screen.findByText('Name and directory are required')).toBeTruthy();
    expect(fetchMock).not.toHaveBeenCalled();

    fireEvent.change(screen.getByLabelText('Directory'), { target: { value: ' /work/widget ' } });
    fireEvent.click(screen.getByRole('button', { name: 'Save' }));

    await waitFor(() => expect(fetchMock).toHaveBeenCalledTimes(1));
    expect(fetchMock.mock.calls[0]?.[0]).toBe('/api/projects');
    expect(JSON.parse(String(fetchMock.mock.calls[0]?.[1]?.body))).toEqual({
      name: 'widget',
      dir: '/work/widget',
      repos: ['acme/widget'],
    });
    expect(onProjectsChanged).toHaveBeenCalledOnce();
    expect(screen.queryByLabelText('Add local directory')).toBeNull();
    expect((screen.getByLabelText('Workspace') as HTMLSelectElement).value).toBe('/work/widget');
    expect((screen.getByLabelText('Title') as HTMLInputElement).value).toBe('Keep the draft title');
    expect((screen.getByLabelText('Notes') as HTMLTextAreaElement).value).toBe('Keep the public API stable.');
    expect((screen.getByLabelText('Priority') as HTMLSelectElement).value).toBe('high');
    expect((screen.getByLabelText('Status') as HTMLSelectElement).value).toBe('review');
    expect((screen.getByLabelText('Include lint:0:golangci-lint:0:pkg/store/save.go:23:errcheck') as HTMLInputElement).checked).toBe(false);
    expect(screen.getByText('expected record to persist')).toBeTruthy();
    expect((addTodo as HTMLButtonElement).disabled).toBe(false);

    fireEvent.click(addTodo);

    await waitFor(() => expect(fetchMock).toHaveBeenCalledTimes(2));
    expect(fetchMock.mock.calls[1]?.[0]).toBe('/api/todos/new?dir=%2Fwork%2Fwidget');
    const payload = JSON.parse(String(fetchMock.mock.calls[1]?.[1]?.body));
    expect(payload).toMatchObject({
      title: 'Keep the draft title',
      priority: 'high',
      status: 'review',
      criteria: [{ text: 'Test `storage › saves records` passes' }],
      prVerification: {
        prNumber: 17,
        repo: 'acme/widget',
        actions: ['*'],
      },
    });
    expect(payload.body).toContain('Keep the public API stable.');
    expect(payload.body).toContain('expected record to persist');
    expect(payload.body).not.toContain('golangci-lint');

    expect((screen.getByLabelText('Workspace') as HTMLSelectElement).value).toBe('/work/widget');
    expect(screen.getByRole('option', { name: 'widget' })).toBeTruthy();
  });

  it('keeps a failed project form open without selecting a workspace', async () => {
    const onProjectsChanged = vi.fn();
    const fetchMock = vi.fn(async () => (
      { ok: false, status: 409, text: async () => 'project already exists' }
    ) as Response);
    vi.stubGlobal('fetch', fetchMock);
    render(
      <CreateTodoFromPRDialog
        open
        onClose={vi.fn()}
        pr={pr}
        detail={detail}
        workspaces={[]}
        onProjectsChanged={onProjectsChanged}
      />,
    );

    fireEvent.click(screen.getByRole('button', { name: 'New project' }));
    fireEvent.change(screen.getByLabelText('Directory'), { target: { value: '/work/widget' } });
    fireEvent.click(screen.getByRole('button', { name: 'Save' }));

    expect(await screen.findByText(/project already exists/)).toBeTruthy();
    expect(screen.getByLabelText('Add local directory')).toBeTruthy();
    expect((screen.getByLabelText('Workspace') as HTMLSelectElement).value).toBe('');
    expect((screen.getByRole('button', { name: 'Add todo' }) as HTMLButtonElement).disabled).toBe(true);
    expect(onProjectsChanged).not.toHaveBeenCalled();
  });

  it('prefers a matching workspace and does not duplicate a locally added project after refresh', async () => {
    const fetchMock = vi.fn(async () => (
      { ok: true, text: async () => '' }
    ) as Response);
    vi.stubGlobal('fetch', fetchMock);
    const other = { name: 'other', dir: '/work/other', repos: ['acme/other'] };
    const matching = { name: 'gavel', dir: '/work/gavel', repos: ['acme/widget'] };
    const added = { name: 'widget-local', dir: '/work/widget', repos: ['acme/widget'] };
    const { rerender } = render(
      <CreateTodoFromPRDialog
        open
        onClose={vi.fn()}
        pr={pr}
        detail={detail}
        workspaces={[other, matching]}
      />,
    );

    expect((screen.getByLabelText('Workspace') as HTMLSelectElement).value).toBe('/work/gavel');
    fireEvent.click(screen.getByRole('button', { name: 'New project' }));
    fireEvent.change(screen.getByLabelText('Name'), { target: { value: added.name } });
    fireEvent.change(screen.getByLabelText('Directory'), { target: { value: added.dir } });
    fireEvent.click(screen.getByRole('button', { name: 'Save' }));
    await waitFor(() => expect((screen.getByLabelText('Workspace') as HTMLSelectElement).value).toBe(added.dir));

    rerender(
      <CreateTodoFromPRDialog
        open
        onClose={vi.fn()}
        pr={pr}
        detail={detail}
        workspaces={[other, matching, added]}
      />,
    );

    expect(screen.getAllByRole('option', { name: added.name })).toHaveLength(1);
    expect((screen.getByLabelText('Workspace') as HTMLSelectElement).value).toBe(added.dir);

    rerender(
      <CreateTodoFromPRDialog
        open={false}
        onClose={vi.fn()}
        pr={pr}
        detail={detail}
        workspaces={[other, matching]}
      />,
    );
    rerender(
      <CreateTodoFromPRDialog
        open
        onClose={vi.fn()}
        pr={pr}
        detail={detail}
        workspaces={[other, matching]}
      />,
    );

    expect(screen.queryByRole('option', { name: added.name })).toBeNull();
    expect((screen.getByLabelText('Workspace') as HTMLSelectElement).value).toBe(matching.dir);
  });

  it('submits selected test and lint details with criteria and PR verification', async () => {
    const onCreated = vi.fn();
    const fetchMock = vi.fn(async (_input: RequestInfo | URL, _init?: RequestInit) => createdResponse());
    vi.stubGlobal('fetch', fetchMock);
    render(
      <CreateTodoFromPRDialog
        open
        onClose={vi.fn()}
        pr={pr}
        detail={detail}
        workspaces={workspaces}
        onCreated={onCreated}
      />,
    );

    fireEvent.change(screen.getByLabelText('Notes'), { target: { value: 'Keep the public API stable.' } });
    fireEvent.click(screen.getByRole('button', { name: 'Add todo' }));

    await waitFor(() => expect(fetchMock).toHaveBeenCalledTimes(1));
    expect(fetchMock.mock.calls[0]?.[0]).toBe('/api/todos/new?dir=%2Fwork%2Fgavel');
    const payload = JSON.parse(String(fetchMock.mock.calls[0]?.[1]?.body));
    expect(payload.pr).toEqual({ number: pr.number, url: pr.url });
    expect(payload.body).toContain('Keep the public API stable.');
    expect(payload.body).toContain('## Failure details');
    expect(payload.body).toContain('expected record to persist');
    expect(payload.body).toContain('stderr: persistence failed');
    expect(payload.body).toContain('golangci-lint (errcheck)');
    expect(payload.body).toContain('pkg/store/save.go:23');
    expect(payload.body).toContain('return value is not checked');
    expect(payload.body).not.toContain('check log must stay out of the body');
    expect(payload.body).not.toContain('Please keep the public API stable.');
    expect(payload.criteria).toEqual([
      { text: 'Test `storage › saves records` passes' },
      { text: 'Resolve golangci-lint (errcheck) violation at pkg/store/save.go:23' },
    ]);
    expect(payload.prVerification).toEqual({
      prNumber: 17,
      repo: 'acme/widget',
      actions: ['*'],
    });
    expect(onCreated).toHaveBeenCalledTimes(1);
  });

  it('uses the same deselected candidates for the body and criteria', async () => {
    const fetchMock = vi.fn(async (_input: RequestInfo | URL, _init?: RequestInit) => createdResponse());
    vi.stubGlobal('fetch', fetchMock);
    render(
      <CreateTodoFromPRDialog
        open
        onClose={vi.fn()}
        pr={pr}
        detail={detail}
        workspaces={workspaces}
      />,
    );

    fireEvent.click(screen.getByLabelText('Include lint:0:golangci-lint:0:pkg/store/save.go:23:errcheck'));
    fireEvent.click(screen.getByRole('button', { name: 'Add todo' }));

    await waitFor(() => expect(fetchMock).toHaveBeenCalledTimes(1));
    const payload = JSON.parse(String(fetchMock.mock.calls[0]?.[1]?.body));
    expect(payload.body).toContain('expected record to persist');
    expect(payload.body).not.toContain('golangci-lint');
    expect(payload.body).not.toContain('return value is not checked');
    expect(payload.criteria).toEqual([
      { text: 'Test `storage › saves records` passes' },
    ]);
    expect(payload.prVerification).toEqual({
      prNumber: 17,
      repo: 'acme/widget',
      actions: ['*'],
    });
  });

  it('submits selected comment content and its verification ID', async () => {
    const fetchMock = vi.fn(async (_input: RequestInfo | URL, _init?: RequestInit) => createdResponse());
    vi.stubGlobal('fetch', fetchMock);
    render(
      <CreateTodoFromPRDialog
        open
        onClose={vi.fn()}
        pr={pr}
        detail={detail}
        workspaces={workspaces}
      />,
    );

    fireEvent.click(screen.getByLabelText('Include comment:901:0'));
    fireEvent.click(screen.getByRole('button', { name: 'Add todo' }));

    await waitFor(() => expect(fetchMock).toHaveBeenCalledTimes(1));
    const payload = JSON.parse(String(fetchMock.mock.calls[0]?.[1]?.body));
    expect(payload.body).toContain('Please keep the public API stable.');
    expect(payload.body).toContain('##### Verification');
    expect(payload.body).toContain('https://github.com/acme/widget/pull/17#discussion_r901');
    expect(payload.prVerification).toEqual({
      prNumber: 17,
      repo: 'acme/widget',
      commentIds: [901],
      actions: ['*'],
    });
    expect(payload.criteria).toEqual([
      { text: 'Test `storage › saves records` passes' },
      { text: 'Resolve golangci-lint (errcheck) violation at pkg/store/save.go:23' },
    ]);
  });

  it('offers a conflicting PR\'s merge conflict as a preselected signal and quick todo', async () => {
    const fetchMock = vi.fn(async (_input: RequestInfo | URL, _init?: RequestInit) => createdResponse());
    vi.stubGlobal('fetch', fetchMock);
    render(<CreateTodoFromPRDialog open onClose={vi.fn()} pr={{ ...pr, mergeable: 'CONFLICTING' }} detail={detail} workspaces={workspaces} />);

    expect(screen.getByText('Merge conflicts')).toBeTruthy();
    expect((screen.getByLabelText('Include conflict:main') as HTMLInputElement).checked).toBe(true);
    fireEvent.click(screen.getByRole('button', { name: 'Resolve merge conflicts' }));
    expect((screen.getByLabelText('Title') as HTMLInputElement).value).toBe('Resolve merge conflicts in acme/widget#17');
    fireEvent.click(screen.getByRole('button', { name: 'Add todo' }));

    await waitFor(() => expect(fetchMock).toHaveBeenCalledTimes(1));
    const payload = JSON.parse(String(fetchMock.mock.calls[0]?.[1]?.body));
    expect(payload.criteria).toEqual([{ text: 'PR merges into `main` without conflicts' }]);
    expect(payload.prVerification).toEqual({ prNumber: 17, repo: 'acme/widget', conflicts: true });
    expect(payload.body).toContain('## Merge conflicts');
    expect(payload.body).toContain('Rebase the branch onto the current `main`');
    expect(payload.body).not.toContain('## Failure details');
  });

  it('names merge conflicts among the signals a PR without any lacks', () => {
    render(<CreateTodoFromPRDialog open onClose={vi.fn()} pr={{ ...pr, checkStatus: undefined }} detail={null} workspaces={workspaces} />);

    expect(screen.getByText(/^No merge conflicts, failing tests, lint violations, checks, or open comments on this PR/)).toBeTruthy();
  });

  it('pages a phone between the signal list and the tapped signal\'s detail', () => {
    viewport.mobile = true;
    render(<CreateTodoFromPRDialog open onClose={vi.fn()} pr={pr} detail={detail} workspaces={workspaces} />);
    const signals = screen.getAllByRole('checkbox').length;
    expect(signals).toBeGreaterThan(0);

    fireEvent.click(screen.getByRole('button', { name: /saves records/ }));
    expect(screen.queryAllByRole('checkbox')).toHaveLength(0);
    expect(screen.getByText(/stderr: persistence failed/)).toBeTruthy();

    fireEvent.click(screen.getByRole('button', { name: 'Back to signals' }));
    expect(screen.getAllByRole('checkbox')).toHaveLength(signals);
  });
});

function HostedTestDialog() {
  return <ModalProvider scope="gavel:pr-todo-test" forms={prTodoForms}><LaunchPRTodo /></ModalProvider>;
}

function LaunchPRTodo() {
  const { openModal } = useModal();
  return <Button type="button" onClick={() => openModal(newPRTodoFormKey, { pr, detail, workspaces })}>New todo</Button>;
}
