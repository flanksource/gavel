import type { ReactNode } from 'react';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { act, fireEvent, render, screen, waitFor } from '@testing-library/react';
import { afterEach, describe, expect, it, vi } from 'vitest';
import { PRActions } from './PRActions';
import { prActionForms } from './PRActionDialog';
import { ModalProvider } from '@flanksource/clicky-ui/components';
import { queryKeys } from '../query';
import type { PRDetail, PRItem } from '../types';

vi.mock('@flanksource/clicky-ui/components', async (importOriginal) => {
  const { Button, DropdownMenu, SegmentedControl, Switch, ModalProvider, useModal, zIndex } = await importOriginal<typeof import('@flanksource/clicky-ui/components')>();
  return {
  Button,
  SegmentedControl,
  Switch,
  ModalProvider,
  useModal,
  zIndex,
  SplitButton: ({ label, onClick, title, disabled, items }: { label: ReactNode; onClick?: () => void; title?: string; disabled?: boolean; items?: Array<{ label: ReactNode; onSelect?: () => void }> }) => (
    <div><Button onClick={onClick} title={title} disabled={disabled}>{label}</Button>
      {/* react-doctor-disable-next-line react-doctor/no-array-index-as-key -- test stub renders a fixed menu list */}
      {items?.map((item, index) => <Button key={index} onClick={item.onSelect} disabled={disabled}>{item.label}</Button>)}
    </div>
  ),
  DropdownMenu,
  Modal: ({ children, footer, title, error, minimized }: { children: ReactNode; footer: ReactNode; title: string; error?: ReactNode; minimized?: boolean }) => !minimized && (
    // oxlint-disable-next-line clicky-ui/no-adhoc-overlay -- this IS the stub standing in for clicky's Modal.
    <div role="dialog" aria-label={title}>{children}{error && <div role="alert">{error}</div>}{footer}</div>
  ),
  };
});

// SessionTail is clicky-ui's (tested there); the double records which session it follows.
vi.mock('@flanksource/clicky-ui/ai', () => ({
  SessionTail: ({ src }: { src: string }) => <span data-testid="session-tail">{src}</span>,
}));

// The AI rebase run stream is the tab's event hub; this double lets a test play Captain's frames.
const streams = vi.hoisted(() => [] as { url: string; listeners: Map<string, (event: Event) => void> }[]);
vi.mock('../eventHub', () => ({
  openEventStream: (url: string) => {
    const stream = { url, listeners: new Map<string, (event: Event) => void>() };
    streams.push(stream);
    return {
      addEventListener: (name: string, listener: (event: Event) => void) => stream.listeners.set(name, listener),
      removeEventListener: (name: string, listener: (event: Event) => void) => {
        if (stream.listeners.get(name) === listener) stream.listeners.delete(name);
      },
      close: () => {},
    };
  },
}));

function makePR(overrides: Partial<PRItem> = {}): PRItem {
  return {
    number: 7,
    title: 'Test PR',
    author: 'octocat',
    repo: 'acme/widget',
    source: 'feature',
    target: 'main',
    state: 'OPEN',
    checkStatus: { passed: 3, failed: 0, pending: 0, running: 0 },
    isDraft: false,
    url: 'https://github.com/acme/widget/pull/7',
    updatedAt: '2026-01-01T00:00:00Z',
    ...overrides,
  };
}

const detail = { pr: { nodeId: 'PR_node_7', state: 'OPEN' } } as PRDetail;

const prCommit = (oid: string, messageHeadline: string) => ({
  oid, messageHeadline, committedDate: '2026-01-01T00:00:00Z', additions: 1, deletions: 0, changedFiles: 1,
});
const mergeDetail = { pr: {
  nodeId: 'PR_node_7', state: 'OPEN', headRefOid: 'head-1', title: 'Add widgets', headRefName: 'feature',
  prCommits: [prCommit('a'.repeat(40), 'feat: add widget'), prCommit('b'.repeat(40), 'test: cover widget')],
} } as PRDetail;

