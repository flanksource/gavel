import { isSessionInspectorTab, type SessionInspectorTab } from '@flanksource/clicky-ui/ai';
import type { PRItem } from './types';
import { emptyFilters, type Filters, type FilterMode } from './components/FilterBar';
import { isProjectRefParam } from './projectRef';
import { isTodoDetailTab, type TodoDetailTabKey } from './components/todos/TodoDetailTabs';
import { EMPTY_INBOX_FILTERS, type InboxFilters } from '@flanksource/clicky-ui/comments/gavel';

export type ExportFormat = 'json' | 'md';

// Tab is the top-level view, encoded as the first path segment. PRs, projects,
// todos, sessions, tasks, prompts and sandbox runs carry their selection in the path;
// PR facets and the task time range are encoded in the query. The platform tab is the hosted
// platform dashboard; its selection is the organization it shows alone. Settings is a hosted
// organization's settings page, opened from the organization menu rather than the tab bar; its
// selection is the section Clerk shows.
export type Tab = 'prs' | 'projects' | 'processes' | 'todos' | 'comments' | 'sessions' | 'activity' | 'tasks' | 'prompts' | 'runners' | 'runs' | 'platform' | 'settings';

const SPA_TABS: readonly Tab[] = ['projects', 'processes', 'todos', 'comments', 'sessions', 'activity', 'tasks', 'prompts', 'runners', 'runs', 'platform', 'settings'];
// The comment inbox's include/exclude facets and their query params. Its
// project facet is `projects`: `project` is the dashboard-wide scope.
const commentFacetParams = [['status', 'status'], ['phase', 'phase'], ['author', 'author'], ['kind', 'kind'], ['project', 'projects']] as const;
export type CommentFilters = InboxFilters;
export const emptyCommentFilters: CommentFilters = EMPTY_INBOX_FILTERS;

export interface RouteState {
  tab: Tab;
  selectedPath: string;
  // scopeProject is the dashboard-wide project filter encoded as
  // ?project=<name> on every top-level route.
  scopeProject: string;
  projectDiffPath: string;
  projectRunId: string;
  projectHistory: boolean;
  projectResults: boolean;
  // projectRef is the worktree/branch shown in the project detail pane, encoded
  // as ?ref=wt:<path> or ?ref=br:<name>; "" is the main checkout.
  projectRef: string;
  // todoView is what the selected todo's detail pane shows, encoded as
  // ?tab=&sessionTab=&sessions= on /todos/{ref}. Query params, not path
  // segments, because a todo ref may itself contain "/". Unset fields mean the
  // pane's defaults (and are left out of the URL).
  todoView: TodoDetailView;
  taskTimeRange?: { from: string; to: string } | undefined;
  commentFilters?: CommentFilters | undefined;
  filters: Filters;
}

export interface TodoDetailView {
  tab?: TodoDetailTabKey;
  sessionTab?: SessionInspectorTab;
  // Attempt (prompt run) ids selected in the Session tab's inspector.
  sessionIds?: string[];
}

function parseTodoView(params: URLSearchParams): TodoDetailView {
  const tab = params.get('tab') ?? '';
  const sessionTab = params.get('sessionTab') ?? '';
  const sessionIds = splitCSV(params.get('sessions'));
  return {
    ...(isTodoDetailTab(tab) ? { tab } : {}),
    ...(isSessionInspectorTab(sessionTab) ? { sessionTab } : {}),
    ...(sessionIds.length ? { sessionIds } : {}),
  };
}

function setTodoViewParams(params: URLSearchParams, view: TodoDetailView) {
  if (view.tab) params.set('tab', view.tab);
  if (view.sessionTab) params.set('sessionTab', view.sessionTab);
  if (view.sessionIds?.length) params.set('sessions', view.sessionIds.join(','));
}

function splitCSV(value: string | null): string[] {
  if (!value) return [];
  return value.split(',').map(v => v.trim()).filter(Boolean);
}

// Tri-state facets are encoded in the URL as a CSV where excluded keys carry a
// leading "-" (e.g. repos=foo,-bar means include foo, exclude bar).
export function parseFacet(value: string | null): Record<string, FilterMode> {
  const out: Record<string, FilterMode> = {};
  for (const raw of splitCSV(value)) {
    if (raw.startsWith('-')) out[raw.slice(1)] = 'exclude';
    else out[raw] = 'include';
  }
  return out;
}

export function buildFacet(modes: Record<string, FilterMode>): string {
  return Object.entries(modes)
    .map(([k, m]) => (m === 'exclude' ? `-${k}` : k))
    .join(',');
}

