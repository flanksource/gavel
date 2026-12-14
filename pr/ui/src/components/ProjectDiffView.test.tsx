import type { ReactNode } from 'react';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { Button } from '@flanksource/clicky-ui/components';
import { cleanup, fireEvent, render, screen, waitFor } from '@testing-library/react';
import { afterEach, describe, expect, it, vi } from 'vitest';
import type { LocalSelection } from './useProjectStage';
import { ProjectDiffView } from './ProjectDiffView';

interface Selection {
  isSelected: (target: { side: 'old' | 'new'; line: number }) => boolean;
  onChange: (targets: { side: 'old' | 'new'; line: number }[], selected: boolean) => void;
  disabled?: boolean;
  label?: (target: { side: 'old' | 'new'; line: number }, selected: boolean) => string;
  hunkLabel?: (hunk: number, selected: boolean) => string;
}

// A stand-in for clicky-ui's GitDiffPanel that exposes the diff text and drives
// its lineSelection the way a gutter click does.
vi.mock('@flanksource/clicky-ui/data', async importOriginal => ({
  ...await importOriginal<typeof import('@flanksource/clicky-ui/data')>(),
  GitDiffPanel: ({ loading, payload, error, lineSelection }: { loading: boolean; payload: { diff?: string } | null; error: string; lineSelection?: Selection }) => (
    <div data-testid={lineSelection ? 'gutter-panel' : 'plain-panel'}>
      <span>{loading ? 'loading' : error || payload?.diff || 'empty'}</span>
      {lineSelection && (
        <>
          <input
            type="checkbox"
            aria-label={lineSelection.label?.({ side: 'new', line: 3 }, lineSelection.isSelected({ side: 'new', line: 3 }))}
            checked={lineSelection.isSelected({ side: 'new', line: 3 })}
            onChange={event => lineSelection.onChange([{ side: 'new', line: 3 }, { side: 'old', line: 2 }], event.target.checked)}
          />
          <input
            type="checkbox"
            aria-label={lineSelection.label?.({ side: 'old', line: 2 }, lineSelection.isSelected({ side: 'old', line: 2 }))}
            checked={lineSelection.isSelected({ side: 'old', line: 2 })}
            onChange={event => lineSelection.onChange([{ side: 'old', line: 2 }], event.target.checked)}
          />
          <input
            type="checkbox"
            aria-label={lineSelection.hunkLabel?.(1, lineSelection.isSelected({ side: 'new', line: 3 }))}
            checked={lineSelection.isSelected({ side: 'new', line: 3 })}
            onChange={event => lineSelection.onChange([{ side: 'new', line: 3 }], event.target.checked)}
          />
        </>
      )}
    </div>
  ),
}));

vi.mock('@flanksource/clicky-ui/icons', () => ({ UiDiff: () => <span />, UiEdit: () => <span /> }));

vi.mock('./ProjectFileEditor', () => ({
  ProjectFileEditor: ({ value, onChange }: { value: string; onChange: (value: string) => void }) => (
    <textarea aria-label="File contents" value={value} onChange={event => onChange(event.target.value)} />
  ),
}));

afterEach(() => {
  cleanup();
  vi.unstubAllGlobals();
  vi.restoreAllMocks();
});

function createClient() {
  return new QueryClient({ defaultOptions: { queries: { retry: false, gcTime: Infinity }, mutations: { retry: false } } });
}

function Provider({ client, children }: { client: QueryClient; children: ReactNode }) {
  return <QueryClientProvider client={client}>{children}</QueryClientProvider>;
}

const json = (value: unknown, status = 200) => new Response(JSON.stringify(value), { status, headers: { 'Content-Type': 'application/json' } });
const payload = (extra: Record<string, unknown> = {}) => ({ path: 'one.go', diff: 'combined diff', staged: '', unstaged: '', ...extra });

describe('ProjectDiffView editing', () => {
  const original = 'name: original\n';
  const draft = 'name: edited\n';
  const revision = 'original-revision';
  const path = 'deploy/values.yaml';
  const worktree = '/work/gavel-wt';
  const fileURL = '/api/projects/gavel/file?path=deploy%2Fvalues.yaml&worktree=%2Fwork%2Fgavel-wt';

  function setup({ editable = true, stale = false } = {}) {
    let source = original;
    const fetchMock = vi.fn(async (input: RequestInfo | URL, init?: RequestInit) => {
      if (input !== fileURL) return json(payload({ path, diff: source === original ? 'Original diff' : 'Saved diff', editable }));
      if (init?.method !== 'PUT') return json({ source, revision });
      if (stale) return json({ error: 'File changed on disk' }, 409);
      source = JSON.parse(String(init.body)).source;
      return json({ ok: true });
    });
    vi.stubGlobal('fetch', fetchMock);
    render(<Provider client={createClient()}>
      <ProjectDiffView projectName="gavel" path={path} worktree={worktree} actions={<Button type="button">Run prompt</Button>} />
    </Provider>);
    return () => fetchMock.mock.calls.filter(([, init]) => init?.method === 'PUT');
  }

  async function edit() {
    fireEvent.click(await screen.findByRole('button', { name: 'Edit file' }));
    const editor = await screen.findByRole<HTMLTextAreaElement>('textbox', { name: 'File contents' });
    expect(editor.value).toBe(original);
    fireEvent.change(editor, { target: { value: draft } });
    return editor;
  }

  it('saves the working copy and refreshes the diff', async () => {
    const writes = setup();
    await edit();
    expect(screen.queryByRole('button', { name: 'Edit file' })).toBeNull();
    fireEvent.click(screen.getByRole('button', { name: 'Save' }));
    expect(await screen.findByText('Saved diff')).toBeTruthy();
    expect(screen.queryByRole('textbox', { name: 'File contents' })).toBeNull();
    expect(writes().map(([url, init]) => [url, JSON.parse(String(init?.body))])).toEqual([
      [fileURL, { source: draft, revision }],
    ]);
  });

  it('discards the draft without writing and loads the original when reopened', async () => {
    const writes = setup();
    await edit();
    fireEvent.click(screen.getByRole('button', { name: 'Discard' }));
    expect(await screen.findByText('Original diff')).toBeTruthy();
    await edit();
    expect(writes()).toEqual([]);
  });

  it('keeps the draft on a stale save', async () => {
    setup({ stale: true });
    const editor = await edit();
    fireEvent.click(screen.getByRole('button', { name: 'Save' }));
    expect((await screen.findByRole('alert')).textContent).toContain('File changed on disk');
    expect(editor.value).toBe(draft);
  });

  it('leaves editing unavailable for unsupported diff targets', async () => {
    setup({ editable: false });
    expect(await screen.findByText('Original diff')).toBeTruthy();
    expect(screen.queryByRole('button', { name: 'Edit file' })).toBeNull();
  });
});

