// Tests the organization's connections page: its LLM tokens above its git connections, which it
// lists by type under a header like the tokens'.
import type { ReactNode } from 'react';
import { fireEvent, render, screen } from '@testing-library/react';
import { afterEach, beforeEach, expect, it, vi } from 'vitest';
import { OrgConnections } from './OrgConnections';
import { queryTestWrapper } from './todos/queryTestWrapper';

// clicky-ui's connections page is a stand-in: these tests cover where the page puts it and what it
// asks of it, not clicky-ui's own behaviour. create is what clicky-ui hands the header: opening its
// Add Connection dialog, or nothing for a catalog the caller can't change.
const panel = vi.hoisted(() => ({ create: vi.fn() as (() => void) | undefined }));
vi.mock('./settings/ConnectionsPanel', () => ({
  ConnectionsPanel: ({ layout, renderHeader }: { layout?: string; renderHeader?: (create: (() => void) | undefined) => ReactNode }) => (
    <section aria-label="Connections list" data-layout={layout}>{renderHeader?.(panel.create)}</section>
  ),
}));

beforeEach(() => {
  panel.create = vi.fn();
  vi.stubGlobal('fetch', vi.fn(async () => new Response(JSON.stringify({ kinds: [], keys: [], canEdit: true }))));
});
afterEach(() => vi.unstubAllGlobals());

it('shows the LLM tokens above the git connections', async () => {
  render(<OrgConnections />, { wrapper: queryTestWrapper() });

  const tokens = await screen.findByRole('heading', { level: 2, name: 'LLM tokens' });
  const git = screen.getByRole('heading', { level: 2, name: 'Git connections' });
  expect(tokens.compareDocumentPosition(git) & Node.DOCUMENT_POSITION_FOLLOWING).toBeTruthy();
  expect(await screen.findByRole('button', { name: 'Add LLM token' })).toBeTruthy();
});

it('lists the git connections by type, under a header whose Add Git Connection opens the create dialog', () => {
  render(<OrgConnections />, { wrapper: queryTestWrapper() });

  expect(screen.getByRole('region', { name: 'Connections list' }).dataset.layout).toBe('list');
  fireEvent.click(screen.getByRole('button', { name: 'Add Git Connection' }));
  expect(panel.create).toHaveBeenCalledOnce();
});

it('offers no Add Git Connection when the caller can\'t change the connections', () => {
  panel.create = undefined;
  render(<OrgConnections />, { wrapper: queryTestWrapper() });

  expect(screen.getByRole('heading', { level: 2, name: 'Git connections' })).toBeTruthy();
  expect(screen.queryByRole('button', { name: 'Add Git Connection' })).toBeNull();
});
