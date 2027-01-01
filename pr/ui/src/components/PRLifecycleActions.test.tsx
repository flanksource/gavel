import type { ReactNode } from 'react';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { fireEvent, render, screen, waitFor } from '@testing-library/react';
import { afterEach, expect, it, vi } from 'vitest';
import { PRLifecycleActions } from './PRLifecycleActions';
import { setAuthMode } from '../query';
import type { PRItem } from '../types';

vi.mock('@flanksource/clicky-ui/components', () => ({ Button: ({ children, ...props }: { children: ReactNode }) => <button {...props}>{children}</button> }));
afterEach(() => {
  vi.unstubAllGlobals();
  setAuthMode('none');
});

it('refreshes once and retires the preview when hosted history reports a completed run', async () => {
  setAuthMode('clerk');
  const snapshot = vi.fn(() => Response.json({
    actions: [{ step: { name: 'review' }, event: { id: 'update', type: 'pr.update' } }],
    runs: [],
  }));
  vi.stubGlobal('fetch', vi.fn(async (url: string, init?: RequestInit) => {
    if (init?.method === 'POST') return Response.json({ model: 'reviewer', readOnly: true, spec: { user: 'Review' }, specHash: 'preview' });
    if (url.includes('history=1')) return Response.json({ runs: [{ id: 'external', state: 'completed', specProfile: 'review' }] });
    return snapshot();
  }));
  const client = new QueryClient({ defaultOptions: { queries: { retry: false } } });
  render(<QueryClientProvider client={client}><PRLifecycleActions pr={{ repo: 'acme/cli', number: 7 } as PRItem} projects={[]} /></QueryClientProvider>);
  const toggle = screen.getByText('Lifecycle actions');
  fireEvent.click(toggle);
  fireEvent.click(await screen.findByRole('button', { name: 'Preview: Review current changes' }));
  expect(await screen.findByRole('button', { name: 'Start review' })).toBeTruthy();
  fireEvent.click(toggle);
  await waitFor(() => expect(screen.queryByText('Start review')).toBeNull());
  fireEvent.click(toggle);
  await waitFor(() => expect(snapshot).toHaveBeenCalledTimes(2));
  await waitFor(() => expect(screen.getByText('Preview').closest('button')?.disabled).toBe(false));
  expect(screen.queryByText('Start review')).toBeNull();
});

it('replaces a pending context request when history reports a completed run', async () => {
  setAuthMode('clerk');
  const completed = { runs: [{ id: 'external', state: 'completed', specProfile: 'review' }], actions: [] };
  const snapshot = vi.fn<() => Promise<Response>>()
    .mockResolvedValueOnce(Response.json({ runs: [], actions: [] }))
    .mockImplementationOnce(() => new Promise(() => {}))
    .mockResolvedValueOnce(Response.json(completed));
  vi.stubGlobal('fetch', vi.fn(async (url: string) => url.includes('history=1') ? Response.json(completed) : snapshot()));
  const client = new QueryClient({ defaultOptions: { queries: { retry: false } } });
  render(<QueryClientProvider client={client}><PRLifecycleActions pr={{ repo: 'acme/cli', number: 7 } as PRItem} projects={[]} /></QueryClientProvider>);
  fireEvent.click(screen.getByText('Lifecycle actions'));
  const refresh = await screen.findByRole('button', { name: 'Refresh lifecycle context' });
  await waitFor(() => expect(refresh).toHaveProperty('disabled', false));
  fireEvent.click(refresh);
  await waitFor(() => expect(snapshot).toHaveBeenCalledTimes(2));
  void client.refetchQueries({ queryKey: ['pr-lifecycle-history'] });
  await waitFor(() => expect(client.getQueriesData({ queryKey: ['pr-lifecycle'] })[0]?.[1]).toEqual(completed));
});

it('loads only when opened and carries the preview identity into manual kickoff', async () => {
  const calls: Array<{ url: string; body?: Record<string, unknown> }> = [];
  vi.stubGlobal('fetch', vi.fn(async (url: string, init?: RequestInit) => {
    const body = init?.body ? JSON.parse(String(init.body)) as Record<string, unknown> : undefined;
    calls.push({ url, body });
    if (body?.operation === 'preview') return Response.json({ spec: { prompt: 'Inspect the diff' }, specHash: 'spec-a' });
    return Response.json({ headSha: 'head-a', definition: 'definition-a', actions: [{ step: { name: 'review' }, event: { id: 'update:head-a', type: 'pr.update', body: '', author: '' }, reason: 'true' }], runs: [] });
  }));
  const client = new QueryClient({ defaultOptions: { queries: { retry: false } } });
  render(<QueryClientProvider client={client}><PRLifecycleActions pr={{ repo: 'acme/cli', number: 7 } as PRItem} projects={[{ name: 'cli', dir: '/work/cli', repos: ['acme/cli'] }]} /></QueryClientProvider>);
  expect(calls).toHaveLength(0);
  fireEvent.click(screen.getByText('Lifecycle actions'));
  fireEvent.click(await screen.findByRole('button', { name: 'Preview review' }));
  fireEvent.click(await screen.findByRole('button', { name: 'Start review' }));
  await waitFor(() => expect(calls.some(call => call.body?.operation === 'start')).toBe(true));
  expect(calls.find(call => call.body?.operation === 'start')?.body).toEqual({ operation: 'start', headSha: 'head-a', definition: 'definition-a', step: 'review', eventId: 'update:head-a', specHash: 'spec-a' });
});

it('refreshes the hosted snapshot once when history confirms cancellation', async () => {
  setAuthMode('clerk');
  const calls: string[] = [];
  vi.stubGlobal('fetch', vi.fn(async (url: string, init?: RequestInit) => {
    const history = url.includes('history=1');
    const cancel = init?.method === 'POST';
    calls.push(cancel ? 'cancel' : history ? 'history' : 'snapshot');
    if (cancel) return Response.json({});
    const state = calls.includes('cancel') ? 'cancelled' : 'running';
    const runs = [{ id: 'run-a', specProfile: 'review', canControl: true, state }];
    return Response.json(history ? { runs } : { runs, actions: [], headSha: 'head-a', definition: 'review' });
  }));
  const client = new QueryClient({ defaultOptions: { queries: { retry: false } } });
  render(<QueryClientProvider client={client}><PRLifecycleActions pr={{ repo: 'acme/cli', number: 7 } as PRItem} projects={[]} /></QueryClientProvider>);
  fireEvent.click(screen.getByText('Lifecycle actions'));
  fireEvent.click(await screen.findByRole('button', { name: 'Cancel run' }));
  await screen.findByText('PR review · cancelled');
  expect(calls).toEqual(['snapshot', 'cancel', 'history', 'snapshot']);
});
