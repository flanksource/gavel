import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { renderHook, waitFor } from '@testing-library/react';
import type { PropsWithChildren } from 'react';
import { afterEach, expect, it, vi } from 'vitest';
import { useAgentSessions } from './sessionQueries';

const streams = vi.hoisted(() => [] as string[]);

vi.mock('../../eventHub', () => ({
  openEventStream: (url: string) => {
    streams.push(url);
    return { addEventListener: () => {}, removeEventListener: () => {}, close: () => {}, onerror: null };
  },
}));

afterEach(() => {
  streams.length = 0;
  vi.unstubAllGlobals();
});

it('follows session changes beside the list they continue, from its cursor', async () => {
  const fetchMock = vi.fn(async () => new Response(JSON.stringify({ sessions: [], errors: [] }), {
    status: 200, headers: { 'Content-Type': 'application/json', 'X-Change-Cursor': 'checkpoint' },
  }));
  vi.stubGlobal('fetch', fetchMock);
  const client = new QueryClient({ defaultOptions: { queries: { retry: false } } });
  const wrapper = ({ children }: PropsWithChildren) => <QueryClientProvider client={client}>{children}</QueryClientProvider>;
  renderHook(() => useAgentSessions({ enabled: true }), { wrapper });

  await waitFor(() => expect(streams).toEqual(['/api/v1/sessions/changes?after=checkpoint']));
  expect(fetchMock).toHaveBeenCalledWith('/api/v1/sessions', expect.anything());
});
