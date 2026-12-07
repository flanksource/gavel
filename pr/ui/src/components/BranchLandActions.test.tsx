import type React from 'react';
import type { ReactNode } from 'react';
import type { SpecRuntimeBarProps } from '@flanksource/clicky-ui/ai';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { act, fireEvent, render, screen, waitFor, within } from '@testing-library/react';
import { afterEach, describe, expect, it, vi } from 'vitest';
import { queryKeys } from '../query';
import type { BranchMergeResult, GitWorktree } from '../types';
import { BranchLandActions, branchLandBlockedReasons, mergeTargets, type BranchLandActionsProps } from './BranchLandActions';
import type { ProjectFileStatus } from './ProjectStatusView';
import { uncommittedPlan, type UncommittedChoice } from './UncommittedChangesPrompt';

/* oxlint-disable clicky-ui/prefer-clicky-components --
   These raw elements ARE the test doubles for clicky-ui's Button/SplitButton/InputField:
   the real SplitButton mounts floating-ui, which crashes under vitest. The SplitButton
   double renders its menu items inline so the secondary entries are reachable; the Modal
   double renders in place instead of in a portal. */
vi.mock('@flanksource/clicky-ui/components', async (importOriginal) => ({
  SegmentedControl: (await importOriginal<typeof import('@flanksource/clicky-ui/components')>()).SegmentedControl,
  Modal: ({ children, footer, title }: { children: ReactNode; footer: ReactNode; title: string }) => (
    // oxlint-disable-next-line clicky-ui/no-adhoc-overlay -- this IS the stub standing in for clicky's Modal.
    <div role="dialog" aria-label={title}>{children}{footer}</div>
  ),
  Button: ({ children, variant: _variant, size: _size, loading, disabled, ...props }: React.ButtonHTMLAttributes<HTMLButtonElement> & { variant?: string; size?: string; loading?: boolean }) => (
    <button type="button" disabled={disabled || loading} {...props}>{children}</button>
  ),
  Combobox: ({ ariaLabel, value, onChange, options }: { ariaLabel: string; value: string; onChange: (value: string) => void; options: { value: string; label: string }[] }) => (
    <select aria-label={ariaLabel} value={value} onChange={event => onChange(event.currentTarget.value)}>
      {options.map(option => <option key={option.value} value={option.value}>{option.label}</option>)}
    </select>
  ),
  InputField: ({ value, onChange, disabled, ...props }: { value?: string; onChange?: (value: string) => void; disabled?: boolean; 'aria-label'?: string; placeholder?: string }) => (
    <input value={value} disabled={disabled} onChange={event => onChange?.(event.currentTarget.value)} {...props} />
  ),
  SplitButton: ({ label, onClick, items, disabled, primaryDisabled, loading, title }: {
    label: ReactNode;
    onClick: () => void;
    items: { label: ReactNode; onSelect?: () => void; disabled?: boolean; title?: string }[];
    disabled?: boolean;
    primaryDisabled?: boolean;
    loading?: boolean;
    title?: string;
  }) => (
    <div role="group" aria-label={title}>
      <button type="button" onClick={onClick} disabled={disabled || primaryDisabled || loading}>{label}</button>
      {/* react-doctor-disable-next-line react-doctor/no-array-index-as-key -- test stub renders a fixed menu list */}
      {items.map((item, index) => <button key={index} type="button" title={item.title} onClick={item.onSelect} disabled={disabled || item.disabled}>{item.label}</button>)}
    </div>
  ),
}));
// A commit queued from the uncommitted-changes prompt finishes at once.
vi.mock('@flanksource/clicky-ui/hooks', async importOriginal => ({
  ...await importOriginal<typeof import('@flanksource/clicky-ui/hooks')>(),
  usePrompts: () => ({ pending: [] }),
  useTaskRun: ({ id }: { id: string }) => (id
    ? { isComplete: true, status: 'complete', snapshots: [{ type: 'group', status: 'success' }] }
    : { isComplete: false, status: '', snapshots: [] }),
}));
// SessionTail is clicky-ui's (tested there); the double records which session it follows.
vi.mock('@flanksource/clicky-ui/ai', async importOriginal => ({
  ...await importOriginal<typeof import('@flanksource/clicky-ui/ai')>(),
  SessionTail: ({ src }: { src: string }) => <span data-testid="session-tail">{src}</span>,
  SpecRuntimeBar: ({ ariaLabel, fields, onChange }: SpecRuntimeBarProps) => (
    <div>
      {fields?.map(field => <span key={field.id} title={field.title}>{field.caption}</span>)}
      <button type="button" aria-label={ariaLabel} onClick={() => onChange({ model: MODEL, effort: 'high' })}>Choose model</button>
    </div>
  ),
}));
/* oxlint-enable clicky-ui/prefer-clicky-components */

