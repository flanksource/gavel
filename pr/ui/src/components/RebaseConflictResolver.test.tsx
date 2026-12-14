import type { ReactNode } from 'react';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { cleanup, fireEvent, render, screen, waitFor, within } from '@testing-library/react';
import { afterEach, describe, expect, it, vi } from 'vitest';
import type { ConflictFile, RebaseContext, RebaseOperation } from '../types/branchRebase';
import { ProjectRebase } from './ProjectRebase';
import { RebaseConflictResolver, shortSideLabel } from './RebaseConflictResolver';

const viewport = vi.hoisted(() => ({ mobile: false }));
vi.mock('../useIsMobile', () => ({ useIsMobile: () => viewport.mobile }));

vi.mock('./promptRun', () => ({ usePromptRun: () => ({ state: { status: 'idle' }, active: false, start: vi.fn(), stop: vi.fn() }) }));
vi.mock('@flanksource/clicky-ui/ai', async (importOriginal) => ({ ...await importOriginal<typeof import('@flanksource/clicky-ui/ai')>(), SessionTail: () => null }));
// The real SplitButton mounts floating-ui, which crashes under vitest.
vi.mock('@flanksource/clicky-ui/components', async (importOriginal) => {
  const actual = await importOriginal<typeof import('@flanksource/clicky-ui/components')>();
  return { ...actual, SplitButton: ({ label, onClick, disabled }: { label: ReactNode; onClick: () => void; disabled?: boolean }) => <actual.Button disabled={disabled} onClick={onClick}>{label}</actual.Button> };
});

// Monaco does not run under jsdom; a textarea plays the editor so edits can be typed.
vi.mock('@flanksource/clicky-ui/monaco', () => ({
  MonacoProvider: ({ children }: { children: ReactNode }) => <>{children}</>,
  MonacoEditor: ({ value, onChange, readOnly, path }: { value: string; onChange?: (value: string) => void; readOnly?: boolean; path: string }) => (
    <textarea aria-label={path} value={value} readOnly={readOnly} onChange={event => onChange?.(event.currentTarget.value)} />
  ),
}));

const WORKTREE ='/src/acme.wt-topic';
const PATH = 'git/merge.go';
const OURS = 'func Merge() error {\n';
const THEIRS = 'func Merge(opts Options) error {\n';
const conflicted = `package git\n<<<<<<< HEAD\n${OURS}=======\n${THEIRS}>>>>>>> caed350e (feat: options)\n`;
const operation: RebaseOperation = { id: 'op-1', worktree: WORKTREE, branch: 'topic', strategy: 'rebase', target: 'refs/remotes/origin/main', targetSha: 'target', originalHead: 'before', stashSha: '', phase: 'rebase', error: 'could not apply caed350e', conflicts: [PATH], aborted: false };
const file: ConflictFile = {
  path: PATH, content: conflicted, exists: true,
  base: { label: 'common ancestor', content: '', present: false },
  ours: { label: 'origin/main', content: `package git\n${OURS}`, present: true },
  theirs: { label: 'caed350e feat: options', content: `package git\n${THEIRS}`, present: true },
};
const json = (value: unknown, status = 200) => new Response(JSON.stringify(value), { status, headers: { 'Content-Type': 'application/json' } });

function setup() {
  let live: RebaseOperation = operation;
  const fetch = vi.fn(async (url: string, init?: RequestInit) => {
    if (url.startsWith('/api/projects/acme/branch/rebase/conflict?')) return json(file);
    if (url === '/api/projects/acme/branch/rebase/resolve') { live = { ...live, conflicts: [] }; return json(live); }
    if (url === '/api/projects/acme/branch/rebase/continue') { live = { ...live, phase: 'done', conflicts: [] }; return json(live); }
    if (init?.method === 'POST') throw new Error(`unexpected POST ${url}`);
    const context: RebaseContext = { executable: 'gavel', branch: '', head: 'mid', dirtyCount: 0, targets: [], operation: live.phase === 'done' ? null : live };
    return json(context);
  });
  vi.stubGlobal('fetch', fetch);
  const client = new QueryClient({ defaultOptions: { queries: { retry: false }, mutations: { retry: false } } });
  render(<QueryClientProvider client={client}><ProjectRebase projectName="acme" worktree={WORKTREE} branch="">
    {({ status }) => <div data-testid="status">{status}</div>}
  </ProjectRebase></QueryClientProvider>);
  const posted = (suffix: string) => fetch.mock.calls.filter(([url, init]) => init?.method === 'POST' && url.endsWith(suffix)).map(([, init]) => JSON.parse(String(init?.body)));
  return { fetch, posted };
}

afterEach(() => { viewport.mobile = false; cleanup(); vi.unstubAllGlobals(); vi.clearAllMocks(); });

describe('shortSideLabel', () => {
  it.each([
    ['main', 'main'],
    ['1845a775e feat(ui): add OtelTraceBrowser, open-trace span filtering', '1845a775e feat(ui): add OtelTra…'],
  ])('shortens %j to %j', (label, short) => {
    expect(shortSideLabel(label)).toBe(short);
  });
});

