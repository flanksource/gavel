import type React from 'react';
import type { ReactNode } from 'react';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { act, cleanup, fireEvent, render, screen, waitFor } from '@testing-library/react';
import { afterEach, describe, expect, it, vi } from 'vitest';
import type { ProjectGit } from '../types';
import type { CheckoutSwitchPlan } from '../types/checkoutSwitch';
import { CheckoutSwitch, checkoutSyncChoices, defaultCheckoutSync } from './CheckoutSwitch';

/* oxlint-disable clicky-ui/prefer-clicky-components --
   These raw elements ARE the test doubles for clicky-ui's Button/Modal/SplitButton:
   the real SplitButton and DropdownMenu mount floating-ui, which crashes under vitest,
   and the Modal double renders in place instead of in a portal. */
vi.mock('@flanksource/clicky-ui/components', async importOriginal => ({
  SegmentedControl: (await importOriginal<typeof import('@flanksource/clicky-ui/components')>()).SegmentedControl,
  Modal: ({ children, footer, title, onClose }: { children: ReactNode; footer: ReactNode; title: string; onClose: () => void }) => (
    // oxlint-disable-next-line clicky-ui/no-adhoc-overlay -- this IS the stub standing in for clicky's Modal.
    <div role="dialog" aria-label={title}>{children}{footer}<button type="button" aria-label="Dismiss" onClick={onClose} /></div>
  ),
  Button: ({ children, variant: _variant, size: _size, loading, disabled, ...props }: React.ButtonHTMLAttributes<HTMLButtonElement> & { variant?: string; size?: string; loading?: boolean }) => (
    <button type="button" disabled={disabled || loading} {...props}>{children}</button>
  ),
  SplitButton: () => null,
  DropdownMenu: () => null,
}));
// SessionTail is clicky-ui's (tested there); the double records which session it follows.
vi.mock('@flanksource/clicky-ui/ai', async importOriginal => ({
  ...await importOriginal<typeof import('@flanksource/clicky-ui/ai')>(),
  SessionTail: ({ src }: { src: string }) => <span data-testid="session-tail">{src}</span>,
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

const plan = (overrides: Partial<CheckoutSwitchPlan>): CheckoutSwitchPlan => ({
  repo: '/src/acme', current: 'feature', head: 'aaaa', branch: 'main', branchHead: 'bbbb',
  upstream: 'origin/main', upstreamHead: 'cccc', ahead: 0, behind: 3, unpreserved: [], branchOnly: [], currentAhead: 2, dirtyCount: 0,
  ...overrides,
});

const reasons = (input: CheckoutSwitchPlan) =>
  Object.fromEntries(checkoutSyncChoices(input).map(choice => [choice.id, choice.reason]));

const commit = (sha: string, subject: string) => ({ sha, subject });

describe('checkoutSyncChoices', () => {
  it('lists fast-forward, promote, reset, switch only in that order', () => {
    expect(checkoutSyncChoices(plan({})).map(choice => choice.id)).toEqual(['fast-forward', 'promote', 'reset', 'none']);
  });

  it('allows every move for a branch that is only behind its upstream', () => {
    expect(reasons(plan({}))).toEqual({ 'fast-forward': '', promote: '', reset: '', none: '' });
  });

  it('refuses a fast-forward but allows promote and a reset when the diverged commits are held elsewhere', () => {
    const choices = checkoutSyncChoices(plan({ ahead: 6, behind: 28 }));
    expect(Object.fromEntries(choices.map(choice => [choice.id, choice.reason]))).toEqual({
      'fast-forward': 'main has 6 commits origin/main lacks, so it cannot fast-forward.',
      promote: '',
      reset: '',
      none: '',
    });
  });

  it('defaults to promote when main has diverged from its upstream', () => {
    expect(defaultCheckoutSync(checkoutSyncChoices(plan({ ahead: 3, behind: 1, branchOnly: [commit('1111', 'feat: x')] })))).toBe('promote');
  });

  it('defaults to fast-forward when main is only behind', () => {
    expect(defaultCheckoutSync(checkoutSyncChoices(plan({})))).toBe('fast-forward');
  });

  it('describes promoting a branch that main has commits ahead of as rebasing onto main first', () => {
    const promote = checkoutSyncChoices(plan({ ahead: 3, branchOnly: [commit('1', 'a'), commit('2', 'b'), commit('3', 'c')] })).find(choice => choice.id === 'promote');
    expect(promote?.label).toBe('Promote');
    expect(promote?.effect).toBe(
      'Fetches origin/main, rebases feature onto main (carrying the 3 commits only main holds), then onto origin/main, and makes feature the new main, replacing the old main. The old main commits are kept because they are rebased in.',
    );
  });

  it('describes promoting a branch that main has nothing extra on as rebasing onto the upstream only', () => {
    const promote = checkoutSyncChoices(plan({})).find(choice => choice.id === 'promote');
    expect(promote?.effect).toBe('Fetches origin/main, rebases feature onto it and makes feature the new main, replacing the old main.');
  });

  it('refuses promote from a detached HEAD', () => {
    expect(reasons(plan({ current: '' })).promote).toBe('The checkout is on a detached HEAD, so there is no branch to promote.');
  });

  it('refuses promote when the checkout is already on the branch', () => {
    expect(reasons(plan({ current: 'main' })).promote).toBe('The checkout is already on main, so there is nothing to promote.');
  });

  it('refuses promote without an upstream or when it is gone', () => {
    expect(reasons(plan({ upstream: undefined, upstreamHead: undefined })).promote).toBe('main tracks no upstream.');
    expect(reasons(plan({ upstreamHead: undefined })).promote).toBe('origin/main no longer exists.');
  });

  it('refuses a reset that would orphan commits only the branch holds', () => {
    const unpreserved = [{ sha: '0f8161680000', subject: 'feat: local only' }];
    expect(reasons(plan({ ahead: 1, unpreserved })).reset).toBe('Resetting would orphan 1 commit no other branch holds.');
  });

  it('refuses every move while tracked files are dirty', () => {
    const dirty = '2 tracked files in the checkout have uncommitted changes: commit or discard them first.';
    expect(reasons(plan({ dirtyCount: 2 }))).toEqual({ 'fast-forward': dirty, promote: dirty, reset: dirty, none: dirty });
  });

  it('refuses syncing a branch without an upstream but still allows a plain switch', () => {
    expect(reasons(plan({ upstream: undefined, upstreamHead: undefined }))).toEqual({
      'fast-forward': 'main tracks no upstream.', promote: 'main tracks no upstream.', reset: 'main tracks no upstream.', none: '',
    });
  });

  it('refuses a plain switch onto the branch already checked out', () => {
    expect(reasons(plan({ current: 'main' })).none).toBe('The checkout is already on main.');
  });

  it('refuses every move when another worktree has the branch checked out', () => {
    expect(reasons(plan({ checkedOutIn: '/src/acme-main' })).none).toBe('main is checked out in /src/acme-main.');
    expect(reasons(plan({ checkedOutIn: '/src/acme-main' })).promote).toBe('main is checked out in /src/acme-main.');
  });
});

const PROJECT = 'acme';
const URL_BASE = `/api/projects/${PROJECT}/checkout/switch`;
const git = {
  base: 'main', currentBranch: 'feature', baseCheckedOut: false, upstreamAhead: 0, upstreamBehind: 3, computedAt: '2026-10-13T00:00:00Z', generation: 1, branches: [], worktrees: [],
} as ProjectGit;
const divergedPlan = plan({ ahead: 3, behind: 1, branchOnly: [commit('1111111100', 'feat: only on main')] });

const json = (status: number, body: unknown) => new Response(JSON.stringify(body), { status, headers: { 'Content-Type': 'application/json' } });
const conflictBody = (conflict: object) => ({ error: 'rebase conflicted', conflict });

const RUN_ID = 'run-1';
const SESSION_ID = 'sess/1';
const RUN_STOP_URL = `/api/captain/prompt/runs/${RUN_ID}/stop`;

interface Recorded { url: string; body: unknown }

// GET serves the plan; each POST to the switch endpoint answers the next of
// `switchResponses`; POSTs to /resolve answer `resolveResponse`.
function stubServer({ switchResponses, resolveResponse = json(202, { runId: RUN_ID, sessionId: '' }) }: { switchResponses: Response[]; resolveResponse?: Response }) {
  const posts: Recorded[] = [];
  vi.stubGlobal('fetch', vi.fn(async (url: string, init?: RequestInit) => {
    if (init?.method !== 'POST') return json(200, divergedPlan);
    posts.push({ url, body: init.body ? JSON.parse(String(init.body)) : undefined });
    if (url === `${URL_BASE}/resolve`) return resolveResponse;
    if (url === RUN_STOP_URL) return json(200, {});
    const next = switchResponses.shift();
    if (!next) throw new Error('unexpected extra POST to the switch endpoint');
    return next;
  }));
  return posts;
}

function renderSwitch() {
  const client = new QueryClient({ defaultOptions: { queries: { retry: false }, mutations: { retry: false } } });
  const invalidate = vi.spyOn(client, 'invalidateQueries');
  render(<QueryClientProvider client={client}><CheckoutSwitch projectName={PROJECT} git={git} /></QueryClientProvider>);
  return { invalidate };
}

async function openAndPromote() {
  fireEvent.click(screen.getByRole('button', { name: /Switch to main/ }));
  await screen.findByText(/^Fetches origin\/main/);
  fireEvent.click(screen.getByRole('button', { name: 'Promote' }));
}

const switchRequest = { branch: 'main', expectedHead: 'aaaa', sync: 'promote' };

describe('CheckoutSwitch promote conflicts', () => {
  afterEach(() => {
    cleanup();
    vi.unstubAllGlobals();
    streams.length = 0;
  });

  it('offers promote by default for a diverged main and lists the commits it carries', async () => {
    stubServer({ switchResponses: [] });
    renderSwitch();
    fireEvent.click(screen.getByRole('button', { name: /Switch to main/ }));
    expect(await screen.findByText(/carrying the 1 commit only main holds/)).toBeTruthy();
    expect(screen.getByText('11111111 feat: only on main')).toBeTruthy();
  });

  it('shows the conflicting step, the files and both ways forward on a 409', async () => {
    stubServer({ switchResponses: [json(409, conflictBody({ step: 'onto-upstream', files: ['a.go', 'b/c.go', 'd.md'], fallback: '' }))] });
    renderSwitch();
    await openAndPromote();
    expect(await screen.findByText('Rebasing feature onto origin/main conflicted in 3 files.')).toBeTruthy();
    expect(screen.getByText('a.go')).toBeTruthy();
    expect(screen.getByText('b/c.go')).toBeTruthy();
    expect(screen.getByText(/Nothing in the checkout changed/)).toBeTruthy();
    expect(screen.getByRole('button', { name: 'Merge instead' })).toBeTruthy();
    expect(screen.getByRole('button', { name: 'Resolve with agent' })).toBeTruthy();
  });

  it('names the onto-branch step', async () => {
    stubServer({ switchResponses: [json(409, conflictBody({ step: 'onto-branch', files: ['a.go'], fallback: '' }))] });
    renderSwitch();
    await openAndPromote();
    expect(await screen.findByText('Rebasing feature onto main conflicted in 1 file.')).toBeTruthy();
  });

  it('re-posts the same request with fallback merge when Merge instead is chosen', async () => {
    const posts = stubServer({
      switchResponses: [
        json(409, conflictBody({ step: 'onto-upstream', files: ['a.go'], fallback: '' })),
        json(200, { branch: 'main', head: 'dddd000', sync: 'promote', previousBranch: 'feature', previousHead: 'aaaa', previousBranchHead: 'bbbb' }),
      ],
    });
    renderSwitch();
    await openAndPromote();
    fireEvent.click(await screen.findByRole('button', { name: 'Merge instead' }));
    await waitFor(() => expect(posts).toHaveLength(2));
    expect(posts.map(post => post.body)).toEqual([switchRequest, { ...switchRequest, fallback: 'merge' }]);
    expect(await screen.findByText(/On main at dddd000/)).toBeTruthy();
  });

  it('hides Merge instead and says merging conflicted when the merge fallback conflicts too', async () => {
    stubServer({
      switchResponses: [
        json(409, conflictBody({ step: 'onto-upstream', files: ['a.go'], fallback: '' })),
        json(409, conflictBody({ step: 'onto-upstream', files: ['a.go', 'z.go'], fallback: 'merge' })),
      ],
    });
    renderSwitch();
    await openAndPromote();
    fireEvent.click(await screen.findByRole('button', { name: 'Merge instead' }));
    expect(await screen.findByText('Merging origin/main into feature conflicted in 2 files.')).toBeTruthy();
    expect(screen.queryByRole('button', { name: 'Merge instead' })).toBeNull();
    expect(screen.getByText(/Merging conflicted too/)).toBeTruthy();
    expect(screen.getByRole('button', { name: 'Resolve with agent' })).toBeTruthy();
  });

  async function startResolve() {
    const posts = stubServer({ switchResponses: [json(409, conflictBody({ step: 'onto-branch', files: ['a.go'], fallback: '' }))] });
    const rendered = renderSwitch();
    await openAndPromote();
    fireEvent.click(await screen.findByRole('button', { name: 'Resolve with agent' }));
    expect(await screen.findByText('Starting agent…')).toBeTruthy();
    return { posts, ...rendered };
  }

  it('follows the launched run on its stream and tails the session once the run frame names it', async () => {
    const { posts } = await startResolve();
    expect(posts.at(-1)).toEqual({ url: `${URL_BASE}/resolve`, body: { branch: 'main', expectedHead: 'aaaa' } });
    expect(streams.at(-1)?.url).toBe(`/api/captain/prompt/runs/${RUN_ID}/stream`);
    expect(screen.queryByTestId('session-tail')).toBeNull();
    emit('run', { sessionId: SESSION_ID });
    expect((await screen.findByTestId('session-tail')).textContent).toBe('/api/v1/sessions/sess%2F1');
    expect(screen.queryByText('Starting agent…')).toBeNull();
    expect(screen.getByText(/Gavel makes feature the new main when the run succeeds/)).toBeTruthy();
    expect(screen.queryByRole('button', { name: 'Resolve with agent' })).toBeNull();
  });

  it('stops the run from the Stop button', async () => {
    const posts = (await startResolve()).posts;
    fireEvent.click(screen.getByRole('button', { name: 'Stop' }));
    await waitFor(() => expect(posts.at(-1)?.url).toBe(RUN_STOP_URL));
  });

  it('reports the new main and refreshes project data when the run succeeds', async () => {
    const { invalidate } = await startResolve();
    invalidate.mockClear();
    emit('run', { sessionId: SESSION_ID });
    emit('done', { sessionId: SESSION_ID, success: true });
    expect(await screen.findByText("main now points at the agent's result.")).toBeTruthy();
    expect(screen.queryByRole('dialog')).toBeNull();
    await waitFor(() => expect(invalidate).toHaveBeenCalled());
  });

  it('shows the failed run error and brings back the conflict actions', async () => {
    await startResolve();
    emit('error', { sessionId: SESSION_ID, success: false, error: 'the agent could not finish the rebase' });
    expect(await screen.findByText('the agent could not finish the rebase')).toBeTruthy();
    expect(screen.getByRole('button', { name: 'Resolve with agent' })).toBeTruthy();
    expect(screen.getByRole('button', { name: 'Merge instead' })).toBeTruthy();
  });

  it('surfaces a failed resolve start as an error and keeps the conflict actions', async () => {
    stubServer({
      switchResponses: [json(409, conflictBody({ step: 'onto-branch', files: ['a.go'], fallback: '' }))],
      resolveResponse: json(409, { error: 'main moved since the plan' }),
    });
    const { invalidate } = renderSwitch();
    await openAndPromote();
    const resolve = await screen.findByRole('button', { name: 'Resolve with agent' });
    invalidate.mockClear();
    // A stalled refetch must not hold back the error.
    invalidate.mockReturnValue(new Promise(() => {}));
    fireEvent.click(resolve);
    expect(await screen.findByText(/Resolve the conflict switching to main: main moved since the plan/)).toBeTruthy();
    expect(screen.getByRole('button', { name: 'Resolve with agent' })).toBeTruthy();
    expect(invalidate).toHaveBeenCalled();
  });

  it('shows a 409 without a conflict body as a plain error', async () => {
    stubServer({ switchResponses: [json(409, { error: 'main moved since the plan was read' })] });
    renderSwitch();
    await openAndPromote();
    expect((await screen.findByRole('alert')).textContent).toContain('main moved since the plan was read');
    expect(screen.queryByRole('button', { name: 'Merge instead' })).toBeNull();
  });
});
