import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { cleanup, fireEvent, render, screen, waitFor, within } from '@testing-library/react';
import { afterEach, describe, expect, it, vi } from 'vitest';
import commitSchema from '../../../../schemas/commit.schema.json';
import lintSchema from '../../../../schemas/lint.schema.json';
import openPRSchema from '../../../../schemas/open-pr.schema.json';
import testSchema from '../../../../schemas/test.schema.json';
import { isListingRequest, listingResponse } from '../testSupport/cacheResponse';
import { ProjectActionDialog, type ProjectAction } from './ProjectActionDialog';

const storageKey = 'gavel.project-action-options.v2';
const projectName = 'acme/widget';
const documents = { commit: commitSchema, 'open-pr': openPRSchema, lint: lintSchema, test: testSchema };
const repo = 'acme/widget';
const projectGit = {
  base: 'main', currentBranch: 'feat/current', baseCheckedOut: false, upstreamAhead: 0, upstreamBehind: 0, worktrees: [],
  branches: [{ name: 'spike', head: 'b2', ahead: 1, behind: 0, worktree: '', diff: { commits: 1, files: 1, adds: 1, dels: 0 }, lastCommitAt: '2026-11-26T10:00:00Z' }],
  computedAt: '2026-11-27T10:00:00Z', generation: 1,
};
const prSnapshot = {
  fetchedAt: '2026-11-27T10:00:00Z', config: { repos: [repo] },
  prs: [{ number: 42, title: 'Add retries', author: 'dev', repo, source: 'feat/retries', target: 'main', state: 'OPEN', isDraft: false, url: `https://github.com/${repo}/pull/42`, updatedAt: '2026-11-27T09:00:00Z' }],
};

afterEach(() => { cleanup(); vi.unstubAllGlobals(); });

function renderAction(action: ProjectAction, modelFailures = 0) {
  const fetchMock = vi.fn(async (url: string): Promise<Response | object> => {
    if (url === '/api/chat/models' && modelFailures-- > 0) {
      return { ok: false, status: 503, text: async () => 'model catalog unavailable' };
    }
    if (isListingRequest(url, 'prs')) return listingResponse(prSnapshot.prs);
    return {
      ok: true,
      json: async () => url === `/api/projects/${encodeURIComponent(projectName)}/git` ? projectGit : url === '/api/chat/models' ? [{
        id: 'example-api', provider: 'example', label: 'Example model', reasoning: true,
        capabilitiesKnown: true, supportedEfforts: ['low', 'high'], configured: true,
        runtime: { model: 'example-model', mode: 'api' },
      }] : url === '/api/chat/runtimes' ? [{
        family: 'example', provider: 'example', catalogPrefix: 'example',
        modes: ['api', 'agent'].map(mode => ({ mode, schema: { type: 'object', properties: { model: { type: 'string' }, effort: { type: 'string' } } } })),
      }] : { schemaVersion: 2, action, schema: documents[action], defaults: { 'ai-fix-max-iterations': 0, recursive: true } },
    };
  });
  vi.stubGlobal('fetch', fetchMock);
  const client = new QueryClient({ defaultOptions: { queries: { retry: false } } });
  const props = { projectName, repos: [repo], stagedFiles: ['one.go'], onClose: vi.fn(), onRun: vi.fn().mockResolvedValue(undefined) };
  const view = render(<QueryClientProvider client={client}><ProjectActionDialog {...props} action={action} /></QueryClientProvider>);
  return { ...props, fetchMock, refreshStaged: (stagedFiles: string[]) => {
    view.rerender(<QueryClientProvider client={client}><ProjectActionDialog {...props} stagedFiles={stagedFiles} action={action} /></QueryClientProvider>);
  }, reopen: () => {
    view.rerender(<QueryClientProvider client={client}><ProjectActionDialog {...props} action={null} /></QueryClientProvider>);
    view.rerender(<QueryClientProvider client={client}><ProjectActionDialog {...props} action={action} /></QueryClientProvider>);
  } };
}

