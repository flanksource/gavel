import { Suspense, lazy, useCallback, useEffect, useMemo, useRef, useState } from 'react';
import {
  Icon,
  LintResults,
  TestRunner,
  aggregateStatusCounts,
  annotateRoutePaths,
  buildLintTree,
  collapseSingleChildChains,
  filterTests,
  findLintNode,
  findNodeByRoutePath,
  isProcessExited,
  totalLintViolations,
  violationIgnoreActions,
  type LintAction,
  type LintFilters,
  type LintGrouping,
  type LinterResult,
  type OpenFileTarget,
  type Test as ClickyTest,
  type TestFilters,
  type Violation,
} from '@flanksource/clicky-ui/data';
import {
  lintFindings,
  testFindings,
  type FileFinding,
  type FileRef,
  type FileReviewView,
  type FileTreeSelection,
  type ProblemFilters,
} from '@flanksource/clicky-ui/file-findings';
import { Button, Tabs, copyText } from '@flanksource/clicky-ui/components';
import {
  UiArrowLeft,
  UiBeaker,
  UiChartLineUp,
  UiEdit,
  UiFileCode,
  UiHistory,
  UiListChecks,
  UiLoader,
  UiRefresh,
  UiServerProcess,
  UiZap,
} from '@flanksource/clicky-ui/icons';
import { gavelRegistry } from './adapters';
import { BenchView } from './components/BenchView';
import { FixtureBenchView } from './components/FixtureBenchView';
import { EventsTab } from './components/EventsTab';
import { LintTasks } from './components/LintTasks';
import { RunActions } from './components/RunActions';
import { RunPrompts } from './components/RunPrompts';
import { RunHistory } from './components/RunHistory';
import { RunProcesses } from './components/RunProcesses';
import { RunSwitcher } from './components/RunSwitcher';
import { ShardFilter, type ResultsShards } from './components/ShardFilter';
import { UseFacts } from './components/UseFacts';
import { WaitingBadge, WaitingForRunner, WhereItRuns } from './components/WhereItRuns';
import { waitingWork } from './remoteWork';
import { apiBase, apiUrl } from './config';
import { fetchProcessMetricsFromSamples } from './processMetrics';
import { useProcessTrace } from './hooks/use-process-trace';
import { latestEventRun } from './events';
import { useEvents } from './hooks/use-events';
import { useRunHistory } from './hooks/use-run-history';
import { useFixtureEdit } from './hooks/use-fixture-edit';
import { discardMessage, editableFixture, fixtureResults, hasFixtureResults, resultFile, type FixtureEditFile } from './fixture-edit';
import { stepResults } from './fixtureEditors';
import type { RecentRun } from './stepHistory';
import type { EditMode } from './EditTab';
import { useTestRun } from './hooks/use-test-run';
import { buildLintRerunBody } from './lintRerun';
import {

  buildRoute,
  parseRoute,
  type RouteState,
  type TabKey,
} from './routes';
import { rebaseTraces, processMount, processSources, withProcessSource } from './traces';
import type { RemoteWork, RerunRequest, Test, TestEditAction, TestEditScope } from './types';
import { withExportPaths } from './exportPaths';
import { replaceNode, useDeferredDetail } from './hooks/use-deferred-detail';
import { isLintOnlyPhase, processLinksByPid, stripTestTaskGroup, type ProcessStepLink } from './utils';

function countFixtureWork(tests: Test[]): number {
  return tests.reduce((count, test) => count + (test.fixture ? 1 : 0) + countFixtureWork(test.children || []), 0);
}

const asGavel = (tests: ClickyTest[]): Test[] => tests as Test[];

// The Files tab (and with it the file viewer and its highlighter) is a separate chunk, loaded
// the first time the tab is shown.
const FilesTab = lazy(() => import('./FilesTab'));
// The fixture editor brings Monaco and its workers, so it loads on first use too.
const EditTab = lazy(() => import('./EditTab'));
// A prompt lint result's live session pulls in the AI bundle, so it too loads
// on first use.
const PromptRunView = lazy(() => import('./PromptRunView'));

function renderPromptRun(result: LinterResult) {
  if (!result.run_id) return null;
  return (
    <Suspense fallback={<p role="status" className="text-sm text-muted-foreground">Loading the prompt run…</p>}>
      <PromptRunView result={result} baseUrl={apiBase()} />
    </Suspense>
  );
}

function FilesLoading() {
  return (
    <div className="flex h-full items-center justify-center text-sm text-muted-foreground" role="status">
      <Icon icon={UiLoader} className="mr-2 animate-spin text-blue-500" />
      Loading files...
    </div>
  );
}

// withWorkDir fills a test's missing work dir with the run's git root, so a test
// that recorded only an absolute file still resolves to a path under a root the
// file endpoint accepts.
function withWorkDir(tests: ClickyTest[], root: string | undefined): ClickyTest[] {
  if (!root) return tests;
  return tests.map(test => ({
    ...test,
    work_dir: test.work_dir || root,
    ...(test.children ? { children: withWorkDir(test.children, root) } : {}),
  }));
}

function findingKey(finding: FileFinding): string {
  return [finding.workDir, finding.file, finding.line, finding.rule, finding.message].join('\0');
}

// sourceUrl is where a mapped source is browsed at a finding's line: the
// source's URL with line=<n> added, unless it already names a line.
export function sourceUrl(url: string | undefined, line: number | undefined): string | undefined {
  if (!url) return undefined;
  if (!line) return url;
  const parsed = new URL(url);
  if (!parsed.searchParams.has('line')) parsed.searchParams.set('line', String(line));
  return parsed.toString();
}

async function fetchFile(ref: FileRef, scope: { runId?: string }): Promise<string> {
  const params = new URLSearchParams();
  if (ref.workDir) params.set('work_dir', ref.workDir);
  params.set('path', ref.file);
  const res = await fetch(apiUrl(`/api/file?${params}`, scope));
  const body = await res.text();
  if (!res.ok) throw new Error(`${res.status} ${body.trim() || res.statusText}`);
  return body;
}

