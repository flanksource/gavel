// Tests the signed-in user's own model keys: what the page says about the runs that use them and
// their calls before a key is set.
import { render, screen } from '@testing-library/react';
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