describe('ProjectActionDialog sparse v2 options', () => {
  it('inherits precommit configuration after clearing an override', async () => {
    const view = renderAction('commit');
    const choices = within(await screen.findByRole('radiogroup', { name: 'Precommit checks' }));
    expect(choices.getByRole('radio', { name: 'Inherit' }).getAttribute('aria-checked')).toBe('true');
    fireEvent.click(choices.getByRole('radio', { name: 'Fail' }));
    fireEvent.click(choices.getByRole('radio', { name: 'Inherit' }));
    fireEvent.click(screen.getByRole('button', { name: 'Commit staged' }));
    await waitFor(() => expect(view.onRun).toHaveBeenCalledWith('commit', { files: ['one.go'] }));
  });

  it('remembers an explicitly selected prompt mode', async () => {
    const view = renderAction('commit');
    const choices = within(await screen.findByRole('radiogroup', { name: 'Precommit checks' }));
    fireEvent.click(choices.getByRole('radio', { name: 'Prompt' }));
    fireEvent.click(screen.getByRole('button', { name: 'Commit staged' }));
    await waitFor(() => expect(view.onRun).toHaveBeenCalledWith('commit', { files: ['one.go'], precommit: 'prompt' }));
    view.reopen();
    await waitFor(() => expect(within(screen.getByRole('radiogroup', { name: 'Precommit checks' })).getByRole('radio', { name: 'Prompt' }).getAttribute('aria-checked')).toBe('true'));
  });

  it.each([
    { action: 'commit' as const, button: 'Commit staged', field: 'Commit message', expected: { files: ['one.go'] } },
    { action: 'lint' as const, button: 'Run lint', field: 'Files and directories', expected: { files: ['one.go'] } },
    { action: 'test' as const, button: 'Run tests', field: 'Package paths', expected: {} },
  ])('submits no untouched defaults for $action', async ({ action, button, field, expected }) => {
    const view = renderAction(action);
    await screen.findByText(field, { exact: true });
    fireEvent.click(screen.getByRole('button', { name: button }));
    await waitFor(() => expect(view.onRun).toHaveBeenCalledWith(action, expected));
    expect(JSON.parse(localStorage.getItem(storageKey) ?? '{}')[projectName][action]).toEqual({ schemaVersion: 2, value: {} });
  });

  it('ignores v1 preferences and adds only the first edited field', async () => {
    localStorage.setItem('gavel.project-action-options.v1', JSON.stringify({
      [projectName]: { commit: { schemaVersion: 1, value: { 'ai-fix-max-iterations': 0, 'commit-all': true } } },
    }));
    const view = renderAction('commit');
    fireEvent.change(await screen.findByRole('textbox', { name: 'Commit message' }), { target: { value: 'fix: selected files' } });
    fireEvent.click(screen.getByRole('button', { name: 'Commit staged' }));
    await waitFor(() => expect(view.onRun).toHaveBeenCalledWith('commit', { files: ['one.go'], message: 'fix: selected files' }));
    expect(JSON.parse(localStorage.getItem(storageKey) ?? '{}')[projectName].commit.value).toEqual({ message: 'fix: selected files' });
  });

  it('retains authored options while project status refreshes the selected files', async () => {
    const view = renderAction('commit');
    fireEvent.change(await screen.findByRole('textbox', { name: 'Commit message' }), { target: { value: 'fix: selected files' } });
    view.refreshStaged(['two.go']);
    fireEvent.click(screen.getByRole('button', { name: 'Commit staged' }));
    await waitFor(() => expect(view.onRun).toHaveBeenCalledWith('commit', { files: ['two.go'], message: 'fix: selected files' }));
  });

  it('remembers explicit false and clears it when metadata inheritance is restored', async () => {
    const view = renderAction('commit');
    const metadata = async () => within(await screen.findByRole('radiogroup', { name: 'Commit metadata' }));
    expect((await metadata()).getByRole('radio', { name: 'Inherit', checked: true })).toBeDefined();
    fireEvent.click((await metadata()).getByRole('radio', { name: 'Disabled' }));
    fireEvent.click(screen.getByRole('button', { name: 'Commit staged' }));
    await waitFor(() => expect(view.onRun).toHaveBeenCalledWith('commit', { files: ['one.go'], 'add-metadata': false }));
    view.reopen();
    expect((await metadata()).getByRole('radio', { name: 'Disabled', checked: true })).toBeDefined();
    fireEvent.click((await metadata()).getByRole('radio', { name: 'Inherit' }));
    fireEvent.click(screen.getByRole('button', { name: 'Commit staged' }));
    await waitFor(() => expect(view.onRun).toHaveBeenLastCalledWith('commit', { files: ['one.go'] }));
    expect(view.fetchMock.mock.calls.filter(([url]) => url.includes('/actions/schema'))).toHaveLength(1);
    expect(view.fetchMock.mock.calls.filter(([url]) => url === '/api/chat/models')).toHaveLength(1);
    expect(view.fetchMock.mock.calls.filter(([url]) => url === '/api/chat/runtimes')).toHaveLength(1);
  });

  it('reveals grouping overrides and removes them when grouping is disabled', async () => {
    const view = renderAction('commit');
    fireEvent.change(await screen.findByRole('textbox', { name: 'Commit message' }), { target: { value: 'fix: selected files' } });
    expect(screen.queryByText('Maximum logical commits', { exact: true })).toBeNull();
    const grouping = screen.getByRole('switch', { name: 'Split into logical commits' });
    fireEvent.click(grouping);
    fireEvent.change(await screen.findByRole('spinbutton', { name: 'Maximum logical commits' }), { target: { value: '3' } });
    expect(screen.queryByRole('textbox', { name: 'Commit message' })).toBeNull();
    fireEvent.click(grouping);
    expect(screen.queryByText('Maximum logical commits', { exact: true })).toBeNull();
    fireEvent.click(screen.getByRole('button', { name: 'Commit staged' }));
    await waitFor(() => expect(view.onRun).toHaveBeenCalledWith('commit', { files: ['one.go'], 'commit-all': false }));
  });

  it('preserves explicitly authored automatic zero', async () => {
    const view = renderAction('test');
    fireEvent.change(await screen.findByRole('spinbutton', { name: 'Ginkgo parallel nodes' }), { target: { value: '0' } });
    fireEvent.click(screen.getByRole('button', { name: 'Run tests' }));
    await waitFor(() => expect(view.onRun).toHaveBeenCalledWith('test', { nodes: 0 }));
  });

  it('reveals an empty repair limit and removes an authored limit when repair is disabled', async () => {
    const view = renderAction('commit');
    const repair = within(await screen.findByRole('radiogroup', { name: 'Repair lint findings' }));
    expect(screen.queryByRole('spinbutton', { name: 'Maximum repair iterations' })).toBeNull();
    fireEvent.click(repair.getByRole('radio', { name: 'Enabled' }));
    const limit = await screen.findByRole('spinbutton', { name: 'Maximum repair iterations' });
    expect((limit as HTMLInputElement).value).toBe('');
    fireEvent.change(limit, { target: { value: '4' } });
    fireEvent.click(repair.getByRole('radio', { name: 'Disabled' }));
    expect(screen.queryByRole('spinbutton', { name: 'Maximum repair iterations' })).toBeNull();
    fireEvent.click(screen.getByRole('button', { name: 'Commit staged' }));
    await waitFor(() => expect(view.onRun).toHaveBeenCalledWith('commit', { files: ['one.go'], 'ai-fix': 'false' }));
  });

  it.each(['Lint checks', 'Secret checks', 'Repair lint findings', 'Tidy Go modules'])('renders %s as inherited segmented toggles', async label => {
    const view = renderAction('commit');
    const toggle = within(await screen.findByRole('radiogroup', { name: label }));
    expect(toggle.getByRole('radio', { name: 'Inherit' }).getAttribute('aria-checked')).toBe('true');
    fireEvent.click(toggle.getByRole('radio', { name: 'Enabled' }));
    fireEvent.click(toggle.getByRole('radio', { name: 'Disabled' }));
    fireEvent.click(toggle.getByRole('radio', { name: 'Inherit' }));
    fireEvent.click(screen.getByRole('button', { name: 'Commit staged' }));
    await waitFor(() => expect(view.onRun).toHaveBeenCalledWith('commit', { files: ['one.go'] }));
  });

  it('uses only native runtime controls and preserves unrelated options', async () => {
    const view = renderAction('commit');
    const bar = within(await screen.findByRole('group', { name: 'Commit AI runtime' }));
    expect(screen.queryByRole('textbox', { name: 'Message model' })).toBeNull();
    expect(screen.queryByText('Fallback models', { exact: true })).toBeNull();
    expect(screen.queryByText('Temperature', { exact: true })).toBeNull();
    expect(screen.queryByText('Bypass AI cache', { exact: true })).toBeNull();
    fireEvent.change(screen.getByRole('textbox', { name: 'Commit message' }), { target: { value: 'fix: selected files' } });
    fireEvent.click(bar.getByTitle('Model — unspecified'));
    fireEvent.mouseDown(await screen.findByRole('option', { name: 'Example model' }));
    fireEvent.click(bar.getByTitle('Runtime options'));
    expect(screen.getAllByRole('menuitem').map(item => item.textContent)).toEqual(['Effort']);
    fireEvent.click(await screen.findByRole('menuitem', { name: 'Effort' }));
    fireEvent.click(await screen.findByRole('menuitem', { name: 'High' }));
    fireEvent.click(screen.getByRole('button', { name: 'Commit staged' }));
    await waitFor(() => expect(view.onRun).toHaveBeenCalledWith('commit', {
      files: ['one.go'], message: 'fix: selected files', model: 'example-model', mode: 'api', effort: 'high',
    }));
  });

  it('authors only the selected mode through the native picker', async () => {
    const view = renderAction('commit');
    const bar = within(await screen.findByRole('group', { name: 'Commit AI runtime' }));
    fireEvent.click(bar.getByTitle('Runtime mode — API'));
    fireEvent.click(await screen.findByRole('menuitem', { name: 'Agent' }));
    fireEvent.click(screen.getByRole('button', { name: 'Commit staged' }));
    await waitFor(() => expect(view.onRun).toHaveBeenCalledWith('commit', { files: ['one.go'], mode: 'agent' }));
  });

  it('excludes removed AI settings from remembered v2 options', async () => {
    localStorage.setItem(storageKey, JSON.stringify({ [projectName]: { commit: { schemaVersion: 2, value: {
      'group-model': 'old-group', fallback: ['old-fallback'], temperature: '0', 'no-cache': false, 'add-metadata': false,
    } } } }));
    const view = renderAction('commit');
    await screen.findByRole('group', { name: 'Commit AI runtime' });
    fireEvent.click(screen.getByRole('button', { name: 'Commit staged' }));
    await waitFor(() => expect(view.onRun).toHaveBeenCalledWith('commit', { files: ['one.go'], 'add-metadata': false }));
    expect(JSON.parse(localStorage.getItem(storageKey) ?? '{}')[projectName].commit.value).toEqual({ 'add-metadata': false });
  });

  it('preserves compact model selectors until a runtime control is edited', async () => {
    const saved = { model: 'api:example-model:high', effort: 'low', 'add-metadata': false };
    localStorage.setItem(storageKey, JSON.stringify({ [projectName]: { commit: { schemaVersion: 2, value: saved } } }));
    const view = renderAction('commit');
    const bar = within(await screen.findByRole('group', { name: 'Commit AI runtime' }));
    expect(bar.getByTitle('Reasoning effort').textContent).toContain('High');
    fireEvent.click(screen.getByRole('button', { name: 'Commit staged' }));
    await waitFor(() => expect(view.onRun).toHaveBeenLastCalledWith('commit', { ...saved, files: ['one.go'] }));
    view.reopen();
    fireEvent.click(within(await screen.findByRole('group', { name: 'Commit AI runtime' })).getByTitle('Reasoning effort'));
    fireEvent.click(await screen.findByRole('menuitem', { name: 'Low' }));
    fireEvent.click(screen.getByRole('button', { name: 'Commit staged' }));
    await waitFor(() => expect(view.onRun).toHaveBeenLastCalledWith('commit', {
      files: ['one.go'], model: 'example-model', mode: 'api', effort: 'low', 'add-metadata': false,
    }));
  });

  it('clears native model and effort overrides without changing other authored fields', async () => {
    localStorage.setItem(storageKey, JSON.stringify({ [projectName]: { commit: { schemaVersion: 2, value: {
      model: 'example-model', effort: 'high', 'add-metadata': false,
    } } } }));
    const view = renderAction('commit');
    const bar = within(await screen.findByRole('group', { name: 'Commit AI runtime' }));
    fireEvent.click(bar.getByTitle('Model — example-model'));
    fireEvent.mouseDown(await screen.findByRole('option', { name: /^-/ }));
    fireEvent.click(bar.getByTitle('Reasoning effort'));
    fireEvent.click(await screen.findByRole('menuitem', { name: /^-/ }));
    fireEvent.click(screen.getByRole('button', { name: 'Commit staged' }));
    await waitFor(() => expect(view.onRun).toHaveBeenCalledWith('commit', { files: ['one.go'], 'add-metadata': false }));
  });

  it.each(['lint', 'test'] as const)('does not load AI catalogs for %s', async action => {
    const view = renderAction(action);
    await screen.findByText(action === 'lint' ? 'Files and directories' : 'Package paths', { exact: true });
    expect(view.fetchMock.mock.calls.map(([url]) => url)).toEqual([
      `/api/projects/acme%2Fwidget/actions/schema?action=${action}`,
    ]);
    expect(screen.queryByRole('group', { name: 'Commit AI runtime' })).toBeNull();
  });

  it('retries catalog failures while preserving authored options', async () => {
    const view = renderAction('commit', 1);
    expect((await screen.findByRole('alert')).textContent).toContain('model catalog unavailable');
    fireEvent.change(screen.getByRole('textbox', { name: 'Commit message' }), { target: { value: 'fix: retry catalog' } });
    fireEvent.click(screen.getByRole('button', { name: 'Retry AI catalogs' }));
    await screen.findByRole('group', { name: 'Commit AI runtime' });
    fireEvent.click(screen.getByRole('button', { name: 'Commit staged' }));
    await waitFor(() => expect(view.onRun).toHaveBeenCalledWith('commit', { files: ['one.go'], message: 'fix: retry catalog' }));
  });

  it.each([
    { action: 'lint' as const, toggle: 'Summarize repeated findings', dependent: 'Examples per rule' },
    { action: 'test' as const, toggle: 'Discover fixture tests', dependent: 'Fixture globs' },
    { action: 'test' as const, toggle: 'Run lint alongside tests', dependent: 'Per-linter timeout' },
  ])('reveals $dependent through native listeners', async ({ action, toggle, dependent }) => {
    renderAction(action);
    const input = await screen.findByRole('switch', { name: toggle });
    expect(screen.queryByText(dependent, { exact: true })).toBeNull();
    fireEvent.click(input);
    expect(await screen.findByText(dependent, { exact: true })).toBeTruthy();
  });

  it('offers Open PR push options without the staged files and sends only what was chosen', async () => {
    const view = renderAction('open-pr');
    expect(await screen.findByRole('dialog', { name: 'Advanced Open PR options' })).toBeTruthy();
    const push = within(await screen.findByRole('radiogroup', { name: 'What to push' }));
    fireEvent.click(push.getByRole('radio', { name: 'Whole branch' }));
    fireEvent.click(screen.getByLabelText('Enable auto-merge'));
    fireEvent.click(screen.getByRole('button', { name: 'Open PR' }));
    await waitFor(() => expect(view.onRun).toHaveBeenCalledWith('open-pr', { push: 'branch', 'auto-merge': true }));
  });

  it('shows the auto-merge method only once auto-merge is enabled', async () => {
    renderAction('open-pr');
    const autoMerge = await screen.findByLabelText('Enable auto-merge');
    expect(screen.queryByRole('radiogroup', { name: 'Auto-merge method' })).toBeNull();
    fireEvent.click(autoMerge);
    const methods = within(await screen.findByRole('radiogroup', { name: 'Auto-merge method' }));
    expect(methods.getByRole('radio', { name: 'Inherit', checked: true })).toBeTruthy();
  });

  it('offers the base, branches and open PRs as the Open PR target', async () => {
    const view = renderAction('open-pr');
    const target = await screen.findByRole('combobox', { name: 'Target' });
    await waitFor(() => expect(view.fetchMock.mock.calls.some(([url]) => isListingRequest(url, 'prs'))).toBe(true));
    fireEvent.focus(target);
    fireEvent.keyDown(target, { key: 'ArrowDown' });
    const listbox = await screen.findByRole('listbox');
    expect(within(listbox).getAllByRole('option').map(option => option.textContent)).toEqual([
      expect.stringContaining('main'),
      expect.stringContaining('spike'),
      expect.stringContaining('#42 Add retries'),
    ]);
  });

  it('sends a typed [remote/]base[:topic] target as written', async () => {
    const view = renderAction('open-pr');
    const target = await screen.findByRole('combobox', { name: 'Target' });
    fireEvent.change(target, { target: { value: 'zim/main:feat/new-topic' } });
    fireEvent.keyDown(target, { key: 'Enter' });
    fireEvent.click(screen.getByRole('button', { name: 'Open PR' }));
    await waitFor(() => expect(view.onRun).toHaveBeenCalledWith('open-pr', { target: 'zim/main:feat/new-topic' }));
  });

  it('does not save rejected requests', async () => {
    const view = renderAction('commit');
    view.onRun.mockRejectedValueOnce(new Error('Selected files changed'));
    await screen.findByRole('textbox', { name: 'Commit message' });
    fireEvent.click(screen.getByRole('button', { name: 'Commit staged' }));
    expect(await screen.findByRole('alert')).toHaveProperty('textContent', 'Selected files changed');
    expect(localStorage.getItem(storageKey)).toBeNull();
    expect(view.onClose).not.toHaveBeenCalled();
  });
});