function renderActions(props: Partial<React.ComponentProps<typeof PRActions>> = {}) {
  const client = new QueryClient({ defaultOptions: { queries: { retry: false }, mutations: { retry: false } } });
  const tree = (child: ReactNode) => <QueryClientProvider client={client}>
    <ModalProvider scope="gavel:pr-actions-test" forms={prActionForms}>{child}</ModalProvider>
  </QueryClientProvider>;
  return { client, tree, ...render(tree(<PRActions pr={makePR()} detail={detail} {...props} />)) };
}

afterEach(() => {
  window.sessionStorage.clear();
  vi.unstubAllGlobals();
  vi.restoreAllMocks();
});

function openActions() {
  fireEvent.click(screen.getByRole('button', { name: 'Pull request actions' }));
}

describe('PRActions', () => {
  it('explains unstable checks and refreshes without merging, then reflects the live PR state', () => {
    const onChanged = vi.fn();
    const fetchMock = vi.fn();
    vi.stubGlobal('fetch', fetchMock);
    const { client } = renderActions({ onChanged, detail: { pr: {
      ...mergeDetail.pr!, mergeStateStatus: 'UNSTABLE',
      statusCheckRollup: [{ name: 'Docker', status: 'IN_PROGRESS', conclusion: '' }],
    } } });
    openActions();
    fireEvent.click(screen.getByRole('menuitem', { name: 'Merge' }));
    expect(screen.getByRole<HTMLButtonElement>('button', { name: 'Auto-merge' }).disabled).toBe(true);
    expect(screen.getByRole('status').textContent).toContain('Docker');
    fireEvent.click(screen.getByRole('button', { name: 'Refresh checks' }));
    expect(onChanged).toHaveBeenCalledOnce();
    expect(fetchMock).not.toHaveBeenCalled();
    act(() => { client.setQueryData(queryKeys.prDetail('acme/widget', 7), { pr: { ...mergeDetail.pr, mergeStateStatus: 'CLEAN' } }); });
    return waitFor(() => expect(screen.getByRole('status').textContent).toContain('Ready to merge'));
  });

  it('explains a late unstable rejection without retrying as an immediate merge', async () => {
    const fetchMock = vi.fn(async () => Response.json({ error: 'GitHub refused the merge: Pull request Pull request is in unstable status' }, { status: 422 }));
    vi.stubGlobal('fetch', fetchMock);
    renderActions();
    fireEvent.click(screen.getByRole('button', { name: 'Merge' }));
    fireEvent.click(screen.getByRole('button', { name: 'Auto-merge' }));
    expect((await screen.findByRole('alert')).textContent).toContain('GitHub only waits for required checks');
    expect(fetchMock).toHaveBeenCalledOnce();
  });

  it('disables mutations while the parent TODO run is active, including an open confirmation', () => {
    const view = renderActions();
    fireEvent.click(screen.getByRole('button', { name: 'Merge' }));
    view.rerender(view.tree(<PRActions pr={makePR()} detail={detail} disabled />));
    expect(screen.getAllByRole('button', { name: 'Merge' }).every(button => (button as HTMLButtonElement).disabled)).toBe(true);
    expect(screen.getByRole<HTMLButtonElement>('button', { name: 'Auto-merge' }).disabled).toBe(true);
    openActions();
    expect(screen.getByRole<HTMLButtonElement>('menuitem', { name: 'Approve' }).disabled).toBe(true);
  });

  it('confirms an Azure rebase merge without requiring a GitHub node ID', async () => {
    const url = 'https://dev.azure.com/acme/product/_git/service/pullrequest/27';
    const fetchMock = vi.fn(async () => new Response('{"status":"ok"}'));
    vi.stubGlobal('fetch', fetchMock);
    renderActions({ pr: makePR({ number: 27, repo: 'acme/product/service', url }), detail: { pr: { provider: 'azuredevops', state: 'OPEN', headRefOid: 'reviewed-head' } } as PRDetail });
    expect(screen.queryByRole('button', { name: 'Approve' })).toBeNull();
    expect(screen.queryByRole('button', { name: 'Update branch' })).toBeNull();
    expect((screen.getByRole('button', { name: 'Merge' }) as HTMLButtonElement).disabled).toBe(false);
    fireEvent.click(screen.getByRole('button', { name: 'Merge' }));
    expect(fetchMock).not.toHaveBeenCalled();
    expect(screen.queryByRole('button', { name: 'Auto-merge' })).toBeNull();
    fireEvent.click(screen.getAllByRole('button', { name: 'Merge' }).at(-1)!);
    await waitFor(() => expect(fetchMock).toHaveBeenCalledWith('/api/prs/merge', {
      method: 'POST', headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ url, method: 'rebase', auto: false, headSha: 'reviewed-head' }),
    }));
  });

  it('offers one Merge button and picks the method and auto-merge in its confirmation', async () => {
    const fetchMock = vi.fn(async () => new Response('{"status":"ok"}'));
    vi.stubGlobal('fetch', fetchMock);
    renderActions({ detail: mergeDetail });
    expect(screen.getAllByRole('button', { name: /merge/i }).map(button => button.textContent)).toEqual(['Merge']);

    fireEvent.click(screen.getByRole('button', { name: 'Merge' }));
    const dialog = screen.getByRole('dialog', { name: 'Merge pull request' });
    expect(Array.from(dialog.querySelectorAll('[role="radio"]')).map(radio => radio.textContent)).toEqual(['Rebase', 'Squash', 'Merge commit']);
    expect(screen.queryByRole('textbox', { name: 'Commit title' })).toBeNull();
    fireEvent.click(screen.getByRole('radio', { name: /Squash/ }));
    expect(screen.queryByRole('switch', { name: /Auto-merge/ })).toBeNull();
    const autoMerge = screen.getByRole('button', { name: 'Auto-merge' });
    expect(autoMerge.nextElementSibling).toBe(screen.getAllByRole('button', { name: 'Merge' }).at(-1));
    fireEvent.change(screen.getByRole('textbox', { name: 'Commit title' }), { target: { value: 'feat: widgets (#7)' } });
    fireEvent.click(autoMerge);

    await waitFor(() => expect(fetchMock).toHaveBeenCalledWith('/api/prs/merge', expect.objectContaining({
      body: JSON.stringify({
        url: 'https://github.com/acme/widget/pull/7', method: 'squash', auto: true, headSha: 'head-1',
        commitTitle: 'feat: widgets (#7)', commitBody: '* feat: add widget\n\n* test: cover widget',
      }),
    })));
  });

  it('lists the commits being merged', () => {
    renderActions({ detail: mergeDetail });
    fireEvent.click(screen.getByRole('button', { name: 'Merge' }));
    const dialog = screen.getByRole('dialog', { name: 'Merge pull request' });
    expect(dialog.textContent).toContain('2 commits into main');
    expect(dialog.textContent).toContain('feat: add widget');
    expect(dialog.textContent).toContain('test: cover widget');
  });

  it('explains a refused rebase and switches to a prefilled merge commit instead', async () => {
    const fetchMock = vi.fn(async () => new Response(JSON.stringify({
      error: 'GitHub can\'t rebase this branch onto its base', detail: 'GraphQL errors: This branch can\'t be rebased', rebaseNotAllowed: true,
    }), { status: 409, headers: { 'Content-Type': 'application/json' } }));
    vi.stubGlobal('fetch', fetchMock);
    renderActions({ detail: mergeDetail });
    fireEvent.click(screen.getByRole('button', { name: 'Merge' }));
    fireEvent.click(screen.getAllByRole('button', { name: 'Merge' }).at(-1)!);

    const alert = await screen.findByRole('alert');
    expect(alert.textContent).toContain('GitHub can\'t rebase this branch onto its base');
    expect(alert.textContent).not.toContain('Submission outcome unknown');
    expect((screen.getAllByRole('button', { name: 'Merge' }).at(-1) as HTMLButtonElement).disabled).toBe(true);

    fireEvent.click(screen.getByRole('button', { name: /Create a merge commit instead/ }));
    expect(screen.queryByRole('alert')).toBeNull();
    expect((screen.getByRole('textbox', { name: 'Commit title' }) as HTMLInputElement).value).toBe('Merge pull request #7 from acme/feature');
    expect((screen.getByRole('textbox', { name: 'Commit message' }) as HTMLTextAreaElement).value).toBe('Add widgets');
    fireEvent.click(screen.getAllByRole('button', { name: 'Merge' }).at(-1)!);
    await waitFor(() => expect(fetchMock).toHaveBeenLastCalledWith('/api/prs/merge', expect.objectContaining({
      body: JSON.stringify({
        url: 'https://github.com/acme/widget/pull/7', method: 'merge', auto: false, headSha: 'head-1',
        commitTitle: 'Merge pull request #7 from acme/feature', commitBody: 'Add widgets',
      }),
    })));
  });
  it('promotes Merge on green and keeps the other choices in the three-dot menu', () => {
    renderActions({ pr: makePR({ behind: 1 }) });
    expect(screen.getAllByRole('button').map(el => el.textContent)).toEqual(['Merge', '']);
    openActions();
    expect(screen.getAllByRole('menuitem').map(el => el.textContent)).toEqual(['New todo', 'Approve', 'Update branch']);
  });

  it.each([
    ['failed', { passed: 1, failed: 1, running: 0, pending: 0 }],
    ['running', { passed: 1, failed: 0, running: 1, pending: 0 }],
    ['pending', { passed: 1, failed: 0, running: 0, pending: 1 }],
    ['empty', { passed: 0, failed: 0, running: 0, pending: 0 }],
    ['unknown', undefined],
  ] as const)('promotes New todo with %s checks and keeps Merge confirmation available', (_, checkStatus) => {
    renderActions({ pr: makePR({ checkStatus, mergeable: 'MERGEABLE' }) });
    expect(screen.getAllByRole('button').map(el => el.textContent)).toEqual(['New todo', '']);
    openActions();
    fireEvent.click(screen.getByRole('menuitem', { name: 'Merge' }));
    expect(screen.getByRole('dialog', { name: 'Merge pull request' })).toBeTruthy();
  });

  it.each(['MERGED', 'CLOSED'])('offers only New todo on a %s PR without other controls', state => {
    renderActions({ pr: makePR({ state }), detail: null });
    expect(screen.getByRole('button', { name: 'New todo' })).toBeTruthy();
    expect(screen.queryByLabelText('Pull request actions')).toBeNull();
  });

  it.each([
    { isDraft: true }, { mergeStateStatus: 'BLOCKED' },
    { mergeReadiness: { state: 'pending' } }, { reviewDecision: 'CHANGES_REQUESTED' },
  ])('does not promote Merge when checks pass but the PR is blocked by %o', block => {
    renderActions({ detail: { pr: { ...detail.pr!, ...block } } });
    expect(screen.getByRole('button', { name: 'New todo' })).toBeTruthy();
  });

  it.each([{ mergeable: 'CONFLICTING' }, { mergeStateStatus: 'DIRTY' }, { mergeReadiness: { state: 'conflicting' } }])(
    'prioritizes a rebase todo over passing checks when %o', conflict => {
      renderActions({ detail: { pr: { ...detail.pr!, ...conflict } } });
      expect(screen.getByRole('button', { name: 'Rebase todo' })).toBeTruthy();
      openActions();
      expect(screen.getByRole<HTMLButtonElement>('menuitem', { name: 'Merge' }).disabled).toBe(true);
      expect(screen.getByRole('menuitem', { name: 'New todo' })).toBeTruthy();
    },
  );

  it('says what Merge is waiting on beside the button, and stops once it is promoted', () => {
    const blocked = { pr: {
      ...detail.pr!, mergeStateStatus: 'UNSTABLE',
      statusCheckRollup: [{ name: 'Reviewer', status: 'IN_PROGRESS', conclusion: '' }],
    } };
    const view = renderActions({ detail: blocked });
    expect(screen.getByRole('button', { name: 'New todo' })).toBeTruthy();
    expect(screen.getByText('Waiting on Reviewer')).toBeTruthy();
    view.rerender(view.tree(<PRActions pr={makePR()} detail={detail} />));
    expect(screen.getByRole('button', { name: 'Merge' })).toBeTruthy();
    expect(screen.queryByText(/Waiting on/)).toBeNull();
  });

  it.each([{ isDraft: true }, { state: 'MERGED' }, { mergeable: 'CONFLICTING' }])(
    'leaves the merge reason out when %o already explains the action', override => {
      renderActions({ detail: { pr: {
        ...detail.pr!, ...override, statusCheckRollup: [{ name: 'Reviewer', status: 'IN_PROGRESS', conclusion: '' }],
      } } });
      expect(screen.queryByText(/Waiting on/)).toBeNull();
    },
  );

  it('updates the primary action as detailed checks and workflows arrive', () => {
    const pr = makePR({ checkStatus: undefined });
    const passing = { pr: { ...detail.pr!, statusCheckRollup: [{ name: 'CI', status: 'COMPLETED', conclusion: 'SUCCESS' }] } };
    const view = renderActions({ pr, detail: null });
    expect(screen.getByRole('button', { name: 'New todo' })).toBeTruthy();
    view.rerender(view.tree(<PRActions pr={pr} detail={passing} />));
    expect(screen.getByRole('button', { name: 'Merge' })).toBeTruthy();
    const runs = { build: { databaseId: 1, name: 'Build', status: 'completed', conclusion: 'failure' } };
    view.rerender(view.tree(<PRActions pr={pr} detail={{ ...passing, runs }} />));
    expect(screen.getByRole('button', { name: 'New todo' })).toBeTruthy();
  });

  it('submits approval once and invalidates only the selected PR caches', async () => {
    let finishRequest: (response: Response) => void = () => undefined;
    const fetchMock = vi.fn(() => new Promise<Response>(resolve => { finishRequest = resolve; }));
    vi.stubGlobal('fetch', fetchMock);
    const onChanged = vi.fn();
    const { client } = renderActions({ onChanged });
    const invalidate = vi.spyOn(client, 'invalidateQueries');

    openActions();
    fireEvent.click(screen.getByRole('menuitem', { name: 'Approve' }));
    fireEvent.change(screen.getByPlaceholderText('Optional approval comment'), { target: { value: 'Looks good' } });
    const confirm = screen.getAllByRole('button', { name: 'Approve' }).at(-1)!;
    fireEvent.click(confirm);
    fireEvent.click(confirm);

    await waitFor(() => expect(fetchMock).toHaveBeenCalledTimes(1));
    expect(fetchMock).toHaveBeenCalledWith('/api/prs/approve', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ repo: 'acme/widget', number: 7, nodeId: 'PR_node_7', body: 'Looks good' }),
    });
    finishRequest(new Response(JSON.stringify({ status: 'ok' }), {
      status: 200,
      headers: { 'Content-Type': 'application/json' },
    }));

    await waitFor(() => expect(onChanged).toHaveBeenCalledTimes(1));
    expect(invalidate).toHaveBeenCalledWith({ queryKey: queryKeys.prSnapshot(), exact: true });
    expect(invalidate).toHaveBeenCalledWith({ queryKey: queryKeys.prDetail('acme/widget', 7), exact: true });
    expect(invalidate).toHaveBeenCalledTimes(2);
  });

  it('keeps the confirmation modal open and surfaces contextual mutation errors', async () => {
    vi.stubGlobal('fetch', vi.fn(async () => new Response(JSON.stringify({ error: 'branch protection denied the merge' }), {
      status: 409,
      headers: { 'Content-Type': 'application/json' },
    })));
    const onChanged = vi.fn();
    renderActions({ onChanged });

    fireEvent.click(screen.getByRole('button', { name: 'Merge' }));
    fireEvent.click(screen.getAllByRole('button', { name: 'Merge' }).at(-1)!);

    expect(await screen.findByText('Merge pull request: branch protection denied the merge')).toBeTruthy();
    expect(screen.getByRole('dialog', { name: 'Merge pull request' })).toBeTruthy();
    expect(onChanged).not.toHaveBeenCalled();
  });

  it('reopens the chosen merge settings after leaving the PR while the request is pending', async () => {
    let finish!: (response: Response) => void;
    vi.stubGlobal('fetch', vi.fn(() => new Promise<Response>(resolve => { finish = resolve; })));
    const view = renderActions();
    fireEvent.click(screen.getByRole('button', { name: 'Merge' }));
    fireEvent.click(screen.getByRole('radio', { name: /Squash/ }));
    fireEvent.click(screen.getAllByRole('button', { name: 'Merge' }).at(-1)!);
    expect(screen.getByRole('status').textContent).toContain('Submitting');
    expect(screen.queryByRole('dialog')).toBeNull();
    view.rerender(view.tree(<h1>Activity</h1>));
    await waitFor(() => expect(finish).toBeTypeOf('function'));
    await act(async () => finish(new Response(JSON.stringify({ error: 'Head changed' }), { status: 409 })));
    expect(screen.getByRole('heading', { name: 'Activity' })).toBeTruthy();
    expect(screen.getByRole('dialog', { name: 'Merge pull request' }).textContent).toContain('Head changed');
    expect(screen.getByRole('radio', { name: /Squash/, checked: true })).toBeTruthy();
  });
});

