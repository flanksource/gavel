import type { ComponentType, ReactNode } from 'react';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { act, fireEvent, render, screen, waitFor } from '@testing-library/react';
import { afterEach, describe, expect, it, vi } from 'vitest';
import { PRActions, type ExtraAction } from './PRActions';
import { prActionForms } from './PRActionDialog';
import { ModalProvider, ToastProvider } from '@flanksource/clicky-ui/components';
import { queryKeys } from '../query';
import type { PRDetail, PRItem } from '../types';
import { UiAdd, type IconProps } from '@flanksource/clicky-ui/icons';

// clicky-ui's SplitButton / DropdownMenu pull @floating-ui/react, which resolves
// a duplicate React 18 under vitest and crashes on render. Stub the components so
// the test exercises PRActions' own collapse branching, not clicky internals. A
// closed DropdownMenu renders only its trigger — mirror that so hidden menu items
// stay out of the DOM; menuItems records them for tests of the menu's contents.
const menuItems = vi.hoisted(() => ({ current: [] as { label?: ReactNode }[] }));
vi.mock('@flanksource/clicky-ui/components', async (importOriginal) => {
  const { Button, SegmentedControl, Switch, ModalProvider, ToastProvider, useModal, useToast, zIndex } = await importOriginal<typeof import('@flanksource/clicky-ui/components')>();
  return {
  Button,
  SegmentedControl,
  Switch,
  ModalProvider,
  ToastProvider,
  useToast,
  useModal,
  zIndex,
  SplitButton: ({ label, onClick, title, primaryDisabled, items }: { label: ReactNode; onClick?: () => void; title?: string; primaryDisabled?: boolean; items?: Array<{ label: ReactNode; disabled?: boolean; onSelect?: () => void }> }) => (
    <div role="group" aria-label={title}><Button onClick={onClick} disabled={primaryDisabled}>{label}</Button>
      {/* react-doctor-disable-next-line react-doctor/no-array-index-as-key -- test stub renders a fixed menu list */}
      {items?.map((item, index) => <Button key={index} onClick={item.onSelect} disabled={item.disabled}>{item.label}</Button>)}
    </div>
  ),
  DropdownMenu: ({ trigger, items }: { trigger: ReactNode; items: { label?: ReactNode }[] }) => {
    menuItems.current = items;
    return <div>{trigger}</div>;
  },
  Modal: ({ children, footer, title, error, minimized }: { children: ReactNode; footer: ReactNode; title: string; error?: ReactNode; minimized?: boolean }) => !minimized && (
    // oxlint-disable-next-line clicky-ui/no-adhoc-overlay -- this IS the stub standing in for clicky's Modal.
    <div role="dialog" aria-label={title}>{children}{error && <div role="alert">{error}</div>}<footer>{footer}</footer></div>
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
    isDraft: false,
    url: 'https://github.com/acme/widget/pull/7',
    updatedAt: '2026-01-01T00:00:00Z',
    ...overrides,
  };
}

const newTodo: ExtraAction = { label: 'New todo', icon: UiAdd as ComponentType<IconProps>, onClick: () => {} };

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
    <ToastProvider><ModalProvider scope="gavel:pr-actions-test" forms={prActionForms}>{child}</ModalProvider></ToastProvider>
  </QueryClientProvider>;
  return { client, tree, ...render(tree(<PRActions pr={makePR()} detail={detail} {...props} />)) };
}

afterEach(() => {
  window.sessionStorage.clear();
  vi.unstubAllGlobals();
  vi.restoreAllMocks();
});

describe('PRActions responsive collapse', () => {
  it('lists Git conflicts first and each failed check separately in the merge dialog', () => {
    const statusCheckRollup = ['Format', 'Build', 'Tests'].map(name => ({
      name, status: 'COMPLETED', conclusion: name === 'Build' ? 'SUCCESS' : 'FAILURE',
    }));
    renderActions({ detail: { pr: {
      ...mergeDetail.pr!, mergeable: 'MERGEABLE', mergeStateStatus: 'BLOCKED', statusCheckRollup,
    } } });
    fireEvent.click(screen.getByRole('button', { name: 'Auto-merge' }));
    const list = screen.getByRole('list', { name: 'Merge checklist' });
    expect(Array.from(list.children, row => row.textContent)).toEqual([
      'Git conflictsNone', 'Branch requirementsBlocked', 'FormatFailed', 'TestsFailed',
    ]);
  });

  it('matches required checks by app, deduplicates classic protection and shows only active requirements', () => {
    renderActions({ detail: { pr: {
      ...mergeDetail.pr!, mergeable: 'MERGEABLE', mergeStateStatus: 'BLOCKED',
      branchProtection: { requiredStatusCheckContexts: ['Build', 'Lint'], requiresCommitSignatures: true },
      mergeRules: [
        { type: 'required_status_checks', parameters: { required_status_checks: [
          { context: 'Build', integration_id: 10 }, { context: 'Review' },
        ] } },
        { type: 'pull_request', parameters: { required_approving_review_count: 2, required_review_thread_resolution: true } },
      ],
      statusCheckRollup: [
        { name: 'Build', appId: 11, status: 'COMPLETED', conclusion: 'FAILURE' },
        { name: 'Lint', status: 'COMPLETED', conclusion: 'SUCCESS' },
        { name: 'Review', status: 'IN_PROGRESS', conclusion: '' },
      ],
    } } });
    fireEvent.click(screen.getByRole('button', { name: 'Auto-merge' }));
    const list = screen.getByRole('list', { name: 'Merge checklist' });
    expect(Array.from(list.children, row => row.textContent)).toEqual([
      'Git conflictsNone', 'Required checks1/3 passed', 'BuildMissing', 'ReviewPending', 'LintPassed',
      'Approvals2 required', 'Resolve conversationsRequired', 'Signed commitsRequired', 'Other failing checks1', 'BuildFailed',
    ]);
  });

  it('keeps failed checks below new conflicts while auto-merge confirmation is open', () => {
    const pr = { ...mergeDetail.pr!, mergeable: 'MERGEABLE', mergeStateStatus: 'BLOCKED',
      statusCheckRollup: [{ name: 'Build', status: 'COMPLETED', conclusion: 'FAILURE' }] };
    const view = renderActions({ detail: { pr } });
    fireEvent.click(screen.getByRole('button', { name: 'Auto-merge' }));
    const conflict = { pr: { ...pr, mergeable: 'CONFLICTING', mergeStateStatus: 'DIRTY' } };
    view.rerender(view.tree(<PRActions pr={makePR()} detail={conflict} />));
    const list = screen.getByRole('list', { name: 'Merge checklist' });
    expect(Array.from(list.children, row => row.textContent)).toEqual(['Git conflictsPresent', 'BuildFailed']);
    expect((screen.getByRole('button', { name: 'Enable auto-merge' }) as HTMLButtonElement).disabled).toBe(true);
  });

  it('offers only auto-merge when GitHub blocks immediate merging', () => {
    renderActions({ detail: { pr: { ...mergeDetail.pr!, mergeable: 'MERGEABLE', mergeStateStatus: 'BLOCKED' } } });
    expect(screen.queryByRole('button', { name: 'Merge' })).toBeNull();
    fireEvent.click(screen.getByRole('button', { name: 'Auto-merge' }));
    expect(screen.getByRole('button', { name: 'Enable auto-merge' })).toBeTruthy();
    expect((screen.getByRole('switch', { name: /Auto-merge/ }) as HTMLButtonElement).disabled).toBe(true);
  });

  it('disables immediate merge when a block arrives during confirmation', () => {
    const view = renderActions();
    fireEvent.click(screen.getByRole('button', { name: 'Merge' }));
    const blocked = { pr: { ...mergeDetail.pr!, mergeStateStatus: 'BLOCKED' } };
    view.rerender(view.tree(<PRActions pr={makePR()} detail={blocked} />));
    expect(screen.getByRole('list', { name: 'Merge checklist' }).firstElementChild?.textContent).toBe('Git conflictsUnknown');
    expect((screen.getByRole('button', { name: 'Merge' }) as HTMLButtonElement).disabled).toBe(true);
  });

  it('disables mutations while the parent TODO run is active, including an open confirmation', () => {
    const view = renderActions();
    fireEvent.click(screen.getByRole('button', { name: 'Merge' }));
    view.rerender(view.tree(<PRActions pr={makePR()} detail={detail} disabled />));
    expect(screen.getAllByRole('button', { name: 'Merge' }).every(button => (button as HTMLButtonElement).disabled)).toBe(true);
    expect((screen.getByRole('button', { name: 'Approve' }) as HTMLButtonElement).disabled).toBe(true);
  });

  it('shows a TODO sync warning without offering to repeat a successful merge', async () => {
    const warning = 'Gavel will retry on refresh.';
    vi.stubGlobal('fetch', async () => new Response(JSON.stringify({ status: 'ok', warning })));
    renderActions();
    fireEvent.click(screen.getByRole('button', { name: 'Merge' }));
    fireEvent.click(screen.getAllByRole('button', { name: 'Merge' }).at(-1)!);
    expect(await screen.findByText(warning)).toBeTruthy();
    await waitFor(() => expect(screen.queryByRole('dialog')).toBeNull());
  });

  it('confirms an Azure rebase merge without requiring a GitHub node ID', async () => {
    const url = 'https://dev.azure.com/acme/product/_git/service/pullrequest/27';
    const fetchMock = vi.fn(async () => new Response('{"status":"ok"}'));
    vi.stubGlobal('fetch', fetchMock);
    renderActions({ pr: makePR({ number: 27, repo: 'acme/product/service', url }), detail: { pr: { provider: 'azuredevops', state: 'OPEN', headRefOid: 'reviewed-head' } } as PRDetail });
    expect(screen.getByRole('button', { name: 'Approve' })).toBeTruthy();
    expect(screen.queryByRole('button', { name: 'Update branch' })).toBeNull();
    expect((screen.getByRole('button', { name: 'Merge' }) as HTMLButtonElement).disabled).toBe(false);
    fireEvent.click(screen.getByRole('button', { name: 'Merge' }));
    expect(fetchMock).not.toHaveBeenCalled();
    fireEvent.click(screen.getAllByRole('button', { name: 'Merge' }).at(-1)!);
    await waitFor(() => expect(fetchMock).toHaveBeenCalledWith('/api/prs/merge', {
      method: 'POST', headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ url, method: 'rebase', auto: false, headSha: 'reviewed-head' }),
    }));
  });

  it("enables an Azure pull request's auto-complete once its branch policies pass", async () => {
    const url = 'https://dev.azure.com/acme/product/_git/service/pullrequest/27';
    const fetchMock = vi.fn(async () => new Response('{"status":"ok"}'));
    vi.stubGlobal('fetch', fetchMock);
    renderActions({ pr: makePR({ number: 27, repo: 'acme/product/service', url, provider: 'azure' }), detail: { pr: { provider: 'azuredevops', state: 'OPEN', headRefOid: 'reviewed-head' } } as PRDetail });
    fireEvent.click(screen.getByRole('button', { name: 'Merge' }));
    fireEvent.click(screen.getByRole('switch', { name: /Auto-merge/ }));
    const dialog = screen.getByRole('dialog', { name: 'Merge pull request' });
    expect(dialog.textContent).toContain('Once its branch policies pass, acme/product/service#27 merges');
    fireEvent.click(screen.getByRole('button', { name: 'Enable auto-merge' }));
    await waitFor(() => expect(fetchMock).toHaveBeenCalledWith('/api/prs/merge', {
      method: 'POST', headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ url, method: 'rebase', auto: true, headSha: 'reviewed-head' }),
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
    fireEvent.click(screen.getByRole('switch', { name: /Auto-merge/ }));
    expect(dialog.textContent).toContain('Once all required checks pass, acme/widget#7 merges: it squashes its commits into one commit on main.');
    fireEvent.change(screen.getByRole('textbox', { name: 'Commit title' }), { target: { value: 'feat: widgets (#7)' } });
    fireEvent.click(screen.getByRole('button', { name: 'Enable auto-merge' }));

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

    expect(alert.querySelector('button')).toBeNull();
    const mergeCommit = screen.getByRole('button', { name: 'Create a merge commit' });
    expect(mergeCommit.closest('footer')).toBeTruthy();
    expect(screen.getByRole('button', { name: 'Squash and merge' }).closest('footer')).toBeTruthy();
    fireEvent.click(mergeCommit);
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

  it('approves an Azure pull request without a GitHub node ID', async () => {
    const url = 'https://dev.azure.com/acme/product/_git/service/pullrequest/27';
    const fetchMock = vi.fn(async () => new Response('{"status":"ok"}'));
    vi.stubGlobal('fetch', fetchMock);
    renderActions({ pr: makePR({ number: 27, repo: 'acme/product/service', url, provider: 'azure' }), detail: { pr: { provider: 'azuredevops', state: 'OPEN', headRefOid: 'reviewed-head' } } as PRDetail });
    fireEvent.click(screen.getByRole('button', { name: 'Approve' }));
    fireEvent.change(screen.getByPlaceholderText('Optional approval comment'), { target: { value: 'Ship it' } });
    fireEvent.click(screen.getAllByRole('button', { name: 'Approve' }).at(-1)!);
    await waitFor(() => expect(fetchMock).toHaveBeenCalledWith('/api/prs/approve', {
      method: 'POST', headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ repo: 'acme/product/service', number: 27, body: 'Ship it' }),
    }));
  });

  it('merges a GitLab merge request with a merge commit by default, offering no rebase or auto-merge', async () => {
    const url = 'https://gitlab.example.com/acme/api/-/merge_requests/5';
    const fetchMock = vi.fn(async () => new Response('{"status":"ok"}'));
    vi.stubGlobal('fetch', fetchMock);
    renderActions({ pr: makePR({ number: 5, repo: 'acme/api', url, provider: 'gitlab' }), detail: { pr: { provider: 'gitlab', state: 'OPEN', headRefOid: 'reviewed-head' } } as PRDetail });
    expect(screen.getByRole('button', { name: 'Approve' })).toBeTruthy();
    expect(screen.queryByRole('button', { name: 'Update branch' })).toBeNull();
    fireEvent.click(screen.getByRole('button', { name: 'Merge' }));
    const dialog = screen.getByRole('dialog', { name: 'Merge pull request' });
    expect(Array.from(dialog.querySelectorAll('[role="radio"]')).map(radio => radio.textContent)).toEqual(['Squash', 'Merge commit']);
    expect(screen.queryByRole('switch', { name: /Auto-merge/ })).toBeNull();
    fireEvent.click(screen.getAllByRole('button', { name: 'Merge' }).at(-1)!);
    await waitFor(() => expect(fetchMock).toHaveBeenCalledWith('/api/prs/merge', expect.anything()));
    const [, request] = fetchMock.mock.calls[0] as unknown as [string, RequestInit];
    expect(JSON.parse(request.body as string)).toMatchObject({ url, method: 'merge', auto: false, headSha: 'reviewed-head' });
  });
  it('renders every action inline when not collapsed', () => {
    renderActions({ detail: null, collapsed: false, extras: [newTodo] });

    expect(screen.getByText('Approve')).toBeTruthy();
    expect(screen.getByText('Merge')).toBeTruthy();
    expect(screen.getByText('New todo')).toBeTruthy();
    expect(screen.queryByLabelText('Pull request actions')).toBeNull();
  });

  it('collapses the actions behind an overflow trigger when narrow', () => {
    renderActions({ detail: null, collapsed: true, extras: [newTodo] });

    expect(screen.getByLabelText('Pull request actions')).toBeTruthy();
    // The closed menu keeps the individual actions out of the DOM until opened.
    expect(screen.queryByText('Approve')).toBeNull();
    expect(screen.queryByText('New todo')).toBeNull();
  });

  it('keeps a lone action inline even when collapsed', () => {
    // A merged PR has no GitHub actions, so only the New todo extra remains.
    renderActions({ pr: makePR({ state: 'MERGED' }), detail: null, collapsed: true, extras: [newTodo] });

    expect(screen.getByText('New todo')).toBeTruthy();
    expect(screen.queryByLabelText('Pull request actions')).toBeNull();
  });

  it('renders nothing for a merged PR with no extras', () => {
    const { container } = renderActions({ pr: makePR({ state: 'MERGED' }), detail: null, collapsed: false });
    expect(container.firstChild).toBeNull();
  });

  it('submits approval once and invalidates only the selected PR caches', async () => {
    let finishRequest: (response: Response) => void = () => undefined;
    const fetchMock = vi.fn(() => new Promise<Response>(resolve => { finishRequest = resolve; }));
    vi.stubGlobal('fetch', fetchMock);
    const onChanged = vi.fn();
    const { client } = renderActions({ onChanged });
    const invalidate = vi.spyOn(client, 'invalidateQueries');

    fireEvent.click(screen.getByRole('button', { name: 'Approve' }));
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

describe('PRActions draft state', () => {
  const directions = [
    { name: 'a draft', isDraft: true, button: 'Ready for review', title: 'Mark ready for review', hidden: 'Mark as draft' },
    { name: 'a ready PR', isDraft: false, button: 'Mark as draft', title: 'Mark as draft', hidden: 'Ready for review' },
  ];

  it.each(directions)('confirms and toggles $name', async ({ isDraft, button, title, hidden }) => {
    const fetchMock = vi.fn(async () => new Response('{"status":"ok"}'));
    vi.stubGlobal('fetch', fetchMock);
    const onChanged = vi.fn();
    renderActions({ detail: { pr: { ...mergeDetail.pr!, isDraft } }, onChanged });
    expect(screen.queryByRole('button', { name: hidden })).toBeNull();

    fireEvent.click(screen.getByRole('button', { name: button }));
    expect(screen.getByRole('dialog', { name: title }).textContent).toContain('acme/widget#7');
    expect(fetchMock).not.toHaveBeenCalled();
    fireEvent.click(screen.getAllByRole('button', { name: title }).at(-1)!);

    await waitFor(() => expect(onChanged).toHaveBeenCalledTimes(1));
    expect(fetchMock).toHaveBeenCalledWith('/api/prs/draft', {
      method: 'POST', headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ repo: 'acme/widget', number: 7, draft: !isDraft }),
    });
  });

  it.each(directions)('offers the action for $name in the collapsed menu', ({ isDraft, button, hidden }) => {
    renderActions({ detail: { pr: { ...mergeDetail.pr!, isDraft } }, collapsed: true });
    const items = menuItems.current.map(item => render(<div>{item.label}</div>).container.textContent);
    expect(items).toContain(button);
    expect(items).not.toContain(hidden);
  });

  it.each([
    ['merged', { state: 'MERGED' }],
    ['closed', { state: 'CLOSED' }],
    ['Azure DevOps', { provider: 'azuredevops' }],
    ['GitLab', { provider: 'gitlab' }],
  ])('offers neither direction for a %s PR', (_name, overrides) => {
    renderActions({ detail: { pr: { ...mergeDetail.pr!, isDraft: true, ...overrides } } });
    expect(screen.queryByRole('button', { name: /Ready for review|Mark as draft/ })).toBeNull();
  });

  it("shows GitHub's refusal in the dialog", async () => {
    vi.stubGlobal('fetch', vi.fn(async () => new Response(JSON.stringify({ error: 'Draft pull requests are not supported' }), { status: 422 })));
    renderActions({ detail: mergeDetail });
    fireEvent.click(screen.getByRole('button', { name: 'Mark as draft' }));
    fireEvent.click(screen.getAllByRole('button', { name: 'Mark as draft' }).at(-1)!);
    const alert = await screen.findByRole('alert');
    expect(alert.textContent).toContain('Draft pull requests are not supported');
    expect(alert.textContent).not.toContain('outcome unknown');
  });
});

describe('PRActions with auto-merge on', () => {
  const autoMerge = { mergeMethod: 'SQUASH', enabledAt: '2026-01-01T00:00:00Z' };
  const enabled = (overrides: Partial<NonNullable<PRDetail['pr']>> = {}) => ({ pr: {
    ...mergeDetail.pr!, mergeable: 'MERGEABLE', mergeStateStatus: 'BLOCKED', autoMerge, ...overrides,
  } });

  it('says it is on and updates it from the method it was enabled with', async () => {
    const fetchMock = vi.fn(async () => new Response('{"status":"ok"}'));
    vi.stubGlobal('fetch', fetchMock);
    renderActions({ detail: enabled() });
    expect(screen.queryByRole('button', { name: 'Auto-merge' })).toBeNull();

    fireEvent.click(screen.getByRole('button', { name: 'Auto-merge on' }));
    expect(screen.getByRole('radio', { name: /Squash/, checked: true })).toBeTruthy();
    expect((screen.getByRole('textbox', { name: 'Commit title' }) as HTMLInputElement).value).toBe('Add widgets (#7)');
    fireEvent.click(screen.getByRole('radio', { name: /Rebase/ }));
    fireEvent.click(screen.getByRole('button', { name: 'Update auto-merge' }));

    await waitFor(() => expect(fetchMock).toHaveBeenCalledWith('/api/prs/merge', expect.objectContaining({
      body: JSON.stringify({ url: 'https://github.com/acme/widget/pull/7', method: 'rebase', auto: true, headSha: 'head-1' }),
    })));
  });

  it('merges now when auto-merge is switched off on an unblocked PR', () => {
    renderActions({ detail: enabled({ mergeStateStatus: 'UNSTABLE' }) });
    fireEvent.click(screen.getByRole('button', { name: 'Auto-merge on' }));
    fireEvent.click(screen.getByRole('switch', { name: /Auto-merge/ }));
    expect(screen.getByRole('button', { name: 'Merge' })).toBeTruthy();
  });

  it.each([
    ['blocked', {}],
    ['conflicting', { mergeable: 'CONFLICTING', mergeStateStatus: 'DIRTY' }],
    ['a draft', { isDraft: true }],
  ])('disables it after a confirmation when the PR is %s', async (_name, overrides) => {
    const fetchMock = vi.fn(async () => new Response('{"status":"ok"}'));
    vi.stubGlobal('fetch', fetchMock);
    const onChanged = vi.fn();
    renderActions({ detail: enabled(overrides), onChanged });

    fireEvent.click(screen.getByRole('button', { name: 'Disable auto-merge' }));
    expect(screen.getByRole('dialog', { name: 'Disable auto-merge' }).textContent).toContain('acme/widget#7');
    expect(fetchMock).not.toHaveBeenCalled();
    fireEvent.click(screen.getAllByRole('button', { name: 'Disable auto-merge' }).at(-1)!);

    await waitFor(() => expect(onChanged).toHaveBeenCalledTimes(1));
    expect(fetchMock).toHaveBeenCalledWith('/api/prs/disable-auto-merge', {
      method: 'POST', headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ repo: 'acme/widget', number: 7 }),
    });
  });

  it.each([
    ['on', enabled(), ['Auto-merge on', 'Disable auto-merge']],
    ['off', enabled({ autoMerge: undefined }), ['Auto-merge']],
  ])('lists the matching actions in the collapsed menu when it is %s', (_name, state, want) => {
    renderActions({ detail: state, collapsed: true });
    const items = menuItems.current.map(item => render(<div>{item.label}</div>).container.textContent ?? '');
    expect(items.filter(item => /auto-merge/i.test(item))).toEqual(want);
  });
});