describe('Rebase conflict resolver', () => {
  it('shows the selected mobile path even when it is last in a long list', async () => {
    viewport.mobile = true;
    const paths = Array.from({ length: 35 }, (_, index) => `modules/${index}/package.json`);
    const selected = paths[34]!;
    vi.stubGlobal('fetch', vi.fn(async () => json({ ...file, path: selected })));
    render(<QueryClientProvider client={new QueryClient()}>
      <RebaseConflictResolver projectName="acme" initialPath={selected} operation={{ ...operation, conflicts: paths }}
        busy={false} onClose={vi.fn()} onContinue={vi.fn()} onResolved={vi.fn()} continueError={null} />
    </QueryClientProvider>);
    expect(await screen.findByRole('textbox', { name: `conflict://op-1/result/${selected}` })).toBeTruthy();
    const picker = screen.getByRole('button', { name: `Change file, ${selected}` });
    expect(picker.getAttribute('aria-expanded')).toBe('false');
    fireEvent.click(picker);
    fireEvent.click(within(screen.getByRole('list', { name: 'Conflicted paths' })).getAllByRole('button')[0]!);
    expect(await screen.findByRole('textbox', { name: `conflict://op-1/result/${paths[0]}` })).toBeTruthy();
    expect(picker.getAttribute('aria-expanded')).toBe('false');
  });

  it('resolves a conflict block from the replayed commit, stages it and continues the rebase', async () => {
    const { fetch, posted } = setup();
    fireEvent.click(await screen.findByRole('button', { name: 'Resolve conflicts…' }));
    const dialog = await screen.findByRole('dialog', { name: 'Resolve rebase conflicts' });
    await within(dialog).findByRole('list', { name: 'Conflict blocks' });
    expect(fetch.mock.calls.map(([url]) => url)).toContain(`/api/projects/acme/branch/rebase/conflict?${new URLSearchParams({ worktree: WORKTREE, operation: 'op-1', path: PATH })}`);

    const save = within(dialog).getByRole('button', { name: 'Save and stage' }) as HTMLButtonElement;
    expect(save.disabled).toBe(true);
    expect(save.title).toBe('Conflict markers remain at line 2');
    expect((within(dialog).getByRole('button', { name: 'Continue rebase' }) as HTMLButtonElement).disabled).toBe(true);

    fireEvent.click(within(dialog).getByRole('button', { name: 'Use caed350e feat: options for lines 2–6' }));
    expect(save.disabled).toBe(false);
    fireEvent.click(save);
    await waitFor(() => expect(posted('/resolve')).toEqual([{ worktree: WORKTREE, operation: 'op-1', path: PATH, content: `package git\n${THEIRS}` }]));

    await within(dialog).findByText('All conflicts staged; continue to finish the rebase.');
    const resume = within(screen.getByRole('dialog', { name: 'Resolve rebase conflicts' })).getByRole('button', { name: 'Continue rebase' }) as HTMLButtonElement;
    expect(resume.disabled).toBe(false);
    fireEvent.click(resume);
    await waitFor(() => expect(posted('/continue')).toEqual([{ worktree: WORKTREE, branch: '', expectedHead: 'mid', operation: 'op-1' }]));
    await waitFor(() => expect(screen.queryByRole('dialog', { name: 'Resolve rebase conflicts' })).toBeNull());
    expect(within(screen.getByTestId('status')).getByRole('status').textContent).toBe('Rebase complete.');
  });

  it('saves a hand-edited result and shows each side read-only', async () => {
    const { posted } = setup();
    const edited = 'package git\nfunc Merge(ctx context.Context, opts Options) error {\n';
    fireEvent.click(await screen.findByRole('button', { name: 'Resolve conflicts…' }));
    const dialog = await screen.findByRole('dialog', { name: 'Resolve rebase conflicts' });
    const result = await within(dialog).findByRole('textbox', { name: `conflict://op-1/result/${PATH}` }) as HTMLTextAreaElement;
    expect(result.value).toBe(conflicted);

    fireEvent.click(within(dialog).getByRole('radio', { name: 'Ours · origin/main' }));
    const ours = within(dialog).getByRole('textbox', { name: `conflict://op-1/ours/${PATH}` }) as HTMLTextAreaElement;
    expect([ours.value, ours.readOnly]).toEqual([file.ours.content, true]);
    fireEvent.click(within(dialog).getByRole('radio', { name: 'Result (editable)' }));

    fireEvent.change(within(dialog).getByRole('textbox', { name: `conflict://op-1/result/${PATH}` }), { target: { value: edited } });
    fireEvent.click(within(dialog).getByRole('button', { name: 'Save and stage' }));
    await waitFor(() => expect(posted('/resolve')).toEqual([{ worktree: WORKTREE, operation: 'op-1', path: PATH, content: edited }]));
  });
});
