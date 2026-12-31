import { useState } from 'react';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { fireEvent, render, screen, waitFor, within } from '@testing-library/react';
import { afterEach, describe, expect, it, vi } from 'vitest';
import { ProjectStatusView } from './ProjectStatusView';
import { projectStatusResponse, statusWithStates } from './ProjectStatusView.fixture';
import { RebaseActionContext, RebaseRecoveryContext } from './rebaseAction';

vi.mock('../useIsMobile', () => ({ useIsMobile: () => true }));
vi.mock('../useGitFocus', () => ({ useGitFocus: () => ({ error: '' }) }));
vi.mock('./ProjectCommitTasks', () => ({ ProjectCommitTasks: () => null }));
vi.mock('./ProjectDiffView', () => ({ ProjectDiffView: ({ path }: { path: string }) => <div>Reviewing {path}</div> }));

afterEach(() => vi.unstubAllGlobals());

function Review({ worktree }: { worktree?: string }) {
  const [path, setPath] = useState('');
  return <ProjectStatusView project={projectStatusResponse.project} worktree={worktree} diffPath={path} onDiffPathChange={setPath} />;
}

describe('mobile project commit staging', () => {
  it('opens a specific conflict and keeps all changes available without a commit toolbar', async () => {
    vi.stubGlobal('fetch', vi.fn(async () => Response.json(projectStatusResponse)));
    const resolve = vi.fn();
    const conflicts = Array.from({ length: 35 }, (_, i) => `modules/${i}/package.json`);
    const client = new QueryClient();
    render(<QueryClientProvider client={client}>
      <RebaseRecoveryContext.Provider value={{ id: 'paused', branch: 'topic', conflicts, resolve, busy: false }}>
        <Review />
      </RebaseRecoveryContext.Provider>
    </QueryClientProvider>);
    const list = await screen.findByRole('list', { name: 'Unresolved conflicts' });
    expect(within(list).getAllByRole('button')).toHaveLength(conflicts.length);
    fireEvent.click(within(list).getByRole('button', { name: 'Resolve modules/34/package.json' }));
    expect(resolve).toHaveBeenCalledWith(conflicts[34]);
    fireEvent.click(screen.getByRole('radio', { name: 'All changes' }));
    expect(screen.getByRole('treeitem', { name: 'one.go' })).toBeTruthy();
    expect(screen.queryByRole('button', { name: 'Commit options' })).toBeNull();
  });

  it.each([undefined, '/work/feature'])('opens a PR from a clean checkout through the enabled action menu (%s)', async worktree => {
    const fetchMock = vi.fn(async (_url: string, init?: RequestInit) => Response.json(
      init?.method === 'POST' ? { runId: 'open-pr-review' } : { ...projectStatusResponse, files: [] },
    ));
    vi.stubGlobal('fetch', fetchMock);
    const client = new QueryClient({ defaultOptions: { queries: { retry: false } } });
    render(<QueryClientProvider client={client}><Review worktree={worktree} /></QueryClientProvider>);

    await screen.findByText('Working tree clean');
    expect((screen.getByRole('button', { name: 'Commit staged (0)' }) as HTMLButtonElement).disabled).toBe(true);
    const menu = screen.getByRole('button', { name: 'Commit options' });
    expect((menu as HTMLButtonElement).disabled).toBe(false);
    fireEvent.click(menu);
    fireEvent.click(await screen.findByRole('menuitem', { name: 'Open PR' }));

    await waitFor(() => expect(fetchMock.mock.calls.filter(([, init]) => init?.method === 'POST')).toHaveLength(1));
    const request = fetchMock.mock.calls.find(([, init]) => init?.method === 'POST');
    expect(request?.[0]).toBe('/api/projects/gavel/commit-queue');
    expect(JSON.parse(String(request?.[1]?.body))).toEqual({ action: 'open-pr', files: [], ...(worktree ? { worktree } : {}) });
  });

  it('folds the ref pane\'s Rebase… into the commit options menu', async () => {
    vi.stubGlobal('fetch', vi.fn(async () => Response.json({ ...projectStatusResponse, files: [] })));
    const onSelect = vi.fn();
    const client = new QueryClient({ defaultOptions: { queries: { retry: false } } });
    render(<QueryClientProvider client={client}><RebaseActionContext.Provider value={{ label: 'Rebase…', onSelect }}><Review /></RebaseActionContext.Provider></QueryClientProvider>);

    await screen.findByText('Working tree clean');
    fireEvent.click(screen.getByRole('button', { name: 'Commit options' }));
    fireEvent.click(await screen.findByRole('menuitem', { name: 'Rebase…' }));
    expect(onSelect).toHaveBeenCalledTimes(1);
  });

  it('leaves project and branch identity to the ref header', async () => {
    vi.stubGlobal('fetch', vi.fn(async () => Response.json(projectStatusResponse)));
    const client = new QueryClient({ defaultOptions: { queries: { retry: false } } });
    render(<QueryClientProvider client={client}><Review /></QueryClientProvider>);

    await screen.findByRole('treeitem', { name: 'one.go' });
    expect(screen.queryByRole('heading', { name: 'gavel' })).toBeNull();
  });

  it('offers a way back to files when the status request fails during a diff deep link', async () => {
    vi.stubGlobal('fetch', vi.fn(async () => new Response(JSON.stringify({ error: 'status unavailable' }), {
      status: 503, headers: { 'Content-Type': 'application/json' },
    })));
    const onDiffPathChange = vi.fn();
    const client = new QueryClient({ defaultOptions: { queries: { retry: false } } });
    render(<QueryClientProvider client={client}><ProjectStatusView project={projectStatusResponse.project} diffPath="one.go" onDiffPathChange={onDiffPathChange} /></QueryClientProvider>);
    await screen.findByText(/status unavailable/);
    fireEvent.click(screen.getByRole('button', { name: 'Back to files' }));
    expect(onDiffPathChange).toHaveBeenCalledWith('');
  });

  it.each([undefined, '/work/feature'])('stages the reviewed file and queues the commit in the correct checkout (%s)', async worktree => {
    let staged = false;
    const fetchMock = vi.fn(async (url: string, init?: RequestInit) => {
      if (init?.method === 'POST' && url.includes('/stage')) {
        staged = true;
        return Response.json({ ok: true });
      }
      if (init?.method === 'POST') return Response.json({ runId: 'commit-review' }, { status: 202 });
      return Response.json(statusWithStates(staged ? { 'one.go': 'staged' } : {}));
    });
    vi.stubGlobal('fetch', fetchMock);
    const client = new QueryClient({ defaultOptions: { queries: { retry: false } } });
    render(<QueryClientProvider client={client}><Review worktree={worktree} /></QueryClientProvider>);

    const row = await screen.findByRole('treeitem', { name: 'one.go' });
    fireEvent.click(within(row).getByText('one.go'));
    expect(await screen.findByText('Reviewing one.go')).toBeTruthy();
    fireEvent.click(screen.getByRole('checkbox', { name: 'Stage one.go' }));
    await waitFor(() => expect((screen.getByRole('checkbox', { name: 'Stage one.go' }) as HTMLInputElement).checked).toBe(true));
    const stage = fetchMock.mock.calls.find(([url, init]) => init?.method === 'POST' && url.includes('/stage'))!;
    expect(stage[0]).toBe(`/api/projects/gavel/stage${worktree ? `?worktree=${encodeURIComponent(worktree)}` : ''}`);
    expect(JSON.parse(String(stage[1]?.body))).toEqual({ paths: ['one.go'], unstage: false });
    fireEvent.click(screen.getByRole('button', { name: 'Back to files' }));
    expect((await screen.findByRole('checkbox', { name: 'Stage one.go' }) as HTMLInputElement).checked).toBe(true);
    fireEvent.click(screen.getByRole('button', { name: 'Commit staged (1)' }));

    await waitFor(() => expect(fetchMock.mock.calls.filter(([url, init]) => init?.method === 'POST' && url.includes('/commit-queue'))).toHaveLength(1));
    const request = fetchMock.mock.calls.find(([url, init]) => init?.method === 'POST' && url.includes('/commit-queue'));
    expect(request?.[0]).toBe('/api/projects/gavel/commit-queue');
    expect(JSON.parse(String(request?.[1]?.body))).toEqual({ action: 'commit', files: ['one.go'], ...(worktree ? { worktree } : {}) });
  });
});