describe('PRActions split button', () => {
  const autoMerge = { mergeMethod: 'SQUASH', enabledAt: '2026-01-01T00:00:00Z' };
  // The primary action comes first, then its menu; a trailing "(off)" marks a disabled one.
  it.each([
    ['a ready PR', {}, ['Merge', 'Approve', 'Mark as draft']],
    ['auto-merge on', { mergeStateStatus: 'BLOCKED', autoMerge }, ['Auto-merge on', 'Approve', 'Disable auto-merge', 'Mark as draft']],
    ['conflicts', { mergeable: 'CONFLICTING', mergeStateStatus: 'DIRTY' }, ['Merge (off)', 'Approve', 'Mark as draft']],
    ['a draft', { isDraft: true, autoMerge }, ['Ready for review', 'Auto-merge on (off)', 'Approve', 'Disable auto-merge']],
    ['an Azure DevOps draft', { provider: 'azuredevops', isDraft: true }, ['Merge (off)', 'Approve']],
  ])('leads with the next step and keeps the rest in its menu for %s', (_name, overrides, want) => {
    renderActions({ pr: makePR({ behind: 2 }), detail: { pr: { ...mergeDetail.pr!, ...overrides } }, extras: [newTodo] });
    const buttons = Array.from(screen.getByRole('group', { name: 'More pull request actions' }).querySelectorAll('button'));
    expect(buttons.map(button => `${button.textContent}${button.disabled ? ' (off)' : ''}`)).toEqual(want);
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
    fireEvent.click(screen.getByRole('button', { name: 'Update' }));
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

    const send = await screen.findByRole('button', { name: 'Send to rebase prompt' });
    expect(send.closest('footer')).toBeTruthy();
    fireEvent.click(send);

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
