import type React from 'react';
import type { ReactElement, ReactNode } from 'react';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { act, fireEvent, render, screen, waitFor, within } from '@testing-library/react';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { openEventStream } from '../eventHub';
import { queryKeys } from '../query';
import { projectDiffQueryKey } from './projectMutations';
import { projectStatusResponse as statusResponse, statusWithStates } from './ProjectStatusView.fixture';
import { ProjectStatusView } from './ProjectStatusView';
import { CheckoutSwitch } from './CheckoutSwitch';
import type { ProjectGit } from '../types';

const { useTestRunMock, copyTextMock } = vi.hoisted(() => ({ useTestRunMock: vi.fn(), copyTextMock: vi.fn() }));
let queryClient: QueryClient;

vi.mock('../clipboard', () => ({ copyText: copyTextMock }));

vi.mock('@flanksource/gavel/testrunner/hooks', () => ({
  useTestRun: useTestRunMock,
}));

// The focus lease has its own spec (useGitFocus.test.tsx); here it would only
// add POSTs to the request counts these tests assert on.
vi.mock('../useGitFocus', () => ({ useGitFocus: () => ({ error: '' }) }));

/* oxlint-disable clicky-ui/prefer-clicky-components --
   Raw elements are the test doubles for clicky-ui's components: the real
   SplitButton and FilterBar mount floating-ui, which crashes under vitest. */
vi.mock('@flanksource/clicky-ui/components', async () => ({
  SegmentedControl: (await vi.importActual<typeof import('@flanksource/clicky-ui/components')>('@flanksource/clicky-ui/components')).SegmentedControl,
  Button: ({ children, onClick, loading: _loading, ...props }: React.ButtonHTMLAttributes<HTMLButtonElement> & { loading?: boolean }) => (
    <button onClick={onClick} {...props}>{children}</button>
  ),
  SplitButton: ({ label, onClick, items, title, disabled }: {
    label: ReactNode;
    onClick: () => void;
    items: { label: ReactNode; onSelect?: () => void }[];
    title?: string;
    disabled?: boolean;
  }) => (
    <div>
      <button type="button" onClick={onClick} disabled={disabled}>{label}</button>
      {items.map((item, index) => (
        // react-doctor-disable-next-line react-doctor/no-array-index-as-key -- test stub renders a fixed menu list
        <button key={index} type="button" aria-label={`${title}: advanced`} onClick={item.onSelect} disabled={disabled}>
          {item.label}
        </button>
      ))}
    </div>
  ),
  Modal: ({ open, title, children, footer }: { open: boolean; title?: ReactNode; children: ReactNode; footer?: ReactNode }) => open ? (
    <section aria-label={typeof title === 'string' ? title : undefined}>{children}{footer}</section>
  ) : null,
  DropdownMenu: (await import('./projectTreeDoubles')).DropdownMenuDouble,
  ConfirmDialog: (await vi.importActual<typeof import('@flanksource/clicky-ui/components')>('@flanksource/clicky-ui/components')).ConfirmDialog,
  JsonSchemaForm: ({ value, onChange }: { value: Record<string, unknown>; onChange: (value: Record<string, unknown>) => void }) => (
    <div>
      <output data-testid="advanced-options">{JSON.stringify(value)}</output>
      <button type="button" onClick={() => onChange({ ...value, changed: true, linters: ['golangci-lint'] })}>
        Apply sample options
      </button>
    </div>
  ),
  SplitPane: ({ left, right }: { left: ReactNode; right: ReactNode }) => <div>{left}{right}</div>,
  FilterBar: ({ filters = [] }: { filters?: { key: string; options: { value: string; label?: string }[]; value: Record<string, string>; onChange: (value: Record<string, string>) => void }[] }) => (
    <div>
      {filters.flatMap(filter => filter.options.map(option => (
        <button key={`${filter.key}:${option.value}`} type="button" onClick={() => filter.onChange({ ...filter.value, [option.value]: 'include' })}>
          {`Include ${filter.key} ${option.label ?? option.value}`}
        </button>
      )))}
    </div>
  ),
}));
/* oxlint-enable clicky-ui/prefer-clicky-components */

vi.mock('./ProjectCommitTasks', () => ({
  ProjectCommitTasks: ({ preferredRunId, onLockedFilesChange, onFinishedTasksChange, onComplete, onRunChange }: {
    preferredRunId?: string;
    onLockedFilesChange: (files: Map<string, number>) => void;
    onFinishedTasksChange: (tasks: Map<string, string>) => void;
    onComplete: () => void;
    onRunChange: (runId: string) => void;
  }) => preferredRunId ? (
    <section aria-label="Commit tasks">
      <span>{preferredRunId}</span>
      <button type="button" onClick={() => onLockedFilesChange(new Map([['one.go', 1]]))}>Report one.go locked</button>
      <button type="button" onClick={() => onFinishedTasksChange(new Map([['first', 'success'], ['second', 'failed']]))}>Finish batch</button>
      <button type="button" onClick={onComplete}>Complete commit tasks</button>
      <button type="button" onClick={() => onRunChange('commit-run-2')}>Retry commit tasks</button>
    </section>
  ) : null,
}));

beforeEach(() => {
  queryClient = new QueryClient({ defaultOptions: { queries: { retry: false, gcTime: Infinity } } });
  const values = new Map<string, string>();
  vi.stubGlobal('localStorage', {
    clear: () => values.clear(),
    getItem: (key: string) => values.get(key) ?? null,
    removeItem: (key: string) => values.delete(key),
    setItem: (key: string, value: string) => values.set(key, value),
  });
  useTestRunMock.mockReset();
  useTestRunMock.mockReturnValue({
    snapshot: { status: { running: true }, tests: [] },
    tests: [],
    lint: [],
    status: { running: true },
    statusText: 'Running tests...',
    done: false,
    error: undefined,
  });
});

