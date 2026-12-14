// Tests the organization's connections page: its LLM tokens above its other connections.
import { render, screen } from '@testing-library/react';
import { expect, it, vi } from 'vitest';
import { OrgConnections } from './OrgConnections';
import { queryTestWrapper } from './todos/queryTestWrapper';

// clicky-ui's connections page is a stand-in: these tests cover where the page puts it, not
// clicky-ui's own behaviour.
vi.mock('./settings/ConnectionsPanel', () => ({ ConnectionsPanel: () => <section aria-label="Other connections" /> }));

it('shows the LLM tokens above the other connections', async () => {
  vi.stubGlobal('fetch', vi.fn(async () => new Response(JSON.stringify({ kinds: [], comingSoon: [], keys: [], canEdit: true }))));
  render(<OrgConnections />, { wrapper: queryTestWrapper() });

  const tokens = await screen.findByRole('heading', { level: 2, name: 'LLM tokens' });
  const others = screen.getByRole('region', { name: 'Other connections' });
  expect(tokens.compareDocumentPosition(others) & Node.DOCUMENT_POSITION_FOLLOWING).toBeTruthy();
  expect(await screen.findByRole('button', { name: 'Add LLM token' })).toBeTruthy();
});
