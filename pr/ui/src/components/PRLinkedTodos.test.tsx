import { act, render, screen, waitFor, within } from '@testing-library/react';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import type { PRLinkedTodo } from '../types';
import { PRLinkedTodos } from './PRLinkedTodos';
import { queryTestWrapper } from './todos/queryTestWrapper';

const PR_URL = 'https://github.com/acme/ledger/pull/42';
const SESSION_ID = '2bb92956-bffb-4d29-a71e-62a7c57e15f3';

const linked: PRLinkedTodo[] = [
  {
    id: 'full-1', shortId: 'ab12', title: 'Fix ledger rounding', status: 'in_progress', priority: 'high', relation: 'implements', source: 'manual', sessionId: SESSION_ID,
    runtime: { provider: 'anthropic', model: 'claude-sonnet-4-5-20250929', effort: 'high' },
  },
  { id: 'full-2', shortId: 'cd34', title: 'Audit precision', status: 'completed', priority: 'low', relation: 'related', source: 'triage' },
];

let response: () => Promise<Response>;
let fetchMock: ReturnType<typeof vi.fn>;

function json(body: unknown, status = 200) {
  return Promise.resolve({ ok: status < 400, status, json: async () => body, text: async () => JSON.stringify(body), clone() { return this; } } as unknown as Response);
}

async function renderLinked() {
  const view = render(<PRLinkedTodos prUrl={PR_URL} />, { wrapper: queryTestWrapper() });
  await waitFor(() => expect(fetchMock).toHaveBeenCalled());
  await act(async () => { await new Promise(resolve => setTimeout(resolve, 0)); });
  return view;
}

beforeEach(() => {
  response = () => json(linked);
  fetchMock = vi.fn(() => response());
  vi.stubGlobal('fetch', fetchMock);
});

afterEach(() => {
  vi.unstubAllGlobals();
});

describe('PRLinkedTodos', () => {
  it('renders cached links and removals without another request', () => {
    const view = render(<PRLinkedTodos prUrl={PR_URL} linkedTodos={linked} />, { wrapper: queryTestWrapper() });
    expect(screen.getByText('Audit precision')).toBeTruthy();
    view.rerender(<PRLinkedTodos prUrl={PR_URL} linkedTodos={[]} />);
    expect(view.container.textContent).toBe('');
    expect(fetchMock).not.toHaveBeenCalled();
  });

  it('asks /api/prs/todos for the PR by URL', async () => {
    await renderLinked();

    const url = new URL(String(fetchMock.mock.calls[0]![0]), 'http://x');
    expect(url.pathname).toBe('/api/prs/todos');
    expect(Object.fromEntries(url.searchParams)).toEqual({ url: PR_URL });
  });

  it('links a todo that has run to its session, keeping its id linked to the todo', async () => {
    await renderLinked();

    expect(screen.getByRole('link', { name: 'Fix ledger rounding' }).getAttribute('href')).toBe(`/sessions/${SESSION_ID}`);
    expect(screen.getByRole('link', { name: 'ab12' }).getAttribute('href')).toBe('/todos/ab12');
  });

  it('lists each linked todo with its status, relation, and a never-run todo linked to its route', async () => {
    await renderLinked();

    const section = screen.getByRole('heading', { name: 'Linked TODOs' }).closest('section')!;
    expect(screen.getByRole('link', { name: 'Audit precision' }).getAttribute('href')).toBe('/todos/cd34');
    const rows = within(section).getAllByRole('listitem');
    expect(rows).toHaveLength(2);
    expect(within(rows[0]!).queryByText('implements')).toBeNull();
    expect(within(rows[0]!).getByRole('img', { name: 'in progress' })).toBeTruthy();
    expect(within(rows[1]!).getByText('related')).toBeTruthy();
    expect(within(rows[1]!).getByText('triage')).toBeTruthy();
    expect(within(rows[1]!).getByRole('img', { name: 'completed' })).toBeTruthy();
  });

  it('names the agent of the latest run by provider icon, short model and effort icon', async () => {
    await renderLinked();

    const [ran, never] = within(screen.getByRole('list')).getAllByRole('listitem');
    const runtime = within(ran!).getByTitle('anthropic · claude-sonnet-4-5-20250929 · effort high');
    expect(runtime.textContent).toBe('sonnet-4.5');
    expect(within(runtime).getByLabelText('anthropic')).toBeTruthy();
    expect(within(runtime).getByLabelText('Effort high')).toBeTruthy();
    expect(within(never!).queryByTitle(/effort/)).toBeNull();
  });

  it('renders nothing for a PR with no linked todos', async () => {
    response = () => json([]);
    const { container } = await renderLinked();

    expect(container.textContent).toBe('');
  });

  it('reports a failed lookup instead of pretending there are no links', async () => {
    response = () => json({ error: 'database disabled' }, 500);
    await renderLinked();

    expect(screen.getByText(/Failed to load todos linked to .*database disabled/)).toBeTruthy();
  });
});
