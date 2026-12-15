// The PR dashboard's root: loads pull requests, projects and todos, and lays out the sidebar list,
// filters and the selected pull request's detail for the desktop, mobile and menu-bar views.
import { lazy, Suspense, useState, useEffect, useEffectEvent, useMemo, useCallback, useRef } from 'react';
import type { PRItem, PRInfo, SearchConfig, Project } from './types';
import { PRList } from './components/PRList';
import { PRInbox } from './components/PRInbox';
import { RepoVisibilityPicker } from './components/RepoVisibilityPicker';
import { ConnectGitHubButton } from './components/GitHubConnect';
import { PRDetailPanel } from './components/PRDetail';
import { FilterBar, emptyFilters, type Filters } from './components/FilterBar';
import { AppShell, Button, SplitButton } from '@flanksource/clicky-ui/components';
import { TaskManager, TaskManagerButton } from '@flanksource/clicky-ui/data';
import { ChatButton } from '@flanksource/clicky-ui/ai';
import { ActivityView } from './components/ActivityView';
import { CommentsDetailPane } from './components/comments/CommentsView';
import { CommentsSidebar } from './components/comments/CommentsSidebar';
import { GitScanContext, type GitScan } from './components/gitScanStatus';
import { useCommentListings } from './components/comments/queries';
import { TodoNewButton, TodoWorkspaceList, TodoDetailPane, TodoFullPane } from './components/TodoView';
import { EmptyPane, dashboardSplit } from './components/DashboardLayout';
import { useWorkspaceTodos } from './components/todos/useWorkspaceTodos';
import { PlanReviewBar, TodoReviewButton, useReviewMode } from './components/todos/PlanReview';
import { useOpenCreateTodo } from './components/todos/CreateTodoDialog';
import { TodoNewPage } from './components/todos/TodoNewPage';
import { StatusIndicator } from './components/StatusIndicator';
import { OrgChooser } from './components/OrgChooser';
import { AddProjectDialog } from './components/AddProjectDialog';
import { SettingsPage, type SettingsScope } from './components/settings/SettingsPage';
import { ProjectDetailPane, ProjectsSidebar } from './components/ProjectsView';
import { HostedProjectPane, HostedProjectsSidebar } from './components/HostedProjectsView';
import { ProcessManager } from './components/ProcessManager';
import { RunsView } from './components/RunsView';
import { OrganizationSettings, settingsPath, settingsSections } from './components/OrganizationSettings';
import { PastDueBanner, usePastDuePlan } from './components/billing/PastDueBanner';
import { SidebarTheme, ThemeToggle } from './components/ThemeToggle';
import { UserMenu, WorkspaceSwitcher } from './components/UserMenu';
import { githubScopeVisible, hostControlsVisible, tabFor, visibleTabs } from './hostedUI';
import { currentAuthMode } from './query';
import { meQuery } from './components/oneShotQueries';
import { useQuery } from '@tanstack/react-query';
import { CommandPalette, SearchTrigger } from './components/CommandPalette';
import { chatPageContextItems } from './components/chatPageContext';
import { flattenTodos, type TodoEntry } from './components/todos/todoGroup';
import { computeCounts, collectRepos, collectAuthors, filterPRs, prsAwaitingFirstFetch } from './utils';
import { useCopyFeedback } from './useCopyFeedback';
import {
  annotateRoutePaths,
  buildRoute,
  emptyCommentFilters,
  findPRByRoutePath,
  parseRoute,
  type RouteState,
  type Tab,
  type TodoDetailView,
} from './routes';
import { copyCurrentViewForAgent, downloadCurrentView } from './export';
import { loadUIState, saveUIState, filtersFromStored } from './storage';
import { useDocumentVisible } from './useDocumentVisible';
import { useProjectGitSummary } from './projectGitQueries';
import { useProjectCatalog } from './useProjectCatalog';
import { useAppQueries } from './useAppQueries';
import { useAppMutations } from './useAppMutations';
import { usePRDetailStream } from './usePRDetailStream';
import { useIsMobile } from './useIsMobile';
import { UiActivity, UiAdd, UiArrowLeft, UiChatDots, UiCheck, UiCog, UiCopy, UiDotsVertical, UiFolder, UiGitPr, UiJson, UiListChecks, UiMarkdown, UiOrganization, UiPlayCircle, UiRobotAi, UiSearch, UiTerminal } from '@flanksource/clicky-ui/icons';
import { SessionsDetailPane, SessionsSidebar } from './components/sessions/SessionsView';
import { MenubarView } from './components/mobile/MenubarView';
import { MobilePRList } from './components/mobile/MobilePRList';
import { ProcessesPage } from './components/ProcessesPage';
import type { MobileTab } from './mobileTabs';
import { useAgentSessions } from './components/sessions/sessionQueries';
import { PromptsView } from './components/prompts/PromptsView';
import type { IconProps } from '@flanksource/clicky-ui/icons';
import type { ComponentType, ReactNode } from 'react';
import { Spinner } from './icons/Spinner';
import { applyProjectScope } from './projectScope';

const defaultConfig: SearchConfig = { repos: [] };

// PlatformView is code-split: only platform admins open it, and its charts pull in recharts,
// so the rest of the dashboard loads without them.
const PlatformView = lazy(() => import('./components/platform/PlatformView').then(m => ({ default: m.PlatformView })));

// Percentage width of the AppShell body sidebar per tab. A PR row carries title,
// repo, checks and badges so it wants half the body; a project is just a name and
// a run list, so its list is narrow.
const bodySplitByTab: Partial<Record<Tab, number>> = { prs: 50, projects: 22, todos: 38, comments: 38, sessions: 32 };

function prFromRoutePath(path: string): PRItem | null {
  const parts = path.split('/').filter(Boolean);
  if (parts.length !== 3) return null;
  const number = Number(parts[2]);
  if (!Number.isInteger(number) || number <= 0) return null;
  const repo = `${parts[0]}/${parts[1]}`;
  return {
    number,
    repo,
    title: `${repo}#${number}`,
    author: 'unknown',
    source: '...',
    target: '...',
    state: 'OPEN',
    isDraft: false,
    url: `https://github.com/${repo}/pull/${number}`,
    updatedAt: new Date().toISOString(),
    route_path: path,
  };
}

function mergePRItemFromDetail(pr: PRItem, info: PRInfo): PRItem {
  const author = info.author?.login || pr.author;
  return {
    ...pr,
    title: info.title || pr.title,
    author,
    authorAvatarUrl: info.author?.avatarUrl || pr.authorAvatarUrl,
    source: info.headRefName || pr.source,
    target: info.baseRefName || pr.target,
    state: info.state || pr.state,
    isDraft: info.isDraft,
    reviewDecision: info.reviewDecision || pr.reviewDecision,
    mergeable: info.mergeable || pr.mergeable,
    url: info.url || pr.url,
  };
}

