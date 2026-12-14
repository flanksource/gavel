import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { cleanup, fireEvent, render, screen, waitFor } from '@testing-library/react';
import { afterEach, describe, expect, it, vi } from 'vitest';
import { ProjectPromptRunDialog } from './ProjectPromptRunDialog';

vi.mock('../../eventHub', () => ({ openEventStream: () => ({
  addEventListener: vi.fn(), removeEventListener: vi.fn(), close: vi.fn(),
}) }));

const launch = { project: 'acme', workDir: '/work/acme', path: '' };
const catalogURL = `/api/settings/prompts/catalog?project=${launch.project}`;
const lookupURL = '/api/lookups/git/branches';

const shipSchema = {
  type: 'object',
  required: ['worktree', 'branch'],
  'x-order': ['worktree', 'branch', 'land', 'mergeMethod'],
  properties: {
    worktree: {
      type: 'string',
      description: 'Checkout the branch lives in',
      'x-clicky-lookup': { url: '/api/lookups/git/worktrees', filter: 'path', scope: { param: 'repo', from: 'repo' } },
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
    if (url === '/api/chat/models') return Response.json([{ id: 'inherited-model', provider: 'example', label: 'Project model', configured: true }]);
    if (url === '/api/chat/runtimes') return Response.json([{ family: 'example', provider: 'example', catalogPrefix: 'example', modes: [{ mode: 'api', schema: { type: 'object', properties: { model: { type: 'string' } } } }] }]);
    if (url.startsWith('/api/lookups/git/')) {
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

afterEach(() => { cleanup(); vi.unstubAllGlobals(); });

describe('ProjectPromptRunDialog with a declared input schema', () => {
  const ship = () => selectPrompt('ship', catalogEntry('ship', { variables: ['worktree', 'branch', 'land', 'mergeMethod'], inputSchema: shipSchema }));

  it('renders only the schema fields, with the launch checkout and enum defaults filled in', async () => {
    await ship();
    expect(await screen.findByDisplayValue(launch.workDir)).toBeTruthy();
    expect(screen.getByText('Checkout the branch lives in')).toBeTruthy();
    expect(screen.getByDisplayValue('auto')).toBeTruthy();
    expect(screen.getByDisplayValue('rebase')).toBeTruthy();
    expect(screen.queryByLabelText('equal')).toBeNull();
    expect(screen.queryByLabelText('shq')).toBeNull();
    expect(screen.queryByLabelText('gavelExecutable')).toBeNull();
  });

  it('keeps Run prompt disabled until every required field has a value', async () => {
    await ship();
    await screen.findByDisplayValue(launch.workDir);
    expect((screen.getByRole('button', { name: 'Run prompt' }) as HTMLButtonElement).disabled).toBe(true);
  });

  it.each([
    { field: 'worktree', url: '/api/lookups/git/worktrees', filter: 'path' },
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

  it('runs with the checkout, the picked branch and the enum defaults as strings', async () => {
    const fetchMock = await ship();
    const branch = (await screen.findAllByRole('combobox')).find(input => input.getAttribute('id')?.endsWith('branch'));
    fireEvent.focus(branch!);
    fireEvent.change(branch!, { target: { value: 'feat' } });
    fireEvent.mouseDown(await screen.findByRole('option', { name: 'feat/login' }));
    fireEvent.click(screen.getByRole('button', { name: 'Run prompt' }));
    await waitFor(() => {
      const request = fetchMock.mock.calls.find(([url]) => url === '/api/v1/prompt/run?args=ship')?.[1];
      expect(JSON.parse(String(request?.body)).variables).toEqual({
        worktree: launch.workDir, branch: 'feat/login', land: 'auto', mergeMethod: 'rebase',
      });
    });
  });
});

describe('ProjectPromptRunDialog without an input schema', () => {
  it('shows the runtime bar alongside the lint fix variables and preserves inherited runtime on run', async () => {
    const fetchMock = await selectPrompt('lint-ai-fix', catalogEntry('lint-ai-fix', { variables: ['violations'] }));
    expect(await screen.findByRole('group', { name: 'Prompt runtime' })).toBeTruthy();
    fireEvent.change(screen.getByLabelText('violations'), { target: { value: 'unused import' } });
    fireEvent.click(screen.getByRole('button', { name: 'Run prompt' }));
    await waitFor(() => {
      const request = fetchMock.mock.calls.find(([url]) => url === '/api/v1/prompt/run?args=lint-ai-fix')?.[1];
      expect(JSON.parse(String(request?.body))).toMatchObject({ variables: { violations: 'unused import' } });
      expect(JSON.parse(String(request?.body)).spec).toEqual({ setup: { cwd: launch.workDir } });
    });
  });

  it('falls back to one text input per declared variable', async () => {
    await selectPrompt('review-file', catalogEntry('review-file', { variables: ['worktree', 'question'] }));
    expect(await screen.findByLabelText('worktree')).toHaveProperty('value', launch.workDir);
    expect(screen.getByLabelText('question')).toHaveProperty('value', '');
  });
});
