import { useState, type ReactNode } from 'react';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { fireEvent, render, renderHook, screen, waitFor, within } from '@testing-library/react';
import { afterEach, describe, expect, it, vi } from 'vitest';
import { EMPTY_INBOX_FILTERS, projectScope, type NativeListItem } from '@flanksource/clicky-ui/comments/gavel';
import { CommentsDetailPane } from './CommentsView';
import { CommentsSidebar } from './CommentsSidebar';
import { EventSourceProvider } from '@flanksource/clicky-ui/hooks';
import { listingParams, listingResponse, quotedInValues } from '../../testSupport/cacheResponse';
import { useCommentListings } from './queries';

const { openEventStream } = vi.hoisted(() => ({ openEventStream: vi.fn() }));
vi.mock('@flanksource/clicky-ui/ai', async importOriginal => ({
  ...await importOriginal<typeof import('@flanksource/clicky-ui/ai')>(),
  SessionInspector: ({ src }: { src: string }) => <div data-testid="comment-session" data-src={src} />,
}));

const projects = [{ name: 'Acme UI', dir: 'repo:acme', repos: [] }, { name: 'API', dir: '/work/api', repos: [] }];
const uiScope = projectScope('Acme UI');
const apiScope = projectScope('API');

function thread(id: string, scope: string): NativeListItem {
  return {
    id, bodyMarkdown: `Review ${id}`, author: { kind: 'user', id: 'ada' },
    target: { scopeUri: scope, uri: `${scope}/files/README.md`, kind: 'file' },
    status: 'open', phase: 'active', version: 7, unread: false, readVersion: 7,
    createdAt: '2026-11-01T10:00:00Z', updatedAt: '2026-11-01T10:00:00Z',
  };
}

// What the cache registry answers for a comments query: the rows of the scopes its scopeUri filter names.
function commentRows(url: URL, byScope: Record<string, NativeListItem[]>, { cursor }: { cursor?: string } = {}) {
  const scopes = quotedInValues(url.searchParams.get('scopeUri')!);
  return listingResponse(scopes.flatMap(scope => (byScope[scope] ?? []).map(row => ({ ...row, scopeUri: scope }))), { cursor });
}

function show({ local = false, selectedId = '', initialFilters = EMPTY_INBOX_FILTERS } = {}) {
  const query = new QueryClient({ defaultOptions: { queries: { retry: false } } });
  function DashboardComments() {
    const [selection, setSelection] = useState(selectedId);
    const [filters, setFilters] = useState(initialFilters);
    const comments = useCommentListings({ projects, filters, enabled: true });
    return <>
      <CommentsSidebar query={comments} projects={projects} projectsLoaded projectError=""
        filters={filters} selectedId={selection} local={local} onSelect={setSelection} onFiltersChange={setFilters} />
      <CommentsDetailPane query={comments} projects={projects} selectedId={selection} local={local} projectsLoaded projectError="" />
    </>;
  }
  return render(<QueryClientProvider client={query}><EventSourceProvider value={openEventStream}><DashboardComments /></EventSourceProvider></QueryClientProvider>);
}

afterEach(() => vi.unstubAllGlobals());