describe('ProjectDiffView queries', () => {
  it('deduplicates concurrent consumers and reuses the cached diff after remount', async () => {
    const fetchMock = vi.fn(async () => json(payload({ diff: 'diff:one.go' })));
    vi.stubGlobal('fetch', fetchMock);
    const client = createClient();

    const first = render(
      <Provider client={client}>
        <ProjectDiffView projectName="gavel" path="one.go" />
        <ProjectDiffView projectName="gavel" path="one.go" />
      </Provider>,
    );

    expect(await screen.findAllByText('diff:one.go')).toHaveLength(2);
    expect(fetchMock).toHaveBeenCalledTimes(1);
    first.unmount();

    render(
      <Provider client={client}>
        <ProjectDiffView projectName="gavel" path="one.go" />
      </Provider>,
    );

    expect(await screen.findByText('diff:one.go')).toBeTruthy();
    expect(fetchMock).toHaveBeenCalledTimes(1);
  });

  it('cancels the prior request when the diff identity changes', async () => {
    const signals: AbortSignal[] = [];
    vi.stubGlobal('fetch', vi.fn((_input: RequestInfo | URL, init?: RequestInit) => {
      signals.push(init?.signal as AbortSignal);
      return new Promise<Response>(() => undefined);
    }));
    const client = createClient();

    const view = render(
      <Provider client={client}>
        <ProjectDiffView projectName="gavel" path="one.go" />
      </Provider>,
    );
    await waitFor(() => expect(signals).toHaveLength(1));

    view.rerender(
      <Provider client={client}>
        <ProjectDiffView projectName="gavel" path="two.go" />
      </Provider>,
    );

    await waitFor(() => expect(signals).toHaveLength(2));
    expect(signals[0].aborted).toBe(true);
  });
});

describe('ProjectDiffView gutter staging', () => {
  const diff = '@@ -1,2 +1,3 @@\n a\n-b\n+B\n+c\n';
  function setup(selection?: LocalSelection, extra: Record<string, unknown> = {}) {
    const fetchMock = vi.fn(async () => json(payload({ revision: 'version', diff, unstaged: diff, ...extra })));
    vi.stubGlobal('fetch', fetchMock);
    const onSelect = vi.fn();
    render(<Provider client={createClient()}>
      <ProjectDiffView projectName="gavel" path="one.go" selection={selection} onSelect={onSelect} />
    </Provider>);
    return { onSelect, fetchMock };
  }

  it('selects changes against the combined diff without writing to Git', async () => {
    const { onSelect, fetchMock } = setup(undefined, { staged: 'index patch' });
    fireEvent.click(await screen.findByRole('checkbox', { name: 'Stage added line 3' }));
    expect(onSelect).toHaveBeenCalledWith({ revision: 'version', lines: [{ side: 'new', line: 3 }, { side: 'old', line: 2 }] });
    expect(fetchMock).toHaveBeenCalledTimes(1);
  });

  it('can uncheck one line of a fully selected file', async () => {
    const { onSelect } = setup(true);
    fireEvent.click(await screen.findByRole('checkbox', { name: 'Unstage removed line 2' }));
    expect(onSelect).toHaveBeenCalledWith({ revision: 'version', lines: [{ side: 'new', line: 2 }, { side: 'new', line: 3 }] });
  });

  it('clears the last selected hunk', async () => {
    const { onSelect } = setup({ revision: 'version', lines: [{ side: 'new', line: 3 }] });
    fireEvent.click(await screen.findByRole('checkbox', { name: 'Unstage hunk 1' }));
    expect(onSelect).toHaveBeenCalledWith(undefined);
  });

  it('warns about stale selections and starts fresh on the next click', async () => {
    const { onSelect } = setup({ revision: 'other', lines: [{ side: 'new', line: 3 }] });
    expect((await screen.findByRole('alert')).textContent).toContain('changed');
    fireEvent.click(screen.getByRole('checkbox', { name: 'Stage removed line 2' }));
    expect(onSelect).toHaveBeenCalledWith({ revision: 'version', lines: [{ side: 'old', line: 2 }] });
  });

  it.each([{ revision: undefined, unstaged: '' }, { truncated: true }])('keeps folder and truncated diffs read-only', async extra => {
    setup(undefined, extra);
    expect(await screen.findByTestId('plain-panel')).toBeTruthy();
    expect(screen.queryByTestId('gutter-panel')).toBeNull();
  });
});
