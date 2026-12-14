import type { ReactNode } from 'react';
import { createPortal } from 'react-dom';
import { act, cleanup, fireEvent, render, screen, waitFor, within } from '@testing-library/react';
import { QueryClient } from '@tanstack/react-query';
import { Button } from '@flanksource/clicky-ui/components';
import type { ComboboxOption } from '@flanksource/clicky-ui/components';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import type { BranchMergeResult, GitBranchInfo, GitWorktree, Project, ProjectGit } from '../types';
import type { ProjectBranchChangesProps } from './ProjectBranchChanges';
import { ProjectRefPane } from './ProjectRefPane';
import { queryTestWrapper } from './todos/queryTestWrapper';
import { useCommitStatusSlot } from './commitStatusSlot';
import { GitScanContext } from './gitScanStatus';
import { useRebaseAction } from './rebaseAction';
import { queryKeys } from '../query';

const viewport = vi.hoisted(() => ({ mobile: false }));
vi.mock('../useIsMobile', () => ({ useIsMobile: () => viewport.mobile }));

vi.mock('./ProjectStatusView', () => ({
  ProjectStatusView: function StatusView({ project, worktree, diffPath }: { project: Project; worktree?: string; diffPath?: string }) {
    const slot = useCommitStatusSlot();
    const rebase = useRebaseAction();
    return (
      <div data-testid="status-view">
        Status {project.name} in {worktree ?? 'main checkout'} diff={diffPath}
        {slot && createPortal(<Button type="button" aria-label="Show commit details" />, slot)}
        {rebase && <Button type="button" disabled={rebase.disabled} onClick={rebase.onSelect}>{rebase.label}</Button>}
      </div>
    );
  },
}));

/* oxlint-disable clicky-ui/prefer-clicky-components --
   A test double for clicky-ui's Combobox: the real one positions a floating
   menu jsdom cannot lay out. Every option renders as a row carrying its group,
   description and trailing node, and a button that selects it. */
vi.mock('@flanksource/clicky-ui/components', async importOriginal => ({
  ...await importOriginal<typeof import('@flanksource/clicky-ui/components')>(),
  DropdownMenu: ({ trigger }: { trigger: ReactNode }) => <div>{trigger}</div>,
  // The real SplitButton mounts floating-ui; this double renders the primary
  // action and each menu item as a plain button.
  SplitButton: ({ label, onClick, items }: { label: ReactNode; onClick: () => void; items: Array<{ label: ReactNode; onSelect: () => void; disabled?: boolean }> }) => (
    <div>
      <button type="button" onClick={onClick}>{label}</button>
      {items.map((item, index) => <button key={index} type="button" disabled={item.disabled} onClick={item.onSelect}>{item.label}</button>)}
    </div>
  ),
  Combobox: ({ ariaLabel, value, options, onChange }: { ariaLabel: string; value: string; options: ComboboxOption[]; onChange: (value: string) => void }) => (
    <div role="listbox" aria-label={ariaLabel} data-value={value}>
      {options.map(option => (
        <div key={option.value} role="option" aria-selected={option.value === value} aria-label={option.value} data-group={option.group} data-layout={option.layout}>
          <button type="button" disabled={option.disabled} onClick={() => onChange(option.value)}>{option.selectedLabel ?? option.label}</button>
          {option.trailing as ReactNode}
        </div>
      ))}
    </div>
  ),
}));
/* oxlint-enable clicky-ui/prefer-clicky-components */

const NOW = new Date('2026-10-04T12:00:00Z');

const branchChanges = vi.hoisted(() => ({ props: null as unknown }));
vi.mock('./ProjectBranchChanges', () => ({
  ProjectBranchChanges: (props: ProjectBranchChangesProps) => {
    branchChanges.props = props;
    return <Button type="button" onClick={() => props.onMerged(merged)}>Branch view {props.branch.name}</Button>;
  },
}));

const project: Project = { name: 'gavel', dir: '/work/gavel', repos: ['acme/gavel'] };
const merged: BranchMergeResult = {
  targetBranch: 'main', landedSha: '1a2b3c4d5e6f', mode: 'squash', commits: 2, worktreeRemoved: true, branchDeleted: true,
};