describe('dashboard comments', () => {
  it('sends only matching unsent threads and blocks a selection across projects', async () => {
    const sends: unknown[] = [];
    vi.stubGlobal('fetch', (input: string, init?: RequestInit) => {
      const url = new URL(input, 'http://localhost');
      if (url.pathname === '/api/todos/from-comments') {
        sends.push(JSON.parse(String(init?.body)));
        return Response.json({ todoId: 'design', versions: { 'font-a': 8, 'font-b': 8 } });
      }
      if (url.pathname === '/api/me') return Response.json({ user: { id: 'ada' }, org: { role: 'org:member' } });
      if (url.pathname === '/api/cache-data/todos') return listingResponse([
        { id: 'design', ref: 'design', title: 'Layout', status: 'pending', createdBy: 'ada' },
        { id: 'other', ref: 'other', title: 'Layout shared', status: 'pending', visibility: 'public', createdBy: 'grace' },
        { id: 'done', ref: 'done', title: 'Layout done', status: 'completed', createdBy: 'ada' },
      ]);
      const linked = { ...thread('font-linked', uiScope), todoId: 'previous' };
      return commentRows(url, { [uiScope]: [thread('font-a', uiScope), thread('font-b', uiScope), linked,
        { ...thread('font-closed', uiScope), phase: 'final', status: 'closed' },
        { ...thread('font-resolved', uiScope), phase: 'awaiting_outcome', status: 'resolved' },
        { ...thread('font-busy', uiScope), content: { agentRun: { state: 'sent', sessionId: 'busy', requestedAt: '2026-11-01T10:00:00Z' } } },
      ], [apiScope]: [thread('api', apiScope)] });
    });
    show();
    const all = await screen.findByLabelText('Select all matching comments');
    fireEvent.click(all);
    expect(screen.getByText('3 selected')).toBeTruthy();
    expect(screen.getByText(/Select comments from one project/)).toBeTruthy();
    expect(screen.getByRole('button', { name: 'Send to todo' }).hasAttribute('disabled')).toBe(true);
    fireEvent.click(all);
    fireEvent.change(screen.getByRole('searchbox'), { target: { value: 'font' } });
    await waitFor(() => expect(screen.queryByLabelText('Select Review api')).toBeNull());
    fireEvent.click(screen.getByLabelText('Select all matching comments'));
    expect(screen.getByText('2 selected')).toBeTruthy();
    fireEvent.click(screen.getByRole('button', { name: 'Send to todo' }));
    fireEvent.click(screen.getByLabelText('Existing todo'));
    const picker = await screen.findByRole('combobox', { name: 'Todo' });
    fireEvent.focus(picker);
    fireEvent.change(picker, { target: { value: 'Layout' } });
    fireEvent.mouseDown(await screen.findByRole('option', { name: /Layout/ }));
    expect(sends).toEqual([]);
    fireEvent.click(screen.getByRole('button', { name: 'Add to todo' }));
    expect((await screen.findByRole('link', { name: 'Open todo for Review font-a' })).getAttribute('href')).toBe('/todos/design');
    expect(sends).toEqual([{ ids: ['font-a', 'font-b'], todoId: 'design', requestId: expect.any(String) }]);
  });

  it('keeps the resend dialog open after a conflict and preserves the original link', async () => {
    vi.stubGlobal('fetch', (input: string) => {
      const url = new URL(input, 'http://localhost');
      if (url.pathname.endsWith('/capabilities')) return Response.json({ actions: [] });
      if (url.pathname === '/api/todos/from-comments') return Response.json({ error: 'A comment changed' }, { status: 409 });
      const linked = { ...thread('linked', uiScope), todoId: 'previous' };
      return commentRows(url, { [uiScope]: [linked] });
    });
    show({ selectedId: 'linked' });
    fireEvent.click(await screen.findByRole('button', { name: 'Send again' }));
    fireEvent.change(screen.getByLabelText('Todo title'), { target: { value: 'Follow-up' } });
    fireEvent.click(screen.getByRole('button', { name: 'Create todo' }));
    expect(await screen.findByText('Send comments to todo: A comment changed')).toBeTruthy();
    expect(screen.getByDisplayValue('Follow-up')).toBeTruthy();
    expect(screen.getByRole('link', { name: 'Open todo for Review linked', hidden: true }).getAttribute('href')).toBe('/todos/previous');
  });

  it('opens the selected thread in a separate pane and keeps it open when filtered out', async () => {
    vi.stubGlobal('fetch', (input: string) => {
      const url = new URL(input, 'http://localhost');
      if (url.pathname.endsWith('/capabilities')) return Response.json({ actions: [] });
      return commentRows(url, { [uiScope]: [thread('ui', uiScope)] });
    });
    show();

    const list = screen.getByRole('region', { name: 'Comment inbox' });
    const row = await within(list).findByRole('button', { name: 'View Review ui' });
    fireEvent.click(row);
    expect(row.getAttribute('aria-current')).toBe('true');
    const detail = screen.getByRole('region', { name: 'Comment thread' });
    expect(await within(detail).findByText('Review ui')).toBeTruthy();
    expect(within(list).queryByTestId('comment-card')).toBeNull();

    fireEvent.change(within(list).getByRole('searchbox', { name: 'Search comments' }), { target: { value: 'missing' } });
    expect(await within(list).findByText('No threads match these filters')).toBeTruthy();
    expect(within(detail).getByText('Review ui')).toBeTruthy();
  });

  it('marks the target read even when its unread thread is filtered out', async () => {
    const unread = { ...thread('unread', uiScope), unread: true };
    const readTarget = vi.fn();
    vi.stubGlobal('fetch', (input: string, init?: RequestInit) => {
      const url = new URL(input, 'http://localhost');
      if (url.pathname.endsWith('/read')) {
        readTarget(JSON.parse(String(init?.body)));
        return Response.json({ marked: 1 });
      }
      const rows = [thread('matching', uiScope), { ...unread, unread: readTarget.mock.calls.length === 0 }];
      return commentRows(url, { [uiScope]: rows });
    });
    show();

    await screen.findByRole('button', { name: 'View Review unread' });
    fireEvent.change(screen.getByRole('searchbox', { name: 'Search comments' }), { target: { value: 'matching' } });
    await waitFor(() => expect(screen.queryByRole('button', { name: 'View Review unread' })).toBeNull());
    fireEvent.click(screen.getByRole('button', { name: 'Mark README.md read' }));

    await waitFor(() => expect(screen.queryByRole('button', { name: 'Mark README.md read' })).toBeNull());
    expect(readTarget.mock.calls).toEqual([[{ target: { scopeUri: uiScope, uri: unread.target.uri } }]]);
  });

  it.each([
    { capability: 'update', kind: 'root', original: 'Review ui' },
    { capability: 'edit-reply', kind: 'reply', original: 'Reply to review' },
  ])('offers to edit the $kind when Gavel reports $capability', async ({ capability, kind, original }) => {
    const root = thread('ui', uiScope);
    const item = { ...root, messages: [{ id: 'message', bodyMarkdown: 'Reply to review', author: root.author, createdAt: root.createdAt }] };
    vi.stubGlobal('fetch', (input: string) => {
      const url = new URL(input, 'http://localhost');
      if (url.pathname.endsWith('/capabilities')) return Response.json({ actions: [capability] });
      return commentRows(url, { [uiScope]: [item] });
    });
    show({ selectedId: 'ui' });

    const card = within((await screen.findAllByTestId('comment-card')).find(element => element.dataset.commentKind === kind)!);
    await waitFor(() => expect(screen.queryByText('Loading comment actions…')).toBeNull());
    fireEvent.click(card.getByRole('button', { name: 'Comment actions' }));
    fireEvent.click(await screen.findByRole('menuitem', { name: 'Edit' }));
    expect(card.getByTestId('comment-edit-input').textContent).toBe(original);
  });

  it('asks one cache query for the included and excluded facet values, and only the projects the project facet admits', async () => {
    const asked: Array<Record<string, string[]>> = [];
    vi.stubGlobal('fetch', (input: string) => {
      const { searchParams } = new URL(input, 'http://localhost');
      asked.push(Object.fromEntries(['scopeUri', 'status', 'phase', 'authorId', 'kind', 'unread'].flatMap(key => searchParams.has(key) ? [[key, searchParams.getAll(key)]] : [])));
      return listingResponse([]);
    });
    show({ initialFilters: {
      ...EMPTY_INBOX_FILTERS,
      status: { open: 'include', in_progress: 'include' }, phase: { final: 'exclude' }, author: { ada: 'exclude' },
      kind: { page: 'exclude', image: 'exclude' }, project: { API: 'exclude' }, unread: true,
    } });

    await waitFor(() => expect(asked).toEqual([{
      scopeUri: [`in.("${uiScope}")`], status: ['in.("open","in_progress")'], phase: ['not.in.("final")'],
      authorId: ['not.in.("ada")'], kind: ['not.in.("page","image")'], unread: ['is.true'],
    }]));
  });

  it('combines an included and an excluded value of one facet as two filters on its field', async () => {
    const asked: string[][] = [];
    vi.stubGlobal('fetch', (input: string) => {
      asked.push(new URL(input, 'http://localhost').searchParams.getAll('status'));
      return listingResponse([]);
    });
    show({ initialFilters: { ...EMPTY_INBOX_FILTERS, status: { open: 'include', closed: 'exclude' } } });

    await waitFor(() => expect(asked).toEqual([['in.("open")', 'not.in.("closed")']]));
  });

  it('reads every project in one query and continues through later pages', async () => {
    const pageSize = 1000;
    const fetcher = vi.fn((input: string) => {
      const url = new URL(input, 'http://localhost');
      const total = pageSize + 2;
      if (url.searchParams.get('offset') === '0') {
        const rows = Array.from({ length: pageSize }, (_, index) => ({ ...thread(`first-${index}`, uiScope), scopeUri: uiScope }));
        return listingResponse(rows, { total });
      }
      return listingResponse([{ ...thread('later-page', uiScope), scopeUri: uiScope }, { ...thread('api', apiScope), scopeUri: apiScope }], { total });
    });
    vi.stubGlobal('fetch', fetcher);
    const client = new QueryClient({ defaultOptions: { queries: { retry: false } } });
    const wrapper = ({ children }: { children: ReactNode }) => <QueryClientProvider client={client}><EventSourceProvider value={openEventStream}>{children}</EventSourceProvider></QueryClientProvider>;
    const { result } = renderHook(() => useCommentListings({ projects, filters: EMPTY_INBOX_FILTERS, enabled: true }), { wrapper });

    await waitFor(() => expect(result.current.pending).toBe(false));
    expect(result.current.errors).toEqual([]);
    expect(result.current.listings.map(({ project, threads }) => [project, threads.length, threads.at(-1)!.id])).toEqual([['Acme UI', pageSize + 1, 'later-page'], ['API', 1, 'api']]);
    expect(fetcher.mock.calls.map(([input]) => listingParams(input).get('offset'))).toEqual(['0', String(pageSize)]);
    expect(new Set(fetcher.mock.calls.map(([input]) => listingParams(input).get('scopeUri'))).size).toBe(1);
  });

  it('follows one change feed for every project and reloads when it reports a change', async () => {
    const feeds: Array<{ url: string; target: EventTarget }> = [];
    openEventStream.mockImplementation((url: string) => {
      const target = new EventTarget();
      feeds.push({ url, target });
      return Object.assign(target, { close: vi.fn(), readyState: 1 });
    });
    const listCalls = vi.fn();
    let changed = false;
    vi.stubGlobal('fetch', (input: string) => {
      listCalls();
      return commentRows(new URL(input, 'http://localhost'), {
        [uiScope]: [thread(changed ? 'updated' : 'ui', uiScope)], [apiScope]: [thread('api', apiScope)],
      }, { cursor: 'c1' });
    });
    show();
    await screen.findByText('Review ui');
    await waitFor(() => expect(feeds).toHaveLength(1));
    expect(feeds[0]!.url).toBe('/api/cache-data/comments/changes?after=c1');
    expect(listCalls).toHaveBeenCalledTimes(1);

    changed = true;
    feeds[0]!.target.dispatchEvent(new MessageEvent('updated', { lastEventId: '42' }));
    await screen.findByText('Review updated');
    expect(listCalls).toHaveBeenCalledTimes(2);
    expect(feeds).toHaveLength(1);
  });

  it('uses the root version to acknowledge an expanded hosted thread and hides the host actions', async () => {
    const acknowledge = vi.fn();
    vi.stubGlobal('fetch', (input: string, init?: RequestInit) => {
      const url = new URL(input, 'http://localhost');
      if (url.pathname.endsWith('/capabilities')) return Response.json({ actions: ['acknowledge'] });
      if (url.pathname.endsWith('/acknowledge')) {
        acknowledge({ path: url.pathname, body: JSON.parse(String(init?.body)) });
        return Response.json(thread('ui', uiScope));
      }
      return commentRows(url, { [uiScope]: [thread('ui', uiScope)] });
    });
    show({ selectedId: 'ui' });

    await waitFor(() => expect(screen.queryByText('Loading comment actions…')).toBeNull());
    fireEvent.click(await screen.findByRole('button', { name: 'Comment actions' }));
    fireEvent.click(await screen.findByRole('menuitem', { name: 'Acknowledge' }));
    await waitFor(() => expect(acknowledge).toHaveBeenCalledWith({ path: '/api/v1/comments/ui/acknowledge', body: { expectedVersion: 7 } }));
    expect(screen.queryByRole('button', { name: 'Send to agent' })).toBeNull();
    expect(screen.queryByRole('button', { name: 'Open README.md' })).toBeNull();
  });

  it('redelivers a thread still queued for one session to another session or a new agent', async () => {
    const queued = { ...thread('ui', uiScope), content: { agentRun: { state: 'queued', sessionId: 'stuck', requestedAt: '2026-11-01T10:00:00Z', target: { label: 'Stuck review' } } } };
    vi.stubGlobal('fetch', (input: string) => {
      const url = new URL(input, 'http://localhost');
      if (url.pathname.endsWith('/capabilities')) return Response.json({ actions: [] });
      if (url.pathname.endsWith('/agent-sessions')) return Response.json([
        { id: 'stuck', title: 'Stuck review', source: 'claude', inCmux: false, status: 'running', resumable: false },
        { id: 'other', title: 'Docs review', source: 'claude', inCmux: false, status: 'running', resumable: false },
      ]);
      return commentRows(url, { [uiScope]: [queued] });
    });
    show({ selectedId: 'ui', local: true });

    fireEvent.click(await screen.findByRole('button', { name: 'Redeliver to another agent' }));
    await screen.findByRole('menuitem', { name: /Docs review/ });

    expect(screen.getAllByRole('menuitem').map(item => item.textContent)).toEqual([
      expect.stringContaining('Docs review'), "New session (Gavel's default)", 'Advanced…',
    ]);
  });

  it('links the thread\'s delivery chip to its session on the Sessions tab', async () => {
    const queued = { ...thread('ui', uiScope), status: 'in_progress', assignee: { kind: 'agent', id: 'claude:stuck' }, content: { agentRun: { state: 'queued', sessionId: 'stuck', requestedAt: '2026-11-01T10:00:00Z' } } };
    vi.stubGlobal('fetch', (input: string) => {
      const url = new URL(input, 'http://localhost');
      if (url.pathname.endsWith('/capabilities')) return Response.json({ actions: [] });
      if (url.pathname.endsWith('/agent-sessions')) return Response.json([{ id: 'stuck', title: 'Stuck review', source: 'claude', inCmux: false, status: 'running', resumable: false }]);
      return commentRows(url, { [uiScope]: [queued] });
    });
    show({ selectedId: 'ui', local: true });

    const chip = await screen.findByRole('link', { name: 'Open session @Stuck review' });
    expect(chip.getAttribute('href')).toBe('/sessions/stuck');
  });

  it('sends a managed run without a preview', async () => {
    const operations = vi.fn();
    vi.stubGlobal('fetch', (input: string) => {
      const url = new URL(input, 'http://localhost');
      if (url.pathname.endsWith('/capabilities')) return Response.json({ actions: [] });
      if (url.pathname.endsWith('/agent-sessions')) return Response.json([]);
      if (url.pathname === '/api/settings/prompts/catalog') return Response.json([{ id: 'editor-comments' }]);
      if (url.pathname.endsWith('/preview') || url.pathname.endsWith('/deliver')) {
        operations(url.pathname);
        return Response.json(thread('ui', uiScope));
      }
      return commentRows(url, { [uiScope]: [thread('ui', uiScope)] });
    });
    show({ selectedId: 'ui', local: true });

    fireEvent.click(await screen.findByRole('button', { name: 'Send to agent' }));
    fireEvent.click(await screen.findByRole('menuitem', { name: "New session (Gavel's default)" }));
    fireEvent.click(screen.getByRole('button', { name: 'Send comment' }));

    await waitFor(() => expect(operations.mock.calls).toEqual([['/api/v1/comments/ui/deliver']]));
  });

  it('blocks sending a run whose preview failed validation', async () => {
    vi.stubGlobal('fetch', (input: string) => {
      const url = new URL(input, 'http://localhost');
      if (url.pathname.endsWith('/capabilities')) return Response.json({ actions: [] });
      if (url.pathname.endsWith('/agent-sessions')) return Response.json([]);
      if (url.pathname === '/api/settings/prompts/catalog') return Response.json([{ id: 'editor-comments' }]);
      if (url.pathname.endsWith('/preview')) return Response.json({ model: 'Claude', mode: 'managed', tools: [], validationError: 'prompt editor-comments needs a project' });
      return commentRows(url, { [uiScope]: [thread('ui', uiScope)] });
    });
    show({ selectedId: 'ui', local: true });

    fireEvent.click(await screen.findByRole('button', { name: 'Send to agent' }));
    fireEvent.click(await screen.findByRole('menuitem', { name: "New session (Gavel's default)" }));
    const send = screen.getByRole('button', { name: 'Send comment' }) as HTMLButtonElement;
    expect(send.disabled).toBe(false);
    fireEvent.click(screen.getByRole('button', { name: 'Preview run' }));

    await screen.findByText('prompt editor-comments needs a project');
    expect(send.disabled).toBe(true);
  });

  it('previews a proposal-only run before delivering the displayed version', async () => {
    const operations = vi.fn();
    vi.stubGlobal('fetch', (input: string, init?: RequestInit) => {
      const url = new URL(input, 'http://localhost');
      if (url.pathname.endsWith('/capabilities')) return Response.json({ actions: [] });
      if (url.pathname.endsWith('/agent-sessions')) return Response.json([]);
      if (url.pathname === '/api/settings/prompts/catalog') return Response.json([{ id: 'editor-comments' }]);
      if (url.pathname.endsWith('/preview') || url.pathname.endsWith('/deliver')) {
        operations({ path: url.pathname, body: JSON.parse(String(init?.body)) });
        return url.pathname.endsWith('/preview')
          ? Response.json({ model: 'Claude', mode: 'managed', tools: [{ name: 'reply_to_thread', description: '', source: 'thread' }] })
          : Response.json(thread('ui', uiScope));
      }
      return commentRows(url, { [uiScope]: [thread('ui', uiScope)] });
    });
    show({ selectedId: 'ui', local: true });

    fireEvent.click(await screen.findByRole('button', { name: 'Send to agent' }));
    fireEvent.click(await screen.findByRole('menuitem', { name: "New session (Gavel's default)" }));
    fireEvent.click(screen.getByRole('radio', { name: 'Proposal only' }));
    const send = screen.getByRole('button', { name: 'Send comment' }) as HTMLButtonElement;
    fireEvent.click(screen.getByRole('button', { name: 'Preview run' }));
    await screen.findByText('reply_to_thread');
    fireEvent.click(send);

    const target = { kind: 'run', prompt: 'editor-comments', fresh: true, edits: 'propose' };
    await waitFor(() => expect(operations.mock.calls).toEqual([
      [{ path: '/api/v1/comments/ui/deliver/preview', body: { target } }],
      [{ path: '/api/v1/comments/ui/deliver', body: { expectedVersion: 7, requestId: expect.any(String), target } }],
    ]));
  });

  it("picks the run's prompt from the thread project's prompt catalog", async () => {
    const previews = vi.fn();
    const catalogScopes = vi.fn();
    vi.stubGlobal('fetch', (input: string, init?: RequestInit) => {
      const url = new URL(input, 'http://localhost');
      if (url.pathname === '/api/settings/prompts/catalog') {
        catalogScopes(url.searchParams.get('project'));
        // The catalog names library prompts library.<name>; a run takes the bare name.
        return Response.json([{ id: 'library.editor-comments', title: 'Editor comments' }, { id: 'library.review-docs', title: 'Review docs' }, { id: 'todos.verify', title: 'Acceptance checklist' }]);
      }
      if (url.pathname.endsWith('/capabilities')) return Response.json({ actions: [] });
      if (url.pathname.endsWith('/preview')) {
        previews(JSON.parse(String(init?.body)).target.prompt);
        return Response.json({ model: 'Claude', mode: 'managed', tools: [] });
      }
      return commentRows(url, { [uiScope]: [thread('ui', uiScope)] });
    });
    show({ selectedId: 'ui', local: true });

    fireEvent.click(await screen.findByRole('button', { name: 'Send to agent' }));
    fireEvent.click(await screen.findByRole('menuitem', { name: "New session (Gavel's default)" }));
    await waitFor(() => expect(catalogScopes).toHaveBeenCalledWith('Acme UI'));
    const picker = screen.getByRole('combobox', { name: 'Prompt' });
    fireEvent.focus(picker);
    fireEvent.change(picker, { target: { value: 'review' } });
    fireEvent.mouseDown(await screen.findByRole('option', { name: 'review-docs — Review docs' }));
    fireEvent.click(screen.getByRole('button', { name: 'Preview run' }));

    await waitFor(() => expect(previews.mock.calls).toEqual([['review-docs']]));
  });

  it('opens attachment-backed capture context and the recorded agent session from the maximized thread', async () => {
    const captured = {
      ...thread('ui', uiScope),
      attachments: [{ id: 'image-1', name: 'screenshot.png' }],
      content: {
        playground: { page: 'example.com/docs', element: { pageUrl: 'https://example.com/docs', componentName: 'HelpLink', source: 'help.tsx:17', html: '<a>Help</a>' } },
        agentRun: { state: 'sent', sessionId: 'captain-123', requestedAt: '2026-11-01T10:00:00Z' },
      },
    };
    vi.stubGlobal('fetch', (input: string) => {
      const url = new URL(input, 'http://localhost');
      if (url.pathname.endsWith('/capabilities')) return Response.json({ actions: [] });
      if (url.pathname.endsWith('/agent-sessions')) return Response.json([{ id: 'alternate-session', title: 'Docs review', source: 'claude', inCmux: false, status: 'ended', resumable: true }]);
      return commentRows(url, { [uiScope]: [captured] });
    });
    show({ selectedId: 'ui', local: true });

    fireEvent.click(await screen.findByRole('button', { name: 'Comment actions' }));
    fireEvent.click(await screen.findByRole('menuitem', { name: 'Maximise' }));
    const dialog = within(await screen.findByRole('dialog', { name: 'Comment thread' }));
    fireEvent.click(dialog.getByText('Capture'));
    expect(dialog.getByText('help.tsx:17')).toBeTruthy();
    expect(dialog.getByRole('img', { name: 'Captured screenshot' }).getAttribute('src')).toBe('/api/v1/comments/ui/attachments/image-1');
    fireEvent.click(dialog.getByText('Session'));
    expect(dialog.getByTestId('comment-session').getAttribute('data-src')).toBe('/api/v1/sessions/captain-123');
    fireEvent.click(dialog.getByRole('button', { name: 'Redeliver to another agent' }));
    fireEvent.click(await screen.findByRole('menuitem', { name: 'Docs review · resumes' }));
    const send = within(await screen.findByRole('dialog', { name: 'Send comment to agent' }));
    expect(send.getByRole('button', { name: 'Use session Docs review' }).getAttribute('aria-pressed')).toBe('true');
  });
});

it('links to website comment setup on a local dashboard only', () => {
  vi.stubGlobal('fetch', () => new Promise(() => {}));
  const { unmount } = show({ local: true });
  expect(screen.getByRole('link', { name: 'Comment on a website' }).getAttribute('href')).toBe('/comments/setup');
  unmount();
  show();
  expect(screen.queryByRole('link', { name: 'Comment on a website' })).toBeNull();
});