export function App() {
  const initialRoute: RouteState = typeof window !== 'undefined'
    ? parseRoute(window.location)
    : { tab: 'prs', selectedPath: '', scopeProject: '', projectDiffPath: '', projectRunId: '', projectHistory: false, projectResults: false, projectRef: '', todoView: {}, filters: emptyFilters() };

  // Hydrate org/search config and filters from localStorage. URL query params
  // (if present) win for filters so deep links still work.
  const stored = typeof window !== 'undefined' ? loadUIState() : {};
  const hasUrlFilters = typeof window !== 'undefined'
    && ['state', 'checks', 'repos', 'authors', 'age'].some(name => new URLSearchParams(window.location.search).has(name));
  // First-run default hides bots (the daemon now fetches them so the @bots
  // author chip can toggle them back on). URL params and stored filters win.
  const defaultFilters: Filters = { ...emptyFilters(), authors: { '@bots': 'exclude' } };
  const initialFilters = hasUrlFilters ? initialRoute.filters : (filtersFromStored(stored.filters) ?? defaultFilters);
  const initialConfig: SearchConfig = { ...defaultConfig, ...stored.config };

  const [selected, setSelected] = useState<PRItem | null>(null);
  const [filters, setFilters] = useState<Filters>(initialFilters);
  const [selectedPath, setSelectedPath] = useState(initialRoute.selectedPath);
  const [scopeProject, setScopeProject] = useState(initialRoute.scopeProject || initialConfig.project || '');
  const [projectDiffPath, setProjectDiffPath] = useState(initialRoute.projectDiffPath);
  const [projectRunId, setProjectRunId] = useState(initialRoute.projectRunId);
  const [projectHistory, setProjectHistory] = useState(initialRoute.projectHistory);
  const [projectResults, setProjectResults] = useState(initialRoute.projectResults);
  const [projectRef, setProjectRef] = useState(initialRoute.projectRef);
  const [todoView, setTodoView] = useState(initialRoute.todoView);
  const [taskTimeRange, setTaskTimeRange] = useState(initialRoute.taskTimeRange);
  const [commentFilters, setCommentFilters] = useState(initialRoute.commentFilters);
  const authMode = currentAuthMode();
  const hostControls = hostControlsVisible(authMode);
  // A hosted organization whose payment is past due can't start anything, which every page says.
  const pastDuePlan = usePastDuePlan(!hostControls);
  const withPastDue = (toolbar: ReactNode) => (pastDuePlan ? <><PastDueBanner plan={pastDuePlan} />{toolbar}</> : toolbar);
  // The toolbar keeps to one row, except to give the past-due notice a row of its own.
  const toolbarWrap = pastDuePlan ? 'flex-wrap' : 'flex-nowrap';
  const [activeTab, setActiveTab] = useState<Tab>(() => tabFor(authMode, initialRoute.tab));
  const [menubarTab, setMenubarTab] = useState<MobileTab>('prs');
  const [menubarSessionId, setMenubarSessionId] = useState('');
  const [paletteOpen, setPaletteOpen] = useState(false);
  const [statusOpen, setStatusOpen] = useState(false);
  // The shown project page's git scan time, reported by its pane for the health dropdown.
  const [gitScan, setGitScan] = useState<GitScan | null>(null);
  const [mobileMoreOpen, setMobileMoreOpen] = useState(false);
  const { copyState, copyError, beginCopy, resetCopyFeedback } = useCopyFeedback({ copiedMs: 2500, errorMs: 2500 });
  const [addOpen, setAddOpen] = useState(false);
  const [settingsScope, setSettingsScope] = useState<SettingsScope | null>(null);
  const syncedScopeProject = useRef(initialConfig.project ?? '');
  const visible = useDocumentVisible();
  const isMobile = useIsMobile();
  const inbox = !isMobile && !hostControls;
  const me = useQuery(meQuery());

  const pathname = typeof window !== 'undefined' ? window.location.pathname : '';
  const isMenubar = pathname === '/menubar';
  // The processes and new-todo pages act on the host, so a hosted org gets the dashboard.
  const isProcessesPage = hostControls && pathname === '/processes';
  // The focused /todos/new form is a standalone page (like /menubar, /processes)
  // rather than a view inside the Todos tab, so it can be linked to and returns
  // to its referer. parseRoute reads it as the todos tab with selectedPath="new";
  // the early return below renders the form before any of that matters.
  const isTodoNewPage = hostControls && pathname === '/todos/new';

  // The native menu-bar webview stays resident when the popover is dismissed and
  // reports its page hidden even while it is on screen (see useDocumentVisible),
  // so the Page Visibility API is the wrong signal there: gating the live streams
  // on `visible` leaves the popover stuck on stale or empty process/PR data. Treat
  // the menu-bar as always active — the open SSE stream is what keeps the backend
  // sampling — while the desktop tab keeps the pause-on-hide optimization.
  const streamsActive = visible || isMenubar;

  const {
    config,
    prsLoading,
    prError,
    snapshot,
    projects: allProjects,
    projectsLoaded,
    projectError,
    processError,
    refreshProjectsAndProcesses,
  } = useAppQueries({ enabled: streamsActive, prsEnabled: (!isTodoNewPage && !isProcessesPage && (isMenubar ? menubarTab === 'prs' : activeTab === 'prs')) || paletteOpen || statusOpen, hostData: hostControls, initialConfig });
  const {
    error: mutationError,
    markSeen,
    refresh: refreshPRs,
    refreshing: refreshingPRs,
    togglePause,
    saveConfig,
    setIncludeBots,
    setShowClosed,
    setProjectHidden,
    setOrgHidden,
    setOwnerHidden,
  } = useAppMutations();
  const { detail, loading: detailLoading, refresh: refreshDetail } = usePRDetailStream(selected);
  const rawPrs = snapshot.prs;
  const viewer = snapshot.viewer ?? '';
  const botsAvailable = !!snapshot.botsAvailable;
  const includeBotsServer = !!snapshot.includeBots;
  const showClosedServer = !!snapshot.showClosed;
  const unread = snapshot.unread ?? {};
  const fetchedAt = snapshot.fetchedAt;
  const nextFetchIn = snapshot.nextFetchIn;
  const error = mutationError || snapshot.error || processError;
  const paused = snapshot.paused;
  const rateLimit = snapshot.rateLimit;
  const syncStatus = snapshot.syncStatus ?? {};
  const gavelResultsMap = snapshot.gavelResults ?? {};

  // The native menu-bar webview is a small always-on-top popover, so shrink the
  // root font-size a notch: Tailwind's text and spacing are rem-based, so the
  // whole compact window scales down together and fits more without restyling
  // every element. Scoped to the webview — the desktop app keeps 16px.
  useEffect(() => {
    if (!isMenubar) return;
    const root = document.documentElement;
    const previous = root.style.fontSize;
    root.style.fontSize = '13px';
    return () => { root.style.fontSize = previous; };
  }, [isMenubar]);

  const prs = useMemo(() => annotateRoutePaths(rawPrs), [rawPrs]);
  // The projects listing also holds hidden projects; only the project picker lists
  // them (so they can be shown again). Everything else sees visible ones.
  const visibleProjects = useMemo(() => allProjects.filter(project => !project.hidden), [allProjects]);
  const hiddenDirs = useMemo(() => allProjects.filter(project => project.hidden).map(project => project.dir), [allProjects]);
  const scopeProjectHidden = allProjects.some(project => project.hidden && project.name === scopeProject);
  const projectScope = useMemo(
    () => applyProjectScope(visibleProjects, prs, scopeProject),
    [visibleProjects, prs, scopeProject],
  );
  const scopedProjects = projectScope.projects;
  const scopedPRs = projectScope.prs;

  const routeState: RouteState = useMemo(
    () => ({ tab: activeTab, selectedPath, scopeProject, projectDiffPath, projectRunId, projectHistory, projectResults, projectRef, todoView, taskTimeRange, commentFilters, filters }),
    [activeTab, selectedPath, scopeProject, projectDiffPath, projectRunId, projectHistory, projectResults, projectRef, todoView, taskTimeRange, commentFilters, filters],
  );

  const commitRoute = useCallback((next: RouteState, mode: 'push' | 'replace' = 'push') => {
    setActiveTab(tabFor(currentAuthMode(), next.tab));
    setSelectedPath(next.selectedPath);
    setScopeProject(next.scopeProject);
    setProjectDiffPath(next.projectDiffPath);
    setProjectRunId(next.projectRunId);
    setProjectHistory(next.projectHistory);
    setProjectResults(next.projectResults);
    setProjectRef(next.projectRef);
    setTodoView(next.todoView);
    setTaskTimeRange(next.taskTimeRange);
    setCommentFilters(next.commentFilters);
    setFilters(next.filters);
    const url = buildRoute(next);
    const current = `${window.location.pathname}${window.location.search}`;
    if (url !== current) {
      if (mode === 'replace') window.history.replaceState({}, '', url);
      else window.history.pushState({}, '', url);
    }
  }, []);

  // Switching the top-level tab navigates (so /todos, /activity are linkable and
  // back/forward works); the PR selection is dropped when leaving the prs tab.
  const changeTab = useCallback((next: Tab) => {
    commitRoute({ tab: next, selectedPath: '', scopeProject, projectDiffPath: '', projectRunId: '', projectHistory: false, projectResults: false, projectRef: '', todoView: {}, filters });
  }, [commitRoute, filters, scopeProject]);

  // Selecting a todo encodes its ref in the path (/todos/{guid}) so a todo is
  // deep-linkable and back/forward works, mirroring PR selection. An empty id
  // clears the selection back to /todos.
  const navigateTodo = useCallback((id: string) => {
    commitRoute({ tab: 'todos', selectedPath: id, scopeProject, projectDiffPath: '', projectRunId: '', projectHistory: false, projectResults: false, projectRef: '', todoView: {}, filters });
  }, [commitRoute, filters, scopeProject]);

  // The selected todo's detail tab, session inspector tab, and selected
  // attempts ride in the query (/todos/{ref}?tab=session&sessionTab=costs), so
  // a view within a todo is linkable too. Tab clicks push; attempt checkbox
  // toggles replace, so they don't flood the history.
  const navigateTodoView = useCallback((view: TodoDetailView, mode: 'push' | 'replace' = 'push') => {
    commitRoute({ ...routeState, todoView: view }, mode);
  }, [commitRoute, routeState]);

  const navigateSession = useCallback((id: string) => {
    commitRoute({ tab: 'sessions', selectedPath: id, scopeProject, projectDiffPath: '', projectRunId: '', projectHistory: false, projectResults: false, projectRef: '', todoView: {}, filters });
  }, [commitRoute, filters, scopeProject]);

  // A session's worktree opens in its project's detail pane on that ref.
  const navigateSessionProject = useCallback((project: string, projectRef: string) => {
    commitRoute({ tab: 'projects', selectedPath: project, scopeProject, projectDiffPath: '', projectRunId: '', projectHistory: false, projectResults: false, projectRef, todoView: {}, filters });
  }, [commitRoute, filters, scopeProject]);

  const navigateTask = useCallback((id: string | null) => {
    commitRoute({ ...routeState, selectedPath: id ?? '' });
  }, [commitRoute, routeState]);

  const changeTaskTimeRange = useCallback((from: string, to: string) => {
    commitRoute({ ...routeState, taskTimeRange: { from, to } });
  }, [commitRoute, routeState]);

  const navigatePlatformOrg = useCallback((org: string) => {
    commitRoute({ tab: 'platform', selectedPath: org, scopeProject, projectDiffPath: '', projectRunId: '', projectHistory: false, projectResults: false, projectRef: '', todoView: {}, filters });
  }, [commitRoute, filters, scopeProject]);

  const navigateRun = useCallback((id: string) => {
    commitRoute({ tab: 'runs', selectedPath: id, scopeProject, projectDiffPath: '', projectRunId: '', projectHistory: false, projectResults: false, projectRef: '', todoView: {}, filters });
  }, [commitRoute, filters, scopeProject]);

  const navigateProject = useCallback((name: string) => {
    commitRoute({ tab: 'projects', selectedPath: name, scopeProject, projectDiffPath: '', projectRunId: '', projectHistory, projectResults, projectRef: '', todoView: {}, filters });
  }, [commitRoute, filters, projectHistory, projectResults, scopeProject]);

  const navigateProjectRun = useCallback((project: string, runId: string) => {
    commitRoute({ tab: 'projects', selectedPath: project, scopeProject, projectDiffPath: '', projectRunId: runId, projectHistory: true, projectResults, projectRef: '', todoView: {}, filters });
  }, [commitRoute, filters, projectResults, scopeProject]);

  const navigateProjectDiff = useCallback((path: string) => {
    commitRoute({ tab: 'projects', selectedPath, scopeProject, projectDiffPath: path, projectRunId: '', projectHistory, projectResults, projectRef, todoView: {}, filters });
  }, [commitRoute, filters, projectHistory, projectRef, projectResults, scopeProject, selectedPath]);

  // Switching the worktree/branch drops the diff selection: a path from one ref
  // means nothing in another.
  const navigateProjectRef = useCallback((ref: string) => {
    commitRoute({ tab: 'projects', selectedPath, scopeProject, projectDiffPath: '', projectRunId: '', projectHistory, projectResults, projectRef: ref, todoView: {}, filters });
  }, [commitRoute, filters, projectHistory, projectResults, scopeProject, selectedPath]);

  const setProjectHistoryEnabled = useCallback((enabled: boolean) => {
    commitRoute({
      tab: 'projects',
      selectedPath,
      scopeProject,
      projectDiffPath: projectRunId ? '' : projectDiffPath,
      projectRunId: enabled ? projectRunId : '',
      projectHistory: enabled,
      projectResults,
      projectRef,
      todoView: {},
      filters,
    });
  }, [commitRoute, filters, projectDiffPath, projectRef, projectResults, projectRunId, scopeProject, selectedPath]);

  // The Todos data layer is mounted permanently so its chrome can live in the
  // AppShell's body slots, but only fetches while the Todos tab is active — or
  // while the ⌘K palette is open, so its global search can span todos from any
  // tab. The selectedPath is the todo ref on that tab (a PR route path otherwise).
  const onTodosTab = activeTab === 'todos' && !isTodoNewPage;
  const todos = useWorkspaceTodos(scopedProjects, {
    selectedId: onTodosTab ? selectedPath : '',
    onNavigate: navigateTodo,
    view: todoView,
    onViewChange: navigateTodoView,
    enabled: onTodosTab || paletteOpen,
  });
  const openCreateTodo = useOpenCreateTodo();
  const todoWorkspaces = visibleProjects.filter(project => !!project.dir);
  const newTodo = () => openCreateTodo({
    workspaces: todoWorkspaces,
    defaultDir: todos.selected?.dir ?? scopedProjects[0]?.dir,
    onOpen: todos.created,
  });
  // Selecting a prompt encodes its id in the path (/prompts/{id}) and keeps the
  // dashboard project scope in the query so the page remains deep-linkable.
  const navigatePrompt = useCallback((id: string, scope: string) => {
    commitRoute({ tab: 'prompts', selectedPath: id, scopeProject: scope, projectDiffPath: '', projectRunId: '', projectHistory: false, projectResults: false, projectRef: '', todoView: {}, filters: scope === scopeProject ? filters : { ...filters, repos: {} } });
    if (scope !== scopeProject) todos.setFilters({ ...todos.filters, workspaces: {} });
  }, [commitRoute, filters, scopeProject, todos]);
  const review = useReviewMode(todos);
  // The full-width todos layout is a body-sidebar toggle, not a bodySplit tweak:
  // SplitPane seeds its width from defaultSplit once and never re-reads the
  // prop, so a percentage change would do nothing to a mounted pane. Dropping
  // the sidebar is also the only way to reach contentWidth — AppShell forces
  // "full" whenever a body sidebar is present.
  const todosFullWidth = onTodosTab && todos.layout === 'full';
  // ⌘K / Ctrl+K toggles the global search palette from anywhere (even while a
  // field is focused — it isn't a text-editing shortcut).
  useEffect(() => {
    const onKey = (e: KeyboardEvent) => {
      if ((e.metaKey || e.ctrlKey) && !e.altKey && (e.key === 'k' || e.key === 'K')) {
        e.preventDefault();
        setPaletteOpen(o => !o);
      }
    };
    window.addEventListener('keydown', onKey);
    return () => window.removeEventListener('keydown', onKey);
  }, []);

  useEffect(() => {
    const onPopState = () => {
      const next = parseRoute(window.location);
      setActiveTab(tabFor(currentAuthMode(), next.tab));
      setSelectedPath(next.selectedPath);
      setScopeProject(next.scopeProject);
      setProjectDiffPath(next.projectDiffPath);
      setProjectRunId(next.projectRunId);
      setProjectHistory(next.projectHistory);
      setProjectResults(next.projectResults);
      setProjectRef(next.projectRef);
      setTodoView(next.todoView);
      setTaskTimeRange(next.taskTimeRange);
      setCommentFilters(next.commentFilters);
      setFilters(next.filters);
    };
    window.addEventListener('popstate', onPopState);
    return () => window.removeEventListener('popstate', onPopState);
  }, []);

  useEffect(() => {
    if (isMenubar || !scopeProject || new URLSearchParams(window.location.search).has('project')) return;
    window.history.replaceState({}, '', buildRoute(routeState));
  }, [isMenubar, routeState, scopeProject]);

  useEffect(() => {
    if (!projectsLoaded || syncedScopeProject.current === scopeProject) return;
    if (!scopeProject) {
      syncedScopeProject.current = '';
      saveConfig({ ...config, project: '', repos: [], org: '', all: true });
      return;
    }
    const project = visibleProjects.find(candidate => candidate.name === scopeProject);
    if (!project) return;
    syncedScopeProject.current = project.name;
    saveConfig({ ...config, project: project.name, repos: project.repos, org: '', all: false });
  }, [config, visibleProjects, projectsLoaded, saveConfig, scopeProject]);

  // A project hidden while it is the scope (from the picker, the Projects
  // sidebar, or a deep link to one) drops back to All projects, like hideOrg.
  const dropHiddenScope = useEffectEvent(() => {
    updateScopeConfig({ project: '', repos: Array.from(new Set(visibleProjects.flatMap(project => project.repos))), org: '', all: false });
  });
  useEffect(() => {
    if (!scopeProjectHidden) return;
    dropHiddenScope();
  }, [scopeProjectHidden]);

  // When PRs arrive (or the URL selection changes), reconcile `selected` with
  // the route's selectedPath. Fetches detail automatically for deep-linked PRs.
  // Reads the current selection without re-running reconciliation whenever it changes.
  const reconcileSelection = useEffectEvent(() => {
    if (!selectedPath) {
      if (selected) setSelected(null);
      return;
    }
    if (selected && selected.route_path === selectedPath) return;
    const target = findPRByRoutePath(prs, selectedPath);
    if (target) {
      loadPR(target);
      return;
    }
    const direct = prFromRoutePath(selectedPath);
    if (direct) {
      loadPR(direct);
    }
  });
  useEffect(() => {
    // The native menubar webview drives PR selection through its own local
    // state, not the route, so skip route→selection reconciliation there and
    // let onSelect/onBack own it.
    if (isMenubar || isProcessesPage || activeTab !== 'prs') return;
    reconcileSelection();
  }, [isMenubar, isProcessesPage, activeTab, selectedPath, prs]);

  const onProcChanged = useCallback(() => {
    void refreshProjectsAndProcesses();
  }, [refreshProjectsAndProcesses]);

  const projectsByRepo = useMemo(() => {
    const m: Record<string, Project> = {};
    for (const p of scopedProjects) for (const r of p.repos || []) m[r] = p;
    return m;
  }, [scopedProjects]);

  const openAdd = useCallback(() => setAddOpen(true), []);
  // Settings replaces the body until the user navigates: any tab or route change closes it.
  useEffect(() => setSettingsScope(null), [activeTab, selectedPath]);
  const openGlobalSettings = useCallback(() => setSettingsScope({ kind: 'global' }), []);
  const openProjectSettings = useCallback(
    (p: Project) => setSettingsScope({ kind: 'project', project: p }),
    [],
  );

  useEffect(() => { saveUIState(config, filters); }, [config, filters]);

  useEffect(() => {
    if (!detail?.pr) return;
    setSelected(current => current && current.repo === selected?.repo && current.number === selected.number
      ? mergePRItemFromDetail(current, detail.pr!)
      : current);
  }, [detail?.pr, selected?.number, selected?.repo]);

  function loadPR(pr: PRItem) {
    if (selected?.repo === pr.repo && selected.number === pr.number) refreshDetail();
    setSelected(pr);
    markSeen(pr);
  }

  function handleSelect(pr: PRItem) {
    commitRoute({ ...routeState, selectedPath: pr.route_path || `${pr.repo}/${pr.number}` });
    loadPR(pr);
  }

  function clearSelectedPR() {
    setSelected(null);
  }

  // Closing the desktop detail pane tears down the stream + state and drops the
  // selection from the URL, so the pane returns to its empty state and browser
  // back reopens the PR (selecting a PR pushes history the same way).
  function closeSelectedPR() {
    clearSelectedPR();
    commitRoute({ ...routeState, selectedPath: '' });
  }

  function handleFiltersChange(next: Filters) {
    commitRoute({ ...routeState, filters: next });
  }

  function handleRefresh() {
    refreshPRs();
    if (selected) refreshDetail();
  }

  function handlePause() {
    togglePause();
  }

  function updateConfig(partial: Partial<SearchConfig>) {
    saveConfig({ ...config, ...partial });
  }

  function hideProject(name: string, hidden: boolean) {
    const project = allProjects.find(candidate => candidate.name === name);
    if (!project) throw new Error(`Cannot change visibility of unknown project ${JSON.stringify(name)}`);
    setProjectHidden({ dir: project.dir, hidden });
  }

  function hideOrg(login: string, hidden: boolean) {
    setOrgHidden({ login, hidden });
  }

  function updateScopeConfig(partial: Partial<SearchConfig>) {
    if (partial.project !== undefined && partial.project !== scopeProject) {
      syncedScopeProject.current = partial.project;
      if (isMenubar) {
        setScopeProject(partial.project);
        setSelectedPath('');
        setFilters({ ...filters, repos: {} });
      } else {
        commitRoute({
          ...routeState,
          scopeProject: partial.project,
          selectedPath: activeTab === 'prs' || activeTab === 'projects' || activeTab === 'todos' || activeTab === 'comments' ? '' : routeState.selectedPath,
          projectDiffPath: activeTab === 'projects' ? '' : routeState.projectDiffPath,
          projectRunId: activeTab === 'projects' ? '' : routeState.projectRunId,
          projectRef: activeTab === 'projects' ? '' : routeState.projectRef,
          filters: { ...filters, repos: {} },
        });
      }
      if (activeTab === 'prs') setSelected(null);
      todos.setFilters({ ...todos.filters, workspaces: {} });
    }
    updateConfig(partial);
  }

  const onDownloadJSON = useCallback(() => downloadCurrentView(routeState, 'json'), [routeState]);
  const onDownloadMarkdown = useCallback(() => downloadCurrentView(routeState, 'md'), [routeState]);
  const onCopyForAgent = useCallback(async () => {
    if (copyState === 'copying') return;
    beginCopy();
    try {
      await copyCurrentViewForAgent(routeState);
      resetCopyFeedback('copied');
    } catch (e: any) {
      resetCopyFeedback('error', e?.message || 'Copy failed');
    }
  }, [copyState, routeState, beginCopy, resetCopyFeedback]);

  const counts = useMemo(() => computeCounts(scopedPRs), [scopedPRs]);
  const reposList = useMemo(() => collectRepos(scopedPRs), [scopedPRs]);
  const authors = useMemo(() => collectAuthors(scopedPRs, viewer, botsAvailable), [scopedPRs, viewer, botsAvailable]);

  // The @bots chip drives whether the daemon fetches bot PRs at all: when it's
  // not excluding bots, ask the server to include them (and refetch). Excluding
  // bots lets the server drop them at the source. Converges since the snapshot
  // echoes the server's includeBots back into includeBotsServer.
  useEffect(() => {
    const wantBots = (filters.authors['@bots'] ?? '') !== 'exclude';
    if (wantBots === includeBotsServer) return;
    setIncludeBots(wantBots);
  }, [filters.authors, includeBotsServer, setIncludeBots]);

  // Selecting the Closed or Merged State chip opts into fetching closed PRs (the
  // daemon syncs open-only by default). Asking the server to widen the fetch
  // triggers a refetch; deselecting both narrows it back to open. Converges since
  // the snapshot echoes the server's showClosed back into showClosedServer.
  useEffect(() => {
    const wantClosed = filters.state['closed'] === 'include' || filters.state['merged'] === 'include';
    if (wantClosed === showClosedServer) return;
    setShowClosed(wantClosed);
  }, [filters.state, setShowClosed, showClosedServer]);
  const filtered = useMemo(
    () => filterPRs(scopedPRs, { filters, viewer }),
    [scopedPRs, filters, viewer],
  );

  // The ⌘K palette searches PRs and todos in the current dashboard scope,
  // independent of the structured facet filters, and jumps to the chosen item.
  const todoEntries = useMemo(() => flattenTodos(todos.workspaces, todos.byDir), [todos.workspaces, todos.byDir]);
  // What the page in view is about, attached when the assistant opens.
  const chatPageContext = useMemo(
    () => chatPageContextItems({ route: routeState, pr: selected, todos: todoEntries.map(entry => entry.todo), projects: allProjects }),
    [routeState, selected, todoEntries, allProjects],
  );

  // Both halves of the projects tab (the AppShell body sidebar and the detail
  // pane) read one catalog, so it is loaded here rather than inside either one.
  // A hosted org's projects tab lists its repositories instead, so neither the
  // catalog nor the git summary loads there.
  const projectCatalog = useProjectCatalog({ configured: scopedProjects, hiddenDirs, selectedName: selectedPath, enabled: hostControls && activeTab === 'projects', history: projectHistory });
  // The git work summary shown on every project row refreshes slowly and only
  // matters while the Projects tab is on screen.
  const projectGitSummary = useProjectGitSummary({ enabled: hostControls && activeTab === 'projects' && visible });
  // The native menubar webview keeps its tab and open session in local state,
  // because it must stay on /menubar.
  const changeMenubarTab = useCallback((next: MobileTab) => {
    setMenubarTab(next);
    setMenubarSessionId('');
  }, []);
  const agentSessions = useAgentSessions({
    enabled: (isMenubar ? menubarTab === 'sessions' : activeTab === 'sessions') && streamsActive,
  });
  const commentsEnabled = !isMenubar && !settingsScope && activeTab === 'comments' && projectsLoaded && (visibleProjects.length > 0 || !projectError);
  const comments = useCommentListings({ projects: scopedProjects, filters: commentFilters ?? emptyCommentFilters, enabled: commentsEnabled });
  const navigateComment = (id: string) => commitRoute({ ...routeState, selectedPath: id });
  const projectSidebar = <ProjectsSidebar
    catalog={projectCatalog}
    gitSummary={projectGitSummary}
    selectedName={selectedPath}
    selectedRunId={projectRunId}
    historyEnabled={projectHistory}
    onHistoryChange={setProjectHistoryEnabled}
    onSelect={navigateProject}
    onSelectRun={navigateProjectRun}
    onChanged={onProcChanged}
    onAdd={openAdd}
    onSettings={openProjectSettings}
    onHide={project => hideProject(project.name, true)}
  />;
  const projectDetail = <ProjectDetailPane
    catalog={projectCatalog}
    selectedName={selectedPath}
    selectedRunId={projectRunId}
    diffPath={projectDiffPath}
    projectRef={projectRef}
    resultsEnabled={projectResults}
    onRefChange={navigateProjectRef}
    onDiffPathChange={navigateProjectDiff}
    onChanged={onProcChanged}
  />;
  const projectDialogs = <AddProjectDialog open={addOpen} onClose={() => setAddOpen(false)} onSaved={onProcChanged} repoOptions={reposList} />;
  // Settings is a page, not a dialog: the dashboard shows it in the AppShell body
  // (keeping the nav and header actions), the menubar in a full-window container.
  const settingsPage = settingsScope && <SettingsPage scope={settingsScope} repoOptions={reposList} onClose={() => setSettingsScope(null)} onSaved={onProcChanged} />;
  function selectPRFromPalette(pr: PRItem) {
    commitRoute({ tab: 'prs', selectedPath: pr.route_path || `${pr.repo}/${pr.number}`, scopeProject, projectDiffPath: '', projectRunId: '', projectHistory: false, projectResults: false, projectRef: '', todoView: {}, filters });
    loadPR(pr);
  }
  function selectTodoFromPalette(entry: TodoEntry) {
    commitRoute({ tab: 'todos', selectedPath: entry.todo.ref, scopeProject, projectDiffPath: '', projectRunId: '', projectHistory: false, projectResults: false, projectRef: '', todoView: {}, filters });
  }
  function openUUIDFromPalette(uuid: string) {
    // Keep the pasted identity in the URL. The global detail endpoint resolves
    // Todo UUIDs directly and Captain/provider session UUIDs through durable
    // prompt-run links, so reload/back navigation preserves the same lookup.
    commitRoute({ tab: 'todos', selectedPath: uuid, scopeProject, projectDiffPath: '', projectRunId: '', projectHistory: false, projectResults: false, projectRef: '', todoView: {}, filters });
  }

  if (isMenubar) {
    return (
      <>
      <MenubarView
        prs={filtered}
        selected={selected}
        detail={detail}
        detailLoading={detailLoading}
        unread={unread}
        config={{ ...config, project: scopeProject }}
        projects={scopedProjects}
        availableProjects={allProjects}
        onSetProjectHidden={hideProject}
        onSetOrgHidden={hideOrg}
        projectsLoaded={projectsLoaded}
        projectError={projectError}
        projectsByRepo={projectsByRepo}
        syncStatus={syncStatus}
        gavelResults={gavelResultsMap}
        onSelect={loadPR}
        onBack={clearSelectedPR}
        onScopeChange={updateScopeConfig}
        onProcChanged={onProcChanged}
        fetchedAt={fetchedAt}
        error={error}
        tab={menubarTab}
        onTabChange={changeMenubarTab}
        sessions={agentSessions}
        sessionId={menubarSessionId}
        onSessionChange={setMenubarSessionId}
      />
      {projectDialogs}
      {settingsPage && <div className="fixed inset-0 z-50">{settingsPage}</div>}
      </>
    );
  }

  if (isProcessesPage) {
    return (
      <ProcessesPage
        projects={scopedProjects}
        projectsLoaded={projectsLoaded}
        projectError={projectError}
        onProcChanged={onProcChanged}
      />
    );
  }

  if (isTodoNewPage) {
    return <TodoNewPage projects={visibleProjects} projectError={projectError} />;
  }

  const chatButton = hostControls && <ChatButton label="Open Gavel assistant" contextItems={chatPageContext} />;
  const repositoryPicker = !githubScopeVisible(authMode) && (
    <RepoVisibilityPicker
      projects={allProjects}
      onSetRepoHidden={(dir, hidden) => setProjectHidden({ dir, hidden })}
      onSetOwnerHidden={(owner, hidden) => setOwnerHidden({ owner, hidden })}
    />
  );
  const noRepositories = inbox && projectsLoaded && !projectError && allProjects.length === 0;
  const statusIndicator = (
    <StatusIndicator
      issuesOnly={!hostControls && !statusOpen}
      onOpenChange={setStatusOpen}
      fetchedAt={fetchedAt}
      error={error}
      nextFetchIn={nextFetchIn}
      paused={paused}
      rateLimit={rateLimit}
      onRefresh={handleRefresh}
      onPause={handlePause}
      networkBusy={detailLoading || refreshingPRs}
      gitScan={gitScan}
    />
  );
  const shellActions = (overflow: boolean) => (
    <>
      {activeTab === 'todos' && review.count > 0 && !review.active && (
        <div className="mr-auto"><TodoReviewButton review={review} /></div>
      )}
      {inbox && activeTab === 'settings' && <div className="mr-auto"><WorkspaceSwitcher /></div>}
      {inbox && <div className="absolute left-1/2 z-30 -translate-x-1/2">{repositoryPicker}</div>}
      {inbox ? (
        <>
          <Button variant="ghost" size="icon" title="Search (Ctrl+K)" aria-label="Search" onClick={() => setPaletteOpen(true)}><UiSearch /></Button>
          <Button variant="ghost" size="icon" title="New todo" aria-label="New todo" disabled={!todoWorkspaces.length} onClick={newTodo}><UiAdd /></Button>
        </>
      ) : !overflow && <TodoNewButton disabled={todoWorkspaces.length === 0} onNew={newTodo} />}
      {!overflow && chatButton}
      {hostControls && <TaskManagerButton basePath="/api/v1" />}
      {hostControls && <ProcessManager projects={scopedProjects} onProcChanged={onProcChanged} />}
      {githubScopeVisible(authMode) && (
        <OrgChooser config={{ ...config, project: scopeProject }} projects={allProjects} onChange={updateScopeConfig} onSetProjectHidden={hideProject} onSetOrgHidden={hideOrg} />
      )}
      {statusIndicator}
      {hostControls && (
        <Button
          variant="ghost"
          size="icon"
          type="button"
          onClick={openGlobalSettings}
          title="Global settings (~/.gavel.yaml)"
          aria-label="Global settings"
          className="text-muted-foreground hover:text-foreground"
        >
          <UiCog />
        </Button>
      )}
      <UserMenu inbox={inbox} />
      {!inbox && <ThemeToggle />}
    </>
  );
  const bodyBackByTab: Partial<Record<Tab, { selected: boolean; onBack: () => void; label: string }>> = {
    prs: { selected: selected !== null, onBack: closeSelectedPR, label: 'Back to pull requests' },
    projects: { selected: selectedPath !== '', onBack: () => navigateProject(''), label: 'Back to projects' },
    todos: { selected: selectedPath !== '', onBack: () => navigateTodo(''), label: 'Back to todos' },
    comments: { selected: selectedPath !== '', onBack: () => navigateComment(''), label: 'Back to comments' },
    sessions: { selected: selectedPath !== '', onBack: () => navigateSession(''), label: 'Back to sessions' },
    runs: { selected: selectedPath !== '', onBack: () => navigateRun(''), label: 'Back to runs' },
  };
  const bodyBack = settingsPage || (activeTab === 'todos' && todosFullWidth) ? undefined : bodyBackByTab[activeTab];
  // AppShell's own back bar is a row of its own; a phone puts the same action
  // in the header, beside the brand, instead.
  const headerBack = isMobile && bodyBack?.selected ? bodyBack : undefined;
  const brand = <img src="/brand/gavel-logo.svg" alt="gavel" className="h-6 dark:brightness-0 dark:invert" />;
  // Only show filters and the count while the list is visible.
  const prListChrome = activeTab === 'prs' && !(isMobile && selected);
  const prListProps = { prs: filtered, selected, onSelect: handleSelect, unread, syncStatus, gavelResults: gavelResultsMap, projectsByRepo, onProcChanged, viewer, loading: prsAwaitingFirstFetch(snapshot) };
  const prCount = prListChrome && isMobile ? (
    <h1 className="whitespace-nowrap text-lg font-semibold tracking-tight">
      {filtered.length} pull request{filtered.length !== 1 ? 's' : ''}
    </h1>
  ) : undefined;
  const exportButton = (
    <ExportSplitButton
      onJSON={onDownloadJSON}
      onMarkdown={onDownloadMarkdown}
      onCopy={onCopyForAgent}
      copyState={copyState}
      copyError={copyError}
    />
  );
  const prFilters = { filters, onChange: handleFiltersChange, counts, repos: reposList, authors, leading: prCount };
  const prFilterBar = hostControls && prListChrome ? <FilterBar {...prFilters} /> : undefined;
  const mobileToolbar = hostControls && mobileMoreOpen ? (
    <div className="absolute inset-x-0 top-full z-40 flex flex-wrap items-center gap-2 border-b border-border bg-card p-2 shadow-md">
      {shellActions(true)}
      {activeTab === 'prs' && exportButton}
    </div>
  ) : prFilterBar;

  return (
    <GitScanContext.Provider value={setGitScan}>
      <AppShell
        brand={inbox ? <img src="/favicon.svg" alt="Gavel" className="size-8" /> : headerBack ? (
          <>
            <Button variant="ghost" size="icon" type="button" onClick={headerBack.onBack} aria-label={headerBack.label} title={headerBack.label} className="size-9 shrink-0">
              <UiArrowLeft />
            </Button>
            {brand}
          </>
        ) : brand}
        {...(isMobile
          ? {
              className: hostControls ? 'phone' : 'inbox phone',
              sidebarClassName: 'phone-drawer',
              sidebarHeader: repositoryPicker,
              sidebarFooter: !hostControls && (
                <div className="flex items-center gap-2 py-1">
                  <UserMenu inbox />
                  <div className="min-w-0 flex-1 [&_button]:max-w-full [&_img]:shrink-0"><WorkspaceSwitcher /></div>
                  <SidebarTheme />
                </div>
              ),
              navSections: [{ items: shownTabs(me.data?.user?.platformAdmin).map(tab => ({
                key: tab.id,
                label: tab.label,
                icon: tab.icon,
                to: buildRoute({ tab: tab.id, selectedPath: '', scopeProject, projectDiffPath: '', projectRunId: '', projectHistory: false, projectResults: false, projectRef: '', todoView: {}, filters }),
                active: activeTab === tab.id,
              })), groups: hostControls ? [] : [{
                key: 'settings', label: 'Settings', icon: UiCog,
                defaultCollapsed: activeTab !== 'settings',
                items: settingsSections.map(({ path, label, icon }) => ({
                  key: `settings/${path}`, label, icon,
                  to: path ? `${settingsPath}/${path}` : settingsPath,
                  active: activeTab === 'settings' && selectedPath.split('/')[0] === path,
                })),
              }] }],
              mobileSidebarLabel: 'Gavel navigation',
              mobileActions: (
                <MobileShellActions
                  trailing={hostControls ? chatButton : activeTab === 'todos' && review.count > 0 && !review.active ? <TodoReviewButton review={review} /> : statusIndicator}
                  newTodoDisabled={todoWorkspaces.length === 0}
                  onNewTodo={newTodo}
                  moreOpen={mobileMoreOpen}
                  onSearch={() => setPaletteOpen(true)}
                  onToggleMore={hostControls ? () => setMobileMoreOpen(open => !open) : undefined}
                />
              ),
              toolbar: withPastDue(mobileToolbar),
              toolbarClassName: `relative ${toolbarWrap} [@media(pointer:coarse)]:[&_button]:min-h-11 [@media(pointer:coarse)]:[&_button]:min-w-11`,
            }
          : inbox ? {
              className: 'inbox',
              sidebarWidth: 56,
              collapsible: false,
              sidebarClassName: 'desktop-rail bg-muted/40 text-muted-foreground border-border [&>div]:border-border',
              sidebar: <TabBar active={activeTab} onChange={changeTab} rail />,
              toolbar: pastDuePlan && <PastDueBanner plan={pastDuePlan} />,
              sidebarFooter: (
                <div className="flex flex-col items-center gap-2">
                  <Button variant="ghost" size="icon" title="Organization settings" aria-label="Organization settings"
                    className="size-10 rounded-[10px] aria-[current=page]:bg-primary/10 aria-[current=page]:text-primary"
                    aria-current={activeTab === 'settings' ? 'page' : undefined} onClick={() => changeTab('settings')}>
                    <UiCog />
                  </Button>
                  <ThemeToggle rail />
                </div>
              ),
            } : {
              nav: <TabBar active={activeTab} onChange={changeTab} />,
              search: <SearchTrigger onOpen={() => setPaletteOpen(true)} />,
              headerClassName: 'flex-nowrap gap-2 py-2 [&_[data-slot=app-shell-search]]:min-w-24',
              toolbarClassName: toolbarWrap,
              toolbar: withPastDue(prFilterBar),
            })}
        actions={isMobile ? undefined : shellActions(false)}
        bodySidebar={
          settingsPage ? undefined : activeTab === 'prs' ? (
            isMobile && !selected && hostControls
              ? <MobilePRList {...prListProps} onRefresh={refreshPRs} refreshing={refreshingPRs} />
              : !hostControls && prListChrome ? (
                <div className="flex h-full flex-col">
                  <PRInbox {...prListProps} filterBar={prFilters} refresh={isMobile ? { onRefresh: refreshPRs, refreshing: refreshingPRs } : undefined} />
                  {noRepositories && !filtered.length && <div className="text-center"><ConnectGitHubButton /></div>}
                </div>
              ) : <PRList {...prListProps} />
          ) : activeTab === 'projects' && !hostControls ? (
            <HostedProjectsSidebar projects={visibleProjects} selectedName={selectedPath} onSelect={navigateProject} noRepositories={noRepositories} />
          ) : activeTab === 'projects' ? (
            projectSidebar
          ) : activeTab === 'todos' && !todosFullWidth ? (
            <TodoWorkspaceList todos={todos} projectsLoaded={projectsLoaded} projectError={projectError} inbox={inbox} />
          ) : activeTab === 'comments' ? (
            <CommentsSidebar query={comments} projects={visibleProjects} projectsLoaded={projectsLoaded} projectError={projectError}
              filters={commentFilters ?? emptyCommentFilters} selectedId={selectedPath} onSelect={navigateComment}
              onFiltersChange={next => commitRoute({ ...routeState, commentFilters: next }, 'replace')} />
          ) : activeTab === 'sessions' ? (
            <SessionsSidebar query={agentSessions} selectedId={selectedPath} scopeProject={scopeProject} onSelect={navigateSession} />
          ) : undefined
        }
        bodySplit={hostControls ? bodySplitByTab[activeTab] ?? 38 : dashboardSplit}
        // A narrow body pages between the list and the selected item instead
        // of stacking them; the back bar clears the selection.
        {...(bodyBack && activeTab !== 'runs' ? { bodyPane: bodyBack.selected ? 'main' : 'sidebar', ...(headerBack ? {} : { onBodyBack: bodyBack.onBack, bodyBackLabel: bodyBack.label }) } as const : {})}
        // Runs owns its split; give it the same width as AppShell's sidebar pages.
        contentWidth={settingsPage || activeTab === 'settings' || activeTab === 'runs' || (todosFullWidth && !todos.selected) ? 'full' : 'contained'}
        contentClassName="overflow-hidden"
      >
        {settingsPage ? settingsPage : activeTab === 'prs' ? (
          selected ? (
            <PRDetailPanel inbox={!hostControls} pr={selected} detail={detail} loading={detailLoading} projects={scopedProjects} onActionDone={refreshDetail} onRefresh={refreshDetail} onClose={isMobile ? undefined : closeSelectedPR} exportAction={!isMobile && exportButton} />
          ) : (
            <EmptyPane icon={UiGitPr}>Select a PR to view details</EmptyPane>
          )
        ) : activeTab === 'projects' && !hostControls ? (
          <HostedProjectPane project={visibleProjects.find(project => project.name === selectedPath)} onSelectRun={navigateRun} />
        ) : activeTab === 'projects' ? (
          projectDetail
        ) : activeTab === 'todos' ? (
          <div className="flex h-full min-h-0 flex-col">
            {projectError && (
              <div role="alert" className="shrink-0 border-b border-red-200 bg-red-50 px-4 py-2 text-xs text-red-700 dark:border-red-900 dark:bg-red-950/30 dark:text-red-300">
                {projectError}
              </div>
            )}
            <PlanReviewBar review={review} todos={todos} />
            <div className="min-h-0 flex-1">
              {todosFullWidth ? (
                <TodoFullPane todos={todos} projectsLoaded={projectsLoaded} scopeProject={scopeProject} navigationEnabled={!review.active} />
              ) : (
                <TodoDetailPane todos={todos} navigationEnabled={!review.active} />
              )}
            </div>
          </div>
        ) : activeTab === 'comments' ? (
          <CommentsDetailPane query={comments} selectedId={selectedPath} local={hostControls} projectsLoaded={projectsLoaded} projectError={projectError} />
        ) : activeTab === 'sessions' ? (
          <SessionsDetailPane query={agentSessions} selectedId={selectedPath} onOpenTodo={navigateTodo} onOpenProject={navigateSessionProject} />
        ) : activeTab === 'tasks' ? (
          <div className="h-full overflow-y-auto p-4">
            <TaskManager
              basePath="/api/v1"
              selectedId={selectedPath || undefined}
              onSelectRun={navigateTask}
              {...(taskTimeRange ? { timeRange: taskTimeRange } : {})}
              onTimeRangeChange={changeTaskTimeRange}
            />
          </div>
        ) : activeTab === 'runs' ? (
          <RunsView selectedId={selectedPath} onSelect={navigateRun} mobile={isMobile} />
        ) : activeTab === 'platform' ? (
          <Suspense fallback={<div className="p-4 text-sm text-muted-foreground">Loading the platform dashboard…</div>}>
            <PlatformView selectedOrg={selectedPath} onSelectOrg={navigatePlatformOrg} />
          </Suspense>
        ) : activeTab === 'settings' ? (
          <OrganizationSettings section={selectedPath} projects={allProjects} onSelect={path => commitRoute({ ...routeState, selectedPath: path })} />
        ) : activeTab === 'prompts' ? (
          <PromptsView
            projects={scopedProjects}
            scopeProject={scopeProject}
            selectedId={selectedPath}
            onNavigate={navigatePrompt}
          />
        ) : (
          <ActivityView />
        )}
      </AppShell>

      <CommandPalette
        prsLoading={prsLoading}
        prError={prError}
        open={paletteOpen}
        onClose={() => setPaletteOpen(false)}
        prs={prs}
        todos={todoEntries}
        todosLoading={todos.loadingList}
        onSelectPR={selectPRFromPalette}
        onSelectTodo={selectTodoFromPalette}
        onOpenUUID={openUUIDFromPalette}
      />

      {projectDialogs}
    </GitScanContext.Provider>
  );
}

