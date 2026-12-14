import { readFileSync } from 'node:fs';
import { resolve } from 'node:path';
import { fireEvent, render, screen, within } from '@testing-library/react';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { afterEach, expect, it, vi } from 'vitest';
import { SettingsPage } from './SettingsPage';
import { settingsConfigQuery, settingsPromptsQuery, settingsRunContextQuery, settingsSchemaQuery, settingsTraceQuery } from './queries';

vi.mock('../ProjectForm', () => ({ useProjectRegistration: () => ({}) }));
vi.mock('../todos/providers', () => ({ buildRunFamilies: () => [] }));
vi.mock('./models', () => ({ promptModelCatalog: () => [] }));
vi.mock('./extensions', () => ({ buildPre: () => [], buildPost: () => [] }));
vi.mock('./tags/TagDefinitionsPanel', () => ({ TagDefinitionsPanel: () => null }));

afterEach(() => vi.unstubAllGlobals());

const project = { name: 'demo', dir: '/workspace/demo', repos: [] };

it.each(['global', 'project', 'substrate'] as const)('adds and removes a runner (%s) without copying inherited fields or changing routing', async scenario => {
  const kind = scenario === 'substrate' ? 'project' : scenario;
  const client = new QueryClient({ defaultOptions: { queries: { retry: false } } });
  const schema = JSON.parse(readFileSync(resolve('../../gavel.schema.json'), 'utf8'));
  const existing = { linux: { docker: { image: 'golang' }, sync: { links: false } } };
  const rules = [{ runner: 'linux', frameworks: ['go'] }];
  const config = { remote: { runners: existing, rules } };
  const query = kind === 'global' ? 'scope=global' : 'project=demo';
  const sources = kind === 'global' ? [] : [{
    origin: 'user-home', path: '/home/user/.gavel.yaml',
    config: { remote: { runners: { team: { ssh: { url: 'ssh://global.example', identity: '~/.ssh/id' } } } } },
  }];
  client.setQueryData(settingsSchemaQuery().queryKey, schema);
  client.setQueryData(settingsPromptsQuery().queryKey, {});
  client.setQueryData(settingsRunContextQuery().queryKey, { modes: [], runtimes: [], models: [], efforts: [], tools: [], lifecycle: { steps: [] } });
  client.setQueryData(settingsConfigQuery(query).queryKey, { config });
  client.setQueryData(settingsTraceQuery(query).queryKey, { sources, merged: config });
  const writes: unknown[] = [];
  vi.stubGlobal('fetch', async (url: string, init: RequestInit) => {
    if (url === '/api/settings/remote') return Response.json({ frameworks: ['go test', 'vitest'], aliases: { go: 'go test' }, linters: ['eslint'], os: 'linux' });
    if (url === `/api/settings/gavel/trace?${query}`) return Response.json({ sources, merged: config });
    expect(url).toBe(`/api/settings/gavel?${query}`);
    expect(init.method).toBe('PUT');
    const saved = JSON.parse(String(init.body));
    writes.push(saved);
    return Response.json({ config: saved });
  });
  render(<QueryClientProvider client={client}>
    <SettingsPage scope={kind === 'global' ? { kind } : { kind, project }} repoOptions={[]} onClose={vi.fn()} onSaved={vi.fn()} />
  </QueryClientProvider>);
  fireEvent.click(await screen.findByText('Remote runners'));
  expect(screen.getByRole('heading', { name: /SSH hook/ })).toBeTruthy();
  expect(screen.queryByLabelText('Runner name')).toBeNull();
  const header = screen.getByRole('button', { name: /linux.*Docker or Podman/ });
  fireEvent.click(header);
  expect(header.getAttribute('aria-expanded')).toBe('true');
  fireEvent.click(header);
  expect(header.getAttribute('aria-expanded')).toBe('false');
  if (kind === 'project') expect(screen.getByText(/Inherited runners: team/)).toBeTruthy();
  fireEvent.click(screen.getByRole('button', { name: 'Add runner' }));
  const dialog = within(screen.getByRole('dialog'));
  fireEvent.click(dialog.getByRole('button', { name: scenario === 'substrate' ? /Substrate/ : /SSH runner or proxy/ }));
  expect(dialog.getByRole('button', { name: 'Review' }).hasAttribute('disabled')).toBe(true);
  fireEvent.change(screen.getByLabelText('Runner name'), { target: { value: 'team' } });
  const url = 'ssh://proxy.example:2222';
  if (scenario === 'substrate') {
    fireEvent.change(await screen.findByRole('textbox', { name: /Backend/ }), { target: { value: 'dev' } });
    fireEvent.click(screen.getByText('Configure with Captain'));
    for (const [label, value] of [['Environment API', 'env.example:443'], ['Control API', 'api.example:443'], ['Template', 'builder']]) {
      fireEvent.change(screen.getByLabelText(label), { target: { value } });
    }
    expect(screen.getByText(/captain sandbox substrate configure dev/).textContent).toContain('--env-api=env.example:443 --control=api.example:443 --template=builder');
    fireEvent.change(screen.getByLabelText('Kube context'), { target: { value: "team's cluster" } });
    expect(screen.getByText(/captain sandbox substrate configure dev/).textContent).toContain("--kube-context='team'\\''s cluster'");
  } else {
    fireEvent.change(await screen.findByRole('textbox', { name: /URL/ }), { target: { value: url } });
  }
  expect(screen.getByRole('switch', { name: /Links/ }).getAttribute('aria-checked')).toBe('true');
  fireEvent.click(dialog.getByRole('button', { name: 'Review' }));
  expect(writes).toEqual([]);
  expect(dialog.getByText(scenario === 'substrate' ? 'dev' : url)).toBeTruthy();
  fireEvent.click(dialog.getByRole('button', { name: 'Add runner' }));
  expect(screen.queryByRole('dialog')).toBeNull();
  fireEvent.click(screen.getByRole('button', { name: 'Save changes' }));
  await screen.findByText('Up to date');
  const team = scenario === 'substrate' ? { substrate: { backend: 'dev' } } : { ssh: { url } };
  expect(writes).toEqual([{ remote: { runners: { ...existing, team }, rules } }]);
  fireEvent.click(screen.getByRole('button', { name: 'Remove team' }));
  fireEvent.click(screen.getByRole('button', { name: 'Save changes' }));
  await screen.findByText('Up to date');
  expect(writes[1]).toEqual(config);
});