describe('PRActions update branch', () => {
  const behindPR = makePR({ behind: 2 });
  const headDetail = { pr: { nodeId: 'PR_node_7', state: 'OPEN', headRefOid: 'abc123' } } as PRDetail;
  const rebaseVars = {
    repo: '/src/widget', remote: 'origin', number: 7, url: 'https://github.com/acme/widget/pull/7',
    branch: 'feature', base: 'main', baseSha: 'def456', head: 'abc123',
  };
  const conflictBody = (extra: Record<string, unknown>) => new Response(JSON.stringify({
    error: 'update branch (rebase): the branch does not rebase cleanly onto its base', conflict: true, ...extra,
  }), { status: 409, headers: { 'Content-Type': 'application/json' } });

  function updateBranch(fetchMock: ReturnType<typeof vi.fn>, props: Partial<React.ComponentProps<typeof PRActions>> = {}) {
    vi.stubGlobal('fetch', fetchMock);
    renderActions({ pr: behindPR, detail: headDetail, ...props });
    openActions();
    fireEvent.click(screen.getByRole('menuitem', { name: 'Update branch' }));
    fireEvent.click(screen.getAllByRole('button', { name: 'Update branch' }).at(-1)!);
  }

  it('rebases at the head the UI saw', async () => {
    const fetchMock = vi.fn(async () => new Response('{"status":"ok"}'));
    updateBranch(fetchMock);

    await waitFor(() => expect(fetchMock).toHaveBeenCalledTimes(1));
    expect(fetchMock).toHaveBeenCalledWith('/api/prs/update-branch', expect.objectContaining({
      body: JSON.stringify({ repo: 'acme/widget', number: 7, nodeId: 'PR_node_7', headSha: 'abc123' }),
    }));
    await waitFor(() => expect(screen.queryByRole('dialog')).toBeNull());
  });

  it('offers the AI rebase on a conflict and runs the pr-rebase prompt with the server variables', async () => {
    const fetchMock = vi.fn(async (url: string) => url === '/api/prs/update-branch'
      ? conflictBody({ rebase: rebaseVars })
      : new Response(JSON.stringify({ runId: 'run-1' })));
    const onChanged = vi.fn();
    updateBranch(fetchMock, { onChanged });

    expect((await screen.findByRole('alert')).textContent).toContain('does not rebase cleanly');
    fireEvent.click(screen.getByRole('button', { name: /Rebase with AI/ }));

    await waitFor(() => expect(fetchMock).toHaveBeenCalledTimes(2));
    const [url, init] = fetchMock.mock.calls[1] as unknown as [string, RequestInit];
    expect(url).toBe('/api/v1/prompt/run?args=pr-rebase');
    expect(JSON.parse(String(init.body))).toEqual({ variables: rebaseVars });
    await waitFor(() => expect(streams.at(-1)?.url).toBe('/api/captain/prompt/runs/run-1/stream'));

    act(() => streams.at(-1)!.listeners.get('run')?.(new MessageEvent('run', { data: JSON.stringify({ sessionId: 's-1' }) })));
    expect(screen.getByTestId('session-tail').textContent).toBe('/api/v1/sessions/s-1');

    act(() => streams.at(-1)!.listeners.get('done')?.(new MessageEvent('done', { data: JSON.stringify({ success: true }) })));
    expect(onChanged).toHaveBeenCalledTimes(1);
    await waitFor(() => expect(screen.queryByRole('dialog')).toBeNull());
  });

  it('sends a refused rebase-and-merge to the rebase prompt with the server variables', async () => {
    const fetchMock = vi.fn(async (url: string) => url === '/api/prs/merge'
      ? new Response(JSON.stringify({ error: 'GitHub can\'t rebase this branch onto its base', rebaseNotAllowed: true, rebase: rebaseVars }), { status: 409, headers: { 'Content-Type': 'application/json' } })
      : new Response(JSON.stringify({ runId: 'run-2' })));
    vi.stubGlobal('fetch', fetchMock);
    renderActions({ detail: mergeDetail });
    fireEvent.click(screen.getByRole('button', { name: 'Merge' }));
    fireEvent.click(screen.getAllByRole('button', { name: 'Merge' }).at(-1)!);

    fireEvent.click(await screen.findByRole('button', { name: /Send to rebase prompt/ }));

    await waitFor(() => expect(fetchMock).toHaveBeenCalledTimes(2));
    const [url, init] = fetchMock.mock.calls[1] as unknown as [string, RequestInit];
    expect([url, JSON.parse(String(init.body))]).toEqual(['/api/v1/prompt/run?args=pr-rebase', { variables: rebaseVars }]);
  });

  it('says why the rebase prompt cannot run on a refused rebase-and-merge', async () => {
    vi.stubGlobal('fetch', vi.fn(async () => new Response(JSON.stringify({
      error: 'GitHub can\'t rebase this branch onto its base', rebaseNotAllowed: true, rebaseBlocked: 'no project has a local checkout of acme/widget',
    }), { status: 409, headers: { 'Content-Type': 'application/json' } })));
    renderActions({ detail: mergeDetail });
    fireEvent.click(screen.getByRole('button', { name: 'Merge' }));
    fireEvent.click(screen.getAllByRole('button', { name: 'Merge' }).at(-1)!);

    expect((await screen.findByRole('alert')).textContent).toContain('Rebase prompt unavailable: no project has a local checkout of acme/widget');
    expect(screen.queryByRole('button', { name: /Send to rebase prompt/ })).toBeNull();
  });

  it('says why the AI rebase cannot run instead of offering it', async () => {
    updateBranch(vi.fn(async () => conflictBody({ rebaseBlocked: 'no project has a local checkout of acme/widget' })));

    expect((await screen.findByRole('alert')).textContent).toContain('AI rebase unavailable: no project has a local checkout of acme/widget');
    expect(screen.queryByRole('button', { name: /Rebase with AI/ })).toBeNull();
    expect((screen.getAllByRole('button', { name: 'Update branch' }).at(-1) as HTMLButtonElement).disabled).toBe(true);
  });
});
