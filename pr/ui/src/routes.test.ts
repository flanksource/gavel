import { describe, expect, it } from 'vitest';
import { buildRoute, emptyRouteState, parseRoute } from './routes';

describe('comments routes', () => {
  it('restores a thread, project scope and include/exclude inbox filters after a reload', () => {
    const location = new URL('http://localhost:9092/comments?project=My+project&thread=thread-1&q=retry+logic&status=resolved%2C-closed&phase=awaiting_outcome&author=-ada&kind=file%2Cimage&projects=-API&unread=true&review=true');
    const route = parseRoute(location as unknown as Location);
    expect(route).toMatchObject({ tab: 'comments', selectedPath: 'thread-1', scopeProject: 'My project', commentFilters: {
      q: 'retry logic', status: { resolved: 'include', closed: 'exclude' }, phase: { awaiting_outcome: 'include' },
      author: { ada: 'exclude' }, kind: { file: 'include', image: 'include' }, project: { API: 'exclude' }, unread: true, review: true,
    } });
    expect(buildRoute(route)).toBe(location.pathname + location.search);
  });
});

describe('dashboard project scope routes', () => {
  it('round-trips the selected project on the todos route', () => {
    const parsed = parseRoute(new URL('http://localhost:9092/todos?project=Clicky%20UI') as unknown as Location);

    expect(parsed.scopeProject).toBe('Clicky UI');
    expect(buildRoute(parsed)).toBe('/todos?project=Clicky+UI');
  });

  it('keeps the selected project alongside pull request filters', () => {
    const parsed = parseRoute(new URL('http://localhost:9092/prs?project=gavel&state=open') as unknown as Location);

    expect(parsed.scopeProject).toBe('gavel');
    expect(buildRoute(parsed)).toBe('/prs?project=gavel&state=open');
  });
});

describe('runners route', () => {
  it('is a top-level tab of its own', () => {
    const parsed = parseRoute(new URL('http://localhost:9092/runners') as unknown as Location);

    expect(parsed).toEqual({ ...emptyRouteState(), tab: 'runners' });
    expect(buildRoute(parsed)).toBe('/runners');
  });
});

describe('project routes', () => {
  it('round-trips a selected project as a dedicated top-level tab', () => {
    const location = new URL('http://localhost:9092/projects/Clicky%20UI');

    const parsed = parseRoute(location as unknown as Location);

    expect(parsed).toEqual({
      ...emptyRouteState(),
      tab: 'projects',
      selectedPath: 'Clicky UI',
    });
    expect(buildRoute(parsed)).toBe('/projects/Clicky%20UI');
  });

  it('round-trips the selected project diff as a query parameter', () => {
    const location = new URL('http://localhost:9092/projects/gavel?diff=pr%2Fui%2Fsrc');

    const parsed = parseRoute(location as unknown as Location);

    expect(parsed.projectDiffPath).toBe('pr/ui/src');
    expect(buildRoute(parsed)).toBe('/projects/gavel?diff=pr%2Fui%2Fsrc');
  });

  it('round-trips independent project history and result options with a diff', () => {
    const location = new URL('http://localhost:9092/projects/gavel?diff=pr%2Fui%2Fsrc&history=true&results=true');

    const parsed = parseRoute(location as unknown as Location);

    expect(parsed.projectHistory).toBe(true);
    expect(parsed.projectResults).toBe(true);
    expect(buildRoute(parsed)).toBe('/projects/gavel?diff=pr%2Fui%2Fsrc&history=true&results=true');
  });

  it('round-trips a historical project run and drops the diff selection', () => {
    const location = new URL('http://localhost:9092/projects/Clicky%20UI/runs/run-2026-07-21T10-59-33Z?diff=src&results=true');

    const parsed = parseRoute(location as unknown as Location);

    expect(parsed).toEqual({
      ...emptyRouteState(),
      tab: 'projects',
      selectedPath: 'Clicky UI',
      projectRunId: 'run-2026-07-21T10-59-33Z',
      projectHistory: true,
      projectResults: true,
    });
    expect(buildRoute(parsed)).toBe('/projects/Clicky%20UI/runs/run-2026-07-21T10-59-33Z?results=true');
  });
});

