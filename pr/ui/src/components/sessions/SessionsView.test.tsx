import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { render, screen } from '@testing-library/react';
import type { ReactElement, ReactNode } from 'react';
import { afterEach, describe, expect, it, vi } from 'vitest';
import type { AgentSession } from '../../types';
import { SessionsDetailPane, SessionsSidebar } from './SessionsView';

vi.mock('@flanksource/clicky-ui/ai', () => ({
  SessionInspector: ({ src, follow }: { src: string; follow: boolean }) => <div data-testid="inspector" data-src={src} data-follow={String(follow)} />,
}));
vi.mock('./SessionDetail', () => ({
  SessionDetail: ({ session }: { session: AgentSession }) => <div>{session.title}</div>,
}));
vi.mock('./SessionList', () => ({
  SessionList: ({ selectedId }: { selectedId: string }) => <div data-testid="selected-row">{selectedId}</div>,
}));

const selectedId = 'metadata-only';
const actions = { onOpenTodo: vi.fn(), onOpenProject: vi.fn() };
const listed: AgentSession = {
  id: selectedId, title: 'Session with activity', source: 'claude', lifecycleStatus: 'running',
  activityState: 'working', processActive: true, lastActivityAt: '2026-10-11T12:00:00Z',
  tokens: { input: 0, output: 0, cacheRead: 0, total: 0 }, costUsd: 0,
};

function renderSessions(ui: ReactElement) {
  const client = new QueryClient();
  const wrapper = ({ children }: { children: ReactNode }) => <QueryClientProvider client={client}>{children}</QueryClientProvider>;
  return render(ui, { wrapper });
}

afterEach(() => vi.unstubAllGlobals());

describe('SessionsDetailPane direct links', () => {
  it('loads an unlisted session following by its lifecycle and switches to its listed detail when it appears', () => {
    const { rerender } = renderSessions(<SessionsDetailPane selectedId={selectedId} query={{ data: { sessions: [], errors: [] }, error: null }} {...actions} />);
    expect(screen.getByTestId('inspector').getAttribute('data-src')).toBe(`/api/captain/sessions/${selectedId}`);
    expect(screen.getByTestId('inspector').getAttribute('data-follow')).toBe('undefined');

    rerender(<SessionsDetailPane selectedId={selectedId} query={{ data: { sessions: [listed], errors: [] }, error: null }} {...actions} />);
    expect(screen.getByText(listed.title)).toBeTruthy();
    expect(screen.queryByTestId('inspector')).toBeNull();
  });

  it('loads a direct link before the list query resolves', () => {
    renderSessions(<SessionsDetailPane selectedId={selectedId} query={{ data: undefined, error: null }} {...actions} />);
    expect(screen.getByTestId('inspector').getAttribute('data-src')).toBe(`/api/captain/sessions/${selectedId}`);
  });

  it('selects the same desktop row and detail using the ID returned by Captain', async () => {
    const alias = 'provider-id';
    const resolve = vi.fn(async () => Response.json({ id: listed.id }));
    vi.stubGlobal('fetch', resolve);
    const query = { data: { sessions: [listed], errors: [] }, error: null };
    renderSessions(<>
      <SessionsSidebar query={query} selectedId={alias} scopeProject="" onSelect={vi.fn()} />
      <SessionsDetailPane query={query} selectedId={alias} {...actions} />
    </>);

    expect(await screen.findByText(listed.title)).toBeTruthy();
    expect(screen.getByTestId('selected-row').textContent).toBe(listed.id);
    expect(resolve.mock.calls).toEqual([[`/api/captain/sessions/${alias}?view=resume`, expect.any(Object)]]);
  });

  it('shows Captain’s ambiguity error without selecting a listed row', async () => {
    const alias = 'shared-provider-id';
    vi.stubGlobal('fetch', vi.fn(async () => Response.json({ error: 'session id is ambiguous' }, { status: 409 })));
    const query = { data: { sessions: [{ ...listed, providerSessionId: alias }], errors: [] }, error: null };
    renderSessions(<SessionsDetailPane query={query} selectedId={alias} {...actions} />);

    expect((await screen.findByRole('alert')).textContent).toContain('session id is ambiguous');
    expect(screen.queryByText(listed.title)).toBeNull();
  });
});
