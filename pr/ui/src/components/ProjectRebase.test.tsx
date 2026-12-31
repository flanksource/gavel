import type { ReactNode } from 'react';
import { Button } from '@flanksource/clicky-ui/components';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { cleanup, fireEvent, render, screen, waitFor, within } from '@testing-library/react';
import { afterEach, describe, expect, it, vi } from 'vitest';
import type { RebaseContext, RebaseOperation } from '../types/branchRebase';
import { ProjectRebase } from './ProjectRebase';
import type { PromptRunState } from './promptRun';

const viewport = vi.hoisted(() => ({ mobile: false }));
vi.mock('../useIsMobile', () => ({ useIsMobile: () => viewport.mobile }));

const prompt = vi.hoisted(() => ({ start: vi.fn(), success: undefined as undefined | (() => void), state: { status: 'idle' } as PromptRunState }));
vi.mock('./promptRun', () => ({
  usePromptRun: ({ prompt: name, onSuccess }: { prompt: string; onSuccess?: () => void }) => {
    expect(name).toBe('branch-rebase');
    prompt.success = onSuccess;
    return { state: prompt.state, active: false, start: prompt.start, stop: vi.fn() };
  },
}));
const MODEL = 'acme-large';
vi.mock('@flanksource/clicky-ui/ai', async (importOriginal) => {
  return {
    ...await importOriginal<typeof import('@flanksource/clicky-ui/ai')>(),
    SessionTail: () => null,
    // The RuntimeBar is clicky-ui's (tested there); this double plays a model pick.
    SpecRuntimeBar: ({ ariaLabel, onChange, effectiveMode, effectiveModel }: { ariaLabel: string; effectiveMode?: string; effectiveModel?: string; onChange: (value: { model: string }) => void }) => (
      <Button type="button" aria-label={ariaLabel} onClick={() => onChange({ model: MODEL })}>{effectiveMode} {effectiveModel}</Button>
    ),
  };
});
// The real SplitButton mounts floating-ui, which crashes under vitest; this double
// renders the primary action and each menu item as plain buttons.
vi.mock('@flanksource/clicky-ui/components', async (importOriginal) => {
  const actual = await importOriginal<typeof import('@flanksource/clicky-ui/components')>();
  return {
    ...actual,
    SplitButton: ({ label, onClick, disabled, items }: { label: ReactNode; onClick: () => void; disabled?: boolean; items: Array<{ label: ReactNode; onSelect: () => void }> }) => (
      <div>
        <actual.Button disabled={disabled} onClick={onClick}>{label}</actual.Button>
        {items.map(item => <actual.Button key={String(item.label)} disabled={disabled} onClick={item.onSelect}>{item.label}</actual.Button>)}
      </div>
    ),
  };
});

const WORKTREE = '/src/acme/.worktrees/topic';
const operation: RebaseOperation = { id: 'op-123', worktree: WORKTREE, branch: 'topic', strategy: 'rebase', target: 'refs/heads/main', targetSha: 'target', originalHead: 'before', stashSha: 'saved', phase: 'rebase', error: 'Conflicting rebase', conflicts: ['shared file.txt'], aborted: false };
const context: RebaseContext = { executable: 'gavel', branch: 'topic', head: 'before', dirtyCount: 126, targets: [{ ref: 'refs/remotes/origin/main', label: 'origin/main' }, { ref: 'refs/heads/main', label: 'main' }], operation: null };
const json = (value: unknown, status = 200) => new Response(JSON.stringify(value), { status, headers: { 'Content-Type': 'application/json' } });

function setup(value = context, fail = false) {
  let live = value;
  const fetch = vi.fn(async (url: string, init?: RequestInit) => {
    if (url === '/api/settings/prompts/catalog?project=acme') return json([{ id: 'library.branch-rebase', effective: { mode: 'agent', model: 'project-model' } }]);
    if (url === '/api/chat/models') return json([{ id: MODEL, provider: 'example', label: MODEL, configured: true, runtime: { model: MODEL, mode: 'agent' } }]);
    if (url === '/api/chat/runtimes') return json([{ family: 'example', provider: 'example', catalogPrefix: 'example', modes: [{ mode: 'agent', schema: { type: 'object', properties: { model: { type: 'string' } } } }] }]);
    if (init?.method === 'POST') {
      if (fail) return json({ error: operation.error, operation }, 409);
      return json({ ...operation, phase: 'done' });
    }
    return json(live);
  });
  vi.stubGlobal('fetch', fetch);
  const client = new QueryClient({ defaultOptions: { queries: { retry: false }, mutations: { retry: false } } });
  render(<QueryClientProvider client={client}><ProjectRebase projectName="acme" worktree={WORKTREE} branch={value.branch}>
    {({ action, status }) => <><div data-testid="bar"><Button type="button" disabled={action.disabled} onClick={action.onSelect}>{action.label}</Button></div><div data-testid="status">{status}</div></>}
  </ProjectRebase></QueryClientProvider>);
  return { fetch, client, setContext: (next: RebaseContext) => { live = next; } };
}