// The run stream is the tab's event hub; this double hands each test the
// listeners the hook registered so it can play Captain's frames.
const streams = vi.hoisted(() => [] as { url: string; listeners: Map<string, (event: Event) => void>; closed: boolean }[]);
vi.mock('../eventHub', () => ({
  openEventStream: (url: string) => {
    const stream = { url, listeners: new Map<string, (event: Event) => void>(), closed: false };
    streams.push(stream);
    return {
      addEventListener: (name: string, listener: (event: Event) => void) => stream.listeners.set(name, listener),
      removeEventListener: (name: string, listener: (event: Event) => void) => {
        if (stream.listeners.get(name) === listener) stream.listeners.delete(name);
      },
      close: () => { stream.closed = true; },
    };
  },
}));

function emit(name: string, data: unknown) {
  const stream = streams.at(-1);
  if (!stream) throw new Error('no run stream was opened');
  act(() => stream.listeners.get(name)?.(new MessageEvent(name, { data: JSON.stringify(data) })));
}

const PROJECT = 'gavel';
const BRANCH = 'feat/git-panel';
const REPO = '/src/gavel';
const WORKTREE = '/src/gavel/.worktrees/git-panel';
const GAVEL_EXECUTABLE = '/opt/flanksource/gavel';
const MODEL = 'acme-large';

const changes = { staged: 0, unstaged: 0, both: 0, untracked: 0, conflict: 0, adds: 0, dels: 0 };
const projectGit = {
  base: 'main', currentBranch: 'main', baseCheckedOut: true, upstreamAhead: 0, upstreamBehind: 0, computedAt: '2026-10-13T00:00:00Z', generation: 1, branches: [],
  worktrees: [
    { path: REPO, branch: 'main', head: 'aaa', primary: true, detached: false, prunable: false, changes, ahead: 0, lastCommitAt: '2026-10-13T00:00:00Z' },
    { path: WORKTREE, branch: BRANCH, head: 'bbb', primary: false, detached: false, prunable: false, changes, ahead: 3, lastCommitAt: '2026-10-13T00:00:00Z' },
  ],
};

const ready: BranchLandActionsProps = {
  projectName: PROJECT,
  branch: BRANCH,
  base: 'main',
  ahead: 3,
  dirtyCount: 0,
  baseCheckedOut: true,
};

const mergeResult: BranchMergeResult = {
  targetBranch: 'main', landedSha: '1a2b3c4d5e6f1a2b3c4d5e6f1a2b3c4d5e6f1a2b', mode: 'squash', commits: 3, worktreeRemoved: true, branchDeleted: true,
};

function renderActions(props: Partial<BranchLandActionsProps> = {}) {
  const client = new QueryClient({ defaultOptions: { queries: { retry: false }, mutations: { retry: false } } });
  const invalidate = vi.spyOn(client, 'invalidateQueries');
  const onMerged = vi.fn();
  const { unmount } = render(
    <QueryClientProvider client={client}>
      <BranchLandActions {...ready} onMerged={onMerged} {...props} />
    </QueryClientProvider>,
  );
  return { invalidate, onMerged, unmount };
}

const json = (status: number, body: unknown) => new Response(JSON.stringify(body), { status, headers: { 'Content-Type': 'application/json' } });

// Every POST answers status/body; the project's git state (read for the
// primary checkout) is served separately and never counted as a land request.
function stubLand(status: number, body: unknown, git = projectGit) {
  const fetchMock = vi.fn(async (_url: string, _init?: RequestInit) => json(status, body));
  const prepare = vi.fn(async (_init?: RequestInit) => json(200, { repo: REPO, worktree: WORKTREE, executable: GAVEL_EXECUTABLE }));
  vi.stubGlobal('fetch', vi.fn(async (url: string, init?: RequestInit) => {
    if (url === `/api/projects/${PROJECT}/git`) return json(200, git);
    if (url === `/api/projects/${PROJECT}/branch/merge/prepare`) return prepare(init);
    if (url === '/api/chat/models') return json(200, [{ id: MODEL, provider: 'example', label: MODEL }]);
    if (url === '/api/chat/runtimes') return json(200, [{ family: 'example', provider: 'example', modes: [{ mode: 'agent' }] }]);
    return fetchMock(url, init);
  }));
  return Object.assign(fetchMock, { prepare });
}

function posted(fetchMock: ReturnType<typeof stubLand>, path: string) {
  const [url, init] = fetchMock.mock.calls[0] as unknown as [string, RequestInit];
  expect(url).toBe(`/api/projects/${PROJECT}/branch/${path}`);
  expect(init.method).toBe('POST');
  return JSON.parse(String(init.body));
}