const allTabs: { id: Tab; label: string; icon: ComponentType<IconProps> }[] = [
  { id: 'prs', label: 'PRs', icon: UiGitPr },
  { id: 'projects', label: 'Projects', icon: UiFolder },
  { id: 'todos', label: 'Todos', icon: UiCheck },
  { id: 'comments', label: 'Comments', icon: UiChatDots },
  { id: 'runs', label: 'Runs', icon: UiPlayCircle },
  { id: 'sessions', label: 'Sessions', icon: UiTerminal },
  { id: 'tasks', label: 'Tasks', icon: UiListChecks },
  { id: 'prompts', label: 'Prompts', icon: UiRobotAi },
  { id: 'activity', label: 'Activity', icon: UiActivity },
  { id: 'platform', label: 'Platform', icon: UiOrganization },
];

function shownTabs(platformAdmin?: boolean) {
  const shown = new Set(visibleTabs(currentAuthMode(), allTabs.map(t => t.id), platformAdmin));
  return allTabs.filter(t => shown.has(t.id));
}

const mobileIconButton = 'inline-flex size-11 items-center justify-center rounded-md border transition-colors';

function MobileShellActions({ trailing, newTodoDisabled, onNewTodo, moreOpen, onSearch, onToggleMore }: {
  trailing: ReactNode;
  newTodoDisabled: boolean;
  onNewTodo: () => void;
  moreOpen: boolean;
  onSearch: () => void;
  onToggleMore?: () => void;
}) {
  return (
    <>
      <button
        type="button"
        onClick={onSearch}
        aria-label="Search pull requests, todos, and sessions"
        title="Search"
        className={`${mobileIconButton} border-border bg-background text-muted-foreground hover:text-foreground`}
      >
        <UiSearch className="size-4" />
      </button>
      <button
        type="button"
        onClick={onNewTodo}
        disabled={newTodoDisabled}
        aria-label="New todo"
        title="New todo"
        className={`${mobileIconButton} border-border bg-background text-muted-foreground hover:text-foreground disabled:opacity-50`}
      >
        <UiAdd className="size-4" />
      </button>
      {trailing}
      {onToggleMore && <button
        type="button"
        onClick={onToggleMore}
        aria-expanded={moreOpen}
        aria-label="More actions"
        title="More actions"
        className={`${mobileIconButton} ${moreOpen
          ? 'border-primary bg-primary text-primary-foreground'
          : 'border-border bg-background text-muted-foreground hover:text-foreground'}`}
      >
        <UiDotsVertical className="size-4" />
      </button>}
    </>
  );
}

