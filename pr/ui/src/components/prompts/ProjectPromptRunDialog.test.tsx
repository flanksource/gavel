import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { cleanup, fireEvent, render, screen, waitFor } from '@testing-library/react';
import { afterEach, describe, expect, it, vi } from 'vitest';
import { ProjectPromptRunDialog } from './ProjectPromptRunDialog';

vi.mock('../../eventHub', () => ({ openEventStream: () => ({
  addEventListener: vi.fn(), removeEventListener: vi.fn(), close: vi.fn(),
}) }));

const launch = { project: 'acme', workDir: '/work/acme', path: '' };
const catalogURL = `/api/settings/prompts/catalog?project=${launch.project}`;
const lookupURL = '/api/v1/git/branch';

const shipSchema = {
  type: 'object',
  required: ['worktree', 'branch'],
  'x-order': ['worktree', 'branch', 'land', 'mergeMethod'],
  properties: {
    worktree: {
      type: 'string',
      description: 'Checkout the branch lives in',
      'x-clicky-lookup': { url: '/api/v1/git/worktree', filter: 'path', scope: { param: 'repo', from: 'repo' } },
    },
    branch: {
      type: 'string',
      'x-clicky-lookup': { url: lookupURL, filter: 'name', scope: { param: 'repo', from: 'repo' } },
    },
    land: { type: 'string', enum: ['auto', 'none', 'rebase', 'squash', 'merge'], default: 'auto' },
    mergeMethod: { type: 'string', enum: ['rebase', 'squash', 'merge'], default: 'rebase' },
  },
};

function catalogEntry(name: string, extra: Record<string, unknown>) {
  return { id: `library.${name}`, title: name, effective: { mode: 'api', model: 'inherited-model' }, ...extra };
}

async function selectPrompt(name: string, entry: Record<string, unknown>) {
  const fetchMock = vi.fn(async (url: string, _init?: RequestInit) => {
    if (url === catalogURL) return Response.json([entry]);
    if (url === '/api/chat/models' || url === '/api/chat/runtimes') return Response.json([]);
    if (url.startsWith('/api/v1/git/worktree?') || url.startsWith('/api/v1/git/branch?')) {
      const filter = new URL(url, 'http://localhost').searchParams.get('__lookup_filter') ?? '';
      return Response.json({ filters: { [filter]: { options: { 'feat/login': { text: 'feat/login' }, main: { text: 'main' } } } } });
    }
    if (url === `/api/v1/prompt/run?args=${name}`) return Response.json({ runId: 'run-1' });
    throw new Error(`Unexpected request: ${url}`);
  });
  vi.stubGlobal('fetch', fetchMock);
  const client = new QueryClient({ defaultOptions: { queries: { retry: false } } });
  render(<QueryClientProvider client={client}><ProjectPromptRunDialog {...launch} onClose={vi.fn()} /></QueryClientProvider>);
  fireEvent.click(await screen.findByRole('button', { name: 'Toggle options' }));
  fireEvent.mouseDown(await screen.findByRole('option', { name }));
  return fetchMock;
}

function runRequest(fetchMock: Awaited<ReturnType<typeof selectPrompt>>, name: string) {
  return fetchMock.mock.calls.find(([url]) => url === `/api/v1/prompt/run?args=${name}`)?.[1];
}

afterEach(() => { cleanup(); vi.unstubAllGlobals(); });

