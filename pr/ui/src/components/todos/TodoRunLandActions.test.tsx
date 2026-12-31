import type React from 'react';
import type { ReactNode } from 'react';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { fireEvent, render, screen, waitFor } from '@testing-library/react';
import { afterEach, describe, expect, it, vi } from 'vitest';
import type { TodoCommitFile, TodoRunLanding, TodoRunWorkspace, TodoSessionAttempt } from '../../types';
import type { LatestRunWorkspace } from './runWorkspace';
import { todoQueryKeys } from './todoQueries';
import { aiMergeBlockedReason, TodoRunLandActions } from './TodoRunLandActions';
import { setAuthMode } from '../../query';
import { runUsage } from './runUsageFixture';

/* oxlint-disable clicky-ui/prefer-clicky-components --
   These raw <button>s ARE the test doubles for clicky-ui's Button/SplitButton: the
   real SplitButton mounts floating-ui, which crashes under vitest. The SplitButton
   double renders its menu items inline so the draft-PR entry is reachable. */
vi.mock('@flanksource/clicky-ui/components', () => ({
  InputField: ({ value, onChange, className: _className, ...props }: Omit<React.InputHTMLAttributes<HTMLInputElement>, 'onChange'> & { onChange: (value: string) => void }) => (
    <input value={value} onChange={event => onChange(event.currentTarget.value)} {...props} />
  ),
  Button: ({ children, variant: _variant, size: _size, loading, disabled, ...props }: React.ButtonHTMLAttributes<HTMLButtonElement> & { variant?: string; size?: string; loading?: boolean }) => (
    <button type="button" disabled={disabled || loading} {...props}>{children}</button>
  ),
  SplitButton: ({ label, onClick, items, disabled, loading, title }: {
    label: ReactNode;
    onClick: () => void;
    items: { label: ReactNode; onSelect?: () => void }[];
    disabled?: boolean;
    loading?: boolean;
    title?: string;
  }) => (
    <div role="group" aria-label={title}>
      <button type="button" onClick={onClick} disabled={disabled || loading}>{label}</button>
      {/* react-doctor-disable-next-line react-doctor/no-array-index-as-key -- test mock renders a static items prop with no ids */}
      {items.map((item, index) => <button key={index} type="button" onClick={item.onSelect} disabled={disabled}>{item.label}</button>)}
    </div>
  ),
}));
/* oxlint-enable clicky-ui/prefer-clicky-components */

const DIR = '/repo';
const REF = 'todo-1';
const SETUP = '5e7a0000aaaa1111bbbb2222cccc3333dddd4444';
const HEAD = 'd0b5c966aaaa1111bbbb2222cccc3333dddd4444';
const LANDED = '1a2b3c4d5e6f1a2b3c4d5e6f1a2b3c4d5e6f1a2b';

const committed: TodoRunWorkspace = {
  worktree: { repo: DIR, branch: 'shell/289107d9', base: 'ba5e', setup: SETUP, head: HEAD, removed: true },
  commits: [{ sha: HEAD, message: 'feat: record the workspace' }],
};

function latestRun(workspace: TodoRunWorkspace, landing?: TodoRunLanding): LatestRunWorkspace {
  const attempt: TodoSessionAttempt = {
    promptRunId: 'run-2', ordinal: 2, usage: runUsage(), step: 'run', requested: {}, resolved: {},
    status: 'completed', processActive: false, state: 'succeeded', phase: 'finished',
    queuedAt: '2026-09-14T10:00:00Z', admissionSessionId: 'admission-2',
    createdAt: '2026-09-14T10:00:00Z', updatedAt: '2026-09-14T10:01:00Z',
    verification: null, workspace, landing,
  };
  return { attempt, workspace };
}

function renderActions(latest: LatestRunWorkspace, projectName?: string) {
  const client = new QueryClient({ defaultOptions: { queries: { retry: false }, mutations: { retry: false } } });
  const invalidate = vi.spyOn(client, 'invalidateQueries');
  render(
    <QueryClientProvider client={client}>
      <TodoRunLandActions dir={DIR} todoRef={REF} todoTitle="Rate limit /login" latest={latest} projectName={projectName} />
    </QueryClientProvider>,
  );
  return { invalidate };
}

function stubLand(status: number, body: unknown) {
  const fetchMock = vi.fn(async () => new Response(JSON.stringify(body), { status, headers: { 'Content-Type': 'application/json' } }));
  vi.stubGlobal('fetch', fetchMock);
  return fetchMock;
}