const changes = { staged: 0, unstaged: 0, both: 0, untracked: 0, conflict: 0, adds: 0, dels: 0 };
const primary: GitWorktree = {
  path: '/work/gavel', branch: 'main', head: 'a1', primary: true, detached: false, prunable: false, changes, ahead: 0,
  lastCommitAt: '2026-10-02T12:00:00Z',
};
const feat: GitWorktree = {
  path: '/work/gavel-feat', branch: 'feat/x', head: 'b2', primary: false, detached: false, prunable: false,
  changes: { ...changes, unstaged: 2, adds: 3, dels: 1 }, ahead: 2,
  lastCommitAt: '2026-10-04T09:00:00Z', touchedAt: '2026-10-04T11:55:00Z',
};
const aheadClean: GitWorktree = { ...feat, path: '/work/gavel-ahead', branch: 'feat/y', changes, ahead: 1, touchedAt: undefined };
const branch = (name: string, worktree: string, ahead: number): GitBranchInfo => ({
  name, head: 'e5', ahead, behind: 0, worktree, diff: { commits: ahead, files: 1, adds: 5, dels: 2 }, lastCommitAt: '2026-10-04T11:00:00Z',
});

const git: ProjectGit = {
  base: 'main',
  currentBranch: 'main',
  baseCheckedOut: true,
  upstream: 'origin/main',
  upstreamAhead: 2,
  upstreamBehind: 3,
  worktrees: [primary, feat, aheadClean],
  branches: [branch('feat/x', feat.path, 2), branch('feat/y', aheadClean.path, 1), branch('spike', '', 3)],
  computedAt: '2026-10-04T11:59:52Z',
  generation: 3,
};

const focusPosts = vi.hoisted(() => ({ bodies: [] as unknown[] }));

function stubGit(response: () => Response = () => Response.json(git)) {
  vi.stubGlobal('fetch', vi.fn(async (input: RequestInfo | URL, init?: RequestInit) => {
    if (String(input) === '/api/git/focus') {
      focusPosts.bodies.push(JSON.parse(init?.body as string));
      return new Response(null, { status: 204 });
    }
    if (String(input) !== '/api/projects/gavel/git') throw new Error(`unexpected request ${String(input)}`);
    return response();
  }));
}

function renderPane(projectRef = '', overrides: Partial<React.ComponentProps<typeof ProjectRefPane>> = {}) {
  const onRefChange = vi.fn();
  // The scans the pane reports to the dashboard shell's health dropdown.
  const onGitScan = vi.fn();
  const client = new QueryClient({ defaultOptions: { queries: { retry: false, refetchOnWindowFocus: false } } });
  render(
    <GitScanContext.Provider value={onGitScan}>
    <ProjectRefPane
      project={project}
      projectRef={projectRef}
      diffPath=""
      showResults={false}
      onRefChange={onRefChange}
      onDiffPathChange={() => {}}
      onChanged={() => {}}
      {...overrides}
    />
    </GitScanContext.Provider>,
    { wrapper: queryTestWrapper(client) },
  );
  return { client, onRefChange, onGitScan };
}

beforeEach(() => {
  focusPosts.bodies = [];
  vi.useFakeTimers({ toFake: ['Date'] });
  vi.setSystemTime(NOW);
});

afterEach(() => {
  vi.useRealTimers();
  vi.unstubAllGlobals();
});

const pickerValue = () => screen.getByRole('listbox', { name: 'Worktree or branch' }).getAttribute('data-value');