describe('ProjectPromptRunDialog with a declared input schema', () => {
  const ship = () => selectPrompt('ship', catalogEntry('ship', { variables: ['worktree', 'branch', 'land', 'mergeMethod'], inputSchema: shipSchema }));

  it('renders only the schema fields, with the enum defaults filled in and the worktree left empty', async () => {
    await ship();
    expect(await screen.findByDisplayValue('auto')).toBeTruthy();
    expect(screen.queryByDisplayValue(launch.workDir)).toBeNull();
    expect(screen.getByText('Checkout the branch lives in')).toBeTruthy();
    expect(screen.getByDisplayValue('rebase')).toBeTruthy();
    expect(screen.queryByLabelText('equal')).toBeNull();
    expect(screen.queryByLabelText('shq')).toBeNull();
    expect(screen.queryByLabelText('gavelExecutable')).toBeNull();
  });

  it('keeps Run prompt disabled until every required field has a value', async () => {
    await ship();
    await screen.findByDisplayValue('auto');
    expect((screen.getByRole('button', { name: 'Run prompt' }) as HTMLButtonElement).disabled).toBe(true);
  });

  it.each([
    { field: 'worktree', url: '/api/v1/git/worktree', filter: 'path' },
    { field: 'branch', url: lookupURL, filter: 'name' },
  ])('searches the $field lookup through its descriptor url, scoped to the checkout', async ({ field, url, filter }) => {
    const fetchMock = await ship();
    const input = (await screen.findAllByRole('combobox')).find(candidate => candidate.getAttribute('id')?.endsWith(field));
    expect(input).toBeDefined();
    fireEvent.focus(input!);
    fireEvent.change(input!, { target: { value: 'feat' } });
    await waitFor(() => {
      const searches = fetchMock.mock.calls
        .filter(([called]) => String(called).startsWith(url))
        .map(([called]) => new URL(String(called), 'http://localhost'));
      expect(searches.map(search => [search.pathname, search.searchParams.get('__lookup_filter'), search.searchParams.get('__lookup_q'), search.searchParams.get('repo')]))
        .toContainEqual([url, filter, 'feat', launch.workDir]);
    });
  });

  it('runs with the picked worktree, the picked branch and the enum defaults as strings', async () => {
    const fetchMock = await ship();
    for (const [field, option] of [['worktree', 'main'], ['branch', 'feat/login']]) {
      const input = (await screen.findAllByRole('combobox')).find(candidate => candidate.getAttribute('id')?.endsWith(field));
      fireEvent.focus(input!);
      fireEvent.change(input!, { target: { value: option.slice(0, 4) } });
      fireEvent.mouseDown(await screen.findByRole('option', { name: option }));
    }
    fireEvent.click(screen.getByRole('button', { name: 'Run prompt' }));
    await waitFor(() => {
      expect(JSON.parse(String(runRequest(fetchMock, 'ship')?.body)).variables).toEqual({
        worktree: 'main', branch: 'feat/login', land: 'auto', mergeMethod: 'rebase',
      });
    });
  });
});

describe('ProjectPromptRunDialog working directory', () => {
  const runBody = async (name: string, entry: Record<string, unknown>) => {
    const fetchMock = await selectPrompt(name, catalogEntry(name, entry));
    await screen.findByLabelText('question');
    fireEvent.click(screen.getByRole('button', { name: 'Run prompt' }));
    await waitFor(() => expect(runRequest(fetchMock, name)).toBeDefined());
    return JSON.parse(String(runRequest(fetchMock, name)?.body));
  };

  it('leaves setup.cwd to the prompt when its frontmatter declares one', async () => {
    const body = await runBody('declared-cwd', { variables: ['question'], spec: { setup: { cwd: '/prompt/declared/dir' } } });
    expect(body.spec?.setup?.cwd).toBeUndefined();
  });

  it('runs in the project checkout when the prompt declares no setup.cwd', async () => {
    const body = await runBody('plain', { variables: ['question'], spec: {} });
    expect(body.spec).toEqual({ setup: { cwd: launch.workDir } });
  });
});

describe('ProjectPromptRunDialog without an input schema', () => {
  it('falls back to one text input per declared variable', async () => {
    await selectPrompt('review-file', catalogEntry('review-file', { variables: ['repo', 'worktree', 'question'] }));
    expect(await screen.findByLabelText('repo')).toHaveProperty('value', launch.workDir);
    expect(screen.getByLabelText('worktree')).toHaveProperty('value', '');
    expect(screen.getByLabelText('question')).toHaveProperty('value', '');
  });
});