afterEach(() => { viewport.mobile = false; prompt.state = { status: 'idle' }; cleanup(); vi.unstubAllGlobals(); vi.clearAllMocks(); });

describe('Project rebase', () => {
  it.each([4, 35])('keeps the mobile recovery action independent of %i conflict paths and switches to Continue', async count => {
    viewport.mobile = true;
    const conflicts = Array.from({ length: count }, (_, i) => `packages/${i}/src/changes.ts`);
    const paused = { ...operation, target: 'refs/remotes/origin/main', conflicts };
    const { client, setContext } = setup({ ...context, branch: '', operation: paused });
    const banner = await screen.findByRole('region', { name: 'Rebase status' });
    expect(banner.classList.contains('absolute')).toBe(false);
    expect(banner.textContent).toContain('Rebase paused');
    expect(banner.textContent).toContain('topic onto origin/main');
    expect(banner.textContent).toContain(`${count} conflicts remaining`);
    expect(within(banner).queryByRole('list')).toBeNull();
    expect(within(banner).queryByText(operation.error)).toBeNull();
    expect(within(banner).getByRole('button', { name: 'Resolve conflicts…' })).toBeTruthy();
    setContext({ ...context, operation: { ...paused, conflicts: [] } });
    await client.invalidateQueries();
    expect(await screen.findByRole('button', { name: 'Continue rebase' })).toBeTruthy();
    expect(screen.queryByText(/conflicts remaining/)).toBeNull();
  });

  it('lets the user cancel abort without a request or a promise of saved edits when there is no stash', async () => {
    const { fetch } = setup({ ...context, operation: { ...operation, stashSha: '' } });
    fireEvent.click(await screen.findByRole('button', { name: 'Abort rebase…' }));
    const dialog = await screen.findByRole('dialog', { name: 'Abort rebase?' });
    expect(dialog.textContent).toMatch(/discard.*resolution/i);
    expect(dialog.textContent).not.toMatch(/stash|saved edits/i);
    fireEvent.click(within(dialog).getByRole('button', { name: 'Cancel' }));
    expect(fetch.mock.calls.some(([, init]) => init?.method === 'POST')).toBe(false);
  });

  it('previews the source and local edits and defaults to origin/main', async () => {
    const { fetch } = setup();
    await waitFor(() => expect(fetch).toHaveBeenCalled());
    fireEvent.click(screen.getByRole('button', { name: 'Rebase…' }));
    expect(await screen.findByRole('combobox', { name: 'Rebase from' })).toBeTruthy();
    expect(screen.getByText(/126 uncommitted files/)).toBeTruthy();
    fireEvent.click(screen.getByRole('button', { name: 'Rebase' }));
    await waitFor(() => expect(fetch.mock.calls.some(([, init]) => init?.method === 'POST')).toBe(true));
    const [, init] = fetch.mock.calls.find(([, init]) => init?.method === 'POST')!;
    expect(JSON.parse(String(init?.body))).toEqual({ worktree: WORKTREE, branch: 'topic', target: 'refs/remotes/origin/main', expectedHead: 'before', strategy: 'rebase' });
  });

  const postedBody = (fetch: ReturnType<typeof setup>['fetch']) => {
    const [, init] = fetch.mock.calls.find(([, init]) => init?.method === 'POST')!;
    return JSON.parse(String(init?.body));
  };

  it('merges the selected target in from the Rebase split button menu', async () => {
    const { fetch } = setup();
    fireEvent.click(screen.getByRole('button', { name: 'Rebase…' }));
    fireEvent.click(await screen.findByRole('button', { name: 'Merge origin/main in' }));
    await waitFor(() => expect(fetch.mock.calls.some(([, init]) => init?.method === 'POST')).toBe(true));
    expect(postedBody(fetch)).toEqual({ worktree: WORKTREE, branch: 'topic', target: 'refs/remotes/origin/main', expectedHead: 'before', strategy: 'merge' });
  });

  it.each([
    { strategy: 'Merge the target into topic', option: 'Always create a merge commit (--no-ff)', submit: 'Merge', sent: { strategy: 'merge', noFastForward: true } },
    { strategy: 'Rebase topic onto the target', option: 'Keep merge commits (--rebase-merges)', submit: 'Rebase', sent: { strategy: 'rebase', rebaseMerges: true } },
  ])('starts the advanced dialog choice: $submit with its option onto the selected target', async ({ strategy, option, submit, sent }) => {
    const { fetch } = setup();
    fireEvent.click(screen.getByRole('button', { name: 'Rebase…' }));
    const advanced = await screen.findByRole('button', { name: 'Advanced…' }) as HTMLButtonElement;
    await waitFor(() => expect(advanced.disabled).toBe(false));
    fireEvent.click(advanced);
    const dialog = await screen.findByRole('dialog', { name: 'Advanced update options' });
    expect((within(dialog).getByRole('combobox', { name: 'Target' }) as HTMLInputElement).value).toBe('origin/main');
    fireEvent.click(within(dialog).getByRole('radio', { name: strategy }));
    fireEvent.click(within(dialog).getByRole('checkbox', { name: option }));
    fireEvent.click(within(dialog).getByRole('button', { name: submit }));
    await waitFor(() => expect(fetch.mock.calls.some(([, init]) => init?.method === 'POST')).toBe(true));
    expect(postedBody(fetch)).toEqual({ worktree: WORKTREE, branch: 'topic', target: 'refs/remotes/origin/main', expectedHead: 'before', ...sent });
  });

  it('requires an explicit click before handing a failure to the new rebase prompt', async () => {
    setup({ ...context, branch: '', operation });
    const send = await screen.findByRole('button', { name: 'Resolve with AI' });
    expect(prompt.start).not.toHaveBeenCalled();
    fireEvent.click(send);
    const dialog = await screen.findByRole('dialog', { name: 'Resolve with AI' });
    expect(dialog.textContent).toContain('edit files, stage resolutions and continue the rebase');
    expect(prompt.start).not.toHaveBeenCalled();
    expect((await within(dialog).findByRole('button', { name: 'Rebase prompt runtime' })).textContent).toBe('agent project-model');
    fireEvent.click(within(dialog).getByRole('button', { name: 'Start agent' }));
    expect(prompt.start).toHaveBeenCalledWith(expect.objectContaining({ operation: operation.id, worktree: WORKTREE, targetSha: 'target', stashSha: 'saved' }), { spec: {} });
    expect(screen.getByText('shared file.txt')).toBeTruthy();
  });

  it('shows a failed rebase prompt as a copyable error that opens its session', async () => {
    const error = 'exit status 1: unknown command "worktree" for "gavel"';
    prompt.state = { status: 'failed', runId: 'run-1', sessionId: 'sess-1', error };
    setup({ ...context, branch: '', operation });
    const status = await screen.findByTestId('status');
    expect(within(status).getByText(error)).toBeTruthy();
    expect(within(status).getByRole('button', { name: /copy/i })).toBeTruthy();
    expect(within(status).getByRole('button', { name: 'View session' })).toBeTruthy();
  });

  it('sends the rebase prompt with the runtime chosen in the confirmation dialog', async () => {
    setup({ ...context, branch: '', operation });
    fireEvent.click(await screen.findByRole('button', { name: 'Resolve with AI' }));
    const dialog = await screen.findByRole('dialog', { name: 'Resolve with AI' });
    fireEvent.click(await within(dialog).findByRole('button', { name: 'Rebase prompt runtime' }));
    fireEvent.click(within(dialog).getByRole('button', { name: 'Start agent' }));
    expect(prompt.start).toHaveBeenCalledWith(expect.objectContaining({ operation: operation.id }), { spec: { model: MODEL } });
    await waitFor(() => expect(screen.queryByRole('dialog', { name: 'Resolve with AI' })).toBeNull());
  });

  it('says where the saved edits are when Abort retires a rebase that was no longer in progress', async () => {
    const SHA = '8e4b939e2b878f26221426a8d11df6720bdeddcc';
    const stale: RebaseOperation = { ...operation, stashSha: SHA, error: '', conflicts: [] };
    const { fetch, setContext } = setup({ ...context, branch: 'main', operation: stale });
    const live = fetch.getMockImplementation()!;
    fetch.mockImplementation(async (url: string, init?: RequestInit) =>
      init?.method === 'POST' ? json({ ...stale, phase: 'aborted', aborted: true, stashKept: true }) : live(url, init));
    setContext({ ...context, branch: 'main', operation: null });

    fireEvent.click(await screen.findByRole('button', { name: 'Abort rebase…' }));
    const dialog = await screen.findByRole('dialog', { name: 'Abort rebase?' });
    expect(dialog.textContent).toContain(`stash ${SHA.slice(0, 8)}`);
    expect(fetch.mock.calls.some(([, init]) => init?.method === 'POST')).toBe(false);
    fireEvent.click(within(dialog).getByRole('button', { name: 'Abort rebase' }));

    await waitFor(() => expect(screen.getByRole('status').textContent).toBe(`Rebase of topic retired: it was no longer in progress. Saved edits are kept in stash ${SHA.slice(0, 8)} (gavel-rebase:${stale.id}).`));
    expect(fetch).toHaveBeenCalledWith(`/api/projects/acme/branch/rebase/abort`, expect.objectContaining({ method: 'POST' }));
  });

  it('clears the failed request after successful AI recovery instead of keeping a stale operation', async () => {
    const { client, setContext } = setup(context, true);
    await waitFor(() => expect(client.getQueryData(['projects', 'acme', 'rebase', WORKTREE, undefined])).toBeTruthy());
    fireEvent.click(screen.getByRole('button', { name: 'Rebase…' }));
    fireEvent.click(await screen.findByRole('button', { name: 'Rebase' }));
    await screen.findByRole('button', { name: 'Resolve with AI' });
    setContext(context);
    prompt.success?.();
    await client.invalidateQueries();
    await waitFor(() => expect(screen.queryByRole('button', { name: 'Resolve with AI' })).toBeNull());
    expect((await screen.findByRole('status')).textContent).toBe('Recovery complete.');
  });

  describe('restore conflict', () => {
    const SHA = 'f7c4705b33f8be099dd1941750b5dc9c37311987';
    const lines = [
      `restore saved edits (stash ${SHA} retained): git stash apply --index ${SHA} in /repo: exit status 1`,
      'Auto-merging cmd/query/go.mod',
      'CONFLICT (content): Merge conflict in cmd/query/go.mod',
      'Auto-merging go.mod',
      'Index was not unstashed.',
      'internal/x/ddl_test.go already exists, no checkout',
      'error: could not restore untracked files from stash',
      'On branch feat/x',
    ];
    const stderr = lines.join('\n');
    const conflicted: RebaseOperation = { ...operation, phase: 'restore-conflict', stashSha: SHA, error: stderr, conflicts: ['cmd/query/go.mod', 'go.mod'] };

    it('shows a one-line summary, a plain-language explanation and the conflicted paths instead of the raw git output', async () => {
      setup({ ...context, operation: conflicted });
      const status = await screen.findByTestId('status');
      await within(status).findByRole('button', { name: 'Resolve with AI' });

      const summary = within(status).getByTestId('rebase-error-summary');
      expect(summary.textContent).toBe(lines[0]);
      expect(summary.getAttribute('title')).toBe(lines[0]);
      expect(within(status).getByText(`Your saved edits conflict with the rebased branch; stash ${SHA.slice(0, 8)} is kept`)).toBeTruthy();
      expect(within(status).getAllByRole('listitem').map(item => item.textContent)).toEqual(['cmd/query/go.mod', 'go.mod']);
      expect(within(status).queryByText(/could not restore untracked files/)).toBeNull();
      expect(within(status).queryByRole('button', { name: 'Abort rebase…' })).toBeNull();
    });

    it('floats the failure and recovery actions over the pane instead of taking layout space', async () => {
      setup({ ...context, operation: conflicted });
      const panel = await screen.findByRole('region', { name: 'Rebase status' });
      await within(panel).findByRole('button', { name: 'Resolve with AI' });

      expect(panel.className.split(' ')).toEqual(expect.arrayContaining(['absolute', 'z-30', 'overflow-auto', 'max-h-[60%]']));
    });

    it('reveals the raw output in a bounded scrollable terminal panel behind a Details toggle', async () => {
      setup({ ...context, operation: conflicted });
      const status = await screen.findByTestId('status');
      const toggle = await within(status).findByRole('button', { name: 'Details' });
      expect(toggle.getAttribute('aria-expanded')).toBe('false');

      fireEvent.click(toggle);

      expect(toggle.getAttribute('aria-expanded')).toBe('true');
      const panel = within(status).getByTestId('rebase-error-details');
      expect(panel.textContent).toBe(stderr);
      expect(panel.className).toContain('max-h-48');
      expect(panel.className).toContain('overflow-auto');
      expect(panel.className).toContain('bg-black');
    });

    it('keeps the status block out of the trigger bar', async () => {
      setup({ ...context, operation: conflicted });
      const status = await screen.findByTestId('status');
      await within(status).findByRole('button', { name: 'Resolve with AI' });
      expect(within(screen.getByTestId('bar')).queryByRole('alert')).toBeNull();
      expect(within(status).getByRole('alert')).toBeTruthy();
    });
  });

  it('disables the Rebase… action, saying why, for a detached worktree', async () => {
    const { fetch } = setup({ ...context, branch: '' });
    await waitFor(() => expect(fetch).toHaveBeenCalled());
    const action = within(screen.getByTestId('bar')).getByRole('button', { name: 'Rebase…' }) as HTMLButtonElement;
    expect(action.disabled).toBe(true);
  });
});