describe('project ref routes', () => {
  const parse = (url: string) => parseRoute(new URL(`http://localhost:9092${url}`) as unknown as Location);

  it.each([
    ['a worktree', '/projects/gavel?ref=wt%3A%2Fwork%2Fgavel-feat', 'wt:/work/gavel-feat'],
    ['a branch', '/projects/gavel?ref=br%3Afeat%2Fx', 'br:feat/x'],
  ])('round-trips %s selection in the ref query parameter', (_label, url, ref) => {
    const parsed = parse(url);

    expect(parsed.projectRef).toBe(ref);
    expect(buildRoute(parsed)).toBe(url);
  });

  it('keeps the ref alongside the diff selection', () => {
    const parsed = parse('/projects/gavel?diff=src&ref=br%3Afeat');

    expect(parsed.projectDiffPath).toBe('src');
    expect(parsed.projectRef).toBe('br:feat');
    expect(buildRoute(parsed)).toBe('/projects/gavel?diff=src&ref=br%3Afeat');
  });

  it.each([
    ['an unknown prefix', '/projects/gavel?ref=tag%3Av1'],
    ['an empty target', '/projects/gavel?ref=wt%3A'],
    ['a bare value', '/projects/gavel?ref=main'],
    ['a non-project tab', '/todos/todo-1?ref=br%3Afeat'],
    ['a historical run', '/projects/gavel/runs/run-1?ref=br%3Afeat'],
  ])('ignores the ref for %s', (_label, url) => {
    expect(parse(url).projectRef).toBe('');
  });
});

describe('session routes', () => {
  it('round-trips a selected session id with its scope project', () => {
    const sessionId = '0199f0aa-0000-7000-8000-00000000c0de';
    const parsed = parseRoute(new URL(`http://localhost:9092/sessions/${sessionId}?project=gavel`) as unknown as Location);

    expect(parsed).toEqual({ ...emptyRouteState(), tab: 'sessions', selectedPath: sessionId, scopeProject: 'gavel' });
    expect(buildRoute(parsed)).toBe(`/sessions/${sessionId}?project=gavel`);
  });
});

describe('prompt routes', () => {
  it('round-trips a selected prompt with its scope project', () => {
    const location = new URL('http://localhost:9092/prompts/commit.message?project=Clicky%20UI');

    const parsed = parseRoute(location as unknown as Location);

    expect(parsed).toEqual({
      ...emptyRouteState(),
      tab: 'prompts',
      selectedPath: 'commit.message',
      scopeProject: 'Clicky UI',
    });
    expect(buildRoute(parsed)).toBe('/prompts/commit.message?project=Clicky+UI');
  });

  it('keeps the prompts table at the global scope without a query', () => {
    const parsed = parseRoute(new URL('http://localhost:9092/prompts') as unknown as Location);

    expect(parsed).toEqual({ ...emptyRouteState(), tab: 'prompts' });
    expect(buildRoute(parsed)).toBe('/prompts');
  });

  it('treats the project query as dashboard scope on every tab', () => {
    const parsed = parseRoute(new URL('http://localhost:9092/todos?project=x') as unknown as Location);

    expect(parsed.scopeProject).toBe('x');
  });
});

describe('task routes', () => {
  it.each([
    ['/tasks/run-123?from=now-7d&to=now', { from: 'now-7d', to: 'now' }],
    ['/tasks?from=', { from: '', to: '' }],
    ['/tasks?to=2026-11-18T12%3A00%3A00Z', { from: '', to: '2026-11-18T12:00:00Z' }],
  ])('round-trips the time range on %s', (url, range) => {
    const parsed = parseRoute(new URL(`http://localhost:9092${url}`) as unknown as Location);

    expect(parsed.taskTimeRange).toEqual(range);
    expect(buildRoute(parsed)).toBe(url);
  });

  it('round-trips a selected task generation', () => {
    const location = new URL('http://localhost:9092/tasks/run-123');

    const parsed = parseRoute(location as unknown as Location);

    expect(parsed).toEqual({
      ...emptyRouteState(),
      tab: 'tasks',
      selectedPath: 'run-123',
    });
    expect(buildRoute(parsed)).toBe('/tasks/run-123');
  });
});

