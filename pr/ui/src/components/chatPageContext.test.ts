import { describe, expect, it } from 'vitest';
import type { PRItem, Project } from '../types';
import type { TodoItem } from '../types/todos';
import type { RouteState } from '../routes';
import { chatPageContextItems, type ChatPageContextInput } from './chatPageContext';

const project: Project = { name: 'acme-api', short: 'api', dir: '/work/acme-api', repos: ['acme/api'] };

const pr = {
  number: 42,
  title: 'Fix the retry loop',
  author: 'dev',
  repo: 'acme/api',
  source: 'fix/retry',
  target: 'main',
  state: 'open',
  isDraft: false,
  url: 'https://example.com/acme/api/pull/42',
  updatedAt: '2026-12-01T00:00:00Z',
} as PRItem;

const todo: TodoItem = {
  ref: 'retry-loop',
  id: '0b6f9c1e-1111-4222-8333-944455556666',
  shortId: '0b6f9c1e',
  title: 'Make retries bounded',
  status: 'pending',
  priority: 'high',
} as TodoItem;

function input(route: Partial<ChatPageContextInput['route']>, rest: Partial<Omit<ChatPageContextInput, 'route'>> = {}): ChatPageContextInput {
  const base: Pick<RouteState, 'tab' | 'selectedPath' | 'scopeProject' | 'projectRef'> = { tab: 'prs', selectedPath: '', scopeProject: '', projectRef: '' };
  return { route: { ...base, ...route }, pr: null, todos: [], projects: [project], ...rest };
}

const projectItem = (fields: Record<string, string>) => ({
  id: 'entity:project:api',
  type: 'project',
  label: 'acme-api',
  fields,
  payload: { surfaceKey: 'project', id: 'api', record: project },
});

describe('chatPageContextItems', () => {
  it('attaches nothing on an unscoped list page', () => {
    expect(chatPageContextItems(input({ tab: 'todos' }))).toEqual([]);
  });

  it('attaches the scoped project on a list page', () => {
    expect(chatPageContextItems(input({ tab: 'todos', scopeProject: 'acme-api' }))).toEqual([projectItem({ dir: '/work/acme-api' })]);
  });

  it('attaches the selected PR ahead of the scoped project', () => {
    expect(chatPageContextItems(input({ tab: 'prs', selectedPath: 'acme/api/42', scopeProject: 'acme-api' }, { pr }))).toEqual([
      {
        id: 'pr:acme/api#42',
        type: 'pr',
        label: 'Fix the retry loop',
        fields: { repo: 'acme/api', number: '42', branch: 'fix/retry → main', state: 'open' },
        payload: { repo: 'acme/api', number: 42, url: 'https://example.com/acme/api/pull/42' },
      },
      projectItem({ dir: '/work/acme-api' }),
    ]);
  });

  it('attaches the selected project with its worktree ref, by its entity id', () => {
    expect(chatPageContextItems(input({ tab: 'projects', selectedPath: 'acme-api', projectRef: 'br:feature' }))).toEqual([
      projectItem({ dir: '/work/acme-api', ref: 'br:feature' }),
    ]);
  });

  it('attaches the selected TODO by its entity (short) id, titled from the loaded list', () => {
    expect(chatPageContextItems(input({ tab: 'todos', selectedPath: todo.id! }, { todos: [todo] }))).toEqual([
      {
        id: 'entity:todo:0b6f9c1e',
        type: 'todo',
        label: 'Make retries bounded',
        fields: { status: 'pending', priority: 'high', ref: 'retry-loop' },
        payload: { surfaceKey: 'todo', id: '0b6f9c1e', record: todo },
      },
    ]);
  });

  it('falls back to the route ref for a TODO that is not loaded yet', () => {
    expect(chatPageContextItems(input({ tab: 'todos', selectedPath: 'unloaded' }))).toEqual([
      { id: 'entity:todo:unloaded', type: 'todo', label: 'unloaded', fields: {}, payload: { surfaceKey: 'todo', id: 'unloaded' } },
    ]);
  });

  it('attaches nothing for the new-TODO route', () => {
    expect(chatPageContextItems(input({ tab: 'todos', selectedPath: 'new' }))).toEqual([]);
  });

  it.each([
    ['comments', 'entity:comments:c0ffee00-aaaa', 'comments', 'Comment c0ffee00'],
    ['sessions', 'session:c0ffee00-aaaa', 'session', 'Session c0ffee00'],
  ] as const)('attaches the selected %s record', (tab, id, type, label) => {
    const [item] = chatPageContextItems(input({ tab, selectedPath: 'c0ffee00-aaaa' }));
    expect({ id: item?.id, type: item?.type, label: item?.label }).toEqual({ id, type, label });
  });
});
