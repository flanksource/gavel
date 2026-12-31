import { ProviderStatusPanel } from '@flanksource/clicky-ui/ai';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { fireEvent, render, screen, within } from '@testing-library/react';
import { afterEach, expect, it, vi } from 'vitest';
import { setAuthMode } from '../../query';
import { buildRunFamilies, type RunContext } from './providers';

const context: RunContext = {
  modes: [], models: [], efforts: [], tools: [], lifecycle: { steps: [] },
  runtimes: [
    { family: 'claude', provider: 'anthropic', catalogPrefix: 'anthropic', modes: [{ mode: 'api', kind: 'api', keyless: false, schema: { type: 'object' }, availability: { state: 'missing_credentials', remediation: 'Configure credentials on the Whoami page, then refresh.' } }] },
    { family: 'bash', provider: 'bash', catalogPrefix: 'bash', modes: [{ mode: 'api', kind: 'api', keyless: true, schema: { type: 'object' } }] },
  ],
};

afterEach(() => setAuthMode('none', () => {}));

it('leaves the providers of a hosted dashboard as the server describes them', () => {
  setAuthMode('clerk', () => {});
  const [claude] = buildRunFamilies(context);
  expect(claude.statusActions).toBeUndefined();
  expect(claude.modes[0].availability?.remediation).toBe('Configure credentials on the Whoami page, then refresh.');
});

it('opens the local wizard for the canonical provider and refreshes readiness', () => {
  const client = new QueryClient();
  const invalidate = vi.spyOn(client, 'invalidateQueries');
  render(<QueryClientProvider client={client}>
    <ProviderStatusPanel models={[]} families={buildRunFamilies(context)} />
  </QueryClientProvider>);
  const claude = within(screen.getByRole('region', { name: 'Claude provider details' }));
  expect(claude.queryByText(/captain configure/i)).toBeNull();
  expect(claude.queryByText(/Whoami/)).toBeNull();
  expect(claude.getByRole('link', { name: 'Set up provider' }).getAttribute('href')).toBe('/settings/providers?provider=anthropic');
  fireEvent.click(claude.getByRole('button', { name: 'Refresh providers' }));
  expect(invalidate).toHaveBeenCalledWith({ queryKey: ['todos', 'run-context'] });
  fireEvent.click(screen.getByRole('button', { name: 'Bash, ready' }));
  const bash = within(screen.getByRole('region', { name: 'Bash provider details' }));
  expect(bash.queryByText(/captain configure/)).toBeNull();
  expect(bash.getByRole('link', { name: 'Set up provider' }).getAttribute('href')).toBe('/settings/providers?provider=bash');
});
