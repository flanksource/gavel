import { useState } from 'react';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { fireEvent, render, screen, waitFor, within } from '@testing-library/react';
import { afterEach, expect, it, vi } from 'vitest';
import { RemoteSettings, type RemoteConfig } from './RemoteSettings';

afterEach(() => vi.unstubAllGlobals());

const catalog = {
  schema: {
    type: 'object',
    properties: { runtime: { type: 'string', title: 'Runtime', enum: ['ssh', 'docker'] } },
    required: ['runtime'],
    allOf: [
      { if: { properties: { runtime: { const: 'ssh' } } }, then: { properties: { url: { type: 'string', title: 'URL' } }, required: ['url'] } },
      { if: { properties: { runtime: { const: 'docker' } } }, then: { properties: { image: { type: 'string', title: 'Image' } }, required: ['image'] } },
    ],
  },
  defaults: { runtime: 'ssh', image: 'runner:latest' },
  frameworks: ['go test', 'vitest'], aliases: { go: 'go test', vitest: 'vitest' }, linters: ['eslint'], os: 'linux',
};
const linux = { docker: { image: 'golang' }, env: { forward: ['STAGE'] } };
const rules = [{ runner: 'linux', frameworks: ['go'] }];

type Call = { url: string; body: unknown };

function mount(value: RemoteConfig, answers: Record<string, () => Response> = {}) {
  const calls: Call[] = [];
  vi.stubGlobal('fetch', async (url: string, init?: RequestInit) => {
    if (url === '/api/settings/remote') return Response.json(catalog);
    calls.push({ url, body: JSON.parse(String(init?.body)) });
    return answers[url]();
  });
  function Page() {
    const [remote, setRemote] = useState(value);
    return <>
      <RemoteSettings envSchema={{ type: 'object', properties: {} }} value={remote} onChange={setRemote} path="/repo/.gavel.yaml" sources={[
        { origin: 'user-home', path: '/home/.gavel.yaml', config: { remote: { runners: { team: { ssh: { url: 'ssh://team.example' } } } } } },
        { origin: 'git-root', path: '/repo/.gavel.yaml', config: { remote: value as Record<string, unknown> } },
      ]} />
      <output data-testid="value">{JSON.stringify(remote)}</output>
    </>;
  }
  const client = new QueryClient({ defaultOptions: { queries: { retry: false } } });
  render(<QueryClientProvider client={client}><Page /></QueryClientProvider>);
  return calls;
}

const saved = () => JSON.parse(screen.getByTestId('value').textContent!);

it('adds a runner as the server writes it, leaving the others and the rules alone', async () => {
  const team = { ssh: { url: 'ssh://proxy.example:2222' } };
  const calls = mount({ runners: { linux }, rules }, { '/api/settings/remote/runner': () => Response.json(team) });
  expect(await screen.findByText(/Inherited: team/)).toBeTruthy();
  fireEvent.click(screen.getByRole('button', { name: 'Add runner' }));
  const dialog = within(screen.getByRole('dialog'));
  fireEvent.change(dialog.getByLabelText('Name'), { target: { value: 'team' } });
  expect(dialog.getByText(/replaces the inherited runner/)).toBeTruthy();
  fireEvent.change(await dialog.findByRole('textbox', { name: /URL/ }), { target: { value: team.ssh.url } });
  fireEvent.click(dialog.getByRole('button', { name: 'Add' }));
  await waitFor(() => expect(screen.queryByRole('dialog')).toBeNull());
  expect(calls).toEqual([{
    url: '/api/settings/remote/runner',
    body: { name: 'team', base: {}, values: { ...catalog.defaults, url: team.ssh.url } },
  }]);
  expect(saved()).toEqual({ runners: { linux, team }, rules });
});

it('edits a runner through the form over what it already has, and removes it', async () => {
  const next = { docker: { image: 'golang:2' }, env: linux.env };
  const calls = mount({ runners: { linux } }, {
    '/api/settings/remote/runner/form': () => Response.json({ runtime: 'docker', image: 'golang' }),
    '/api/settings/remote/runner': () => Response.json(next),
  });
  fireEvent.click(await screen.findByRole('button', { name: 'Edit linux' }));
  const dialog = within(await screen.findByRole('dialog'));
  fireEvent.change(await dialog.findByRole('textbox', { name: /Image/ }), { target: { value: 'golang:2' } });
  fireEvent.click(dialog.getByRole('button', { name: 'Update' }));
  await waitFor(() => expect(saved()).toEqual({ runners: { linux: next } }));
  expect(calls.map(call => call.body)).toEqual([
    linux,
    { name: 'linux', base: linux, values: { runtime: 'docker', image: 'golang:2' } },
  ]);
  fireEvent.click(screen.getByRole('button', { name: 'Remove linux' }));
  expect(saved()).toEqual({});
});

it('keeps the dialog open with what is wrong when the server refuses a runner', async () => {
  mount({ runners: { linux } }, {
    '/api/settings/remote/runner': () => Response.json({ error: 'remote runner web: url is required' }, { status: 400 }),
  });
  fireEvent.click(await screen.findByRole('button', { name: 'Add runner' }));
  const dialog = within(screen.getByRole('dialog'));
  const add = dialog.getByRole<HTMLButtonElement>('button', { name: 'Add' });
  expect(add.disabled).toBe(true);
  fireEvent.change(dialog.getByLabelText('Name'), { target: { value: 'linux' } });
  expect(dialog.getByRole('alert').textContent).toContain('already');
  expect(add.disabled).toBe(true);
  fireEvent.change(dialog.getByLabelText('Name'), { target: { value: 'web' } });
  fireEvent.click(add);
  await waitFor(() => expect(dialog.getByRole('alert').textContent).toContain('url is required'));
  expect(saved()).toEqual({ runners: { linux } });
});