const renderStatus = (view: ReactElement) => render(<QueryClientProvider client={queryClient}>{view}</QueryClientProvider>);
function deferredResponse() {
  let resolve!: (value: Response) => void;
  const promise = new Promise<Response>(complete => { resolve = complete; });
  return { promise, resolve };
}

function jsonResponse(payload: unknown, status = 200) {
  return new Response(JSON.stringify(payload), { status, headers: { 'Content-Type': 'application/json' } });
}

afterEach(() => {
  vi.useRealTimers();
  window.history.replaceState({}, '', '/');
  vi.unstubAllGlobals();
  vi.restoreAllMocks();
  Object.defineProperty(document, 'visibilityState', { configurable: true, value: 'visible' });
});

describe('ProjectStatusView', () => {
  it.each(['commit', 'discard'])('reviews tracked files and replans the switch after %s', async action => {
    let dirty = true;
    const diff = '@@ -1 +1 @@\n-old\n+new\n';
    const posts: unknown[] = [];
    vi.stubGlobal('fetch', vi.fn(async (url: string, init?: RequestInit) => {
      if (init?.method === 'POST') {
        posts.push([url, JSON.parse(String(init.body))]);
        if (url.endsWith('/checkout/switch')) return jsonResponse({ branch: 'main', head: 'main-head', previousBranchHead: 'main-head', previousBranch: 'feature/projects' });
        if (url.endsWith('/discard')) dirty = false;
        return jsonResponse({ runId: 'commit-run-1', taskId: 'first' });
      }
      if (url.includes('/checkout/switch')) return jsonResponse({
        repo: '/work/gavel', current: 'feature/projects', branch: 'main', head: dirty ? 'old' : 'new',
        dirtyCount: dirty ? 1 : 0, branchOnly: [], unpreserved: [],
      });
      if (url === '/api/editors') return jsonResponse([]);
      if (url === '/api/projects/gavel/diff?path=one.go') return jsonResponse({ path: 'one.go', diff, revision: 'version', staged: '', unstaged: diff });
      return jsonResponse({ ...statusResponse, files: statusResponse.files.filter(file => file.state === 'untracked' || (dirty && file.path === 'one.go')) });
    }));
    renderStatus(<CheckoutSwitch projectName="gavel" git={{ base: 'main', generation: 1 } as ProjectGit} />);
    fireEvent.click(screen.getByRole('button', { name: /Switch to main/ }));
    const row = await screen.findByRole('treeitem', { name: 'one.go' });
    expect(screen.queryByText('generated')).toBeNull();
    fireEvent.click(within(row).getByText('one.go'));
    expect(await screen.findByLabelText('Stage added line 1')).toBeTruthy();
    if (action === 'commit') {
      fireEvent.click(within(row).getByRole('checkbox', { name: 'Stage one.go' }));
      fireEvent.click(screen.getByRole('button', { name: 'Commit staged (1)' }));
      const complete = await screen.findByRole('button', { name: 'Complete commit tasks' });
      expect(posts).toEqual([['/api/projects/gavel/commit-queue', { action, files: ['one.go'] }]]);
      dirty = false;
      fireEvent.click(complete);
    } else {
      fireEvent.click(within(row).getByRole('menuitem', { name: 'Discard changes' }));
      expect(posts).toEqual([]);
      fireEvent.click(screen.getByRole('button', { name: 'Discard changes' }));
      await waitFor(() => expect(posts).toEqual([['/api/projects/gavel/discard', { paths: ['one.go'] }]]));
    }
    fireEvent.click(await screen.findByRole('button', { name: 'Switch only' }));
    await waitFor(() => expect(posts.at(-1)).toEqual(['/api/projects/gavel/checkout/switch', { branch: 'main', expectedHead: 'new', sync: 'none' }]));
  });

  it('opens a test-runner detail dialog from a task href', async () => {
    window.history.replaceState({}, '', '/projects/gavel?action=test&run=test-run-123');
    expect(window.location.search).toBe('?action=test&run=test-run-123');
    vi.stubGlobal('fetch', vi.fn(async () => (
      { ok: true, json: async () => statusResponse }
    ) as Response));

    renderStatus(<ProjectStatusView project={statusResponse.project} />);

    expect(await screen.findByLabelText('Test details · gavel')).toBeTruthy();
    expect(useTestRunMock).toHaveBeenCalledWith(expect.objectContaining({ runId: 'test-run-123' }));
  });

  it('queues a file-scoped gavel commit of the staged files', async () => {
    const fetchMock = vi.fn(async (_input: RequestInfo | URL, init?: RequestInit) => {
      if (init?.method === 'POST') {
        return jsonResponse({ runId: 'commit-run-1', taskId: 'first' }, 202);
      }
      return { ok: true, json: async () => statusWithStates({ 'one.go': 'staged' }) } as Response;
    });
    vi.stubGlobal('fetch', fetchMock);

    renderStatus(<ProjectStatusView project={statusResponse.project} />);

    fireEvent.click(await screen.findByRole('checkbox', { name: 'Stage one.go' }));
    fireEvent.click(screen.getByRole('button', { name: 'Commit staged (1)' }));

    await waitFor(() => expect(fetchMock).toHaveBeenCalledTimes(2));
    expect(fetchMock.mock.calls[1]?.[0]).toBe('/api/projects/gavel/commit-queue');
    expect(JSON.parse(String(fetchMock.mock.calls[1]?.[1]?.body))).toEqual({
      action: 'commit',
      files: ['one.go'],
    });
    const tasks = await screen.findByRole('region', { name: 'Commit tasks' });
    expect(within(tasks).getByText('commit-run-1')).toBeTruthy();

    fireEvent.click(within(tasks).getByRole('button', { name: 'Retry commit tasks' }));

    expect(within(await screen.findByRole('region', { name: 'Commit tasks' })).getByText('commit-run-2')).toBeTruthy();
  });

  it('commits only locally selected files independent of Git staging', async () => {
    const fetchMock = vi.fn(async (_input: RequestInfo | URL, init?: RequestInit) => (
      init?.method === 'POST' ? jsonResponse({ runId: 'commit-run-1', taskId: 'first' }, 202) : jsonResponse(statusWithStates({ 'one.go': 'both', 'generated/output.log': 'staged', 'generated/cache/data.json': 'unstaged' }))
    ));
    vi.stubGlobal('fetch', fetchMock);

    renderStatus(<ProjectStatusView project={statusResponse.project} />);

    expect(await screen.findByRole('button', { name: 'Commit staged (0)' })).toBeTruthy();
    fireEvent.click(screen.getByRole('checkbox', { name: 'Stage one.go' }));
    fireEvent.click(screen.getByRole('checkbox', { name: 'Stage generated/cache/data.json' }));
    fireEvent.click(screen.getByRole('button', { name: 'Commit staged (2)' }));

    await waitFor(() => expect(fetchMock.mock.calls.some(([, init]) => init?.method === 'POST')).toBe(true));
    const call = fetchMock.mock.calls.find(([, init]) => init?.method === 'POST')!;
    expect(JSON.parse(String(call[1]?.body))).toEqual({ action: 'commit', files: ['generated/cache/data.json', 'one.go'] });
  });

  it('queues the exact saved lines after reopening the checkout', async () => {
    const diff = '@@ -1 +1 @@\n-old\n+new\n';
    const fetchMock = vi.fn(async (url: string, init?: RequestInit) => {
      if (init?.method === 'POST') return jsonResponse({ runId: 'commit-run-1', taskId: 'first' }, 202);
      if (url.includes('/diff?')) return jsonResponse({ path: 'one.go', diff, revision: 'version', staged: '', unstaged: diff });
      return jsonResponse(statusResponse);
    });
    vi.stubGlobal('fetch', fetchMock);
    const first = renderStatus(<ProjectStatusView project={statusResponse.project} diffPath="one.go" />);
    fireEvent.click(await screen.findByLabelText('Stage added line 1'));
    first.unmount();
    renderStatus(<ProjectStatusView project={statusResponse.project} />);
    fireEvent.click(await screen.findByRole('button', { name: 'Commit staged (1)' }));
    await screen.findByRole('region', { name: 'Commit tasks' });
    expect(fetchMock.mock.calls.filter(([, init]) => init?.method === 'POST')
      .map(([url, init]) => [url, JSON.parse(String(init?.body))])).toEqual([['/api/projects/gavel/commit-queue', {
        action: 'commit', files: ['one.go'], selections: { 'one.go': { revision: 'version', lines: [{ side: 'new', line: 1 }] } },
      }]]);
  });

  it('hides pending tasks independently and restores only failed selections', async () => {
    const ids = ['first', 'second'];
    const fetchMock = vi.fn(async (_input: RequestInfo | URL, init?: RequestInit) =>
      init?.method === 'POST' ? jsonResponse({ runId: 'commit-run-1', taskId: ids.shift() }, 202) : jsonResponse(statusResponse));
    vi.stubGlobal('fetch', fetchMock);
    renderStatus(<ProjectStatusView project={statusResponse.project} />);
    for (const path of ['one.go', 'generated/output.log']) {
      fireEvent.click(await screen.findByRole('checkbox', { name: `Stage ${path}` }));
      fireEvent.click(screen.getByRole('button', { name: 'Commit staged (1)' }));
      await waitFor(() => expect(screen.queryByRole('treeitem', { name: path })).toBeNull());
    }
    await waitFor(() => expect(ids).toEqual([]));
    expect(screen.queryByRole('treeitem', { name: 'one.go' })).toBeNull();
    fireEvent.click(screen.getByRole('button', { name: 'Finish batch' }));
    await waitFor(() => expect(screen.getByRole<HTMLInputElement>('checkbox', { name: 'Stage one.go' }).checked).toBe(false));
    expect(screen.getByRole<HTMLInputElement>('checkbox', { name: 'Stage generated/output.log' }).checked).toBe(true);
    fireEvent.click(screen.getByRole('button', { name: 'Report one.go locked' }));
    expect(screen.queryByRole('treeitem', { name: 'one.go' })).toBeNull();
    expect(fetchMock.mock.calls.filter(([, init]) => init?.method === 'POST').map(([, init]) => JSON.parse(String(init?.body)))).toEqual([
      { action: 'commit', files: ['one.go'] }, { action: 'commit', files: ['generated/output.log'] },
    ]);
  });

  it('keeps conflicted files out of the stageable lifecycle', async () => {
    vi.stubGlobal('fetch', vi.fn(async () => (
      { ok: true, json: async () => statusResponse }
    ) as Response));

    renderStatus(<ProjectStatusView project={statusResponse.project} />);

    const conflicted = await screen.findByRole('checkbox', { name: 'Stage conflicted.go' });
    expect(conflicted.hasAttribute('disabled')).toBe(true);
    expect(conflicted.getAttribute('title')).toBe('Resolve conflicts before staging');
    expect(screen.getByRole('button', { name: 'Commit staged (0)' }).hasAttribute('disabled')).toBe(true);
  });

  describe('local staging', () => {
    it('hides submitted paths immediately and restores them on rejection without losing the next selection', async () => {
      const deferred = deferredResponse();
      const fetchMock = vi.fn(async (_url: string, init?: RequestInit) => init?.method === 'POST' ? deferred.promise : jsonResponse(statusResponse));
      vi.stubGlobal('fetch', fetchMock);
      renderStatus(<ProjectStatusView project={statusResponse.project} />);
      fireEvent.click(await screen.findByRole('checkbox', { name: 'Stage one.go' }));
      expect(fetchMock).toHaveBeenCalledTimes(1);
      fireEvent.click(screen.getByRole('button', { name: 'Commit staged (1)' }));
      await waitFor(() => expect(screen.queryByRole('treeitem', { name: 'one.go' })).toBeNull());
      fireEvent.click(screen.getByRole('checkbox', { name: 'Stage generated/output.log' }));
      deferred.resolve(jsonResponse({ error: 'queue full' }, 409));
      expect((await screen.findByRole('alert')).textContent).toContain('queue full');
      expect(screen.getByRole('button', { name: 'Commit staged (2)' })).toBeTruthy();
    });

    it.each([
      { checkbox: 'Stage one.go', count: 1 },
      { checkbox: 'Stage directory generated', count: 2 },
      { checkbox: 'Stage all', count: 3 },
    ])('persists $checkbox per checkout without a staging request', async ({ checkbox, count }) => {
      const fetchMock = vi.fn(async () => jsonResponse(statusResponse));
      vi.stubGlobal('fetch', fetchMock);
      const first = renderStatus(<ProjectStatusView project={statusResponse.project} />);
      fireEvent.click(await screen.findByRole('checkbox', { name: checkbox }));
      expect(fetchMock).toHaveBeenCalledTimes(1);
      first.unmount();
      const other = renderStatus(<ProjectStatusView project={statusResponse.project} worktree="/work/feature" />);
      expect(await screen.findByRole('button', { name: 'Commit staged (0)' })).toBeTruthy();
      other.unmount();
      renderStatus(<ProjectStatusView project={statusResponse.project} />);
      expect(await screen.findByRole('button', { name: `Commit staged (${count})` })).toBeTruthy();
      fireEvent.click(screen.getByRole('checkbox', { name: checkbox === 'Stage all' ? 'Unstage all' : checkbox }));
      expect(screen.getByRole('button', { name: 'Commit staged (0)' })).toBeTruthy();
    });

    it('reports storage failures without staging in Git', async () => {
      vi.spyOn(localStorage, 'setItem').mockImplementation(() => { throw new Error('quota exceeded'); });
      vi.stubGlobal('fetch', vi.fn(async () => jsonResponse(statusResponse)));
      renderStatus(<ProjectStatusView project={statusResponse.project} />);
      fireEvent.click(await screen.findByRole('checkbox', { name: 'Stage one.go' }));
      expect((await screen.findByRole('alert')).textContent).toContain('quota exceeded');
      expect(screen.getByRole('button', { name: 'Commit staged (0)' })).toBeTruthy();
    });
  });

  describe('stage all with a scope filter', () => {
    const scoped = {
      ...statusResponse,
      files: statusResponse.files.map(file => ({
        ...file,
        scopes: file.path.startsWith('generated/') ? ['generated'] : ['app'],
      })),
    };

    it('stages only the files the scope filter shows', async () => {
      const fetchMock = vi.fn(async (_input: RequestInfo | URL, init?: RequestInit) => (
        init?.method === 'POST' ? jsonResponse({ ok: true }) : jsonResponse(scoped)
      ));
      vi.stubGlobal('fetch', fetchMock);
      renderStatus(<ProjectStatusView project={statusResponse.project} />);

      fireEvent.click(await screen.findByRole('button', { name: 'Include scope generated (2)' }));
      expect(screen.queryByRole('checkbox', { name: 'Stage one.go' })).toBeNull();
      fireEvent.click(screen.getByRole('checkbox', { name: 'Stage all' }));

      expect(screen.getByRole('button', { name: 'Commit staged (2)' })).toBeTruthy();
      expect(fetchMock).toHaveBeenCalledTimes(1);
    });

    it('counts staged files the filter hides in the commit button', async () => {
      vi.stubGlobal('fetch', vi.fn(async () => jsonResponse({
        ...scoped,
        files: scoped.files.map(file => file.path === 'one.go' ? { ...file, state: 'staged' } : file),
      })));
      renderStatus(<ProjectStatusView project={statusResponse.project} />);

      fireEvent.click(await screen.findByRole('checkbox', { name: 'Stage one.go' }));
      fireEvent.click(screen.getByRole('button', { name: 'Include scope generated (2)' }));

      expect(screen.getByRole('button', { name: 'Commit staged (1)' })).toBeTruthy();
    });
  });

  describe('row menu', () => {
    function menuFetch({ editors = [{ id: 'vscode', label: 'VS Code' }], post = () => jsonResponse({ ok: true }) }: { editors?: unknown; post?: () => Response } = {}) {
      const fetchMock = vi.fn(async (input: RequestInfo | URL, init?: RequestInit) => {
        if (init?.method === 'POST') return post();
        return String(input) === '/api/editors' ? jsonResponse(editors) : jsonResponse(statusResponse);
      });
      vi.stubGlobal('fetch', fetchMock);
      return fetchMock;
    }
    const row = async (path: string) => within((await screen.findByRole('treeitem', { name: path })).firstElementChild as HTMLElement);
    const postCalls = (fetchMock: ReturnType<typeof menuFetch>) => fetchMock.mock.calls
      .filter(([, init]) => init?.method === 'POST')
      .map(([url, init]) => [String(url), JSON.parse(String(init?.body))]);

    it('loads the host editors only once a menu opens and opens the file in the chosen one', async () => {
      const fetchMock = menuFetch({ editors: [{ id: 'vscode', label: 'VS Code' }, { id: 'zed', label: 'Zed' }] });
      renderStatus(<ProjectStatusView project={statusResponse.project} worktree="/work/feature" />);
      const oneGo = await row('one.go');
      expect(fetchMock.mock.calls.some(([url]) => String(url) === '/api/editors')).toBe(false);
      expect(oneGo.queryByRole('menuitem', { name: 'Open in Zed' })).toBeNull();

      fireEvent.click(oneGo.getByRole('button', { name: 'Actions for one.go' }));
      fireEvent.click(await oneGo.findByRole('menuitem', { name: 'Open in Zed' }));

      await waitFor(() => expect(postCalls(fetchMock)).toHaveLength(1));
      expect(postCalls(fetchMock)[0]).toEqual(['/api/projects/gavel/open?worktree=%2Fwork%2Ffeature', { path: 'one.go', editor: 'zed' }]);
      expect(fetchMock.mock.calls.filter(([url]) => String(url) === '/api/editors')).toHaveLength(1);
    });

    it('hides Open in editor when the host has no editor', async () => {
      const fetchMock = menuFetch({ editors: [] });
      renderStatus(<ProjectStatusView project={statusResponse.project} />);
      const oneGo = await row('one.go');

      fireEvent.click(oneGo.getByRole('button', { name: 'Actions for one.go' }));

      await waitFor(() => expect(fetchMock.mock.calls.some(([url]) => String(url) === '/api/editors')).toBe(true));
      expect(oneGo.queryByRole('menuitem', { name: /Open in/ })).toBeNull();
      expect(oneGo.getByRole('menuitem', { name: 'Copy path' })).toBeTruthy();
    });

    it('reports a failed editor lookup instead of silently hiding the editors', async () => {
      vi.stubGlobal('fetch', vi.fn(async (input: RequestInfo | URL) => (
        String(input) === '/api/editors' ? jsonResponse({ error: 'detect failed' }, 500) : jsonResponse(statusResponse)
      )));
      renderStatus(<ProjectStatusView project={statusResponse.project} />);

      fireEvent.click((await row('one.go')).getByRole('button', { name: 'Actions for one.go' }));

      expect((await screen.findByRole('alert')).textContent).toBe('Failed to load editors: detect failed');
    });

    it('copies the path through the clipboard helper', async () => {
      menuFetch();
      copyTextMock.mockResolvedValue(undefined);
      renderStatus(<ProjectStatusView project={statusResponse.project} />);

      fireEvent.click((await (await row('generated/output.log')).findByRole('menuitem', { name: 'Copy path' })));

      await waitFor(() => expect(copyTextMock).toHaveBeenCalledWith('generated/output.log'));
    });

    it('reports a failed copy inline', async () => {
      menuFetch();
      copyTextMock.mockRejectedValue(new Error('Browser rejected the copy request'));
      renderStatus(<ProjectStatusView project={statusResponse.project} />);

      fireEvent.click((await (await row('one.go')).findByRole('menuitem', { name: 'Copy path' })));

      expect((await screen.findByRole('alert')).textContent).toBe('Browser rejected the copy request');
    });

    it('discards only tracked paths when a switch folder also contains untracked changes', async () => {
      const tracked = { ...statusResponse.files[0], path: 'generated/tracked.go' };
      const fetchMock = vi.fn(async (url: string, init?: RequestInit) => {
        if (url === '/api/editors') return jsonResponse([]);
        if (init?.method === 'POST') return jsonResponse({ ok: true });
        return jsonResponse({ ...statusResponse, files: [...statusResponse.files, tracked] });
      });
      vi.stubGlobal('fetch', fetchMock);
      renderStatus(<ProjectStatusView project={statusResponse.project} onCheckoutChange={vi.fn()} />);
      fireEvent.click((await row('generated')).getByRole('menuitem', { name: 'Discard changes' }));
      fireEvent.click(screen.getByRole('button', { name: 'Discard changes' }));
      await waitFor(() => expect(fetchMock).toHaveBeenCalledWith('/api/projects/gavel/discard',
        expect.objectContaining({ body: JSON.stringify({ paths: [tracked.path] }) })));
    });

    it('discards a tracked file only after confirmation', async () => {
      const invalidateQueries = vi.spyOn(queryClient, 'invalidateQueries');
      const fetchMock = menuFetch();
      renderStatus(<ProjectStatusView project={statusResponse.project} />);

      fireEvent.click((await (await row('one.go')).findByRole('menuitem', { name: 'Discard changes' })));
      expect(postCalls(fetchMock)).toHaveLength(0);
      const dialog = screen.getByRole('dialog', { name: 'Discard changes to one.go?' });
      expect(within(dialog).getByText('This cannot be undone.')).toBeTruthy();
      fireEvent.click(within(dialog).getByRole('button', { name: 'Discard changes' }));

      await waitFor(() => expect(postCalls(fetchMock)).toHaveLength(1));
      expect(postCalls(fetchMock)[0]).toEqual(['/api/projects/gavel/discard', { paths: ['one.go'] }]);
      await waitFor(() => expect(invalidateQueries).toHaveBeenCalledWith({ queryKey: queryKeys.projectStatusScope('gavel') }));
    });

    it('deletes an untracked file after confirmation', async () => {
      const fetchMock = menuFetch();
      renderStatus(<ProjectStatusView project={statusResponse.project} />);

      fireEvent.click((await (await row('generated/output.log')).findByRole('menuitem', { name: 'Delete' })));
      fireEvent.click(within(screen.getByRole('dialog', { name: 'Delete generated/output.log?' })).getByRole('button', { name: 'Delete' }));

      await waitFor(() => expect(postCalls(fetchMock)).toHaveLength(1));
      expect(postCalls(fetchMock)[0]).toEqual(['/api/projects/gavel/discard', { paths: ['generated/output.log'] }]);
    });

    it('ignores an untracked directory, a file and an extension through the ignore endpoint', async () => {
      const invalidateQueries = vi.spyOn(queryClient, 'invalidateQueries');
      const fetchMock = menuFetch({ post: () => jsonResponse({ path: 'generated', directory: true, rule: '/generated/', added: true }) });
      renderStatus(<ProjectStatusView project={statusResponse.project} />);

      expect(await screen.findByRole('tree', { name: 'Project files' })).toBeTruthy();
      expect(screen.getByRole('treeitem', { name: 'generated/cache' })).toBeTruthy();
      expect(screen.getByRole('treeitem', { name: 'generated/cache/data.json' })).toBeTruthy();
      fireEvent.click((await (await row('generated')).findByRole('menuitem', { name: 'Ignore generated/' })));
      await waitFor(() => expect(postCalls(fetchMock)).toHaveLength(1));
      fireEvent.click((await (await row('generated/output.log')).findByRole('menuitem', { name: 'Ignore all *.log files' })));
      await waitFor(() => expect(postCalls(fetchMock)).toHaveLength(2));
      fireEvent.click((await (await row('generated/output.log')).findByRole('menuitem', { name: 'Ignore output.log' })));
      await waitFor(() => expect(postCalls(fetchMock)).toHaveLength(3));

      expect(postCalls(fetchMock)).toEqual([
        ['/api/projects/gavel/ignore', { path: 'generated', directory: true }],
        ['/api/projects/gavel/ignore', { path: 'generated/output.log', extension: '.log' }],
        ['/api/projects/gavel/ignore', { path: 'generated/output.log' }],
      ]);
      expect(invalidateQueries).toHaveBeenCalledWith({ queryKey: queryKeys.projectStatusScope('gavel') });
      expect(invalidateQueries).toHaveBeenCalledWith({ queryKey: projectDiffQueryKey('gavel') });
    });

    it('keeps ignoring a tracked file disabled with the reason', async () => {
      menuFetch();
      renderStatus(<ProjectStatusView project={statusResponse.project} />);

      const ignore = (await (await row('one.go')).findByRole('menuitem', { name: 'Ignore one.go' })) as HTMLButtonElement;

      expect(ignore.disabled).toBe(true);
      expect(ignore.title).toBe('.gitignore only hides untracked paths — tracked changes stay');
    });

    it('shows a failed discard inline', async () => {
      menuFetch({ post: () => jsonResponse({ error: 'permission denied' }, 500) });
      renderStatus(<ProjectStatusView project={statusResponse.project} />);

      fireEvent.click((await (await row('one.go')).findByRole('menuitem', { name: 'Discard changes' })));
      fireEvent.click(within(screen.getByRole('dialog')).getByRole('button', { name: 'Discard changes' }));

      expect((await screen.findByRole('alert')).textContent).toBe('Failed to discard one.go in gavel: permission denied');
    });
  });

  it('surfaces contextual project action errors', async () => {
    vi.stubGlobal('fetch', vi.fn(async (_input: RequestInfo | URL, init?: RequestInit) => {
      if (init?.method === 'POST') {
        return new Response(JSON.stringify({ error: 'runner unavailable' }), {
          status: 503,
          headers: { 'Content-Type': 'application/json' },
        });
      }
      return new Response(JSON.stringify(statusResponse), {
        status: 200,
        headers: { 'Content-Type': 'application/json' },
      });
    }));

    renderStatus(<ProjectStatusView project={statusResponse.project} />);

    fireEvent.click(await screen.findByRole('button', { name: 'Lint project' }));
    expect((await screen.findByRole('alert')).textContent).toContain('Failed to start lint for gavel: runner unavailable');
  });

  it('invalidates only project status and diffs when queued commit work completes', async () => {
    const invalidateQueries = vi.spyOn(queryClient, 'invalidateQueries');
    vi.stubGlobal('fetch', vi.fn(async (_input: RequestInfo | URL, init?: RequestInit) => {
      if (init?.method === 'POST') {
        return new Response(JSON.stringify({ runId: 'commit-run-1', taskId: 'first' }), {
          status: 202,
          headers: { 'Content-Type': 'application/json' },
        });
      }
      return new Response(JSON.stringify(statusWithStates({ 'one.go': 'staged' })), {
        status: 200,
        headers: { 'Content-Type': 'application/json' },
      });
    }));

    renderStatus(<ProjectStatusView project={statusResponse.project} />);
    fireEvent.click(await screen.findByRole('checkbox', { name: 'Stage one.go' }));
    fireEvent.click(screen.getByRole('button', { name: 'Commit staged (1)' }));
    fireEvent.click(await screen.findByRole('button', { name: 'Complete commit tasks' }));

    await waitFor(() => {
      expect(invalidateQueries).toHaveBeenCalledWith({ queryKey: queryKeys.projectStatusScope('gavel') });
      expect(invalidateQueries).toHaveBeenCalledWith({ queryKey: projectDiffQueryKey('gavel') });
    });
    expect(invalidateQueries).toHaveBeenCalledTimes(2);
  });

  it('keeps diff counts on the file heading and uses extension-specific file icons', async () => {
    vi.stubGlobal('fetch', vi.fn(async () => (
      { ok: true, json: async () => statusResponse }
    ) as Response));

    renderStatus(<ProjectStatusView project={statusResponse.project} />);

    const goRow = await screen.findByRole('treeitem', { name: 'one.go' });
    const goHeading = goRow.querySelector('[data-file-primary]');
    expect(goHeading).not.toBeNull();
    expect(within(goHeading as HTMLElement).getByText('+12')).toBeTruthy();
    expect(within(goHeading as HTMLElement).getByText('−3')).toBeTruthy();
    expect(goRow.querySelector('[data-file-icon="go"]')).not.toBeNull();

    const jsonRow = screen.getByRole('treeitem', { name: 'generated/cache/data.json' });
    expect(jsonRow.querySelector('[data-file-icon="json"]')).not.toBeNull();
  });

  it('loads and renders snapshot enrichment only for the hidden result option', async () => {
    const enrichedStatus = {
      ...statusResponse,
      resultsStale: true,
      files: statusResponse.files.map((file, index) => index === 0 ? { ...file, resultsStale: true } : file),
    };
    const fetchMock = vi.fn(async () => jsonResponse(enrichedStatus));
    vi.stubGlobal('fetch', fetchMock);

    const base = renderStatus(<ProjectStatusView project={statusResponse.project} showResults={false} />);
    expect(await screen.findByRole('tree', { name: 'Project files' })).toBeTruthy();
    expect(fetchMock).toHaveBeenCalledWith('/api/projects/gavel/status', expect.anything());
    expect(screen.queryByText('4 passed')).toBeNull();
    expect(screen.queryByText('1 lint')).toBeNull();
    expect(screen.queryByText('stale results')).toBeNull();
    expect(screen.queryByText('Test or lint results are from an earlier commit.')).toBeNull();
    base.unmount();

    renderStatus(<ProjectStatusView project={statusResponse.project} showResults />);
    expect(await screen.findByText('4 passed')).toBeTruthy();
    expect(screen.getAllByText('1 lint')).toHaveLength(2);
    expect(screen.getByText('stale results')).toBeTruthy();
    expect(screen.getByText('Test or lint results are from an earlier commit.')).toBeTruthy();
    expect(fetchMock).toHaveBeenCalledWith('/api/projects/gavel/status?includeResults=true', expect.anything());
    expect(fetchMock).toHaveBeenCalledTimes(2);
  });

  it('opens schema-driven lint options and remembers the accepted configuration per project', async () => {
    const fetchMock = vi.fn(async (input: RequestInfo | URL, init?: RequestInit) => {
      const url = String(input);
      if (url.endsWith('/actions/schema?action=lint')) {
        return {
          ok: true,
          json: async () => ({
            schemaVersion: 2,
            action: 'lint',
            schema: {
              type: 'object',
              properties: {
                changed: { type: 'boolean', default: false },
                linters: { type: 'array', items: { type: 'string' } },
                files: { type: 'array', items: { type: 'string' } },
              },
            },
            defaults: { changed: false },
          }),
        } as Response;
      }
      if (init?.method === 'POST') {
        return jsonResponse({ action: 'lint', runId: 'advanced-lint-run', running: false }, 202);
      }
      return { ok: true, json: async () => statusWithStates({ 'one.go': 'staged' }) } as Response;
    });
    vi.stubGlobal('fetch', fetchMock);

    renderStatus(<ProjectStatusView project={statusResponse.project} />);

    fireEvent.click(await screen.findByRole('checkbox', { name: 'Stage one.go' }));
    expect(await screen.findByRole('button', { name: 'Lint staged' })).toBeTruthy();
    fireEvent.click(screen.getByRole('button', { name: 'Lint options: advanced' }));
    expect(await screen.findByLabelText('Advanced lint options')).toBeTruthy();
    expect((await screen.findByTestId('advanced-options')).textContent).toContain('"files":["one.go"]');
    fireEvent.click(screen.getByRole('button', { name: 'Apply sample options' }));
    fireEvent.click(screen.getByRole('button', { name: 'Run lint' }));

    await waitFor(() => expect(fetchMock.mock.calls.some(([, init]) => init?.method === 'POST')).toBe(true));
    const actionCall = fetchMock.mock.calls.find(([, init]) => init?.method === 'POST');
    expect(JSON.parse(String(actionCall?.[1]?.body))).toEqual({
      action: 'lint',
      options: {
        changed: true,
        files: ['one.go'],
        linters: ['golangci-lint'],
      },
    });
    expect(localStorage.getItem('gavel.project-action-options.v2')).toContain('golangci-lint');

    fireEvent.click(screen.getByRole('button', { name: 'Lint options: advanced' }));
    expect((await screen.findByTestId('advanced-options')).textContent).toContain('golangci-lint');
  });

  it('opens schema-driven commit options with the staged files', async () => {
    const fetchMock = vi.fn(async (input: RequestInfo | URL, init?: RequestInit) => {
      const url = String(input);
      if (url.endsWith('/actions/schema?action=commit')) {
        return {
          ok: true,
          json: async () => ({
            schemaVersion: 2,
            action: 'commit',
            schema: {
              type: 'object',
              properties: {
                files: { type: 'array', items: { type: 'string' } },
                message: { type: 'string' },
                precommit: { type: 'string' },
              },
            },
            defaults: { precommit: 'fail' },
          }),
        } as Response;
      }
      if (init?.method === 'POST') {
        return jsonResponse({ runId: 'commit-run-1', taskId: 'first' }, 202);
      }
      return { ok: true, json: async () => statusWithStates({ 'one.go': 'staged' }) } as Response;
    });
    vi.stubGlobal('fetch', fetchMock);

    renderStatus(<ProjectStatusView project={statusResponse.project} />);

    fireEvent.click(await screen.findByRole('checkbox', { name: 'Stage one.go' }));
    expect(await screen.findByRole('button', { name: 'Commit staged (1)' })).toBeTruthy();
    fireEvent.click(screen.getByRole('button', { name: 'Commit options: advanced' }));
    expect(await screen.findByLabelText('Advanced commit options')).toBeTruthy();
    expect((await screen.findByTestId('advanced-options')).textContent).toContain('"files":["one.go"]');
    fireEvent.click(screen.getByRole('button', { name: 'Commit staged' }));

    await waitFor(() => expect(fetchMock.mock.calls.some(([, init]) => init?.method === 'POST')).toBe(true));
    const actionCall = fetchMock.mock.calls.find(([, init]) => init?.method === 'POST');
    expect(String(actionCall?.[0])).toBe('/api/projects/gavel/commit-queue');
    expect(JSON.parse(String(actionCall?.[1]?.body))).toEqual({
      action: 'commit',
      options: {
        files: ['one.go'],
      },
    });
    expect(await screen.findByRole('region', { name: 'Commit tasks' })).toBeTruthy();
  });

  it('contains advanced commit render errors and can reopen the dialog', async () => {
    const storageKey = 'gavel.project-action-options.v2';
    localStorage.setItem(storageKey, '{');
    vi.stubGlobal('fetch', vi.fn(async (input: RequestInfo | URL) => {
      if (String(input).endsWith('/actions/schema?action=commit')) {
        return jsonResponse({
          schemaVersion: 2,
          action: 'commit',
          schema: { type: 'object', properties: {} },
          defaults: {},
        });
      }
      return jsonResponse(statusWithStates({ 'one.go': 'staged' }));
    }));
    renderStatus(<ProjectStatusView project={statusResponse.project} />);

    fireEvent.click(await screen.findByRole('checkbox', { name: 'Stage one.go' }));
    const advanced = await screen.findByRole('button', { name: 'Commit options: advanced' });
    fireEvent.click(advanced);
    const alert = await screen.findByText('Could not render advanced commit options.');
    const dialog = screen.getByLabelText('Advanced commit options');
    expect(dialog.contains(alert)).toBe(true);
    expect(within(dialog).queryByRole('button', { name: 'Commit staged' })).toBeNull();
    expect(screen.getByRole('button', { name: 'Commit staged (1)' })).toBeTruthy();
    fireEvent.click(within(dialog).getByRole('button', { name: 'Close' }));

    localStorage.removeItem(storageKey);
    fireEvent.click(advanced);
    expect(await screen.findByTestId('advanced-options')).toBeTruthy();
  });

  it.each([
    ['test', 'Test changed', 'Test details · gavel'],
    ['lint', 'Lint project', 'Lint details · gavel'],
  ] as const)('opens %s in the test-runner dialog backed by its SSE run id', async (action, button, title) => {
    const runId = `${action}-run-id`;
    const fetchMock = vi.fn(async (_input: RequestInfo | URL, init?: RequestInit) => {
      if (init?.method === 'POST') {
        return jsonResponse({ action, runId, running: true }, 202);
      }
      return { ok: true, json: async () => statusResponse } as Response;
    });
    vi.stubGlobal('fetch', fetchMock);

    renderStatus(<ProjectStatusView project={statusResponse.project} />);

    fireEvent.click(await screen.findByRole('button', { name: button }));

    expect(await screen.findByLabelText(title)).toBeTruthy();
    expect(useTestRunMock).toHaveBeenCalledWith({
      baseUrl: '/api/project-runs',
      enabled: true,
      runId,
      createEventSource: openEventStream,
    });
  });

  it('selects file and folder rows for diff without coupling checkbox clicks', async () => {
    vi.stubGlobal('fetch', vi.fn(async () => (
      { ok: true, json: async () => statusResponse }
    ) as Response));
    const onDiffPathChange = vi.fn();

    renderStatus(<ProjectStatusView project={statusResponse.project} onDiffPathChange={onDiffPathChange} />);

    const fileRow = await screen.findByRole('treeitem', { name: 'one.go' });
    fireEvent.click(within(fileRow).getByText('one.go'));
    expect(onDiffPathChange).toHaveBeenLastCalledWith('one.go');

    onDiffPathChange.mockClear();
    fireEvent.click(within(fileRow).getByRole('checkbox', { name: 'Stage one.go' }));
    expect(onDiffPathChange).not.toHaveBeenCalled();

    const folderRow = screen.getByRole('treeitem', { name: 'generated' });
    fireEvent.click(within(folderRow).getByText('generated'));
    expect(onDiffPathChange).toHaveBeenLastCalledWith('generated');
  });

  it('loads the selected working-tree diff into the right pane', async () => {
    const fetchMock = vi.fn(async (input: RequestInfo | URL) => {
      const url = String(input);
      if (url.includes('/diff?path=one.go')) {
        return { ok: true, json: async () => ({ path: 'one.go', diff: 'diff --git a/one.go b/one.go\n-old\n+new\n' }) } as Response;
      }
      return { ok: true, json: async () => statusResponse } as Response;
    });
    vi.stubGlobal('fetch', fetchMock);

    renderStatus(<ProjectStatusView project={statusResponse.project} diffPath="one.go" />);

    await waitFor(() => expect(fetchMock).toHaveBeenCalledWith('/api/projects/gavel/diff?path=one.go', expect.anything()));
    expect(await screen.findByRole('heading', { name: 'one.go' })).toBeTruthy();
  });

  it('reuses cached project status after remount', async () => {
    const fetchMock = vi.fn(async () => ({ ok: true, json: async () => statusResponse }) as Response);
    vi.stubGlobal('fetch', fetchMock);

    const first = renderStatus(<ProjectStatusView project={statusResponse.project} />);
    expect(await screen.findByText('feature/projects')).toBeTruthy();
    first.unmount();

    renderStatus(<ProjectStatusView project={statusResponse.project} />);
    expect(await screen.findByText('feature/projects')).toBeTruthy();
    expect(fetchMock).toHaveBeenCalledTimes(1);
  });

  it('does not overlap status polls and stops when the action becomes terminal', async () => {
    vi.useFakeTimers();
    const terminal = deferredResponse();
    const fetchMock = vi.fn()
      .mockResolvedValueOnce({ ok: true, json: async () => ({ ...statusResponse, action: { running: true } }) } as Response)
      .mockImplementation(() => terminal.promise);
    vi.stubGlobal('fetch', fetchMock);

    renderStatus(<ProjectStatusView project={statusResponse.project} />);
    await act(async () => undefined);
    expect(fetchMock).toHaveBeenCalledTimes(1);

    await act(async () => vi.advanceTimersByTimeAsync(3_000));
    expect(fetchMock).toHaveBeenCalledTimes(2);

    terminal.resolve({ ok: true, json: async () => ({ ...statusResponse, action: { running: false } }) } as Response);
    await act(async () => undefined);
    await act(async () => vi.advanceTimersByTimeAsync(3_000));
    expect(fetchMock).toHaveBeenCalledTimes(2);
  });

  it('pauses running-action status polling while hidden and refreshes when visible', async () => {
    vi.useFakeTimers();
    const fetchMock = vi.fn(async () => ({
      ok: true,
      json: async () => ({ ...statusResponse, action: { running: true } }),
    }) as Response);
    vi.stubGlobal('fetch', fetchMock);

    renderStatus(<ProjectStatusView project={statusResponse.project} />);
    await act(async () => undefined);
    expect(fetchMock).toHaveBeenCalledTimes(1);

    act(() => {
      Object.defineProperty(document, 'visibilityState', { configurable: true, value: 'hidden' });
      document.dispatchEvent(new Event('visibilitychange'));
    });
    await act(async () => vi.advanceTimersByTimeAsync(3_000));
    expect(fetchMock).toHaveBeenCalledTimes(1);

    act(() => {
      Object.defineProperty(document, 'visibilityState', { configurable: true, value: 'visible' });
      document.dispatchEvent(new Event('visibilitychange'));
    });
    await act(async () => undefined);
    expect(fetchMock).toHaveBeenCalledTimes(2);
  });
});