afterEach(() => {
  vi.unstubAllGlobals();
  vi.restoreAllMocks();
  streams.length = 0;
});

describe('branchLandBlockedReasons', () => {
  it.each([
    ['a branch with nothing past main', { ahead: 0 }, { merge: /no commits ahead of main/, pr: /no commits ahead of main/ }],
    // A known worktree's uncommitted files are settled in the prompt, not refused.
    ['a known worktree with uncommitted changes', { dirtyCount: 2, worktreePath: '/work/gavel-feat' }, { merge: '', pr: '' }],
    ['uncommitted changes in an unknown worktree', { dirtyCount: 2 }, { merge: /2 uncommitted changes in the worktree/, pr: /2 uncommitted changes/ }],
    ['a main checkout that is off the base branch', { baseCheckedOut: false }, { merge: /not on main/, pr: '' }],
    ['a branch ready to land', {}, { merge: '', pr: '' }],
  ])('explains %s', (_label, overrides, expected) => {
    const reasons = branchLandBlockedReasons({ ...ready, ...overrides });

    for (const via of ['merge', 'pr'] as const) {
      const want = expected[via];
      if (want === '') expect(reasons[via]).toBe('');
      else expect(reasons[via]).toMatch(want);
    }
  });

  it('pluralises one uncommitted change', () => {
    expect(branchLandBlockedReasons({ ...ready, dirtyCount: 1 }).merge).toMatch(/1 uncommitted change[^s]/);
  });
});

describe('mergeTargets', () => {
  it('offers every other checked-out branch, sorted, but not the base, the branch itself, detached or prunable checkouts', () => {
    const at = (branch: string, extra: Partial<GitWorktree> = {}): GitWorktree => ({ ...projectGit.worktrees[1]!, path: `/wt/${branch || 'detached'}`, branch, ...extra });
    expect(mergeTargets({
      base: 'main',
      branch: BRANCH,
      worktrees: [projectGit.worktrees[0]!, projectGit.worktrees[1]!, at('release/2.x'), at('hotfix'), at('', { detached: true }), at('stale', { prunable: true })],
    })).toEqual([{ branch: 'hotfix', path: '/wt/hotfix' }, { branch: 'release/2.x', path: '/wt/release/2.x' }]);
  });
});

// The merge is confirmed in a dialog that picks the method; these drive it.
function openMergeDialog() {
  fireEvent.click(screen.getByRole('button', { name: /Merge into main/ }));
  return screen.getByRole('dialog', { name: `Merge ${BRANCH} into main` });
}
const confirmButton = (name: RegExp) => screen.getByRole('button', { name }) as HTMLButtonElement;