const runFiles: TodoCommitFile[] = [
  { path: 'middleware/ratelimit.go', status: 'added', adds: 80, dels: 0 },
  { path: 'handlers/login.go', previousPath: 'handlers/auth.go', status: 'renamed', adds: 4, dels: 1 },
  { path: 'scratch/notes.md', status: 'added', adds: 25, dels: 0 },
];

const openPR = { number: 7, url: 'https://github.com/acme/widgets/pull/7' };

// stubHostedLand answers the landing plan, with files the branch carries and the pull request open
// from it, and then the landing or the removal of files.
function stubHostedLand(
  files: TodoCommitFile[] | { status: number; error: string },
  landing: unknown,
  pullRequest: typeof openPR | null = null,
) {
  const fetchMock = vi.fn(async (input: RequestInfo | URL) => {
    const url = String(input);
    if (url.startsWith('/api/todos/land/plan?')) {
      const params = new URLSearchParams(url.split('?')[1]);
      expect([params.get('dir'), params.get('ref')]).toEqual([DIR, REF]);
      if (!Array.isArray(files)) return new Response(JSON.stringify({ error: files.error }), { status: files.status });
      return new Response(JSON.stringify({ branch: 'gavel/289107d9-run', base: 'main', start: SETUP, head: HEAD, files, pullRequest }), { status: 200 });
    }
    return new Response(JSON.stringify(landing), { status: 200 });
  });
  vi.stubGlobal('fetch', fetchMock);
  return fetchMock;
}

function landedBody(fetchMock: ReturnType<typeof vi.fn>) {
  const call = fetchMock.mock.calls.find(([url]) => url === '/api/todos/land') as unknown as [string, RequestInit] | undefined;
  expect(call, 'POST /api/todos/land').toBeTruthy();
  return JSON.parse(String(call![1].body));
}

function inHostedMode(test: () => Promise<void>) {
  return async () => {
    setAuthMode('clerk', vi.fn());
    try {
      await test();
    } finally {
      setAuthMode('none', vi.fn());
    }
  };
}

const prLanding = { landing: { promptRunId: 'run-2', targetBranch: 'main', landedSha: LANDED, commitCount: 1, landedAt: '2026-09-14T11:00:00Z', via: 'pr', prNumber: 7, prUrl: 'https://github.com/acme/widgets/pull/7' } };

function postedBody(fetchMock: ReturnType<typeof stubLand>) {
  const [url, init] = fetchMock.mock.calls[0] as unknown as [string, RequestInit];
  expect(url).toBe('/api/todos/land');
  expect(init.method).toBe('POST');
  return JSON.parse(String(init.body));
}

const mergeLanding: TodoRunLanding = {
  promptRunId: 'run-2', via: 'merge', targetBranch: 'main', landedSha: LANDED, commitCount: 1, landedAt: '2026-09-14T11:00:00Z',
};

afterEach(() => {
  vi.unstubAllGlobals();
  vi.restoreAllMocks();
});

