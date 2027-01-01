// Tests the organization's runtime presets page: its preset library, which an admin edits and a
// member reads, and for the open preset the LLM token it names for each provider.
import { fireEvent, render, screen, waitFor, within } from '@testing-library/react';
import { afterEach, expect, it, vi } from 'vitest';
import { queryTestWrapper } from './todos/queryTestWrapper';
import { OrgRuntimePresets } from './OrgRuntimePresets';
import type { ModelKey } from './ModelKeys';

const kinds = [
  { name: 'anthropic-api-key', provider: 'anthropic', providerLabel: 'Anthropic', label: 'Anthropic API key', keyPrefix: 'sk-ant-', host: 'api.anthropic.com', header: 'x-api-key', env: 'ANTHROPIC_API_KEY' },
  { name: 'openai-api-key', provider: 'openai', providerLabel: 'OpenAI', label: 'OpenAI API key', keyPrefix: 'sk-', host: 'api.openai.com', header: 'Authorization', prefix: 'Bearer ', env: 'OPENAI_API_KEY' },
];

function key(id: string, name: string, provider: string, inUse: boolean): ModelKey {
  return { id, name, provider, kind: `${provider}-api-key`, hint: '7f3c', inUse, updatedAt: '2026-12-04T12:00:00Z', updatedBy: null, runsThisMonth: 0, models: [] };
}

const source = { kind: 'db', id: 'db', label: 'Database', writable: true, records: ['preset'] };

const builtin = { id: 'plan', key: 'plan', name: 'Plan', description: 'Reads but does not act', scope: 'surface', spec: {}, presets: [], source: { kind: 'builtin', id: 'builtin', label: 'Built-in', writable: false, records: ['preset'] }, updatedAt: '2026-12-18T10:00:00Z' };

type Request = { method: string; url: string; body?: unknown };

// stubServer answers the page's routes as a hosted gavel serve does, recording each request.
function stubServer(canEdit: boolean, named: Record<string, Record<string, string>>) {
  const requests: Request[] = [];
  vi.stubGlobal('fetch', vi.fn(async (input: RequestInfo | URL, init?: RequestInit) => {
    const url = String(input);
    const method = init?.method ?? 'GET';
    const body = init?.body ? JSON.parse(String(init.body)) : undefined;
    requests.push({ method, url, body });
    const path = new URL(url, 'http://gavel').pathname;
    if (method === 'GET' && path === '/api/todos/run/context') {
      return new Response(JSON.stringify({ runtimePresets: [], runtimeProfiles: [], modes: [], runtimes: [], models: [], efforts: [], tools: [] }));
    }
    if (method === 'GET' && path === '/api/settings/runtime-presets') {
      return new Response(JSON.stringify({
        presets: [builtin, { id: 'p1', key: 'reviewer', name: 'Reviewer', description: 'Reviews changes', scope: 'user', spec: { model: 'agent:sonnet' }, presets: [], source, updatedAt: '2026-12-18T10:00:00Z' }],
        profiles: [], sources: [source, builtin.source], canEdit,
      }));
    }
    if (method === 'GET' && path === '/api/model-keys') {
      return new Response(JSON.stringify({
        kinds, canEdit,
        keys: [key('k1', 'Team', 'anthropic', true), key('k2', 'Research', 'anthropic', false), key('k3', 'Codex', 'openai', true)],
      }));
    }
    if (method === 'GET' && path === '/api/preset-model-keys') return new Response(JSON.stringify(named));
    if (method === 'PUT' && path === '/api/preset-model-keys/p1') {
      named.p1 = body as Record<string, string>;
      return new Response(JSON.stringify(body));
    }
    if (method === 'POST' && path === '/api/settings/runtime-presets/resolve') {
      return new Response(JSON.stringify({ resolved: { spec: {}, constraints: {}, trace: [] }, tools: [], permissions: {}, permissionSupport: {}, effectivePolicy: [] }));
    }
    if (method === 'POST' && path === '/api/settings/runtime-presets') return new Response(JSON.stringify({ ...builtin, ...(body as object), id: 'p2', source }));
    if (method === 'DELETE' && path === '/api/settings/runtime-presets/p1') return new Response(null, { status: 204 });
    throw new Error(`unexpected ${method} ${url}`);
  }));
  return requests;
}

afterEach(() => {
  vi.unstubAllGlobals();
  window.history.replaceState({}, '', '/');
});

async function open(name: string) {
  fireEvent.click(await screen.findByRole('button', { name }));
  expect(await screen.findByRole('heading', { name })).toBeTruthy();
}

it('an admin names the token the open preset uses for each provider', async () => {
  const requests = stubServer(true, { p1: { anthropic: 'k2' } });
  render(<OrgRuntimePresets />, { wrapper: queryTestWrapper() });
  await open('Reviewer');
  fireEvent.click(screen.getByText('LLM tokens'));
  const tokens = within(await screen.findByRole('region', { name: 'LLM tokens of Reviewer' }));

  const anthropic = await tokens.findByLabelText('Anthropic') as HTMLSelectElement;
  await waitFor(() => expect(anthropic.value).toBe('k2'));
  expect([...anthropic.options].map(option => option.text)).toEqual(['Used by runs (Team)', 'Team', 'Research']);
  const openai = tokens.getByLabelText('OpenAI') as HTMLSelectElement;
  expect(openai.value).toBe('');
  expect([...openai.options].map(option => option.text)).toEqual(['Used by runs (Codex)', 'Codex']);

  fireEvent.change(openai, { target: { value: 'k3' } });
  await waitFor(() => expect(requests).toContainEqual({ method: 'PUT', url: '/api/preset-model-keys/p1', body: { anthropic: 'k2', openai: 'k3' } }));
  await waitFor(() => expect(openai.value).toBe('k3'));
  fireEvent.change(anthropic, { target: { value: '' } });
  await waitFor(() => expect(requests).toContainEqual({ method: 'PUT', url: '/api/preset-model-keys/p1', body: { openai: 'k3' } }));
});