describe('BranchLandActions', () => {
  it('squash-merges from the dialog by default without a message, closes it and refreshes git, status and summary', async () => {
    const fetchMock = stubLand(200, mergeResult);
    const { invalidate, onMerged } = renderActions();

    openMergeDialog();
    expect(fetchMock).not.toHaveBeenCalled();
    fireEvent.click(confirmButton(/^Squash & merge$/));

    await waitFor(() => expect(fetchMock).toHaveBeenCalledTimes(1));
    expect(posted(fetchMock, 'merge')).toEqual({ branch: BRANCH, mode: 'squash' });
    await waitFor(() => expect(onMerged).toHaveBeenCalledWith(mergeResult));
    await waitFor(() => expect(screen.queryByRole('dialog')).toBeNull());
    expect(invalidate).toHaveBeenCalledWith({ queryKey: queryKeys.projectGitSummary() });
    expect(invalidate).toHaveBeenCalledWith({ queryKey: queryKeys.projectGit(PROJECT) });
    expect(invalidate).toHaveBeenCalledWith({ queryKey: queryKeys.projectStatusScope(PROJECT) });
  });

  it('reports the merge even when the merged branch view unmounts before the response', async () => {
    const fetchMock = stubLand(200, mergeResult);
    const { onMerged, unmount } = renderActions();

    openMergeDialog();
    fireEvent.click(confirmButton(/^Squash & merge$/));
    unmount();

    await waitFor(() => expect(fetchMock).toHaveBeenCalledTimes(1));
    await waitFor(() => expect(onMerged).toHaveBeenCalledWith(mergeResult));
  });

  it('sends the trimmed squash message typed in the dialog', async () => {
    const fetchMock = stubLand(200, mergeResult);
    renderActions();

    openMergeDialog();
    fireEvent.change(screen.getByRole('textbox', { name: 'Squash commit message' }), { target: { value: '  feat: git panel  ' } });
    fireEvent.click(confirmButton(/^Squash & merge$/));

    await waitFor(() => expect(fetchMock).toHaveBeenCalledTimes(1));
    expect(posted(fetchMock, 'merge')).toEqual({ branch: BRANCH, mode: 'squash', message: 'feat: git panel' });
  });

  it('picks each-commit in the dialog, hides the squash message and never sends it', async () => {
    const fetchMock = stubLand(200, { ...mergeResult, mode: 'incremental' });
    renderActions();

    const dialog = openMergeDialog();
    expect(Array.from(dialog.querySelectorAll('[role="radio"]')).map(radio => radio.textContent)).toEqual(['Squash', 'Each commit', 'With AI']);
    fireEvent.change(screen.getByRole('textbox', { name: 'Squash commit message' }), { target: { value: 'ignored' } });
    fireEvent.click(screen.getByRole('radio', { name: /Each commit/ }));
    expect(screen.queryByRole('textbox', { name: 'Squash commit message' })).toBeNull();
    fireEvent.click(confirmButton(/^Merge each commit$/));

    await waitFor(() => expect(fetchMock).toHaveBeenCalledTimes(1));
    expect(posted(fetchMock, 'merge')).toEqual({ branch: BRANCH, mode: 'incremental' });
  });

  it('merges into a target picked from the split button, naming it in the dialog and the request', async () => {
    const release = { ...projectGit.worktrees[1]!, path: '/src/gavel/.worktrees/release', branch: 'release/1.x', ahead: 0 };
    const fetchMock = stubLand(200, { ...mergeResult, targetBranch: 'release/1.x' }, { ...projectGit, worktrees: [...projectGit.worktrees, release] });
    renderActions();

    fireEvent.click(await screen.findByRole('button', { name: /Merge into release\/1\.x/ }));
    const dialog = screen.getByRole('dialog', { name: `Merge ${BRANCH} into release/1.x` });
    expect(dialog.textContent).toContain('Squashes every commit into one commit on release/1.x.');
    fireEvent.click(confirmButton(/^Squash & merge$/));

    await waitFor(() => expect(fetchMock).toHaveBeenCalledTimes(1));
    expect(posted(fetchMock, 'merge')).toEqual({ branch: BRANCH, mode: 'squash', target: 'release/1.x' });
  });

  it.each([
    ['Create PR', false],
    ['Create draft PR', true],
  ])('opens a PR from "%s" and links it', async (name, draft) => {
    const fetchMock = stubLand(200, { number: 42, url: 'https://github.com/acme/widgets/pull/42', topicBranch: 'gavel/feat-git-panel' });
    const { onMerged } = renderActions();

    fireEvent.click(screen.getByRole('button', { name: new RegExp(`^${name}$`) }));

    await waitFor(() => expect(fetchMock).toHaveBeenCalledTimes(1));
    expect(posted(fetchMock, 'pr')).toEqual({ branch: BRANCH, draft });
    const link = await screen.findByRole('link', { name: /#42/ });
    expect(link.getAttribute('href')).toBe('https://github.com/acme/widgets/pull/42');
    expect(onMerged).not.toHaveBeenCalled();
  });

  it('lists conflicting paths and only offers the prompt after a confirmed rollback', async () => {
    stubLand(409, { error: 'squash of feat/git-panel onto main conflicts', conflicts: ['a.txt', 'dir/b.txt'] });
    renderActions();

    const dialog = openMergeDialog();
    fireEvent.click(confirmButton(/^Squash & merge$/));

    const alert = await screen.findByRole('alert');
    expect(dialog.contains(alert)).toBe(true);
    expect(alert.textContent).toContain('conflicts');
    expect(Array.from(alert.querySelectorAll('li')).map(item => item.textContent)).toEqual(['a.txt', 'dir/b.txt']);
    expect(confirmButton(/^Squash & merge$/).disabled).toBe(false);
    expect(screen.queryByRole('button', { name: 'Send to prompt' })).toBeNull();
  });

  it('shows a refused PR inline as a plain error', async () => {
    stubLand(409, { error: 'worktree is dirty' });
    renderActions();

    fireEvent.click(screen.getByRole('button', { name: /Create draft PR/ }));

    const alert = await screen.findByRole('alert');
    expect(alert.textContent).toContain('worktree is dirty');
    expect(alert.querySelector('li')).toBeNull();
  });

  it.each([
    ['ahead', { ahead: 0 }, 'The branch has no commits ahead of main.'],
    ['dirty', { dirtyCount: 3 }, '3 uncommitted changes in the worktree: commit or discard them before landing.'],
  ])('says in the dialog, not inline, why a %s-blocked branch cannot merge, and disables PR', (_label, overrides, reason) => {
    const fetchMock = stubLand(200, mergeResult);
    renderActions(overrides);

    expect(screen.queryByText(reason)).toBeNull();
    expect((screen.getByRole('button', { name: /^Create PR$/ }) as HTMLButtonElement).disabled).toBe(true);
    expect((screen.getByRole('button', { name: /Create draft PR/ }) as HTMLButtonElement).disabled).toBe(true);
    const dialog = openMergeDialog();
    expect(dialog.textContent).toContain(reason);
    expect(confirmButton(/^Squash & merge$/).disabled).toBe(true);
    fireEvent.click(confirmButton(/^Squash & merge$/));
    expect(fetchMock).not.toHaveBeenCalled();
  });

  it('refuses only the merge when the main checkout is off the base branch', () => {
    renderActions({ baseCheckedOut: false });

    expect((screen.getByRole('button', { name: /^Create PR$/ }) as HTMLButtonElement).disabled).toBe(false);
    openMergeDialog();
    expect(screen.getByText('The main checkout is not on main: check out main there before merging.')).toBeTruthy();
    expect(confirmButton(/^Squash & merge$/).disabled).toBe(true);
    fireEvent.click(screen.getByRole('radio', { name: /Each commit/ }));
    expect(confirmButton(/^Merge each commit$/).disabled).toBe(true);
  });
});

describe('BranchLandActions AI merge', () => {
  const RUN = 'run-1';
  const SESSION = 'session-1';
  // Opens the dialog on the AI method and returns its confirm button.
  const chooseAIMerge = () => {
    openMergeDialog();
    fireEvent.click(screen.getByRole('radio', { name: /With AI/ }));
    return () => confirmButton(/^Merge with AI$/);
  };

  function startedRun(fetchMock: ReturnType<typeof stubLand>, call = 0) {
    const [url, init] = fetchMock.mock.calls[call] as unknown as [string, RequestInit];
    expect(url).toBe('/api/v1/prompt/run?args=branch-merge');
    expect(init.method).toBe('POST');
    return JSON.parse(String(init.body));
  }

  it('runs the branch-merge prompt from the dialog, tails its session and reports the landed merge', async () => {
    const fetchMock = stubLand(200, { runId: RUN, status: 'running' });
    const { onMerged } = renderActions({ worktreePath: WORKTREE });

    const aiMerge = chooseAIMerge();
    await waitFor(() => expect(aiMerge().disabled).toBe(false));
    fireEvent.change(screen.getByRole('textbox', { name: 'Squash commit message' }), { target: { value: ' feat: git panel ' } });
    fireEvent.click(aiMerge());

    await waitFor(() => expect(fetchMock).toHaveBeenCalledTimes(1));
    expect(startedRun(fetchMock).variables).toEqual({
      repo: REPO, worktree: WORKTREE, branch: BRANCH, base: 'main', mode: 'squash',
      message: 'feat: git panel', conflicts: [], gavelExecutable: GAVEL_EXECUTABLE,
    });
    await waitFor(() => expect(streams.at(-1)?.url).toBe(`/api/captain/prompt/runs/${RUN}/stream`));
    expect(screen.getByText(/Starting the AI merge/)).toBeTruthy();

    emit('run', { runId: RUN, sessionId: SESSION });
    expect(screen.getByTestId('session-tail').textContent).toBe(`/api/captain/sessions/${SESSION}`);
    expect(aiMerge().disabled).toBe(true);
    expect(screen.getByRole('button', { name: /Merging with AI/ })).toBeTruthy();

    emit('done', { runId: RUN, sessionId: SESSION, success: true });
    expect(onMerged).toHaveBeenCalledWith({
      targetBranch: 'main', landedSha: '', mode: 'squash', commits: 3, worktreeRemoved: true, branchDeleted: true,
    });
    expect(streams.at(-1)?.closed).toBe(true);
    expect(screen.queryByTestId('session-tail')).toBeNull();
  });

  it.each([['a conflict', ['a.txt']], ['another merge failure', []]] as const)('offers to send %s to the prompt only after aborting', async (_label, conflicts) => {
    const error = 'cherry-pick of feat/git-panel onto main failed';
    const fetchMock = stubLand(409, { error, aborted: true, conflicts });
    renderActions({ worktreePath: WORKTREE });

    openMergeDialog();
    fireEvent.click(screen.getByRole('radio', { name: /Each commit/ }));
    fireEvent.click(confirmButton(/^Merge each commit$/));
    const resolve = await screen.findByRole('button', { name: 'Send to prompt' });
    await waitFor(() => expect((resolve as HTMLButtonElement).disabled).toBe(false));
    expect(fetchMock).toHaveBeenCalledTimes(1);
    fetchMock.mockImplementationOnce(async () => json(200, { runId: RUN, status: 'running' }));
    fireEvent.click(resolve);

    await waitFor(() => expect(fetchMock).toHaveBeenCalledTimes(2));
    expect(startedRun(fetchMock, 1).variables).toMatchObject({ mode: 'incremental', conflicts, failure: error });
    await waitFor(() => expect(screen.queryByRole('button', { name: 'Send to prompt' })).toBeNull());
  });

  it('shows a failed run and reports no merge, also once the dialog is closed', async () => {
    stubLand(200, { runId: RUN, status: 'running' });
    const { onMerged } = renderActions({ worktreePath: WORKTREE });

    const aiMerge = chooseAIMerge();
    await waitFor(() => expect(aiMerge().disabled).toBe(false));
    fireEvent.click(aiMerge());
    await waitFor(() => expect(streams).toHaveLength(1));
    emit('error', { runId: RUN, success: false, error: 'workflow.after[0] "git merge --squash" failed' });

    expect((await screen.findByRole('alert')).textContent).toContain('AI merge failed: workflow.after[0]');
    fireEvent.click(screen.getByRole('button', { name: 'Cancel' }));
    expect(screen.queryByRole('dialog')).toBeNull();
    expect(screen.getByRole('alert').textContent).toContain('AI merge failed: workflow.after[0]');
    expect(onMerged).not.toHaveBeenCalled();
    expect(streams[0]?.closed).toBe(true);
  });

  it('fails a run Captain has forgotten once the stream drops, instead of waiting forever', async () => {
    const fetchMock = stubLand(200, { runId: RUN, status: 'running' });
    renderActions({ worktreePath: WORKTREE });

    const aiMerge = chooseAIMerge();
    await waitFor(() => expect(aiMerge().disabled).toBe(false));
    fireEvent.click(aiMerge());
    await waitFor(() => expect(streams).toHaveLength(1));
    fetchMock.mockImplementationOnce(async () => new Response('unknown run', { status: 404 }));
    act(() => streams[0]?.listeners.get('error')?.(new Event('error')));

    expect((await screen.findByRole('alert')).textContent).toContain('no longer knows this merge run');
    expect(fetchMock.mock.calls.at(-1)?.[0]).toBe(`/api/captain/prompt/runs/${RUN}`);
    expect(streams[0]?.closed).toBe(true);
  });

  it('requires a new worktree for an unchecked-out branch and passes the runtime and prepared path to Captain', async () => {
    const fetchMock = stubLand(200, { runId: RUN }, { ...projectGit, worktrees: [projectGit.worktrees[0]!] });
    renderActions();

    const aiMerge = chooseAIMerge();
    fireEvent.click(await screen.findByRole('button', { name: 'AI merge runtime' }));
    expect(screen.getByTitle('Source — New worktree').textContent).toContain('New worktree');
    expect(fetchMock.prepare).not.toHaveBeenCalled();
    expect(fetchMock).not.toHaveBeenCalled();
    fireEvent.click(aiMerge());

    await waitFor(() => expect(fetchMock).toHaveBeenCalledTimes(1));
    expect(fetchMock.prepare).toHaveBeenCalledWith(expect.objectContaining({
      method: 'POST',
      body: JSON.stringify({ branch: BRANCH, target: 'main', source: 'new' }),
    }));
    expect(startedRun(fetchMock)).toEqual({
      variables: { repo: REPO, worktree: WORKTREE, branch: BRANCH, base: 'main', mode: 'squash', message: '', conflicts: [], gavelExecutable: GAVEL_EXECUTABLE },
      spec: { model: MODEL, effort: 'high' },
    });
  });

  it('surfaces a failed worktree preparation without starting the prompt', async () => {
    const fetchMock = stubLand(200, { runId: RUN });
    fetchMock.prepare.mockResolvedValueOnce(json(409, { error: 'The branch is already checked out' }));
    renderActions();

    const aiMerge = chooseAIMerge();
    await waitFor(() => expect(aiMerge().disabled).toBe(false));
    fireEvent.click(aiMerge());

    expect((await screen.findByRole('alert')).textContent).toContain('The branch is already checked out');
    expect(fetchMock).not.toHaveBeenCalled();
  });
});

describe('uncommittedPlan', () => {
  const file = (path: string, state: ProjectFileStatus['state']) => ({ path, state } as ProjectFileStatus);
  const files = [file('notes.md', 'untracked'), file('a.go', 'unstaged'), file('b.go', 'conflict')];

  it.each([
    ['defaults untracked files to ignore and changed files to commit', {}, 'pr', { ignore: ['notes.md'], commit: ['a.go', 'b.go'], leave: [], blocked: /Resolve the conflicts in b\.go/ }],
    ['leaves files out of a PR', { 'b.go': 'leave' }, 'pr', { ignore: ['notes.md'], commit: ['a.go'], leave: ['b.go'], blocked: /^$/ }],
    ['refuses to leave files behind a merge', { 'b.go': 'leave' }, 'merge', { ignore: ['notes.md'], commit: ['a.go'], leave: ['b.go'], blocked: /removes the worktree/ }],
  ] as const)('%s', (_label, choices, intent, want) => {
    const plan = uncommittedPlan({ files, choices: choices as Record<string, UncommittedChoice>, intent });
    expect({ ignore: plan.ignore, commit: plan.commit, leave: plan.leave }).toEqual({ ignore: want.ignore, commit: want.commit, leave: want.leave });
    expect(plan.blocked).toMatch(want.blocked);
  });
});

describe('BranchLandActions uncommitted changes prompt', () => {
  const statusUrl = `/api/projects/${PROJECT}/status?worktree=${encodeURIComponent(WORKTREE)}`;
  const dirtyFiles = [{ path: 'notes.md', state: 'untracked' }, { path: 'a.go', state: 'unstaged' }];

  // The worktree is dirty until the prompt applies its choices; every POST is recorded.
  function stubWorktree() {
    const posts: { url: string; body: unknown }[] = [];
    let applied = false;
    vi.stubGlobal('fetch', vi.fn(async (url: string, init?: RequestInit) => {
      if (url === `/api/projects/${PROJECT}/git`) return json(200, projectGit);
      if (url === statusUrl) return json(200, { workDir: WORKTREE, branch: BRANCH, files: applied ? [] : dirtyFiles });
      if (init?.method !== 'POST') throw new Error(`unexpected ${url}`);
      posts.push({ url, body: JSON.parse(String(init.body)) });
      if (url.startsWith(`/api/projects/${PROJECT}/commit-queue`)) { applied = true; return json(202, { runId: 'commit-1' }); }
      if (url.endsWith('/branch/pr')) return json(200, { number: 5, url: 'https://example.com/acme/pull/5', topicBranch: 'feat/x' });
      return json(200, {});
    }));
    return posts;
  }

  it('asks what to do with each uncommitted file before a PR, applies it, then opens the PR', async () => {
    const posts = stubWorktree();
    renderActions({ dirtyCount: 2, worktreePath: WORKTREE });

    fireEvent.click(screen.getByRole('button', { name: /^Create PR$/ }));
    const dialog = await screen.findByRole('dialog', { name: `Uncommitted changes in ${BRANCH}` });
    await within(dialog).findByText('notes.md');
    fireEvent.click(within(dialog).getByRole('button', { name: 'Commit 1, ignore 1' }));
    fireEvent.click(await within(dialog).findByRole('button', { name: 'Continue to PR' }));

    await waitFor(() => expect(posts.map(post => post.url.split('?')[0])).toEqual([
      `/api/projects/${PROJECT}/ignore`,
      `/api/projects/${PROJECT}/stage`,
      `/api/projects/${PROJECT}/commit-queue`,
      `/api/projects/${PROJECT}/branch/pr`,
    ]));
    expect(posts.map(post => post.body)).toEqual([
      { path: 'notes.md' },
      { paths: ['a.go'], unstage: false },
      { action: 'commit', files: ['a.go'], worktree: WORKTREE },
      { branch: BRANCH, draft: false },
    ]);
    expect(posts[0]!.url).toContain(`worktree=${encodeURIComponent(WORKTREE)}`);
  });

  it('opens a PR without the files the user leaves out, committing nothing', async () => {
    const posts = stubWorktree();
    renderActions({ dirtyCount: 2, worktreePath: WORKTREE });

    fireEvent.click(screen.getByRole('button', { name: /Create draft PR/ }));
    const dialog = await screen.findByRole('dialog', { name: `Uncommitted changes in ${BRANCH}` });
    await within(dialog).findByText('notes.md');
    for (const path of ['notes.md', 'a.go']) {
      fireEvent.click(within(within(dialog).getByRole('radiogroup', { name: `What to do with ${path}` })).getByRole('radio', { name: /Leave/ }));
    }
    fireEvent.click(within(dialog).getByRole('button', { name: 'Continue to PR without 2 files' }));

    await waitFor(() => expect(posts).toEqual([{ url: `/api/projects/${PROJECT}/branch/pr`, body: { branch: BRANCH, draft: true } }]));
  });

  it('offers a merge only commit or ignore, then opens the merge dialog once the worktree is clean', async () => {
    stubWorktree();
    renderActions({ dirtyCount: 2, worktreePath: WORKTREE });

    fireEvent.click(screen.getByRole('button', { name: /Merge into main/ }));
    const dialog = await screen.findByRole('dialog', { name: `Uncommitted changes in ${BRANCH}` });
    await within(dialog).findByText('notes.md');
    expect(within(dialog).queryByRole('radio', { name: /Leave/ })).toBeNull();
    fireEvent.click(within(dialog).getByRole('button', { name: 'Commit 1, ignore 1' }));
    fireEvent.click(await within(dialog).findByRole('button', { name: 'Continue to merge' }));

    expect(await screen.findByRole('dialog', { name: `Merge ${BRANCH} into main` })).toBeTruthy();
  });
});

describe('BranchLandActions cherry pick', () => {
  const NEWER = 'b'.repeat(40);
  const OLDER = 'a'.repeat(40);
  const commit = (hash: string, subject: string) => ({ hash, subject, authorName: 'Ada', authorEmail: 'ada@example.com', authorDate: '2026-10-13T00:00:00Z' });
  const candidates = (url: URL) => ({
    target: url.searchParams.get('target') ?? 'main',
    remote: url.searchParams.get('remote') === 'true',
    targets: url.searchParams.get('remote') === 'true' ? ['main', 'release'] : ['main', 'hotfix'],
    commits: [commit(NEWER, 'feat: add b'), commit(OLDER, 'feat: add a')],
  });

  // GETs answer the candidates for the asked target; the POST answers result.
  function stubCherryPick(result: unknown) {
    const gets: URL[] = [];
    const post = vi.fn(async (_init?: RequestInit) => json(200, result));
    vi.stubGlobal('fetch', vi.fn(async (url: string, init?: RequestInit) => {
      if (url === `/api/projects/${PROJECT}/git`) return json(200, projectGit);
      const parsed = new URL(url, 'http://dashboard');
      if (parsed.pathname !== `/api/projects/${PROJECT}/branch/cherry-pick`) throw new Error(`unexpected ${url}`);
      if (init?.method === 'POST') return post(init);
      gets.push(parsed);
      return json(200, candidates(parsed));
    }));
    return { gets, post };
  }

  const openCherryPick = async () => {
    fireEvent.click(screen.getByRole('button', { name: /Cherry pick…/ }));
    return screen.findByRole('dialog', { name: `Cherry-pick from ${BRANCH}` });
  };

  it('opens a PR against origin carrying only the chosen commit', async () => {
    const { gets, post } = stubCherryPick({ targetBranch: 'main', commits: 1, number: 9, url: 'https://example.com/acme/pull/9', topicBranch: 'feat/b' });
    const { invalidate } = renderActions();

    await openCherryPick();
    fireEvent.click(await screen.findByRole('checkbox', { name: /feat: add b/ }));
    fireEvent.click(screen.getByRole('button', { name: /^Open PR with 1 commit$/ }));

    await waitFor(() => expect(post).toHaveBeenCalledTimes(1));
    expect(gets[0]?.search).toBe(`?branch=${encodeURIComponent(BRANCH)}&remote=true`);
    expect(JSON.parse(String(post.mock.calls[0]![0]!.body))).toEqual({ branch: BRANCH, target: 'main', remote: true, commits: [NEWER] });
    expect((await screen.findByRole('status')).textContent).toBe('Opened #9 from feat/b with 1 commit.');
    expect(invalidate).toHaveBeenCalledWith({ queryKey: queryKeys.projectGit(PROJECT) });
  });

  it('cherry-picks onto a chosen local branch, listing the commits in history order', async () => {
    const { gets, post } = stubCherryPick({ targetBranch: 'hotfix', commits: 2, landedSha: 'c'.repeat(40) });
    renderActions();

    await openCherryPick();
    fireEvent.click(screen.getByRole('radio', { name: /Local/ }));
    await waitFor(() => expect(gets.at(-1)?.searchParams.get('remote')).toBe('false'));
    fireEvent.change(await screen.findByRole('combobox', { name: 'Target branch' }), { target: { value: 'hotfix' } });
    await waitFor(() => expect(gets.at(-1)?.searchParams.get('target')).toBe('hotfix'));
    fireEvent.click(await screen.findByRole('checkbox', { name: /feat: add a/ }));
    fireEvent.click(screen.getByRole('checkbox', { name: /feat: add b/ }));
    fireEvent.click(screen.getByRole('button', { name: /^Cherry-pick 2 commits onto hotfix$/ }));

    await waitFor(() => expect(post).toHaveBeenCalledTimes(1));
    expect(JSON.parse(String(post.mock.calls[0]![0]!.body))).toEqual({ branch: BRANCH, target: 'hotfix', remote: false, commits: [NEWER, OLDER] });
    expect((await screen.findByRole('status')).textContent).toBe(`Cherry-picked 2 commits onto hotfix at ${'c'.repeat(8)}.`);
  });

  it('keeps the submit disabled until a commit is chosen', async () => {
    stubCherryPick({});
    renderActions();

    await openCherryPick();
    await screen.findByRole('checkbox', { name: /feat: add b/ });

    expect((screen.getByRole('button', { name: /^Open PR with 0 commits$/ }) as HTMLButtonElement).disabled).toBe(true);
  });
});