export function parseRoute(location: Location): RouteState {
  const trimmed = location.pathname.replace(/^\/+|\/+$/g, '');
  const segments = trimmed ? trimmed.split('/').map(decodeURIComponent) : [];
  const first = segments[0];
  const tab: Tab = SPA_TABS.find(candidate => candidate === first) ?? 'prs';
  let selectedPath = '';
  let projectRunId = '';
  if (tab === 'projects' && segments.length > 1) {
    selectedPath = segments[1];
    if (segments.length === 4 && segments[2] === 'runs') projectRunId = segments[3];
  } else if ((tab === 'prs' || tab === 'todos' || tab === 'sessions' || tab === 'tasks' || tab === 'prompts' || tab === 'runs' || tab === 'platform' || tab === 'settings') && segments.length > 1) {
    selectedPath = segments.slice(1).join('/');
  }

  const params = new URLSearchParams(location.search);
  const scopeProject = params.get('project') ?? '';
  if (tab === 'comments') selectedPath = params.get('thread') ?? '';
  return {
    tab,
    selectedPath,
    scopeProject,
    projectDiffPath: tab === 'projects' && !projectRunId ? params.get('diff') ?? '' : '',
    projectRunId,
    projectHistory: tab === 'projects' && (projectRunId !== '' || params.get('history') === 'true'),
    projectResults: tab === 'projects' && params.get('results') === 'true',
    projectRef: tab === 'projects' && !projectRunId && selectedPath && isProjectRefParam(params.get('ref') ?? '') ? params.get('ref') ?? '' : '',
    todoView: tab === 'todos' && selectedPath ? parseTodoView(params) : {},
    ...(tab === 'comments' ? { commentFilters: {
      ...emptyCommentFilters,
      ...Object.fromEntries(commentFacetParams.map(([key, param]) => [key, parseFacet(params.get(param))])),
      q: params.get('q') ?? '', unread: params.get('unread') === 'true', review: params.get('review') === 'true',
    } } : {}),
    ...(tab === 'tasks' && (params.has('from') || params.has('to'))
      ? { taskTimeRange: { from: params.get('from') ?? '', to: params.get('to') ?? '' } }
      : {}),
    filters: {
      state: parseFacet(params.get('state')),
      checks: parseFacet(params.get('checks')),
      repos: parseFacet(params.get('repos')),
      authors: parseFacet(params.get('authors')),
      age: parseFacet(params.get('age')),
    },
  };
}

export function buildRoute(state: RouteState): string {
  const segments: string[] = [state.tab];
  if (state.tab === 'projects' && state.selectedPath) {
    segments.push(encodeURIComponent(state.selectedPath));
    if (state.projectRunId) segments.push('runs', encodeURIComponent(state.projectRunId));
  } else if ((state.tab === 'prs' || state.tab === 'todos' || state.tab === 'sessions' || state.tab === 'tasks' || state.tab === 'prompts' || state.tab === 'runs' || state.tab === 'platform' || state.tab === 'settings') && state.selectedPath) {
    segments.push(...state.selectedPath.split('/').map(encodeURIComponent));
  }

  // The project scope applies dashboard-wide. PR facets and project detail
  // options remain specific to their owning tabs.
  const params = new URLSearchParams();
  if (state.scopeProject) params.set('project', state.scopeProject);
  if (state.tab === 'prs') {
    const { state: st, checks, repos, authors, age } = state.filters;
    if (Object.keys(st).length) params.set('state', buildFacet(st));
    if (Object.keys(checks).length) params.set('checks', buildFacet(checks));
    if (Object.keys(repos).length) params.set('repos', buildFacet(repos));
    if (Object.keys(authors).length) params.set('authors', buildFacet(authors));
    if (Object.keys(age).length) params.set('age', buildFacet(age));
  } else if (state.tab === 'projects') {
    if (!state.projectRunId && state.projectDiffPath) params.set('diff', state.projectDiffPath);
    if (!state.projectRunId && state.projectHistory) params.set('history', 'true');
    if (state.projectResults) params.set('results', 'true');
    if (!state.projectRunId && state.projectRef) params.set('ref', state.projectRef);
  } else if (state.tab === 'todos' && state.selectedPath) {
    setTodoViewParams(params, state.todoView);
  } else if (state.tab === 'comments') {
    if (state.selectedPath) params.set('thread', state.selectedPath);
    const filters = state.commentFilters ?? emptyCommentFilters;
    if (filters.q) params.set('q', filters.q);
    for (const [key, param] of commentFacetParams) if (Object.keys(filters[key]).length) params.set(param, buildFacet(filters[key]));
    if (filters.unread) params.set('unread', 'true');
    if (filters.review) params.set('review', 'true');
  } else if (state.tab === 'tasks' && state.taskTimeRange) {
    const { from, to } = state.taskTimeRange;
    if (from || !to) params.set('from', from);
    if (to) params.set('to', to);
  }

  const query = params.toString();
  return `/${segments.join('/')}${query ? `?${query}` : ''}`;
}

export function buildExportRoute(state: RouteState, format: ExportFormat): string {
  const route = buildRoute(state);
  const [path, query = ''] = route.split('?', 2);
  return `${path}.${format}${query ? `?${query}` : ''}`;
}

export function annotateRoutePaths(prs: PRItem[]): PRItem[] {
  return prs.map(pr => ({ ...pr, route_path: `${pr.repo}/${pr.number}` }));
}

export function findPRByRoutePath(prs: PRItem[], target: string): PRItem | null {
  if (!target) return null;
  for (const pr of prs) {
    if (pr.route_path === target) return pr;
  }
  return null;
}

export function emptyRouteState(): RouteState {
  return {
    tab: 'prs',
    selectedPath: '',
    scopeProject: '',
    projectDiffPath: '',
    projectRunId: '',
    projectHistory: false,
    projectResults: false,
    projectRef: '',
    todoView: {},
    filters: emptyFilters(),
  };
}