function TabBar({ active, onChange, rail }: { active: Tab; onChange: (t: Tab) => void; rail?: boolean }) {
  const me = useQuery(meQuery());
  return (
    <div role={rail ? 'navigation' : undefined} aria-label={rail ? 'Gavel navigation' : undefined} className={rail ? 'flex flex-col items-center gap-2 pt-2' : 'flex gap-1 border-b border-transparent'}>
      {shownTabs(me.data?.user?.platformAdmin).map(t => {
        const Icon = t.icon;
        return (
          <Button
            variant="ghost"
            key={t.id}
            title={t.label}
            aria-label={t.label}
            aria-current={active === t.id ? 'page' : undefined}
            onClick={() => onChange(t.id)}
            className={`${rail ? 'size-10 rounded-xl' : 'gap-1.5 px-2 py-1.5 text-sm rounded-md transition h-auto justify-start'} ${
              active === t.id
                ? 'bg-primary/10 text-primary font-medium'
                : 'text-muted-foreground hover:bg-muted'
            }`}
          >
            <Icon className={rail ? 'text-xl' : 'size-4'} />
            {!rail && <span className="max-[1400px]:sr-only">{t.label}</span>}
          </Button>
        );
      })}
    </div>
  );
}

function ExportSplitButton({ onJSON, onMarkdown, onCopy, copyState, copyError }: {
  onJSON: () => void;
  onMarkdown: () => void;
  onCopy: () => void;
  copyState: 'idle' | 'copying' | 'copied' | 'error';
  copyError: string;
}) {
  const CopyIcon = copyState === 'copied' ? UiCheck : copyState === 'copying' ? Spinner : UiCopy;
  const tone = copyState === 'copied' ? 'text-green-700' : copyState === 'error' ? 'text-red-700' : '';
  return (
    <SplitButton
      variant="outline"
      size="sm"
      title="Export options"
      label={(
        <span className={`flex items-center gap-1 ${tone}`} title={copyError || 'Copy Markdown export for agent'}>
          <CopyIcon />
          {copyState === 'copying' ? 'Copying…' : copyState === 'copied' ? 'Copied' : copyState === 'error' ? 'Copy failed' : 'Copy'}
        </span>
      )}
      onClick={onCopy}
      items={[
        { label: <span className="flex items-center gap-2"><UiJson />Download JSON</span>, title: 'Download current view as JSON', onSelect: onJSON },
        { label: <span className="flex items-center gap-2"><UiMarkdown />Download Markdown</span>, title: 'Download current view as Markdown', onSelect: onMarkdown },
      ]}
    />
  );
}
