import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { fireEvent, render, screen, waitFor } from '@testing-library/react';
import { afterEach, expect, it, vi } from 'vitest';
import { ProviderSetupPage } from './ProviderSetupPage';

function catalog(ready = false) {
  const available = { state: 'available' };
  return {
    defaultProvider: 'anthropic',
    providers: [
      { provider: 'bash', family: 'bash', defaults: { mode: 'api', model: 'bash', effort: '' },
        modes: [{ mode: 'api', keyless: true, availability: available, models: [{ id: 'bash' }] }] },
      { provider: 'anthropic', family: 'claude', defaults: { mode: 'api', model: 'alpha', effort: 'high' },
        modes: [
          { mode: 'api', keyless: false, availability: ready ? available : { state: 'missing_credentials' },
            models: ready ? [{ id: 'alpha', efforts: ['low', 'high'] }, { id: 'beta' }] : [] },
          { mode: 'agent', keyless: false, availability: available, defaultModel: 'local', models: [{ id: 'local' }] },
          { mode: 'cli', availability: { state: 'disabled' }, models: [] },
        ] },
    ],
  };
}

function openSetup(provider: string, data = catalog()) {
  window.history.replaceState(null, '', '/settings/providers?provider=' + provider);
  const fetchMock = vi.fn().mockResolvedValueOnce(Response.json(data));
  vi.stubGlobal('fetch', fetchMock);
  const client = new QueryClient({ defaultOptions: { queries: { retry: false } } });
  render(<QueryClientProvider client={client}><ProviderSetupPage /></QueryClientProvider>);
  return fetchMock;
}

afterEach(() => {
  vi.unstubAllGlobals();
  window.history.replaceState(null, '', '/');
});

it('does not claim a configured mode is ready if the catalog returns no enabled models', async () => {
  const data = catalog(true);
  data.providers[1].modes[0].models = [];
  openSetup('anthropic', data);
  expect((await screen.findByRole('alert')).textContent).toContain('No enabled models');
  expect(screen.queryByText('Ready')).toBeNull();
  expect(screen.getByText('Continue').closest('button')?.disabled).toBe(true);
  expect(screen.getByLabelText('API key')).toBeTruthy();
});

it('allows changing the provider and only makes a selection the default after explicit confirmation', async () => {
  const fetchMock = openSetup('anthropic');
  fireEvent.click(await screen.findByText('Back'));
  fireEvent.click(screen.getByRole('button', { name: /Bash/ }));
  fireEvent.click(screen.getByText('Continue'));
  fireEvent.click(screen.getByRole('checkbox'));
  fireEvent.click(screen.getByText('Review'));
  expect(screen.getByText('Change to Bash')).toBeTruthy();
  expect(fetchMock).toHaveBeenCalledTimes(1);
  fetchMock.mockResolvedValueOnce(Response.json({ provider: 'bash', active: true }));
  fireEvent.click(screen.getByText('Save provider'));
  await screen.findByText('Provider saved');
  expect(JSON.parse(fetchMock.mock.calls[1][1].body).makeDefault).toBe(true);
});

it('reviews keyless Bash without a credential, effort or implicit write and retries a rejected save', async () => {
  const fetchMock = openSetup('bash');
  expect(await screen.findByText(/No API key required/)).toBeTruthy();
  expect(screen.queryByLabelText('API key')).toBeNull();
  fireEvent.click(screen.getByText('Continue'));
  expect(screen.queryByLabelText('Reasoning effort')).toBeNull();
  fireEvent.click(screen.getByText('Review'));
  expect(fetchMock).toHaveBeenCalledTimes(1);
  fetchMock.mockResolvedValueOnce(new Response('model unavailable', { status: 422 }));
  fireEvent.click(screen.getByText('Save provider'));
  expect((await screen.findByRole('alert')).textContent).toContain('model unavailable');
  fetchMock.mockResolvedValueOnce(Response.json({ provider: 'bash', active: false }));
  fireEvent.click(screen.getByText('Save provider'));
  expect(await screen.findByText('Provider saved')).toBeTruthy();
  expect(fetchMock).toHaveBeenLastCalledWith('/api/captain/ai/providers/bash/defaults',
    expect.objectContaining({ method: 'PUT', body: JSON.stringify({ mode: 'api', model: 'bash', effort: '', makeDefault: false }) }));
});

it('validates and stores only the new key, refreshes models and clears incompatible effort on model changes', async () => {
  const fetchMock = openSetup('anthropic');
  const input = await screen.findByLabelText('API key');
  expect(input.getAttribute('type')).toBe('password');
  expect(screen.getByText('Continue').closest('button')?.disabled).toBe(true);
  fireEvent.change(input, { target: { value: 'candidate' } });
  fetchMock.mockResolvedValueOnce(Response.json({ saved: true, valid: true })).mockResolvedValueOnce(Response.json(catalog(true)));
  fireEvent.click(screen.getByText('Validate and save key'));
  await waitFor(() => expect(screen.getByText('Continue').closest('button')?.disabled).toBe(false));
  expect(fetchMock).toHaveBeenNthCalledWith(2, '/api/captain/ai/providers/anthropic/token',
    expect.objectContaining({ method: 'PUT', body: JSON.stringify({ token: 'candidate' }) }));
  fireEvent.click(screen.getByText('Continue'));
  expect((screen.getByLabelText('Reasoning effort') as HTMLSelectElement).value).toBe('high');
  fireEvent.change(screen.getByLabelText('Model'), { target: { value: 'beta' } });
  expect(screen.queryByLabelText('Reasoning effort')).toBeNull();
  fireEvent.click(screen.getByText('Review'));
  expect(document.body.textContent).not.toContain('candidate');
  fetchMock.mockResolvedValueOnce(Response.json({ provider: 'anthropic', active: true }));
  fireEvent.click(screen.getByText('Save provider'));
  await screen.findByText('Provider saved');
  expect(JSON.parse(fetchMock.mock.calls[3][1].body)).toEqual({ mode: 'api', model: 'beta', effort: '', makeDefault: false });
});

it('clears a pending key when changing to a local agent and reflects mode-specific models', async () => {
  const fetchMock = openSetup('anthropic');
  fireEvent.change(await screen.findByLabelText('API key'), { target: { value: 'candidate' } });
  fireEvent.change(screen.getByLabelText('Runtime mode'), { target: { value: 'agent' } });
  expect(screen.queryByLabelText('API key')).toBeNull();
  fireEvent.click(screen.getByText('Continue'));
  expect((screen.getByLabelText('Model') as HTMLSelectElement).value).toBe('local');
  fireEvent.click(screen.getByText('Back'));
  fireEvent.change(screen.getByLabelText('Runtime mode'), { target: { value: 'api' } });
  expect((screen.getByLabelText('API key') as HTMLInputElement).value).toBe('');
  expect(fetchMock).toHaveBeenCalledTimes(1);
});