describe('sandbox run routes', () => {
  it('round-trips a selected run', () => {
    const parsed = parseRoute(new URL('http://localhost:9092/runs/0199f0aa-0000-7000-8000-00000000c0de') as unknown as Location);

    expect(parsed).toEqual({ ...emptyRouteState(), tab: 'runs', selectedPath: '0199f0aa-0000-7000-8000-00000000c0de' });
    expect(buildRoute(parsed)).toBe('/runs/0199f0aa-0000-7000-8000-00000000c0de');
  });
});

describe('platform dashboard route', () => {
  it('round-trips the platform tab', () => {
    const parsed = parseRoute(new URL('http://localhost:9092/platform') as unknown as Location);

    expect(parsed).toEqual({ ...emptyRouteState(), tab: 'platform' });
    expect(buildRoute(parsed)).toBe('/platform');
  });

  it('round-trips one organization of the platform dashboard', () => {
    const parsed = parseRoute(new URL('http://localhost:9092/platform/0199f0aa-0000-7000-8000-00000000c0de') as unknown as Location);

    expect(parsed).toEqual({ ...emptyRouteState(), tab: 'platform', selectedPath: '0199f0aa-0000-7000-8000-00000000c0de' });
    expect(buildRoute(parsed)).toBe('/platform/0199f0aa-0000-7000-8000-00000000c0de');
  });
});

describe('organization settings route', () => {
  it('round-trips the organization settings page', () => {
    const parsed = parseRoute(new URL('http://localhost:9092/settings') as unknown as Location);

    expect(parsed).toEqual({ ...emptyRouteState(), tab: 'settings' });
    expect(buildRoute(parsed)).toBe('/settings');
  });

  it('round-trips a section of the organization settings, which Clerk routes within', () => {
    const parsed = parseRoute(new URL('http://localhost:9092/settings/connections') as unknown as Location);

    expect(parsed).toEqual({ ...emptyRouteState(), tab: 'settings', selectedPath: 'connections' });
    expect(buildRoute(parsed)).toBe('/settings/connections');
  });
});

describe('todo detail view routes', () => {
  const parse = (url: string) => parseRoute(new URL(`http://localhost:9092${url}`) as unknown as Location);

  it('round-trips the detail tab, inspector tab, and selected attempts of a todo', () => {
    const url = '/todos/todo-7?tab=session&sessionTab=costs&sessions=run-a%2Crun-b';

    const parsed = parse(url);

    expect(parsed).toEqual({
      ...emptyRouteState(),
      tab: 'todos',
      selectedPath: 'todo-7',
      todoView: { tab: 'session', sessionTab: 'costs', sessionIds: ['run-a', 'run-b'] },
    });
    expect(buildRoute(parsed)).toBe(url);
  });

  it('keeps a slash-containing ref in the path and the view in the query', () => {
    const parsed = parse('/todos/pkg/file.go/todo-3?tab=plan');

    expect(parsed.selectedPath).toBe('pkg/file.go/todo-3');
    expect(parsed.todoView).toEqual({ tab: 'plan' });
    expect(buildRoute(parsed)).toBe('/todos/pkg/file.go/todo-3?tab=plan');
  });

  it('leaves the default view out of the URL', () => {
    expect(buildRoute({ ...emptyRouteState(), tab: 'todos', selectedPath: 'todo-7' })).toBe('/todos/todo-7');
  });

  it('ignores unknown tab names', () => {
    expect(parse('/todos/todo-7?tab=bogus&sessionTab=nope').todoView).toEqual({});
  });

  it('drops the view when no todo is selected', () => {
    const parsed = parse('/todos?tab=session');

    expect(parsed.todoView).toEqual({});
    expect(buildRoute({ ...parsed, todoView: { tab: 'session' } })).toBe('/todos');
  });
});
