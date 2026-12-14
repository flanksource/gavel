import { fireEvent, render, screen, within } from '@testing-library/react';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { cacheContextItem, cacheContextQuery, type OpenAPISpec, type OperationsApiClient } from '@flanksource/clicky-ui/rpc';
import { afterEach, describe, expect, it, vi } from 'vitest';
import {
  chatContextCacheResources,
  chatContextSurfaceFilter,
  chatContextTypeConfig,
  createGavelEntityClient,
  GAVEL_ENTITY_OPENAPI_PATH,
  GavelContextPicker,
  prContextSource,
} from './chatContext';
import { todoWindowStart } from './todos/todoWindow';
import type { PRItem } from '../types';

const listOperation = (surface: string) => ({
  operationId: surface,
  'x-clicky': { surface, verb: 'list' as const, scope: 'collection' as const },
  responses: {},
});

// The generated document carries every registered entity; the picker lists
// TODOs, projects and comments.
const entitySpec: OpenAPISpec = {
  openapi: '3.0.0',
  info: { title: 'gavel', version: '1' },
  'x-clicky': {
    surfaces: [
      { key: 'todo', entity: 'todo', title: 'todo' },
      { key: 'project', entity: 'project', title: 'project' },
      { key: 'comments', entity: 'comments', title: 'comments' },
      { key: 'label', entity: 'label', title: 'Labels' },
    ],
  },
  paths: {
    '/api/v1/todo': { get: listOperation('todo') },
    '/api/v1/project': { get: listOperation('project') },
    '/api/v1/comments': { get: listOperation('comments') },
    '/api/v1/label': { get: listOperation('label') },
  },
};

function renderPicker(client: OperationsApiClient) {
  const queryClient = new QueryClient({ defaultOptions: { queries: { retry: false } } });
  render(
    <QueryClientProvider client={queryClient}>
      <GavelContextPicker client={client} items={[]} onAdd={vi.fn()} onAddMany={vi.fn()} />
    </QueryClientProvider>,
  );
}

describe('chat context surfaces', () => {
  it.each([
    ['todo', true],
    ['project', true],
    ['comments', true],
    ['label', false],
    ['toString', false],
  ])('attaching %s is allowed: %s', (key, allowed) => {
    expect(chatContextSurfaceFilter({ key, entity: key, title: key }, {} as never)).toBe(allowed);
  });

  it('gives each attachable surface and page context type an icon for its context chips', () => {
    expect(Object.keys(chatContextTypeConfig).sort()).toEqual(['comments', 'pr', 'project', 'session', 'todo']);
    expect(chatContextTypeConfig.todo?.icon).toBeDefined();
    expect(chatContextTypeConfig.project?.icon).toBeDefined();
  });

  it('links project badges by encoded project name rather than the short entity id', () => {
    expect(chatContextTypeConfig.project?.href?.({
      id: 'entity:project:cap', type: 'project', label: 'Captain UI',
    })).toBe('/projects/Captain%20UI');
  });
});

describe('createGavelEntityClient', () => {
  it('reads the generated entity document rather than the hand-built projects one', async () => {
    const fetchSpy = vi.fn(async (_input: RequestInfo | URL, _init?: RequestInit) => new Response(JSON.stringify(entitySpec), {
      headers: { 'Content-Type': 'application/json' },
    }));

    await createGavelEntityClient(fetchSpy as typeof fetch).getOpenAPISpec();

    expect(fetchSpy).toHaveBeenCalledTimes(1);
    expect(fetchSpy.mock.calls[0]?.[0]).toBe(GAVEL_ENTITY_OPENAPI_PATH);
  });
});

function stubCacheData(rows: unknown[] = [], status = 200) {
  const fetchSpy = vi.fn(async (_input: string) => new Response(status === 200 ? JSON.stringify(rows) : 'listing unavailable', {
    status,
    headers: { 'Content-Type': 'application/json', 'Content-Range': `*/${rows.length}` },
  }));
  vi.stubGlobal('fetch', fetchSpy);
  return fetchSpy;
}

const requested = (input: string) => {
  const url = new URL(input, 'http://localhost');
  return { path: url.pathname, params: Object.fromEntries(url.searchParams) };
};

afterEach(() => vi.unstubAllGlobals());

