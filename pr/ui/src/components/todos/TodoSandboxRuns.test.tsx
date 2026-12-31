// Tests the todo detail's Sandbox tab: the todo's own sandbox runs, newest first, each with what
// happened to its environment.
import { render, screen, waitFor, within } from '@testing-library/react';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { queryTestWrapper } from './queryTestWrapper';
import { TodoSandboxRuns } from './TodoSandboxRuns';
import type { SandboxRun } from '../RunsView';

const run: SandboxRun = {
  id: 'run-1', kind: 'agent', status: 'succeeded', backend: 'substrate', hasLog: true, todoId: 'todo-1',
  createdAt: '2026-10-22T10:00:00Z', startedAt: '2026-10-22T10:00:05Z', finishedAt: '2026-10-22T10:09:00Z', spec: { step: 'implement' },
  events: [
    { id: '1', at: '2026-10-22T10:00:00Z', source: 'gavel', kind: 'queued', message: 'queued' },
    { id: '2', at: '2026-10-22T10:00:01Z', source: 'gavel', kind: 'created', message: 'created environment gavel-run-1', data: { environment: 'gavel-run-1' } },
    { id: '3', at: '2026-10-22T10:09:00Z', source: 'gavel', kind: 'deleted', message: 'deleted environment gavel-run-1', data: { environment: 'gavel-run-1' } },
  ],
};

let fetchMock: ReturnType<typeof vi.fn>;

beforeEach(() => {
  fetchMock = vi.fn((input: RequestInfo | URL) => {
    const url = String(input);
    if (url === '/api/sandbox-runs?todo=todo-1') return Promise.resolve(new Response(JSON.stringify([run]), { status: 200 }));
    if (url === '/api/sandbox-runs?todo=todo-2') return Promise.resolve(new Response('[]', { status: 200 }));
    throw new Error(`unexpected fetch ${url}`);
  });
  vi.stubGlobal('fetch', fetchMock);
});

afterEach(() => {
  vi.unstubAllGlobals();
});

describe('TodoSandboxRuns', () => {
  it('lists the todo\'s sandbox runs with what happened to each one\'s environment', async () => {
    render(<TodoSandboxRuns todoId="todo-1" />, { wrapper: queryTestWrapper() });

    const item = await screen.findByRole('listitem', { name: 'Agent run implement' });
    expect(item.textContent).toContain('succeeded');
    const chain = within(item).getByRole('list', { name: 'Run events' });
    expect(within(chain).getAllByRole('button').map(button => button.textContent)).toEqual(['queued', 'created', 'deleted']);
  });

  it('says when the todo has run nothing in a sandbox', async () => {
    render(<TodoSandboxRuns todoId="todo-2" />, { wrapper: queryTestWrapper() });

    await waitFor(() => expect(screen.getByText('This todo has no sandbox runs yet.')).toBeTruthy());
  });
});