// withOwnNames records every node's own name, which collapsing a single-child
// chain into it ("pkg/ > TestFoo") would otherwise lose and which a rerun of
// that test is addressed by, and the test cell it is below.
function withOwnNames(tests: Test[], parentCell?: string): Test[] {
  return tests.map(test => {
    const cell = test.cell ?? parentCell;
    return { ...test, own_name: test.name, ...(cell ? { cell } : {}), ...(test.children ? { children: withOwnNames(test.children, cell) } : {}) };
  });
}

// rerunBody is the rerun request for a test node: every package beneath it, its
// module root, and — for a leaf — the test itself. `error` explains a node whose
// packages span several module roots, which the server cannot rerun as one.
function rerunBody(node: Test): { body: RerunRequest } | { error: string } {
  const paths = new Set<string>();
  const workDirs = new Set<string>();
  const collect = (n: Test) => {
    if (n.package_path) paths.add(n.package_path);
    if (n.work_dir) workDirs.add(n.work_dir);
    (n.children || []).forEach(collect);
  };
  collect(node);
  if (workDirs.size > 1) return { error: 'Rerun across multiple module roots is not supported' };
  const isLeaf = !node.children || node.children.length === 0;
  return {
    body: {
      package_paths: Array.from(paths),
      work_dir: workDirs.size === 1 ? Array.from(workDirs)[0] : '',
      test_name: isLeaf && !node.package_interruption ? node.own_name ?? node.name : '',
      suite: node.suite || [],
      framework: node.framework || '',
      ...(node.cell ? { cell: node.cell } : {}),
    },
  };
}

function PageHeader({ icon, title, status, actions }: { icon: typeof UiBeaker; title: string; status?: string; actions?: React.ReactNode }) {
  return (
    <div className="flex min-w-0 items-center gap-3 border-b border-border bg-card px-density-4 py-density-2" data-page-header="">
      <h1 className="inline-flex shrink-0 items-center gap-1.5 text-base font-bold">
        <Icon icon={icon} className="text-primary" />
        {title}
      </h1>
      {status && <span className="truncate text-sm text-muted-foreground">{status}</span>}
      {actions && <div className="ml-auto flex shrink-0 items-center gap-1">{actions}</div>}
    </div>
  );
}

function Waiting({ done, work }: { done: boolean; work: RemoteWork | undefined }) {
  return (
    <div className="flex h-full items-center justify-center p-8 text-center text-sm text-muted-foreground">
      {done ? 'No tests were run' : work ? <WaitingForRunner work={work} /> : (
        <div>
          <Icon icon={UiLoader} className="animate-spin text-3xl text-blue-500" />
          <p className="mt-2">Waiting for test results...</p>
        </div>
      )}
    </div>
  );
}

const NOTICE_MS = 8000;
const GLOBAL_STOP_KEY = '__global__';

export interface AppProps {
  /** Scopes every request to one run of a MultiServer (`${base}/${runId}/api/...`). */
  runId?: string;
  /** Opens another run's page; each run is served under its own base path, so this is a full page load. */
  navigate?: (href: string) => void;
}

const loadPage = (href: string) => window.location.assign(href);