describe('GavelContextPicker', () => {
  it('scopes its search to TODOs, projects and comments, and searches each in the cache listings', async () => {
    const fetchSpy = stubCacheData();
    const executeCommand = vi.fn();
    renderPicker({ getOpenAPISpec: async () => entitySpec, executeCommand });

    fireEvent.click(screen.getByRole('button', { name: 'Add context' }));

    const scopes = await screen.findByRole('group', { name: 'Scope' });
    expect(await within(scopes).findByRole('button', { name: 'TODOs' })).toBeTruthy();
    expect(within(scopes).getByRole('button', { name: 'Projects' })).toBeTruthy();
    expect(within(scopes).getByRole('button', { name: 'Comments' })).toBeTruthy();
    expect(within(scopes).getByRole('button', { name: 'Pull requests' })).toBeTruthy();
    expect(within(scopes).queryByRole('button', { name: 'Labels' })).toBeNull();
    await vi.waitFor(() => expect(fetchSpy.mock.calls.map(([url]) => requested(url).path).sort()).toEqual([
      '/v1/comments', '/v1/projects', '/v1/prs', '/v1/todos',
    ]));
    expect(executeCommand).not.toHaveBeenCalled();
  });
});

describe('chatContextCacheResources', () => {
  const now = Date.parse('2026-12-12T10:00:00Z');
  const { todo, project, comments } = chatContextCacheResources(now);

  it('searches the visible TODOs of the recent window by title, ref or short id, newest first', () => {
    expect(cacheContextQuery(todo, 'clicky-ui#15', 50)).toEqual({
      hidden: 'is.false',
      updatedAt: `gte.${todoWindowStart(now)}`,
      or: '(title.ilike."*clicky-ui#15*",ref.ilike."*clicky-ui#15*",shortId.ilike."*clicky-ui#15*")',
      order: 'updatedAt.desc',
      limit: '50',
    });
  });

  it('widens the TODO search past the window, still leaving out hidden projects', () => {
    expect(todo.widen?.params).toEqual({ hidden: 'is.false' });
  });

  it.each([
    ['todo', todo, { shortId: '0b6f9c1e', ref: 'clicky-ui#15', title: 'Fix palette', status: 'open', priority: 'high' }, 'entity:todo:0b6f9c1e', 'Fix palette'],
    ['project', project, { name: 'captain', short: 'cap', dir: '/src/captain' }, 'entity:project:cap', 'captain'],
    ['comments', comments, { id: 'c-1', bodyMarkdown: '\n  Rename the flag\nbecause…', status: 'open', path: 'main.go', targetUri: 'file://main.go' }, 'entity:comments:c-1', 'Rename the flag'],
  ] as const)('attaches a cached %s row under its entity id, the one page context uses', (key, resource, row, id, label) => {
    const item = cacheContextItem({ key, entity: key, title: key }, resource as never, row);
    expect([item.id, item.label]).toEqual([id, label]);
  });

  it.each([
    ['a ref naming its issue', 'clicky-ui#15', { status: 'open', ref: 'clicky-ui#15' }],
    ['a ref that is only the TODO id', '9c14bdd3-d85d-484e-bcf6-d928e7788bf1', { status: 'open' }],
  ])('describes a TODO by its status, and by %s only when it adds something', (_name, ref, fields) => {
    const row = { id: '9c14bdd3-d85d-484e-bcf6-d928e7788bf1', shortId: '9c14bdd3', ref, title: 'Fix palette', status: 'open' };
    expect(todo.item(row as never).fields).toEqual(fields);
  });

  it('keeps the comments table out, since its list needs a scope', () => {
    expect([todo.browse, project.browse, comments.browse]).toEqual([undefined, undefined, false]);
  });
});

describe('prContextSource', () => {
  const pr = { number: 7, title: 'Bound the retry loop', repo: 'acme/api', source: 'fix/retry', target: 'main', state: 'open', url: 'https://example.com/7' } as PRItem;

  it('searches the cached pull requests by title, repo, branch or number and attaches them as PR context', async () => {
    const fetchSpy = stubCacheData([pr]);

    const items = await prContextSource.load('7');

    expect(items.map(item => item.id)).toEqual(['pr:acme/api#7']);
    expect(requested(fetchSpy.mock.calls[0]![0])).toEqual({
      path: '/v1/prs',
      params: {
        or: '(title.ilike."*7*",repo.ilike."*7*",source.ilike."*7*",target.ilike."*7*",number.eq.7)',
        order: 'updatedAt.desc',
        limit: '50',
      },
    });
  });

  it('fails loudly when the PR listing fails', async () => {
    stubCacheData([], 503);
    await expect(prContextSource.load('')).rejects.toThrow('prs: 503 listing unavailable');
  });
});
