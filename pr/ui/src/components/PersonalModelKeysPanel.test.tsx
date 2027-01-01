// Tests the signed-in user's own model keys: what the page says about the runs that use them and
// their calls before a key is set, and disconnecting one.
import { fireEvent, render, screen, waitFor } from '@testing-library/react';
import { afterEach, expect, it, vi } from 'vitest';
import { queryTestWrapper } from './todos/queryTestWrapper';
import { PersonalModelKeysPanel } from './PersonalModelKeysPanel';

afterEach(() => vi.unstubAllGlobals());

it('says an organization\'s LLM token settings don\'t govern the runs on the user\'s own keys, though its usage counts their calls', async () => {
  vi.stubGlobal('fetch', vi.fn(async () => new Response(JSON.stringify({ kinds: [], keys: [] }))));
  render(<PersonalModelKeysPanel />, { wrapper: queryTestWrapper() });

  expect(await screen.findByText(
    'An organization\'s LLM token settings don\'t apply to your keys: the runs on them can call any model, and never run on the organization\'s default instead. You pay for their model calls, which still count towards the organization\'s usage and budgets.',
  )).toBeTruthy();
});

it('disconnects a key once the user confirms', async () => {
  const methods: string[] = [];
  vi.stubGlobal('fetch', vi.fn(async (_url: string, init?: RequestInit) => {
    methods.push(init?.method ?? 'GET');
    if (init?.method === 'DELETE') return new Response(null, { status: 204 });
    return new Response(JSON.stringify({
      kinds: [{ name: 'anthropic-api-key', provider: 'anthropic', label: 'Anthropic API key', keyPrefix: 'sk-ant-api' }],
      keys: methods.includes('DELETE') ? [] : [{ id: 'k1', provider: 'anthropic', kind: 'anthropic-api-key', updatedAt: '2026-10-14T10:00:00Z', runsThisMonth: 2 }],
    }));
  }));
  render(<PersonalModelKeysPanel />, { wrapper: queryTestWrapper() });

  fireEvent.click(await screen.findByRole('button', { name: 'Disconnect Anthropic API key' }));
  expect(methods).not.toContain('DELETE');
  fireEvent.click(screen.getByRole('button', { name: 'Disconnect' }));
  await waitFor(() => expect(screen.getByText(/Not connected/)).toBeTruthy());
  expect(methods).toContain('DELETE');
});