export function App({ runId, navigate = loadPage }: AppProps = {}) {
  const scope = useMemo(() => (runId ? { runId } : {}), [runId]);
  const base = apiBase(scope);
  const run = useTestRun({ ...scope, deferDetails: true });
  const { snapshot, tests, lint, status: snapshotStatus, runMeta, done, statusText, error: streamError } = run;
  const performance = snapshot?.performance;
  const runError = snapshot?.error;
  const lintRun = !!snapshotStatus.lint_run;
  const events = useEvents();
  const history = useRunHistory(latestEventRun(events.files));
  const fixtureEdit = useFixtureEdit(scope);

  // react-doctor-disable-next-line react-doctor/prefer-use-sync-external-store -- route is app state mirrored to the URL; it keeps per-tab filters the URL omits, so it is not derivable from location
  const [route, setRoute] = useState<RouteState>(() => parseRoute(window.location));
  const [expandAll, setExpandAll] = useState<boolean | null>(null);
  const [rerunBusy, setRerunBusy] = useState(false);
  // The attempt picked in the selected node's header; none shows the latest,
  // which a retry's new attempt becomes, so the view follows the retry.
  const [attemptChoice, setAttemptChoice] = useState<{ path: string; id: number } | null>(null);
  const [ignoreBusy, setIgnoreBusy] = useState(false);
  const [testEditBusy, setTestEditBusy] = useState(false);
  const [stopBusyKey, setStopBusyKey] = useState<string | null>(null);
  const [notice, setNotice] = useState<string | undefined>(undefined);
  const noticeTimer = useRef<number | null>(null);
  const firstSeen = useRef(Date.now());
  const [now, setNow] = useState(Date.now());

  const say = useCallback((message: string) => {
    setNotice(message);
    if (noticeTimer.current !== null) window.clearTimeout(noticeTimer.current);
    noticeTimer.current = window.setTimeout(() => setNotice(undefined), NOTICE_MS);
  }, []);
  useEffect(() => () => { if (noticeTimer.current !== null) window.clearTimeout(noticeTimer.current); }, []);

  useEffect(() => {
    if (done) return;
    const timer = window.setInterval(() => setNow(Date.now()), 1000);
    return () => window.clearInterval(timer);
  }, [done]);

  const startTime = runMeta?.started ? Date.parse(runMeta.started) : firstSeen.current;
  const endTime = runMeta?.ended ? Date.parse(runMeta.ended) : null;

  const commitRoute = useCallback((next: RouteState, mode: 'push' | 'replace' = 'push') => {
    setRoute(next);
    const url = buildRoute(next);
    const current = `${window.location.pathname}${window.location.search}`;
    if (url === current) return;
    if (mode === 'replace') window.history.replaceState({}, '', url);
    else window.history.pushState({}, '', url);
  }, []);

  // The fixture editor's unsaved file, which leaving the editor asks about, and
  // the file it last had open, which returning to it opens again.
  const unsavedFixture = useRef<string | null>(null);
  const onEditorDirty = useCallback((file: string | null) => { unsavedFixture.current = file; }, []);
  const leaveEditor = useCallback(() => unsavedFixture.current === null || window.confirm(discardMessage(unsavedFixture.current)), []);
  const [editMode, setEditMode] = useState<EditMode>();
  const lastEdit = useRef<Pick<RouteState, 'selectedPath' | 'workDir' | 'step'>>({ selectedPath: '' });
  const shownRoute = useRef(route);
  useEffect(() => {
    shownRoute.current = route;
    if (route.tab !== 'edit') return;
    lastEdit.current = { selectedPath: route.selectedPath, ...(route.workDir ? { workDir: route.workDir } : {}), ...(route.step ? { step: route.step } : {}) };
  }, [route]);

  useEffect(() => {
    const onPopState = () => {
      const next = parseRoute(window.location);
      const shown = shownRoute.current;
      const sameFile = next.tab === shown.tab && next.selectedPath === shown.selectedPath && next.workDir === shown.workDir;
      if (sameFile || leaveEditor()) setRoute(next);
      // The browser already moved: put the kept page's URL back.
      else window.history.pushState({}, '', buildRoute(shown));
    };
    window.addEventListener('popstate', onPopState);
    return () => window.removeEventListener('popstate', onPopState);
  }, [leaveEditor]);

  // A fixture benchmark or profile run opens on its Bench tab.
  useEffect(() => {
    if (performance && route.tab === 'tests' && window.location.pathname === `${apiBase()}/`) {
      commitRoute({ ...route, tab: 'bench', selectedPath: '' }, 'replace');
    }
  }, [performance, route, commitRoute]);

  // `gavel fixtures --ui --edit` runs nothing up front, so its page opens on the editor.
  useEffect(() => {
    if (fixtureEdit.enabled && route.tab === 'tests' && !route.selectedPath && tests.length === 0) {
      commitRoute({ ...route, tab: 'edit', selectedPath: '' }, 'replace');
    }
  }, [fixtureEdit.enabled]); // eslint-disable-line react-hooks/exhaustive-deps

  // Fixtures that events start have no results until one arrives.
  const listening = events.files.length > 0;
  useEffect(() => {
    if (listening && done && route.tab === 'tests' && !route.selectedPath && tests.length === 0) {
      commitRoute({ ...route, tab: 'events', selectedPath: '' }, 'replace');
    }
  }, [listening, done]); // eslint-disable-line react-hooks/exhaustive-deps

  // While linters are still running but the test phase has settled, drop the
  // "Running tests across packages" virtual task group so the only pending row
  // is "Running linters". Real parsed test results stay visible.
  const displayedTests = useMemo(
    () => (isLintOnlyPhase(tests, !!snapshotStatus.running) ? stripTestTaskGroup(tests) : tests),
    [tests, snapshotStatus.running],
  );
  const totals = useMemo(() => aggregateStatusCounts(displayedTests), [displayedTests]);
  const waiting = useMemo(() => (snapshot ? waitingWork(snapshot) : undefined), [snapshot]);
  // Nothing has a result yet and nothing runs, so the summary could only read 0%.
  const idle = totals.passed + totals.failed + totals.skipped + totals.warned + totals.aborted + totals.timedout === 0 ? waiting : undefined;
  const listedTests = useMemo(
    () => annotateRoutePaths(collapseSingleChildChains(withExportPaths(filterTests(withOwnNames(displayedTests), route.filters.status, route.filters.framework)))),
    [displayedTests, route.filters],
  );
  const listedSelection = useMemo(
    () => (route.tab === 'tests' && route.selectedPath ? findNodeByRoutePath(listedTests, route.selectedPath) : null),
    [route.tab, route.selectedPath, listedTests],
  );
  const selectedDetail = useDeferredDetail(base, listedSelection);
  const selectedTest = selectedDetail.node;
  // The tree marks its selection by reference, so it lists the node with its detail loaded.
  const filteredTests = useMemo(
    () => (selectedTest && selectedTest !== listedSelection ? replaceNode(listedTests, selectedTest) : listedTests),
    [listedTests, listedSelection, selectedTest],
  );
  const selectedRemoteTest = !!selectedTest && filteredTests.some(root =>
    root.name.startsWith('remote:') && !!findNodeByRoutePath([root], route.selectedPath));

  const lintTree = useMemo(
    () => buildLintTree({ results: lint ?? [], grouping: route.lintGrouping, filters: route.lintFilters }),
    [lint, route.lintGrouping, route.lintFilters],
  );
  const selectedLint = route.tab === 'lint' && route.selectedPath ? findLintNode(lintTree, route.selectedPath) : null;
  const lintTotal = useMemo(() => totalLintViolations(lint ?? []), [lint]);

  // The Files tab's findings: every lint violation and failed test that names a
  // file, rooted at the work dir it ran in (the git root when it recorded none).
  const gitRoot = snapshot?.git?.root;
  const { findings, linterByFinding, sourceUrlByFinding } = useMemo(() => {
    const linterByFinding = new Map<string, string>();
    const sourceUrlByFinding = new Map<string, string>();
    const lintEntries = (lint ?? []).flatMap(result => {
      const workDir = result.work_dir || gitRoot;
      return lintFindings([{ ...result, ...(workDir ? { work_dir: workDir } : {}) }]).map(finding => {
        linterByFinding.set(findingKey(finding), result.linter);
        const url = sourceUrl(result.sources?.[finding.file]?.url, finding.line);
        if (url) sourceUrlByFinding.set(findingKey(finding), url);
        return finding;
      });
    });
    return { findings: [...lintEntries, ...testFindings(withWorkDir(tests, gitRoot))], linterByFinding, sourceUrlByFinding };
  }, [lint, tests, gitRoot]);
  const selectedFileNode = useMemo<FileTreeSelection | null>(() => {
    if (route.tab !== 'files' || (!route.selectedPath && !route.folder)) return null;
    const ref = { file: route.selectedPath, ...(route.workDir ? { workDir: route.workDir } : {}) };
    return { kind: route.folder ? 'folder' : 'file', ref };
  }, [route.tab, route.selectedPath, route.folder, route.workDir]);

  const traces = useMemo(() => rebaseTraces(snapshotStatus.traces, base), [snapshotStatus.traces, base]);
  const processTraceAvailable = !!processMount(snapshotStatus.traces);
  const sources = useMemo(() => processSources(snapshotStatus.traces), [snapshotStatus.traces]);
  const source = sources.find(item => item.run === route.processSource) ?? sources[0];
  const remoteSource = !!source && source.run !== snapshotStatus.traces?.process_run;
  const localTrace = useProcessTrace({
    traces: snapshotStatus.traces,
    done,
    base,
    ...(!remoteSource && route.tab === 'processes' && route.selectedPath ? { selectedKey: route.selectedPath } : {}),
  });
  const remoteTrace = useProcessTrace({
    traces: remoteSource && route.tab === 'processes' ? withProcessSource(snapshotStatus.traces, source) : undefined,
    done,
    base,
    ...(remoteSource && route.tab === 'processes' && route.selectedPath ? { selectedKey: route.selectedPath } : {}),
  });
  const trace = remoteSource ? remoteTrace : localTrace;
  const processUnavailable = source && snapshotStatus.traces?.runs[source.run]?.unavailable;
  const processCount = useMemo(() => trace.nodes.filter(node => !isProcessExited(node)).length, [trace.nodes]);
  const rootProcess = useMemo(() => trace.nodes.find(node => node.isRoot) ?? null, [trace.nodes]);
  const selectedProcess = route.tab === 'processes' ? trace.nodes.find(node => node.key === route.selectedPath) ?? null : null;

  // Route paths for step links come from the unfiltered tree so a link never
  // lands on a test the active status filter would hide.
  const processLinks = useMemo(
    () => (processTraceAvailable ? processLinksByPid(asGavel(annotateRoutePaths(collapseSingleChildChains(displayedTests.filter(test => !test.package?.startsWith('remote:')))))) : new Map<number, ProcessStepLink>()),
    [processTraceAvailable, displayedTests],
  );

  useEffect(() => {
    if (route.tab !== 'processes' || route.selectedPath || !rootProcess) return;
    commitRoute({ ...route, selectedPath: rootProcess.key }, 'replace');
  }, [route, rootProcess, commitRoute]);

  // A selection the data no longer has (a stale URL, a filtered-out or deleted
  // node) is cleared once the data it would be found in has arrived.
  useEffect(() => {
    if (!route.selectedPath) return;
    const ready = route.tab === 'tests' ? tests.length > 0 || done
      : route.tab === 'lint' ? lintRun || done || !!lint
        : route.tab === 'processes' ? trace.nodes.length > 0
          : true;
    const found = route.tab === 'tests' ? selectedTest : route.tab === 'lint' ? selectedLint : route.tab === 'processes' ? selectedProcess : true;
    if (!ready || found) return;
    commitRoute({ ...route, selectedPath: route.tab === 'processes' && rootProcess ? rootProcess.key : '' }, 'replace');
  }, [route, selectedTest, selectedLint, selectedProcess, tests.length, done, lintRun, lint, trace.nodes.length, rootProcess, commitRoute]);

  const onTabChange = useCallback((tab: string) => {
    if (tab === route.tab || !leaveEditor()) return;
    const { workDir: _workDir, line: _line, folder: _folder, step: _step, ...rest } = route;
    commitRoute({ ...rest, tab: tab as TabKey, selectedPath: '', ...(tab === 'edit' ? lastEdit.current : {}) });
  }, [route, commitRoute, leaveEditor]);
  const onSelectTest = useCallback((node: ClickyTest | null) => commitRoute({ ...route, selectedPath: node?.route_path ?? '' }), [route, commitRoute]);
  const onFiltersChange = useCallback((filters: TestFilters) => commitRoute({ ...route, tab: 'tests', filters, selectedPath: '' }), [route, commitRoute]);
  const onLintFiltersChange = useCallback((lintFilters: LintFilters) => commitRoute({ ...route, tab: 'lint', lintFilters, selectedPath: '' }), [route, commitRoute]);
  const onLintGroupingChange = useCallback((lintGrouping: LintGrouping) => commitRoute({ ...route, tab: 'lint', lintGrouping, selectedPath: '' }), [route, commitRoute]);
  const onSelectLint = useCallback((selectedPath: string | null) => commitRoute({ ...route, selectedPath: selectedPath ?? '' }), [route, commitRoute]);
  const onSelectProcess = useCallback((key: string) => commitRoute({ ...route, tab: 'processes', selectedPath: key }), [route, commitRoute]);
  const onOpenLocalProcess = useCallback((key: string) => commitRoute({ ...route, tab: 'processes', processSource: snapshotStatus.traces?.process_run, selectedPath: key }), [route, commitRoute, snapshotStatus.traces?.process_run]);
  const onHideExitedChange = useCallback((hideExited: boolean) => commitRoute({ ...route, tab: 'processes', hideExited }, 'replace'), [route, commitRoute]);
  const openFileNode = useCallback((selection: FileTreeSelection, line?: number) => {
    const { workDir: _workDir, line: _line, folder: _folder, ...rest } = route;
    const { ref } = selection;
    commitRoute({
      ...rest,
      tab: 'files',
      selectedPath: ref.file,
      ...(selection.kind === 'folder' ? { folder: true } : {}),
      ...(ref.workDir ? { workDir: ref.workDir } : {}),
      ...(line ? { line } : {}),
    });
  }, [route, commitRoute]);
  const openFile = useCallback((ref: FileRef, line?: number) => openFileNode({ kind: 'file', ref }, line), [openFileNode]);
  const onOpenFile = useCallback(
    (target: OpenFileTarget) => openFile({ file: target.file, ...(target.workDir || gitRoot ? { workDir: target.workDir || gitRoot } : {}) }, target.line),
    [openFile, gitRoot],
  );
  const onSelectFileNode = useCallback((selection: FileTreeSelection) => openFileNode(selection), [openFileNode]);
  const onLineChange = useCallback((line: number | undefined) => {
    const { line: _line, ...rest } = route;
    commitRoute({ ...rest, ...(line ? { line } : {}) }, 'replace');
  }, [route, commitRoute]);
  const onViewChange = useCallback((view: FileReviewView) => commitRoute({ ...route, view }, 'replace'), [route, commitRoute]);
  const onProblemFiltersChange = useCallback((problemFilters: ProblemFilters) => commitRoute({ ...route, problemFilters }, 'replace'), [route, commitRoute]);
  const loadFile = useCallback((ref: FileRef) => fetchFile(ref, scope), [scope]);
  const onSampleChange = useCallback((sampleIndex: number) => commitRoute({ ...route, sampleIndex }), [route, commitRoute]);
  const onOpenStep = useCallback((link: ProcessStepLink) => {
    commitRoute({ ...route, tab: 'tests', filters: { status: new Map(), framework: new Map() }, selectedPath: link.routePath });
  }, [route, commitRoute]);

  const startRerun = useCallback(async (body: RerunRequest, label: string) => {
    if (rerunBusy) return;
    setRerunBusy(true);
    // The rerun's progress shows in the tree and the step's detail as the run updates them.
    say(`Rerunning ${label}...`);
    try {
      const result = await run.rerun(body);
      if (result.conflict) say('Another rerun is in progress');
      else if (!result.ok) say(`Rerun failed: ${result.message ?? result.status}`);
    } catch (e: unknown) {
      say(`Rerun error: ${e instanceof Error ? e.message : String(e)}`);
    } finally {
      setRerunBusy(false);
    }
  }, [rerunBusy, run, say]);

  const onSelectFixture = useCallback((file: Pick<FixtureEditFile, 'rel' | 'root'> | null, step?: string) => {
    const { line: _line, folder: _folder, workDir: _workDir, step: _step, ...rest } = route;
    commitRoute({ ...rest, tab: 'edit', selectedPath: file?.rel ?? '', ...(file ? { workDir: file.root } : {}), ...(step ? { step } : {}) });
  }, [route, commitRoute]);
  // The run streams into the Tests tab, which the editor hands over to.
  const onRunFixture = useCallback((file: FixtureEditFile, fromStep?: string) => {
    const { workDir: _workDir, line: _line, folder: _folder, step: _step, ...rest } = route;
    commitRoute({ ...rest, tab: 'tests', selectedPath: '' });
    void startRerun({ fixture: file.path, ...(fromStep ? { from_step: fromStep } : {}) }, fromStep ? `${file.rel} from step ${fromStep}` : file.rel);
  }, [route, commitRoute, startRerun]);
  const hasResults = useCallback((file: FixtureEditFile) => hasFixtureResults(tests, file.path), [tests]);
  const resultsOf = useCallback((file: FixtureEditFile) => stepResults(tests, test => resultFile(test) === file.path), [tests]);
  const { sequence: runSequence, started: runStarted } = runMeta ?? {};
  const recentRuns = useCallback((file: FixtureEditFile): RecentRun[] => {
    const results = fixtureResults(tests, file.path);
    return results.length > 0 ? [{ id: String(runSequence ?? 0), label: 'This run', ...(runStarted ? { startedAt: runStarted } : {}), tests: results as ClickyTest[] }] : [];
  }, [tests, runSequence, runStarted]);
  const editStep = useCallback((node: Test, stepId: string) => {
    const file = editableFixture(fixtureEdit.listing, node);
    return file && (() => onSelectFixture(file, stepId));
  }, [fixtureEdit.listing, onSelectFixture]);

  const onRerun = useCallback((node: ClickyTest) => {
    if (node.framework === 'task') return;
    const request = rerunBody(node as Test);
    if ('error' in request) say(request.error);
    else void startRerun(request.body, node.name);
  }, [startRerun, say]);

  const onRetryFromStep = useCallback((node: Test, stepId: string) => {
    if (!node.file) {
      say(`Cannot retry from step ${stepId}: it has no fixture file`);
      return;
    }
    const request = rerunBody(node);
    if ('error' in request) {
      say(request.error);
      return;
    }
    setAttemptChoice(null);
    void startRerun({ fixture: node.file, from_step: stepId, work_dir: request.body.work_dir ?? '', ...(node.cell ? { cell: node.cell } : {}) }, `${node.name} from step ${stepId}`);
  }, [startRerun, say]);
  const onAttemptChange = useCallback((id: number) => setAttemptChoice({ path: route.selectedPath, id }), [route.selectedPath]);

  const onCopyRerunCommand = useCallback(async (node: Test, stepId: string) => {
    try {
      await copyText(await run.rerunCommand(node.file ?? '', stepId, node.cell));
      say('Rerun command copied');
    } catch (e: unknown) {
      say(`Cannot copy the rerun command: ${e instanceof Error ? e.message : String(e)}`);
    }
  }, [run, say]);

  const onRerunLint = useCallback(() => {
    const body = buildLintRerunBody(selectedLint, lint ?? []);
    if (!body.work_dir) say('Rerun across multiple lint roots is not supported');
    else void startRerun(body, selectedLint?.name ?? 'lint');
  }, [selectedLint, lint, startRerun, say]);

  // stop stops one task, or the whole run when no task is named.
  const stop = useCallback(async ({ taskId, label }: { taskId?: string; label: string }) => {
    if (stopBusyKey) return;
    setStopBusyKey(taskId ?? GLOBAL_STOP_KEY);
    say(`Stopping ${label}...`);
    try {
      const result = await run.stop(taskId);
      if (!result.ok) say(`Stop failed: ${result.message ?? result.status}`);
    } catch (e: unknown) {
      say(`Stop error: ${e instanceof Error ? e.message : String(e)}`);
    } finally {
      setStopBusyKey(null);
    }
  }, [stopBusyKey, run, say]);
  const onStop = useCallback((node: ClickyTest) => { if (node.task_id) void stop({ taskId: node.task_id, label: node.name }); }, [stop]);
  const onStopAll = useCallback(() => { void stop({ label: 'the run' }); }, [stop]);

  const onIgnore = useCallback(async (action: LintAction) => {
    if (ignoreBusy) return;
    setIgnoreBusy(true);
    try {
      const res = await fetch(apiUrl('/api/lint/ignore', scope), {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify(action.req),
      });
      if (!res.ok) {
        say(`Ignore failed: ${(await res.text()).trim()}`);
        return;
      }
      say('Ignore rule saved to .gavel.yaml');
      if (route.tab !== 'files') commitRoute({ ...route, selectedPath: '' }, 'replace');
    } catch (e: unknown) {
      say(`Ignore error: ${e instanceof Error ? e.message : String(e)}`);
    } finally {
      setIgnoreBusy(false);
    }
  }, [ignoreBusy, scope, route, commitRoute, say]);

  const getFindingActions = useCallback((finding: FileFinding) => {
    if (finding.kind !== 'lint') return [];
    const linter = linterByFinding.get(findingKey(finding));
    if (!linter) throw new Error(`no linter recorded for the finding at ${finding.file}:${finding.line}`);
    const violation: Violation = {
      ...(finding.rule ? { rule: { method: finding.rule } } : {}),
      ...(finding.line ? { line: finding.line } : {}),
    };
    const ignores = violationIgnoreActions({ violation, linter, file: finding.file, workDir: finding.workDir ?? '' });
    const source = sourceUrlByFinding.get(findingKey(finding));
    return [
      ...(source ? [{ label: 'Open original source', onSelect: () => { window.open(source, '_blank', 'noopener,noreferrer'); } }] : []),
      ...ignores.map(action => ({ label: action.label, title: action.title, disabled: ignoreBusy || (Boolean(action.disabledWithoutWorkDir) && !action.req.work_dir), onSelect: () => void onIgnore(action) })),
    ];
  }, [linterByFinding, sourceUrlByFinding, ignoreBusy, onIgnore]);

  const onTestEdit = useCallback(async (node: Test, action: TestEditAction, editScope: TestEditScope) => {
    if (testEditBusy || snapshotStatus.test_edit_supported !== true) return;
    const target = editScope === 'file' ? (node.file || 'file') : (node.name || 'test');
    setTestEditBusy(true);
    say(action === 'skip' ? `Skipping ${target}...` : `Deleting ${target}...`);
    try {
      const result = await run.editTest({
        action,
        scope: editScope,
        framework: node.framework || '',
        work_dir: node.work_dir || '',
        package_path: node.package_path || '',
        file: node.file || '',
        line: node.line || 0,
        test_name: node.name || '',
        suite: node.suite || [],
      });
      if (!result.ok) {
        say(`Test edit failed: ${result.message ?? result.status}`);
        return;
      }
      say(result.message || `${action === 'skip' ? 'Skip' : 'Delete'} ${editScope === 'file' ? 'file' : 'test'} saved`);
      if (action === 'delete') commitRoute({ ...route, selectedPath: '' }, 'replace');
    } catch (e: unknown) {
      say(`Test edit error: ${e instanceof Error ? e.message : String(e)}`);
    } finally {
      setTestEditBusy(false);
    }
  }, [testEditBusy, snapshotStatus.test_edit_supported, run, route, commitRoute, say]);

  const wholeResultRoute = useMemo<RouteState>(() => ({ ...route, selectedPath: '' }), [route]);
  const actions = useMemo(() => ({
    nodeRouteState: (node: Test) => (node.export_path ? { ...route, tab: 'tests' as const, selectedPath: node.export_path } : undefined),
    failingOnlyRouteState: (node: Test) => (node.export_path
      ? { ...route, tab: 'tests' as const, selectedPath: node.export_path, filters: { ...route.filters, status: new Map([['failed', 'include' as const], ['timedout', 'include' as const]]) } }
      : undefined),
    testEditSupported: snapshotStatus.test_edit_supported === true,
    onTestEdit,
    testEditBusy,
    onRetryFromStep: snapshotStatus.read_only ? undefined : onRetryFromStep,
    editStep: snapshotStatus.read_only ? undefined : editStep,
    onCopyRerunCommand: (node: Test, stepId: string) => void onCopyRerunCommand(node, stepId),
    rerunBusy,
    runInProgress: snapshotStatus.running,
    runFile: runMeta?.saved_run_path,
  }), [route, snapshotStatus.test_edit_supported, snapshotStatus.read_only, snapshotStatus.running, onTestEdit, testEditBusy, onRetryFromStep, editStep, onCopyRerunCommand, rerunBusy, runMeta?.saved_run_path]);

  const registry = useMemo(
    () => gavelRegistry({ traces, processes: selectedRemoteTest ? [] : localTrace.nodes, onOpenProcess: onOpenLocalProcess, actions, scope, promptOwner: runMeta?.prompt_owner, base }),
    [traces, selectedRemoteTest, localTrace.nodes, onOpenLocalProcess, actions, scope, runMeta?.prompt_owner, base],
  );
  const fetchProcessMetrics = useMemo(
    () => fetchProcessMetricsFromSamples({ samples: localTrace.samples, nodes: localTrace.nodes }),
    [localTrace.samples, localTrace.nodes],
  );

  const showLintTab = lintRun;
  const showFilesTab = findings.length > 0 || route.tab === 'files';
  const showBenchTab = !!run.bench || !!performance;
  const showProcessesTab = sources.length > 0;
  const remoteTasks = snapshotStatus.remote_tasks ?? [];
  const benchRegressions = run.bench?.deltas?.filter(d => d.significant && d.delta_pct > run.bench!.threshold).length || 0;
  const canExport = (route.tab === 'tests' && displayedTests.length > 0) || (route.tab === 'lint' && lintRun) || (route.tab === 'bench' && showBenchTab);
  const canGlobalStop = snapshotStatus.running && !!snapshotStatus.stop_supported;
  const tabs = [
    ...(fixtureEdit.enabled ? [{ id: 'edit', label: 'Edit', icon: UiEdit, count: fixtureEdit.listing?.files.length ?? 0, countColor: 'bg-muted-foreground' }] : []),
    { id: 'tests', label: 'Tests', icon: UiBeaker, count: totals.failed > 0 ? totals.failed : totals.total, countColor: totals.failed > 0 ? 'bg-red-500' : 'bg-muted-foreground' },
    ...(showLintTab ? [{ id: 'lint', label: 'Lint', icon: UiListChecks, count: lintTotal, countColor: lintTotal > 0 ? 'bg-yellow-500' : 'bg-muted-foreground' }] : []),
    ...(showFilesTab ? [{ id: 'files', label: 'Files', icon: UiFileCode, count: findings.length, countColor: findings.length > 0 ? 'bg-yellow-500' : 'bg-muted-foreground' }] : []),
    ...(showBenchTab ? [{
      id: 'bench', label: 'Bench', icon: UiChartLineUp,
      count: performance ? countFixtureWork(tests) : benchRegressions > 0 ? benchRegressions : (run.bench?.deltas?.length || 0),
      countColor: benchRegressions > 0 ? 'bg-red-500' : 'bg-muted-foreground',
    }] : []),
    ...(showProcessesTab ? [{ id: 'processes', label: 'Processes', icon: UiServerProcess, count: processCount, countColor: 'bg-blue-500' }] : []),
    ...(listening ? [{ id: 'events', label: 'Events', icon: UiZap, count: events.files.reduce((sum, file) => sum + file.pending, 0), countColor: 'bg-blue-500' }] : []),
    ...(history.available ? [{ id: 'history', label: 'History', icon: UiHistory }] : []),
  ];
  const showTabsRow = tabs.length > 1 || history.available;
  // The prompt indicator mounts once, top right: in the tests tab's header
  // actions, else at the right of the tabs row (the history tab has no actions).
  const promptsInRunActions = route.tab === 'tests' || !showTabsRow;
  const prompts = <RunPrompts owner={runMeta?.prompt_owner} scope={scope} />;
  const runActions = (
    <>
      {promptsInRunActions && prompts}
      <UseFacts ai={runMeta?.ai} className="max-lg:hidden!" />
      <RunActions
        runMeta={runMeta}
        canStop={canGlobalStop}
        stopping={stopBusyKey === GLOBAL_STOP_KEY}
        onStop={onStopAll}
        exportState={canExport ? wholeResultRoute : undefined}
      />
    </>
  );
  const localRoot = localTrace.nodes.find(node => node.isRoot);
  const whereItRuns = snapshot && (
    <>
      <WhereItRuns snapshot={snapshot} now={now} onOpenProcesses={localRoot && (() => onOpenLocalProcess(localRoot.key))} />
      {/* The header, which has no room for it on a narrow screen, does not wrap. */}
      <UseFacts ai={runMeta?.ai} className="shrink-0 border-b border-border px-density-3 py-1 lg:hidden!" />
    </>
  );
  // The editor's server runs nothing until asked, so it has no run to report on.
  const neverRan = fixtureEdit.enabled && tests.length === 0 && !snapshotStatus.running && !runError;
  const detailStatus = selectedDetail.error
    ? `Could not load the step detail: ${selectedDetail.error}`
    : selectedDetail.loading ? 'Loading the step detail…' : undefined;
  const status = notice ?? streamError ?? detailStatus ?? (neverRan ? '' : statusText);
  const { __gavelBackTo: backTo, __gavelShards: shards } = window as unknown as { __gavelBackTo?: string; __gavelShards?: ResultsShards | null };

  return (
    <div className="flex h-screen flex-col bg-background text-foreground">
      {(backTo || shards) && (
        <div className="flex shrink-0 items-center gap-3 border-b border-border bg-card px-4 py-1.5 text-sm">
          {backTo && (
            <a href={backTo} className="inline-flex shrink-0 items-center gap-1 text-primary no-underline hover:underline">
              <UiArrowLeft />
              Back to PR
            </a>
          )}
          {shards && (
            <ShardFilter page={shards} location={{ basePath: apiBase(), pathname: window.location.pathname, search: window.location.search }} />
          )}
        </div>
      )}
      {showTabsRow && (
        <div className="flex shrink-0 items-center gap-2 pr-density-4">
          <Tabs tabs={tabs} value={route.tab} onChange={onTabChange} className="min-w-0 flex-1 px-density-4" />
          {history.available && <RunSwitcher history={history} navigate={navigate} />}
          {!promptsInRunActions && prompts}
        </div>
      )}

      <div className="min-h-0 flex-1">
        {route.tab === 'tests' && <div className="flex h-full flex-col">
          {whereItRuns}
          <LintTasks tests={[]} remote={remoteTasks.filter(task => task.context && 'kind' in task.context && task.context.kind === 'test')} />
          <div className="min-h-0 flex-1">{displayedTests.length === 0 ? (
          <div className="flex h-full flex-col">
            <PageHeader icon={UiBeaker} title="Test Results" status={status} actions={runActions} />
            <div className="min-h-0 flex-1"><Waiting done={done} work={waiting} /></div>
          </div>
        ) : (
          <TestRunner
            tests={filteredTests}
            allTests={displayedTests}
            selected={selectedTest}
            filters={route.filters}
            expandAll={expandAll}
            done={done}
            {...(runMeta ? { runMeta } : {})}
            status={snapshotStatus}
            statusText={filteredTests.length === 0 ? `${status} · No tests match the current filters` : status}
            now={now}
            startTime={startTime}
            endTime={endTime}
            busy={{ rerun: rerunBusy, stop: stopBusyKey !== null }}
            onSelect={onSelectTest}
            onFiltersChange={onFiltersChange}
            onExpandAllChange={setExpandAll}
            {...(!snapshotStatus.read_only ? { onRerun } : {})}
            {...(!snapshotStatus.read_only ? { onStop } : {})}
            {...(attemptChoice?.path === route.selectedPath ? { activeAttempt: attemptChoice.id } : {})}
            onAttemptChange={onAttemptChange}
            {...(!selectedRemoteTest ? { fetchProcessMetrics } : {})}
            adapters={registry}
            onOpenFile={onOpenFile}
            showSummary={!idle}
            headerSlot={idle ? <><WaitingBadge work={idle} now={now} />{runActions}</> : runActions}
          />
        )}</div></div>}

        {route.tab === 'lint' && (
          <div className="flex h-full flex-col">
            {whereItRuns}
            <LintTasks tests={tests} remote={remoteTasks.filter(task => task.context && 'kind' in task.context && task.context.kind === 'lint')} />
            <div className="min-h-0 flex-1">
              <LintResults
                results={lint ?? []}
                grouping={route.lintGrouping}
                onGroupingChange={onLintGroupingChange}
                filters={route.lintFilters}
                onFiltersChange={onLintFiltersChange}
                selected={selectedLint ? route.selectedPath : null}
                onSelect={onSelectLint}
                expandAll={expandAll}
                onExpandAllChange={setExpandAll}
                onIgnore={onIgnore}
                ignoreBusy={ignoreBusy}
                onOpenFile={onOpenFile}
                loadSource={loadFile}
                renderRun={renderPromptRun}
                headerSlot={(
                  <>
                    <span className="truncate text-sm text-muted-foreground">{status}</span>
                    {!snapshotStatus.read_only && <Button type="button" size="sm" disabled={rerunBusy} onClick={onRerunLint} title={selectedLint ? 'Rerun the linters for this selection' : 'Rerun the linters'}>
                      <UiRefresh className="mr-1" />
                      {rerunBusy ? 'Running...' : 'Rerun'}
                    </Button>}
                    {runActions}
                  </>
                )}
              />
            </div>
          </div>
        )}

        {route.tab === 'files' && (
          <div className="flex h-full flex-col">
            <PageHeader icon={UiFileCode} title="Files" status={status} actions={runActions} />
            <div className="min-h-0 flex-1">
              <Suspense fallback={<FilesLoading />}>
                <FilesTab
                  findings={findings}
                  selected={selectedFileNode}
                  onSelect={onSelectFileNode}
                  line={route.line}
                  onLineChange={onLineChange}
                  view={route.view ?? 'preview'}
                  onViewChange={onViewChange}
                  problemFilters={route.problemFilters}
                  onProblemFiltersChange={onProblemFiltersChange}
                  loadFile={loadFile}
                  getFindingActions={getFindingActions}
                />
              </Suspense>
            </div>
          </div>
        )}

        {route.tab === 'edit' && (
          <div className="flex h-full flex-col">
            <PageHeader icon={UiEdit} title="Fixture Editor" status={fixtureEdit.error ?? status} actions={runActions} />
            <div className="min-h-0 flex-1">
              {fixtureEdit.listing ? (
                <Suspense fallback={<FilesLoading />}>
                  <EditTab
                    listing={fixtureEdit.listing}
                    selected={route.selectedPath ? { rel: route.selectedPath, ...(route.workDir ? { root: route.workDir } : {}), ...(route.step ? { step: route.step } : {}) } : null}
                    onSelect={onSelectFixture}
                    onRun={onRunFixture}
                    hasResults={hasResults}
                    stepResults={resultsOf}
                    recentRuns={recentRuns}
                    runsBase={base}
                    onDirtyChange={onEditorDirty}
                    mode={editMode}
                    onModeChange={setEditMode}
                    onReloadListing={fixtureEdit.reload}
                    runBusy={rerunBusy || !!snapshotStatus.running}
                    scope={scope}
                  />
                </Suspense>
              ) : (
                <p className="p-density-4 text-sm text-muted-foreground">
                  {fixtureEdit.error ?? 'The fixture editor is served by gavel fixtures --ui --edit.'}
                </p>
              )}
            </div>
          </div>
        )}

        {route.tab === 'bench' && (
          <div className="flex h-full flex-col">
            <PageHeader icon={UiChartLineUp} title={performance ? 'Fixture Benchmark' : 'Benchmark Comparison'} status={status} actions={runActions} />
            <div className="min-h-0 flex-1 overflow-auto">
              {performance
                ? <FixtureBenchView performance={performance} tests={tests} error={runError} sampleIndex={route.sampleIndex} onSampleChange={onSampleChange} />
                : <BenchView bench={run.bench} />}
            </div>
          </div>
        )}

        {route.tab === 'events' && (
          <div className="flex h-full flex-col">
            <PageHeader icon={UiZap} title="Events" status={events.error ?? status} actions={runActions} />
            <div className="min-h-0 flex-1 overflow-auto"><EventsTab files={events.files} /></div>
          </div>
        )}

        {route.tab === 'history' && (
          <div className="flex h-full flex-col">
            <PageHeader icon={UiHistory} title="Run History" status={history.current ? `Viewing ${history.current}` : 'Viewing the latest results'} />
            <div className="flex min-h-0 flex-1 flex-col p-density-2">
              <RunHistory history={history} navigate={navigate} />
            </div>
          </div>
        )}

        {route.tab === 'processes' && (
          <div className="flex h-full flex-col">
            <PageHeader icon={UiServerProcess} title="Processes" status={status} actions={runActions} />
            {sources.length > 1 ? (
              <label className="flex shrink-0 items-center gap-2 px-density-4 py-density-2 text-sm">
                Runner
                <select className="rounded border border-border bg-background px-2 py-1" value={source?.run ?? ''} onChange={event =>
                  commitRoute({ ...route, processSource: event.target.value, selectedPath: '' })}>
                  {sources.map(item => <option key={item.run} value={item.run}>{item.label}</option>)}
                </select>
              </label>
            ) : source && source.label !== 'Local' ? <div className="px-density-4 py-density-2 text-sm">{source.label}</div> : null}
            <div className="min-h-0 flex-1">
              <RunProcesses
                trace={trace}
                {...(processUnavailable ? { unavailable: processUnavailable } : {})}
                selectedKey={selectedProcess?.key ?? null}
                onSelect={onSelectProcess}
                hideExited={!!route.hideExited}
                onHideExitedChange={onHideExitedChange}
                expandAll={expandAll}
                onExpandAllChange={setExpandAll}
                {...(!remoteSource ? { stepLinks: processLinks } : {})}
                onOpenStep={onOpenStep}
              />
            </div>
          </div>
        )}
      </div>
    </div>
  );
}



