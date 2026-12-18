// Tests the organization's runtime presets page: its preset library, which an admin edits and a
// member reads as a list, and under the selected preset the LLM token it names for each provider.
import { fireEvent, render, screen, waitFor, within } from '@testing-library/react';
import { afterEach, expect, it, vi } from 'vitest';
import { queryTestWrapper } from './todos/queryTestWrapper';
import { OrgRuntimePresets } from './OrgRuntimePresets';
import type { ModelKey } from './ModelKeys';

vi.mock('@flanksource/clicky-ui/ai', async importOriginal => {
  const { Button } = await import('@flanksource/clicky-ui/components');
  return {
    ...(await importOriginal<typeof import('@flanksource/clicky-ui/ai')>()),
    RuntimeProfilesWorkspace: ({ presets, onSelectPreset }: {
      presets: Array<{ id: string; name: string }>;
      onSelectPreset: (id: string | undefined) => void;
    }) => (
      <div data-testid="preset-workspace">
        {presets.map(preset => <Button key={preset.id} onClick={() => onSelectPreset(preset.id)}>Select {preset.name}</Button>)}
      </div>
    ),
  };
});

const kinds = [
  { name: 'anthropic-api-key', provider: 'anthropic', providerLabel: 'Anthropic', label: 'Anthropic API key', keyPrefix: 'sk-ant-', host: 'api.anthropic.com', header: 'x-api-key', env: 'ANTHROPIC_API_KEY' },
  { name: 'openai-api-key', provider: 'openai', providerLabel: 'OpenAI', label: 'OpenAI API key', keyPrefix: 'sk-', host: 'api.openai.com', header: 'Authorization', prefix: 'Bearer ', env: 'OPENAI_API_KEY' },
];

function key(id: string, name: string, provider: string, inUse: boolean): ModelKey {
  return { id, name, provider, kind: `${provider}-api-key`, hint: '7f3c', inUse, updatedAt: '2026-12-04T12:00:00Z', updatedBy: null, runsThisMonth: 0, models: [] };
}

const source = { kind: 'db', id: 'db', label: 'Database', writable: true, records: ['preset'] };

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
        presets: [{ id: 'p1', key: 'reviewer', name: 'Reviewer', description: 'Reviews changes', scope: 'user', spec: { model: 'agent:sonnet' }, presets: [], source, updatedAt: '2026-12-18T10:00:00Z' }],
        profiles: [], sources: [source], canEdit,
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
    throw new Error(`unexpected ${method} ${url}`);
  }));
  return requests;
}

afterEach(() => {
  vi.unstubAllGlobals();
});

it('an admin names the token the selected preset uses for each provider', async () => {
  const requests = stubServer(true, { p1: { anthropic: 'k2' } });
  render(<OrgRuntimePresets />, { wrapper: queryTestWrapper() });
  expect(await screen.findByTestId('preset-workspace')).toBeTruthy();
  fireEvent.click(await screen.findByRole('button', { name: 'Select Reviewer' }));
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

it('a member reads the organization\'s presets as a list, without the editor', async () => {
  stubServer(false, {});
  render(<OrgRuntimePresets />, { wrapper: queryTestWrapper() });
  const list = within(await screen.findByRole('list', { name: 'Runtime presets' }));
  expect(list.getByRole('button', { name: 'Reviewer' }).getAttribute('aria-pressed')).toBe('false');
  expect(list.getByText('Reviews changes')).toBeTruthy();
  expect(list.getByText('agent:sonnet · user scope')).toBeTruthy();
  expect(screen.getByText('Only an organization admin changes these presets. Pick them for a run from the Presets menu beside its Run button.')).toBeTruthy();
  expect(screen.queryByTestId('preset-workspace')).toBeNull();

  fireEvent.click(list.getByRole('button', { name: 'Reviewer' }));
  expect(list.getByRole('button', { name: 'Reviewer' }).getAttribute('aria-pressed')).toBe('true');
  expect(await screen.findByRole('region', { name: 'LLM tokens of Reviewer' })).toBeTruthy();
});

it('a member sees the tokens a preset names but can\'t change them', async () => {
  stubServer(false, { p1: { anthropic: 'k2' } });
  render(<OrgRuntimePresets />, { wrapper: queryTestWrapper() });
  fireEvent.click(await screen.findByRole('button', { name: 'Reviewer' }));
  const tokens = within(await screen.findByRole('region', { name: 'LLM tokens of Reviewer' }));
  const anthropic = await tokens.findByLabelText('Anthropic') as HTMLSelectElement;
  await waitFor(() => expect(anthropic.value).toBe('k2'));
  expect(anthropic.disabled).toBe(true);
  expect(tokens.getByText('Only an organization admin changes them.')).toBeTruthy();
});