it('lists the custom presets apart from the built-in ones, and opens one at its own address', async () => {
  stubServer(true, {});
  render(<OrgRuntimePresets />, { wrapper: queryTestWrapper() });
  expect(within(await screen.findByRole('list', { name: 'Custom presets' })).getAllByRole('button').map(row => row.getAttribute('aria-label'))).toEqual(['Reviewer']);
  expect(within(screen.getByRole('list', { name: 'Built-in presets' })).getAllByRole('button').map(row => row.getAttribute('aria-label'))).toEqual(['Plan']);

  await open('Reviewer');
  expect(window.location.search).toBe('?preset=p1');
  window.history.replaceState({}, '', '/settings/runtime-presets');
  fireEvent.popState(window);
  expect(await screen.findByRole('list', { name: 'Custom presets' })).toBeTruthy();
});

it('a built-in preset can be duplicated but not changed or deleted', async () => {
  const requests = stubServer(true, {});
  render(<OrgRuntimePresets />, { wrapper: queryTestWrapper() });
  await open('Plan');
  expect(screen.queryByLabelText('Name')).toBeNull();
  expect(screen.queryByRole('button', { name: 'Delete' })).toBeNull();

  fireEvent.click(screen.getByRole('button', { name: 'Duplicate' }));
  await waitFor(() => expect(requests).toContainEqual({
    method: 'POST', url: '/api/settings/runtime-presets?',
    body: { target: 'db', name: 'Plan copy', description: 'Reads but does not act', scope: 'surface', spec: {}, presets: [] },
  }));
  await waitFor(() => expect(window.location.search).toBe('?preset=p2'));
});

it('asks before deleting a preset', async () => {
  const requests = stubServer(true, {});
  render(<OrgRuntimePresets />, { wrapper: queryTestWrapper() });
  await open('Reviewer');
  fireEvent.click(screen.getByRole('button', { name: 'Delete' }));
  expect(requests.some(request => request.method === 'DELETE')).toBe(false);
  fireEvent.click(await screen.findByRole('button', { name: 'Delete preset' }));
  await waitFor(() => expect(requests.some(request => request.method === 'DELETE')).toBe(true));
  await waitFor(() => expect(window.location.search).toBe(''));
});

it('keeps a preset opened while another is being deleted', async () => {
  const requests = stubServer(true, {});
  const answer = fetch;
  let finish = () => {};
  const held = new Promise<void>(resolve => { finish = resolve; });
  vi.stubGlobal('fetch', async (input: RequestInfo | URL, init?: RequestInit) => {
    if (init?.method === 'DELETE') await held;
    return answer(input, init);
  });
  render(<OrgRuntimePresets />, { wrapper: queryTestWrapper() });
  await open('Reviewer');
  fireEvent.click(screen.getByRole('button', { name: 'Delete' }));
  fireEvent.click(await screen.findByRole('button', { name: 'Delete preset' }));
  fireEvent.click(screen.getByRole('button', { name: 'Runtime presets' }));
  await open('Plan');
  const loads = () => requests.filter(request => request.url === '/api/settings/runtime-presets?').length;
  const before = loads();
  finish();
  await waitFor(() => expect(loads()).toBeGreaterThan(before));
  expect(screen.getByRole('heading', { name: 'Plan' })).toBeTruthy();
  expect(window.location.search).toBe('?preset=plan');
});

it('does not save a preset under a name another preset has', async () => {
  stubServer(true, {});
  render(<OrgRuntimePresets />, { wrapper: queryTestWrapper() });
  await open('Reviewer');
  expect(screen.queryByRole('button', { name: 'Save changes' })).toBeNull();
  fireEvent.change(screen.getByLabelText('Name'), { target: { value: 'plan' } });
  expect(screen.getByText('Give it a name no other preset has.')).toBeTruthy();
  expect((screen.getByRole('button', { name: 'Save changes' }) as HTMLButtonElement).disabled).toBe(true);
  fireEvent.click(screen.getByRole('button', { name: 'Discard' }));
  expect((screen.getByLabelText('Name') as HTMLInputElement).value).toBe('Reviewer');
});

it('a member reads a preset without the controls that change it', async () => {
  stubServer(false, {});
  render(<OrgRuntimePresets />, { wrapper: queryTestWrapper() });
  expect(await screen.findByText(/Only an organization admin changes these presets/)).toBeTruthy();
  expect(screen.queryByRole('button', { name: 'New preset' })).toBeNull();
  await open('Reviewer');
  expect(screen.getByText('Reviews changes')).toBeTruthy();
  expect(screen.getByText('user scope')).toBeTruthy();
  for (const name of ['Duplicate', 'Delete']) expect(screen.queryByRole('button', { name })).toBeNull();
  expect(screen.queryByLabelText('Name')).toBeNull();
});

it('a member sees the tokens a preset names but can\'t change them', async () => {
  stubServer(false, { p1: { anthropic: 'k2' } });
  render(<OrgRuntimePresets />, { wrapper: queryTestWrapper() });
  await open('Reviewer');
  fireEvent.click(screen.getByText('LLM tokens'));
  const tokens = within(await screen.findByRole('region', { name: 'LLM tokens of Reviewer' }));
  const anthropic = await tokens.findByLabelText('Anthropic') as HTMLSelectElement;
  await waitFor(() => expect(anthropic.value).toBe('k2'));
  expect(anthropic.disabled).toBe(true);
  expect(tokens.getByText('Only an organization admin changes them.')).toBeTruthy();
});