describe('TodoRunLandActions', () => {
  it('posts a merge landing and refreshes the session detail and todo list', async () => {
    const fetchMock = stubLand(200, { landing: mergeLanding });
    const { invalidate } = renderActions(latestRun(committed));

    fireEvent.click(screen.getByRole('button', { name: /Merge into current branch/ }));

    await waitFor(() => expect(fetchMock).toHaveBeenCalledTimes(1));
    expect(postedBody(fetchMock)).toEqual({ ref: REF, dir: DIR, via: 'merge' });
    await waitFor(() => expect(invalidate).toHaveBeenCalledWith({ queryKey: todoQueryKeys.sessionDetail(DIR, REF) }));
    // The literal listingKey('todos'): importing cacheListings here loads clicky-ui's real hooks entry ahead
    // of this file's clicky-ui mocks, which then stop applying.
    expect(invalidate).toHaveBeenCalledWith({ queryKey: ['cache-resource', '/api/cache-data', 'todos'] });
    expect(await screen.findByText(/Merged into/)).toBeTruthy();
    expect(screen.queryByRole('button', { name: /Merge into current branch/ })).toBeNull();
  });

  it('lands a hosted run only as a pull request, titled from the todo, carrying every file its branch changed', inHostedMode(async () => {
    const fetchMock = stubHostedLand(runFiles, prLanding);
    renderActions(latestRun(committed));
    expect(screen.queryByRole('button', { name: /Merge into current branch/ })).toBeNull();
    expect((screen.getByRole('textbox', { name: 'PR title' }) as HTMLInputElement).value).toBe('Rate limit /login');
    expect((await screen.findByRole('checkbox', { name: 'scratch/notes.md' }) as HTMLInputElement).checked).toBe(true);

    fireEvent.click(screen.getByRole('button', { name: /^Create PR$/ }));

    await waitFor(() => expect(landedBody(fetchMock)).toEqual({ ref: REF, dir: DIR, via: 'pr', draft: false, title: 'Rate limit /login' }));
  }));

  it('opens a hosted PR with the title the user wrote, leaving out the files they unticked', inHostedMode(async () => {
    const fetchMock = stubHostedLand(runFiles, prLanding);
    renderActions(latestRun(committed));
    fireEvent.change(screen.getByRole('textbox', { name: 'PR title' }), { target: { value: '  Limit login attempts ' } });
    fireEvent.click(await screen.findByRole('checkbox', { name: 'scratch/notes.md' }));
    // A rename is one entry: leaving it out leaves out both of its paths.
    fireEvent.click(screen.getByRole('checkbox', { name: 'handlers/auth.go → handlers/login.go' }));

    fireEvent.click(screen.getByRole('button', { name: /Create draft PR/ }));

    await waitFor(() => expect(landedBody(fetchMock)).toEqual({
      ref: REF, dir: DIR, via: 'pr', draft: true, title: 'Limit login attempts',
      leaveOut: ['handlers/auth.go', 'handlers/login.go', 'scratch/notes.md'],
    }));
  }));

  it.each([
    ['a blank title', () => fireEvent.change(screen.getByRole('textbox', { name: 'PR title' }), { target: { value: '  ' } }), 'A PR needs a title.'],
    ['every file unticked', () => {
      for (const box of screen.getAllByRole('checkbox')) fireEvent.click(box);
    }, 'Tick at least one file to land.'],
  ])('refuses a hosted PR with %s, saying why', (_case, act, reason) => inHostedMode(async () => {
    const fetchMock = stubHostedLand(runFiles, prLanding);
    renderActions(latestRun(committed));
    await screen.findByRole('checkbox', { name: 'scratch/notes.md' });

    act();

    const create = screen.getByRole('button', { name: /^Create PR$/ }) as HTMLButtonElement;
    expect(create.disabled).toBe(true);
    expect(create.closest('[title]')?.getAttribute('title')).toBe(reason);
    expect(fetchMock.mock.calls.some(([url]) => url === '/api/todos/land')).toBe(false);
  })());

  it('says why a hosted run can\'t land while its files fail to load', inHostedMode(async () => {
    stubHostedLand({ status: 500, error: 'list the files branch gavel/289107d9-run changed since main: git failed' }, prLanding);
    renderActions(latestRun(committed));

    expect((await screen.findByRole('alert')).textContent).toContain('list the files branch gavel/289107d9-run changed since main: git failed');
    expect((screen.getByRole('button', { name: /^Create PR$/ }) as HTMLButtonElement).disabled).toBe(true);
  }));

  it('adds a hosted run to the pull request already open from its branch, as it is', inHostedMode(async () => {
    const fetchMock = stubHostedLand(runFiles, prLanding, openPR);
    renderActions(latestRun(committed));

    const add = await screen.findByRole('button', { name: 'Add to PR #7' });
    expect(screen.getByText('scratch/notes.md')).toBeTruthy();
    expect(screen.queryByRole('checkbox')).toBeNull();
    expect(screen.queryByRole('textbox', { name: 'PR title' })).toBeNull();
    expect(screen.queryByRole('button', { name: /Create draft PR/ })).toBeNull();

    fireEvent.click(add);

    await waitFor(() => expect(landedBody(fetchMock)).toEqual({ ref: REF, dir: DIR, via: 'pr', draft: false }));
  }));

  it('removes the files ticked from a landed run\'s open pull request', inHostedMode(async () => {
    const fetchMock = stubHostedLand(runFiles, { head: LANDED }, openPR);
    const { invalidate } = renderActions(latestRun(committed, { ...mergeLanding, via: 'pr', prNumber: 7, prUrl: openPR.url }));

    fireEvent.click(await screen.findByRole('button', { name: 'Remove files from PR #7' }));
    const remove = screen.getByRole('button', { name: 'Remove from PR' }) as HTMLButtonElement;
    expect((screen.getByRole('checkbox', { name: 'scratch/notes.md' }) as HTMLInputElement).checked).toBe(false);
    expect(remove.disabled).toBe(true);
    expect(remove.getAttribute('title')).toBe('Tick the files to take out of the pull request.');
    for (const box of screen.getAllByRole('checkbox')) fireEvent.click(box);
    expect(remove.disabled).toBe(true);
    expect(remove.getAttribute('title')).toBe('A pull request keeps at least one file.');
    fireEvent.click(screen.getByRole('checkbox', { name: 'middleware/ratelimit.go' }));

    fireEvent.click(remove);

    await waitFor(() => {
      const call = fetchMock.mock.calls.find(([url]) => url === '/api/todos/pr/remove-files') as unknown as [string, RequestInit] | undefined;
      expect(call, 'POST /api/todos/pr/remove-files').toBeTruthy();
      expect(call![1].method).toBe('POST');
      expect(JSON.parse(String(call![1].body))).toEqual({ ref: REF, dir: DIR, paths: ['handlers/auth.go', 'handlers/login.go', 'scratch/notes.md'] });
    });
    await waitFor(() => expect(invalidate).toHaveBeenCalledWith({ queryKey: todoQueryKeys.landPlan(DIR, REF) }));
  }));

  it('offers no removal once the landed run\'s pull request is closed', inHostedMode(async () => {
    const fetchMock = stubHostedLand(runFiles, prLanding, null);
    renderActions(latestRun(committed, { ...mergeLanding, via: 'pr', prNumber: 7, prUrl: openPR.url }));

    await waitFor(() => expect(fetchMock.mock.calls.some(([url]) => String(url).startsWith('/api/todos/land/plan?'))).toBe(true));
    expect(screen.getByRole('link', { name: /#7/ })).toBeTruthy();
    expect(screen.queryByRole('button')).toBeNull();
  }));

  it('posts a draft PR landing from the Create PR menu', async () => {
    const fetchMock = stubLand(200, {
      landing: { ...mergeLanding, via: 'pr', prNumber: 42, prUrl: 'https://github.com/acme/widgets/pull/42' },
    });
    renderActions(latestRun(committed));

    fireEvent.click(screen.getByRole('button', { name: /Create draft PR/ }));

    await waitFor(() => expect(fetchMock).toHaveBeenCalledTimes(1));
    expect(postedBody(fetchMock)).toEqual({ ref: REF, dir: DIR, via: 'pr', draft: true });
  });

  it('shows a recorded PR landing with its link, target and sha, and offers no actions', () => {
    renderActions(latestRun(committed, {
      ...mergeLanding, via: 'pr', prNumber: 42, prUrl: 'https://github.com/acme/widgets/pull/42',
    }));

    const link = screen.getByRole('link', { name: /#42/ });
    expect(link.getAttribute('href')).toBe('https://github.com/acme/widgets/pull/42');
    expect(screen.getByText('main')).toBeTruthy();
    expect(screen.getByText('1a2b3c4')).toBeTruthy();
    expect(screen.queryByRole('button')).toBeNull();
  });

  it('renders a 409 conflict inline and keeps the actions', async () => {
    stubLand(409, { error: 'cherry-pick of d0b5c96 onto main conflicts in: a.txt, b.txt' });
    renderActions(latestRun(committed));

    fireEvent.click(screen.getByRole('button', { name: /Merge into current branch/ }));

    const alert = await screen.findByRole('alert');
    expect(alert.textContent).toContain('conflicts in: a.txt, b.txt');
    expect(screen.getByRole('button', { name: /Merge into current branch/ })).toBeTruthy();
  });

  it('renders the cleanup failure of a recorded landing and still refreshes the detail', async () => {
    stubLand(500, { landing: mergeLanding, error: 'landed but could not remove worktree /repo/.worktrees/shell-289107d9' });
    const { invalidate } = renderActions(latestRun(committed));

    fireEvent.click(screen.getByRole('button', { name: /Merge into current branch/ }));

    expect((await screen.findByRole('alert')).textContent).toContain('could not remove worktree');
    expect(invalidate).toHaveBeenCalledWith({ queryKey: todoQueryKeys.sessionDetail(DIR, REF) });
  });

  it.each([
    ['a kept worktree holding uncommitted paths', {
      worktree: { ...committed.worktree, removed: false, kept: true, keptReason: 'commit failed', dirty: ['go.mod'] },
      commits: committed.commits,
    }, /1 uncommitted path/],
    ['a run with no commits past setup', { worktree: { ...committed.worktree, head: SETUP }, commits: [] }, /no commits to land/],
  ])('disables landing for %s, saying why', (_case, workspace: TodoRunWorkspace, reason) => {
    const fetchMock = stubLand(200, { landing: mergeLanding });
    renderActions(latestRun(workspace));

    const merge = screen.getByRole('button', { name: /Merge into current branch/ }) as HTMLButtonElement;
    expect(merge.disabled).toBe(true);
    expect((screen.getByRole('button', { name: /^Create PR$/ }) as HTMLButtonElement).disabled).toBe(true);
    expect(merge.closest('[title]')?.getAttribute('title')).toMatch(reason);
    fireEvent.click(merge);
    expect(fetchMock).not.toHaveBeenCalled();
  });
});

describe('aiMergeBlockedReason', () => {
  it.each([
    ['a workspace that is no project', { target: 'main', branch: 'shell/1' }, /not a registered project/],
    ['a run with no branch', { projectName: 'acme', target: 'main' }, /no branch to merge/],
    ['a checkout off any branch', { projectName: 'acme', branch: 'shell/1' }, /not on a branch/],
    ['a project checkout on a branch', { projectName: 'acme', target: 'main', branch: 'shell/1' }, /^$/],
  ])('explains %s', (_case, input, reason) => {
    expect(aiMergeBlockedReason(input)).toMatch(reason);
  });
});

describe('TodoRunLandActions AI merge fix', () => {
  const PROJECT = 'acme';
  const TARGET = 'feat/remote-runners';
  const MERGE_ERROR = 'git cherry-pick: error: Your local changes to the following files would be overwritten by merge:\n\tpr/ui/src/App.tsx';
  const projectGit = {
    base: 'main', baseSha: 'ba5e', currentBranch: TARGET, baseCheckedOut: false, upstreamAhead: 0, upstreamBehind: 0,
    worktrees: [], branches: [], computedAt: '2026-09-14T10:00:00Z', generation: 1,
  };

  // The merge fails; the project's git state, the AI merge's preparation and its prompt run are answered.
  function stubFailedMerge() {
    const requests: { url: string; body?: unknown }[] = [];
    const json = (status: number, body: unknown) => new Response(JSON.stringify(body), { status, headers: { 'Content-Type': 'application/json' } });
    vi.stubGlobal('fetch', vi.fn(async (input: RequestInfo | URL, init?: RequestInit) => {
      const url = String(input);
      requests.push({ url, ...(init?.body ? { body: JSON.parse(String(init.body)) } : {}) });
      if (url === '/api/todos/land') return json(409, { error: MERGE_ERROR });
      if (url === `/api/projects/${PROJECT}/git`) return json(200, projectGit);
      if (url === `/api/projects/${PROJECT}/branch/merge/prepare`) return json(200, { repo: DIR, worktree: '/cache/shell', executable: '/bin/gavel' });
      if (url === '/api/v1/prompt/run?args=branch-merge') return json(500, { error: 'no agent runtime' });
      throw new Error(`unexpected ${url}`);
    }));
    return requests;
  }

  it('renders a failed merge full width and hands it to the AI merge prompt onto the checkout\'s branch', async () => {
    const requests = stubFailedMerge();
    renderActions(latestRun(committed), PROJECT);

    fireEvent.click(screen.getByRole('button', { name: /Merge into current branch/ }));
    const alert = await screen.findByRole('alert');
    expect(alert.textContent).toContain('would be overwritten by merge');
    expect(alert.className).toContain('basis-full');
    const fix = await screen.findByRole('button', { name: /Fix with AI/ }) as HTMLButtonElement;
    await waitFor(() => expect(fix.disabled).toBe(false));
    fireEvent.click(fix);

    expect((await screen.findByRole('alert')).textContent).toBe('AI merge failed: Could not start the merge run: no agent runtime');
    expect(requests.find(request => request.url.endsWith('/merge/prepare'))?.body).toEqual({ branch: 'shell/289107d9', target: TARGET, source: 'new' });
    expect(requests.find(request => request.url.startsWith('/api/v1/prompt/run'))?.body).toEqual({ variables: {
      repo: DIR, worktree: '/cache/shell', gavelExecutable: '/bin/gavel', branch: 'shell/289107d9', base: TARGET,
      mode: 'incremental', message: '', conflicts: [], failure: expect.stringContaining('would be overwritten by merge'),
    } });
  });

  it('says why the AI fix is unavailable when the todo\'s workspace is no project', async () => {
    stubFailedMerge();
    renderActions(latestRun(committed));

    fireEvent.click(screen.getByRole('button', { name: /Merge into current branch/ }));

    expect((await screen.findByRole('button', { name: /Fix with AI/ }) as HTMLButtonElement).disabled).toBe(true);
    expect(screen.getByRole('alert').textContent).toContain('not a registered project');
  });
});