describe('ProjectRefPane', () => {
  it.each([0, 2])('reviews committed changes in the primary checkout with %s dirty files', async dirty => {
    const checkout = { ...primary, branch: 'feat/primary', ahead: 2, changes: { ...changes, unstaged: dirty } };
    stubGit(() => Response.json({ ...git, currentBranch: checkout.branch, baseCheckedOut: false,
      worktrees: [checkout], branches: [branch(checkout.branch, checkout.path, checkout.ahead)] }));
    renderPane();

    const committed = await screen.findByRole('radio', { name: 'Committed changes (2 ahead)' });
    if (dirty > 0) expect(screen.getByText('Status gavel in main checkout diff=')).toBeTruthy();
    fireEvent.click(committed);
    expect(screen.getByRole('button', { name: 'Branch view feat/primary' })).toBeTruthy();
    expect(branchChanges.props).toMatchObject({ base: 'main', baseCheckedOut: false, dirtyCount: dirty, worktreePath: checkout.path });
    await waitFor(() => expect(focusPosts.bodies).toContainEqual({ project: 'gavel' }));
    fireEvent.click(screen.getByRole('radio', { name: 'Working changes' }));
    expect(screen.getByText('Status gavel in main checkout diff=')).toBeTruthy();
  });

  it("lists a worktree's commit history with the commits not yet on the base marked ahead", async () => {
    const history = ['fix: second on branch', 'feat: first on branch', 'chore: already on main'].map((subject, index) => ({
      hash: `${index + 1}`.repeat(40), subject, authorName: 'Dev', authorEmail: 'dev@example.com', authorDate: '2026-10-04T10:00:00Z',
    }));
    const commitsUrl = `/api/projects/gavel/commits?worktree=${encodeURIComponent(feat.path)}`;
    const requests: string[] = [];
    vi.stubGlobal('fetch', vi.fn(async (input: RequestInfo | URL) => {
      requests.push(String(input));
      if (String(input) === '/api/git/focus') return new Response(null, { status: 204 });
      if (String(input) === commitsUrl) return Response.json(history);
      if (String(input) === '/api/projects/gavel/git') return Response.json(git);
      throw new Error(`unexpected request ${String(input)}`);
    }));
    renderPane(`wt:${feat.path}`);

    fireEvent.click(await screen.findByRole('radio', { name: 'Commits' }));

    const list = await screen.findByRole('list', { name: 'Commit history' });
    const rows = within(list).getAllByRole('listitem');
    expect(rows.map(row => [within(row).getByText(/on branch|on main/).textContent, within(row).queryByRole('img', { name: 'Not on main yet' }) !== null])).toEqual([
      ['fix: second on branch', true],
      ['feat: first on branch', true],
      ['chore: already on main', false],
    ]);
    expect(requests).toContain(commitsUrl);
  });

  it('opens an individual commit on a branch without a checkout and returns to all changes', async () => {
    const hash = 'c'.repeat(40);
    const requests: string[] = [];
    vi.stubGlobal('fetch', vi.fn(async (input: RequestInfo | URL) => {
      const url = String(input);
      requests.push(url);
      if (url === '/api/git/focus') return new Response(null, { status: 204 });
      if (url === '/api/projects/gavel/git') return Response.json(git);
      if (url === '/api/projects/gavel/commits?branch=spike&limit=500') {
        return Response.json([{ hash, subject: 'Add feature', authorName: 'Sam', authorDate: feat.lastCommitAt }]);
      }
      if (url.startsWith('/api/todos/commits/diff?')) return Response.json({ diff: '@@ -1 +1 @@\n-before\n+after' });
      throw new Error(`unexpected request ${url}`);
    }));
    renderPane('br:spike');
    fireEvent.click(await screen.findByRole('radio', { name: 'Commits' }));
    fireEvent.click(await screen.findByRole('button', { name: /Add feature/ }));
    expect(await screen.findByText(/after/)).toBeTruthy();
    expect(requests).toContain(`/api/todos/commits/diff?dir=%2Fwork%2Fgavel&hash=${hash}`);
    fireEvent.click(screen.getByRole('radio', { name: /Committed changes/ }));
    expect(screen.getByRole('button', { name: 'Branch view spike' })).toBeTruthy();
  });

  it('offers Commits on a main checkout that is not ahead of the base', async () => {
    stubGit();
    renderPane();
    expect((await screen.findAllByRole('radio')).map(radio => radio.textContent)).toEqual(['Working changes', 'Commits']);
  });

  it('shows the main checkout straight away and the grouped picker once the git state loads', async () => {
    stubGit();

    renderPane();

    expect(screen.getByText('Status gavel in main checkout diff=')).toBeTruthy();
    const picker = await screen.findByRole('listbox', { name: 'Worktree or branch' });
    expect(pickerValue()).toBe('@main');
    expect(within(picker).getAllByRole('option').map(option => [option.getAttribute('aria-label'), option.getAttribute('data-group')])).toEqual([
      ['@main', 'Checkout'],
      ['wt:/work/gavel-feat', 'Worktrees'],
      ['wt:/work/gavel-ahead', 'Worktrees'],
      ['br:spike', 'Branches'],
    ]);
  });

  const summaryParts = (option: HTMLElement) =>
    Array.from(option.querySelectorAll(':scope > span:last-child > span')).map(part => part.textContent);

  it('uses responsive rows for branch names and their commit metadata', async () => {
    stubGit();
    renderPane();
    expect((await screen.findByRole('option', { name: 'br:spike' })).getAttribute('data-layout')).toBe('responsive');
  });

  it('shows each entry with its commits, uncommitted files, lines, last commit and last touched ages', async () => {
    stubGit();
    renderPane();

    const feature = await screen.findByRole('option', { name: 'wt:/work/gavel-feat' });

    expect(summaryParts(feature)).toEqual(['2 commits', '2 uncommitted', '+3−1', '3h', '5m']);
    expect(summaryParts(screen.getByRole('option', { name: 'br:spike' }))).toEqual(['3 commits', '+5−2', '1h']);
    expect(summaryParts(screen.getByRole('option', { name: '@main' }))).toEqual(['23', '2d']);
  });

  it('shows how far the main checkout is ahead of and behind its upstream', async () => {
    stubGit();
    renderPane();

    const main = await screen.findByRole('option', { name: '@main' });

    const upstream = within(main).getByLabelText('2 commits ahead of origin/main, 3 behind');
    expect(upstream.getAttribute('title')).toBe('2 commits ahead of origin/main, 3 behind');
    expect(Array.from(upstream.children).map(part => part.textContent)).toEqual(['2', '3']);
  });

  it('shows no upstream counts for a main checkout level with its upstream', async () => {
    stubGit(() => Response.json({ ...git, upstreamAhead: 0, upstreamBehind: 0 }));
    renderPane();

    const main = await screen.findByRole('option', { name: '@main' });

    expect(summaryParts(main)).toEqual(['2d']);
  });

  it('colours added lines green and removed lines red', async () => {
    stubGit();
    renderPane();

    const feature = await screen.findByRole('option', { name: 'wt:/work/gavel-feat' });

    expect(within(feature).getByText('+3').className).toContain('text-green-600');
    expect(within(feature).getByText('−1').className).toContain('text-red-600');
  });

  it('asks to switch ref with the raw ref value, mapping the main checkout back to ""', async () => {
    stubGit();
    const { onRefChange } = renderPane('br:spike');

    fireEvent.click(await screen.findByRole('button', { name: 'gavel · main' }));
    fireEvent.click(screen.getByRole('button', { name: 'gavel · feat/x' }));

    expect(onRefChange.mock.calls).toEqual([[''], ['wt:/work/gavel-feat']]);
  });

  it('summarises the selected entry beside the picker', async () => {
    stubGit();

    renderPane('wt:/work/gavel-feat');

    const picker = await screen.findByRole('listbox', { name: 'Worktree or branch' });
    expect(Array.from(picker.nextElementSibling?.children ?? []).map(part => part.textContent)).toEqual(['2 commits', '2 uncommitted', '+3−1', '3h', '5m']);
  });

  it('reports when the shown git state was scanned to the health dropdown instead of showing its age', async () => {
    stubGit();

    const { onGitScan } = renderPane('');

    await waitFor(() => expect(onGitScan).toHaveBeenLastCalledWith({ project: project.name, scannedAt: git.computedAt }));
    expect(screen.queryByText(/git state/)).toBeNull();
  });

  it('clears the reported scan when the pane goes away', async () => {
    stubGit();
    const { onGitScan } = renderPane('');
    await waitFor(() => expect(onGitScan).toHaveBeenCalledWith(expect.objectContaining({ project: project.name })));

    cleanup();

    expect(onGitScan).toHaveBeenLastCalledWith(null);
  });

  it('shows the failed ref scan in the ref bar while the rest stays stale', async () => {
    stubGit(() => Response.json({ ...git, error: 'git for-each-ref: exit status 128' }));

    renderPane('');

    const notice = await screen.findByRole('alert');
    expect(notice.textContent).toContain('git for-each-ref: exit status 128');
  });

  it('shows the failed status scan of the worktree on screen only', async () => {
    const failing: GitWorktree = { ...feat, statusError: 'git status: index.lock exists' };
    const other: GitWorktree = { ...aheadClean, statusError: 'git status: other worktree failed' };
    stubGit(() => Response.json({ ...git, worktrees: [primary, failing, other] }));

    renderPane('wt:/work/gavel-feat');

    const notice = await screen.findByRole('alert');
    expect(notice.textContent).toContain('git status: index.lock exists');
    expect(screen.queryByText(/other worktree failed/)).toBeNull();
  });

  it('shows the failed status scan of the main checkout when it is on screen', async () => {
    stubGit(() => Response.json({ ...git, worktrees: [{ ...primary, statusError: 'git status: not a repository' }, feat] }));

    renderPane('');

    expect((await screen.findByRole('alert')).textContent).toContain('git status: not a repository');
  });

  it('shows a failed scan even when the project has only its main checkout', async () => {
    stubGit(() => Response.json({ ...git, worktrees: [primary], branches: [], error: 'refs unreadable' }));

    renderPane('');

    expect((await screen.findByRole('alert')).textContent).toContain('refs unreadable');
    expect(screen.queryByRole('listbox')).toBeNull();
  });

  it('leaves the focus lease to the status view for the main checkout and a worktree with working changes', async () => {
    stubGit();

    renderPane('wt:/work/gavel-feat');
    await screen.findByText(/Status gavel in \/work\/gavel-feat/);

    expect(focusPosts.bodies).toEqual([]);
  });

  it('keeps the branch view mounted when an AI merge prepares its worktree', async () => {
    stubGit();
    const { client } = renderPane('br:spike');
    const view = await screen.findByRole('button', { name: 'Branch view spike' });
    const worktree = { ...aheadClean, path: '/work/gavel-spike', branch: 'spike', ahead: 3 };

    act(() => client.setQueryData(queryKeys.projectGit(project.name), {
      ...git, worktrees: [...git.worktrees, worktree],
      branches: git.branches.map(item => item.name === worktree.branch ? { ...item, worktree: worktree.path } : item),
    }));

    await waitFor(() => expect(branchChanges.props).toMatchObject({ worktreePath: worktree.path }));
    expect(screen.getByRole('button', { name: 'Branch view spike' })).toBe(view);
    expect(pickerValue()).toBe(`wt:${worktree.path}`);
  });

  it.each([
    ['a branch without a worktree', 'br:spike', { project: 'gavel' }],
    ['a worktree shown by its committed changes', 'wt:/work/gavel-ahead', { project: 'gavel', worktree: '/work/gavel-ahead' }],
  ])('holds the focus lease itself for %s', async (_label, ref, body) => {
    stubGit();

    renderPane(ref);
    await screen.findByRole('button', { name: /Branch view/ });

    await waitFor(() => expect(focusPosts.bodies).toEqual([body]));
  });

  it('hides the picker for a project with only its main checkout', async () => {
    stubGit(() => Response.json({ ...git, worktrees: [primary], branches: [] }));

    renderPane();

    await waitFor(() => expect(screen.queryByText('Loading git state…')).toBeNull());
    expect(screen.queryByRole('listbox')).toBeNull();
    expect(screen.getByText(/Status gavel/)).toBeTruthy();
  });

  it('keeps the main checkout usable and reports the failure when the git state cannot load', async () => {
    stubGit(() => Response.json({ error: 'git exploded' }, { status: 500 }));

    renderPane();

    expect((await screen.findByRole('alert')).textContent).toContain('git exploded');
    expect(screen.getByText(/Status gavel in main checkout/)).toBeTruthy();
  });

  it('reviews a linked worktree through the status view scoped to it', async () => {
    stubGit();

    renderPane('wt:/work/gavel-feat', { diffPath: 'one.go' });

    expect(await screen.findByText('Status gavel in /work/gavel-feat diff=one.go')).toBeTruthy();
    expect(pickerValue()).toBe('wt:/work/gavel-feat');
  });

  it('offers a dirty worktree that is ahead its working changes and its committed changes', async () => {
    stubGit();
    renderPane('wt:/work/gavel-feat');

    await screen.findByText(/Status gavel in \/work\/gavel-feat/);
    fireEvent.click(screen.getByRole('radio', { name: /Committed changes \(2 ahead\)/ }));

    expect(screen.getByRole('button', { name: 'Branch view feat/x' })).toBeTruthy();
    expect(branchChanges.props).toMatchObject({
      projectName: 'gavel', base: 'main', baseCheckedOut: true, dirtyCount: 2, worktreePath: '/work/gavel-feat',
    });
  });

  it('opens a clean worktree that is ahead on its committed changes', async () => {
    stubGit();

    renderPane('wt:/work/gavel-ahead');

    expect(await screen.findByRole('button', { name: 'Branch view feat/y' })).toBeTruthy();
    expect(branchChanges.props).toMatchObject({ dirtyCount: 0, worktreePath: '/work/gavel-ahead' });
    fireEvent.click(screen.getByRole('radio', { name: 'Working changes' }));
    expect(screen.getByText(/Status gavel in \/work\/gavel-ahead/)).toBeTruthy();
  });

  it('shows a branch without a worktree as its changes against the base', async () => {
    stubGit();

    renderPane('br:spike');

    expect(await screen.findByRole('button', { name: 'Branch view spike' })).toBeTruthy();
    expect(branchChanges.props).toMatchObject({ projectName: 'gavel', base: 'main', dirtyCount: 0 });
    expect(branchChanges.props).not.toHaveProperty('worktreePath');
    expect(screen.queryByText(/Status gavel/)).toBeNull();
  });

  it.each([
    ['worktree', 'wt:/work/gone', /Worktree \/work\/gone no longer exists/],
    ['branch', 'br:gone', /Branch gone no longer has commits to review/],
  ])('says so and offers the main checkout when the selected %s is gone', async (_kind, ref, message) => {
    stubGit();
    const { onRefChange } = renderPane(ref);

    expect((await screen.findByText(message))).toBeTruthy();
    fireEvent.click(screen.getByRole('button', { name: 'Back to main checkout' }));
    expect(onRefChange).toHaveBeenCalledWith('');
  });

  it('offers Rebase… to the PR actions below the ref bar rather than as a ref bar button', async () => {
    stubGit();
    renderPane('wt:/work/gavel-feat');

    const picker = await screen.findByRole('listbox', { name: 'Worktree or branch' });
    const refBar = picker.closest('.\\@container\\/project-ref') as HTMLElement;
    expect(within(refBar).queryByRole('button', { name: /Rebase/ })).toBeNull();
    fireEvent.click(within(await screen.findByTestId('status-view')).getByRole('button', { name: 'Rebase…' }));
    expect(await screen.findByRole('dialog', { name: 'Rebase branch' })).toBeTruthy();
  });

  it('returns to the main checkout after a merge and reports what landed', async () => {
    stubGit();
    const { onRefChange } = renderPane('br:spike');

    fireEvent.click(await screen.findByRole('button', { name: 'Branch view spike' }));

    expect(onRefChange).toHaveBeenCalledWith('');
    const status = await screen.findByRole('status');
    expect(status.textContent).toContain('Merged spike into main');
    expect(status.textContent).toContain('1a2b3c4');
    expect(status.textContent).toContain('2 commits');
    expect(status.textContent).toContain('worktree removed');
    expect(status.textContent).toContain('branch deleted');
  });

  describe('on a phone', () => {
    beforeEach(() => { viewport.mobile = true; });
    afterEach(() => { viewport.mobile = false; });

    it('shows the rebasing branch and removes checkout actions while detached for recovery', async () => {
      const checkout = { ...primary, branch: '', detached: true };
      vi.stubGlobal('fetch', vi.fn(async (url: string) => {
        if (url === '/api/projects/gavel/git') return Response.json({ ...git, currentBranch: '', baseCheckedOut: false, worktrees: [checkout, feat] });
        if (url.startsWith('/api/projects/gavel/branch/rebase?')) return Response.json({
          executable: 'gavel', branch: '', head: 'mid', dirtyCount: 1, targets: [],
          operation: { id: 'paused', worktree: primary.path, branch: 'topic', phase: 'rebase', target: 'refs/remotes/origin/main', conflicts: ['go.mod'] },
        });
        throw new Error(`Unexpected request ${url}`);
      }));
      renderPane();
      expect(await screen.findByText('gavel · topic')).toBeTruthy();
      expect(screen.queryByRole('button', { name: 'Switch to main…' })).toBeNull();
      expect(screen.queryByRole('radio', { name: 'Working changes' })).toBeNull();
      expect(screen.getByText('topic onto origin/main')).toBeTruthy();
    });

    it('puts the picker on one line, and the stats on a single small line below', async () => {
      stubGit();
      renderPane('wt:/work/gavel-feat');

      const picker = await screen.findByRole('listbox', { name: 'Worktree or branch' });
      const pickerRow = picker.closest('[data-slot="ref-bar-picker"]') as HTMLElement;
      expect(within(pickerRow).queryByRole('button', { name: /Rebase/ })).toBeNull();

      const summary = pickerRow.nextElementSibling as HTMLElement;
      expect(summary.getAttribute('data-slot')).toBe('ref-bar-summary');
      expect(summary.textContent).toMatch(/^2 commits2 uncommitted\+3−1/);
      expect(Array.from(summary.querySelectorAll('.hidden')).map(part => part.textContent)).toEqual(['3h', '5m']);
      expect(screen.queryByText(/git state/)).toBeNull();
    });

    it('hosts a finished commit run chip beside the picker', async () => {
      stubGit();
      renderPane('wt:/work/gavel-feat');

      const picker = await screen.findByRole('listbox', { name: 'Worktree or branch' });
      const pickerRow = picker.closest('[data-slot="ref-bar-picker"]') as HTMLElement;
      expect(within(pickerRow).getByRole('button', { name: 'Show commit details' })).toBeTruthy();
    });
  });
});
