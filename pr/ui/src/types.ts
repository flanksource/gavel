// The dashboard's wire types: pull requests and their detail, projects, processes, the PR snapshot
// and search configuration, as the Go server serves them.
import type { PRLinkedTodo, TodoCounts } from './types/todos';
export * from './types/todos';
export * from './types/sessions';
export * from './types/agentSessions';
export * from './types/todoRun';
export * from './types/projectGit';
export * from './types/agentSessions';

import type { LinterResult, Test } from '@flanksource/clicky-ui/data';

// Gavel artifact details ride the wire in gavel's own shapes so the dashboard
// renders them with clicky-ui's TestRunner / LintResults rather than a parallel
// set of row components. Test, TestSummary and the lint model all come from
// clicky-ui/data (the shared model the Tests tab and the Verification tab's
// VerificationResults also render), so every surface reads one shape.
export type { LinterResult, Test, TestSummary, Violation } from '@flanksource/clicky-ui/data';

export interface FailedCheck {
  name: string;
  detailsUrl?: string;
  failedSteps?: string[];
  logTail?: string;
}

export interface CheckSummary {
  passed: number;
  failed: number;
  running: number;
  pending: number;
  failures?: FailedCheck[];
}

export interface PRItem {
  linkedTodos?: PRLinkedTodo[];
  linkedTodosError?: string;
  // The PR's host: 'azure' for Azure DevOps; absent for GitHub.
  provider?: string;
  number: number;
  title: string;
  author: string;
  authorAvatarUrl?: string;
  // True when the author is a GitHub App bot whose login lacks a "bot" suffix
  // (e.g. renovate); lets the @bots chip group it without the suffix heuristic.
  authorIsApp?: boolean;
  repo: string;
  repoAvatarUrl?: string;
  repoHomepageUrl?: string;
  repoDefaultBranch?: string;
  source: string;
  target: string;
  state: string;
  isDraft: boolean;
  reviewDecision?: string;
  mergeable?: string;
  url: string;
  updatedAt: string;
  isCurrent?: boolean;
  ahead?: number;
  behind?: number;
  checkStatus?: CheckSummary;
  route_path?: string;
}

export interface SearchConfig {
  repos: string[];
  all?: boolean;
  org?: string;
  // Project is the configured workspace selected as the dashboard-wide scope.
  // Its repos constrain PRs while its directory constrains workspace-backed
  // surfaces such as Todos.
  project?: string;
}

// Project associates one or more repos with a local workspace directory where
// Gavel discovers a Procfile. Mirrors pr/ui.Project / projectInfo.
export interface Project {
  name: string;
  // The slug TODOs are filtered by, and the id the generated project entity
  // addresses the project by.
  short?: string;
  dir: string;
  repos: string[];
  // Set when repos were derived from the directory's upstream/origin GitHub
  // remotes because none were registered.
  reposInferred?: boolean;
  // The first of repos whose homepage a tracked PR reports; its favicon is the project's icon.
  repoIcon?: { repo: string; homepageUrl: string };
  hasProcfile?: boolean;
  // Hidden projects are in the cached projects listing but left out of every project
  // list and not tracked for git state; only the project picker lists them.
  hidden?: boolean;
  // A hosted repository's owner as host/owner (absent for a pushed one), and whether the
  // member hides that owner, which hides the project too.
  owner?: string;
  ownerHidden?: boolean;
  // Absent when this workspace's todo store could not be reached — see error.
  // A project is still listed (and its processes still managed) in that case, so
  // never read a missing todoCounts as "zero todos".
  todoCounts?: TodoCounts;
  error?: string;
}

// ProcProcess mirrors procfile.ProcState — one supervised process.
export interface ProcProcess {
  name: string;
  command: string;
  pid?: number;
  status: string;
  started?: string;
  restarts: number;
  exitCode?: number;
  logFile: string;
  taskRunId?: string;
  ports?: number[];
  // Live resource sample of the process group. openFiles is -1 where the
  // platform cannot report it. All omitted/zero for a stopped process.
  cpuPercent?: number;
  memoryRss?: number;
  memoryVms?: number;
  openFiles?: number;
  peakCpuPercent?: number;
  peakMemoryRss?: number;
  peakMemoryVms?: number;
  peakOpenFiles?: number;
  // Per-process breakdown of the process group (leader + descendants).
  tree?: ProcNode[];
}

// ProcNode mirrors procfile.ProcNode — one process in a supervised group's tree.
export interface ProcNode {
  pid: number;
  ppid: number;
  command: string;
  status?: string;
  root?: boolean;
  cpuPercent?: number;
  memoryRss?: number;
  memoryVms?: number;
  openFiles?: number;
  // Why its CPU and memory could not be read, when they are missing.
  usageError?: string;
}

// ProcStatus mirrors pr/ui.procStatus — a project's Procfile supervision state.
// hasProcfile=false is the normal "no Procfile here" state, not an error.
export interface ProcStatus {
  hasProcfile: boolean;
  running: boolean;
  supervisorPid?: number;
  processes?: ProcProcess[];
  // profiles declared in the Procfile; profile is the active one (running
  // supervisor's, else the .gavel.yaml default).
  profiles?: string[];
  profile?: string;
  // Uncommitted changes (staged, unstaged, and untracked) in the project's
  // directory. Absent when the directory is not a git work tree.
  gitChanges?: number;
  error?: string;
}

export interface RateLimit {
  limit: number;
  remaining: number;
  used: number;
  reset: number;
  resource: string;
  // The group of requests this budget stops, e.g. "actions/runs/*": GitHub
  // keeps several budgets under one resource name.
  class?: string;
  // Unix time GitHub accepts those requests again. Set only while it refuses them.
  blockedUntil?: number;
}

export interface Snapshot {
  prs: PRItem[];
  fetchedAt: string;
  nextFetchIn: number;
  incremental: boolean;
  paused: boolean;
  error?: string;
  // Classifies `error` as a known server state: 'no-token' means PR polling
  // cannot run until a GitHub token is configured (error says how).
  errorKind?: 'no-token';
  config: SearchConfig;
  // Login of the authenticated GitHub user, used to resolve the @me author
  // filter client-side. Empty until the auth probe completes.
  viewer?: string;
  // True once the server has learned of any bot author, so the @bots chip stays
  // available even while bots are excluded from the fetch.
  botsAvailable?: boolean;
  // The server's current bot-fetch state; the UI only posts a change when the
  // @bots chip disagrees with this.
  includeBots?: boolean;
  // The server's current closed-PR fetch state; the UI only posts a change when
  // the Closed/Merged State chips disagree with this.
  showClosed?: boolean;
  rateLimit?: RateLimit;
  // Sparse map keyed by `${repo}#${number}`. A PR is unread iff its key
  // appears here. Absent key = read. Server omits the field entirely when
  // every PR is read.
  unread?: Record<string, boolean>;
  syncStatus?: Record<string, PRSyncStatus>;
  gavelResults?: Record<string, GavelResultsSummary>;
}

// Sync status types

export type SyncState = 'queued' | 'syncing' | 'up-to-date' | 'out-of-date' | 'error';

export interface PRSyncStatus {
  state: SyncState;
  lastSynced?: string;
  error?: string;
  phase?: string;
}

// Detail API types

export interface PRInfo {
  mergeRules?: {
    type: string;
    parameters?: {
      required_status_checks?: { context: string; integration_id?: number | null }[];
      strict_required_status_checks_policy?: boolean;
      required_approving_review_count?: number;
      required_review_thread_resolution?: boolean;
      require_code_owner_review?: boolean;
      require_last_push_approval?: boolean;
    };
  }[];
  mergeRulesError?: string;
  branchProtection?: {
    requiredStatusCheckContexts?: string[];
    requiresStrictStatusChecks?: boolean;
    requiresApprovingReviews?: boolean;
    requiredApprovingReviewCount?: number;
    requiresConversationResolution?: boolean;
    requiresCommitSignatures?: boolean;
  };
  provider?: string;
  headRefOid?: string;
  baseRefOid?: string;
  mergeStateStatus?: string;
  mergeReadiness?: { state: string; reasons?: string[] };
  reviewThreads?: PRComment[];
  number: number;
  // nodeId is the GraphQL global node ID, required by the merge / approve /
  // auto-merge actions. Present once PR detail has loaded.
  nodeId?: string;
  title: string;
  body?: string;
  author: { login: string; name?: string; avatarUrl?: string };
  headRefName: string;
  baseRefName: string;
  state: string;
  isDraft: boolean;
  reviewDecision: string;
  mergeable: string;
  url: string;
  additions?: number;
  deletions?: number;
  changedFiles?: number;
  statusCheckRollup?: StatusCheck[];
  prCommits?: PRCommitInfo[];
  prFiles?: PRFileInfo[];
}

// PRCommitInfo is a commit in the PR.
export interface PRCommitInfo {
  oid: string;
  messageHeadline: string;
  messageBody?: string;
  committedDate: string;
  authorName?: string;
  authorLogin?: string;
  authorAvatarUrl?: string;
  additions: number;
  deletions: number;
  changedFiles: number;
}

// PRFileInfo is a changed file in the PR.
export interface PRFileInfo {
  path: string;
  additions: number;
  deletions: number;
  changeType: string;
}

export interface StatusCheck {
  appId?: number;
  required?: boolean;
  name: string;
  status: string;
  conclusion: string;
  workflowName?: string;
  detailsUrl?: string;
}

export interface LogHeading {
  title: string;
  line: number;
  endLine: number;
  depth: number;
}

export interface Step {
  name: string;
  status: string;
  conclusion: string;
  number: number;
  logs?: string;
  logHeadings?: LogHeading[];
}

export interface Job {
  databaseId: number;
  // nativeId is the provider's own job ID: an Azure DevOps job's, which has no databaseId.
  nativeId?: string;
  name: string;
  status: string;
  conclusion: string;
  startedAt?: string;
  completedAt?: string;
  url?: string;
  steps?: Step[];
  logs?: string;
  logHeadings?: LogHeading[];
}

export interface WorkflowRun {
  databaseId: number;
  name: string;
  status: string;
  conclusion: string;
  url?: string;
  jobs?: Job[];
  // stale says why this is an earlier copy of the run. Absent when current.
  stale?: string;
}

export interface PRComment {
  threadId?: string;
  id: number;
  body: string;
  author: string;
  avatarUrl?: string;
  url: string;
  createdAt: string;
  path?: string;
  line?: number;
  isResolved?: boolean;
  isOutdated?: boolean;
  severity?: string;
  botType?: string;
}

export interface GavelResultsSummary {
  // stickyId is the gavel sticky-comment id, e.g. "gavel-test-pg15".
  // Empty for the legacy single-artifact path or for an aggregate.
  stickyId?: string;
  artifactId: number;
  artifactUrl: string;
  // outdated marks results whose run is not one of the PR head's.
  outdated?: boolean;
  // runUrl is the workflow run that uploaded the artifact.
  runUrl?: string;
  // finishedAt is when that run's gavel finished (or started); absent when the artifact has no run times.
  finishedAt?: string;
  testsPassed: number;
  testsFailed: number;
  // testsTimedOut is the subset of testsFailed that timed out; omitted when zero.
  testsTimedOut?: number;
  testsSkipped: number;
  testsTotal: number;
  lintViolations: number;
  lintLinters: number;
  hasBench: boolean;
  benchRegressions?: number;
  // error is either a crash reported by gavel itself (the run died before it
  // could produce results) or a failure to read the artifact at all.
  error?: string;
  exitCode?: number;
  logTail?: string;
  // duration is the summed leaf-test duration in nanoseconds.
  duration?: number;
  // lintDuration totals every linter that ran, in nanoseconds; linters run
  // concurrently, so it is work time, not wall time.
  lintDuration?: number;
  // failures / lint carry a bounded slice of the run itself (up to 5 failing
  // tests and 5 violations); the counts above stay exact.
  failures?: Test[];
  lint?: LinterResult[];
  // commands are the local `gavel test --pr` / `gavel lint --pr` invocations
  // that re-run this shard's failures. PR-scoped, not shard-scoped. Absent on
  // a shard with nothing to reproduce.
  commands?: string[];
}

export interface PRDetail {
  pr?: PRInfo;
  runs?: Record<string, WorkflowRun>;
  // runsError says which workflow runs could not be loaded.
  runsError?: string;
  comments?: PRComment[];
  // One summary per gavel sticky comment on the PR (typically one per
  // matrix shard). Order matches the order of the sticky comments.
  gavelResults?: GavelResultsSummary[];
  error?: string;
  // Progressive loading state (set by frontend, not backend)
  runsLoading?: boolean;
  gavelLoading?: boolean;
}

// Activity API types

export type ActivityKind = 'rest' | 'graphql' | 'search' | 'favicon';

export interface ActivityEntry {
  timestamp: string;
  method: string;
  url: string;
  kind: ActivityKind;
  statusCode: number;
  durationNs: number;
  sizeBytes: number;
  fromCache: boolean;
  error?: string;
}

export interface ActivityKindStats {
  total: number;
  cacheHits: number;
  errors: number;
  totalBytes: number;
  totalNs: number;
}

export interface ActivityStats {
  total: number;
  cacheHits: number;
  errors: number;
  totalBytes: number;
  totalNs: number;
  byKind: Record<string, ActivityKindStats>;
}

export interface ActivitySnapshot {
  entries: ActivityEntry[];
  stats: ActivityStats;
}

export interface CacheStatus {
  enabled: boolean;
  driver: string;
  dsnSource: string;
  dsnMasked: string;
  retentionSec: number;
  counts: Record<string, number>;
  error?: string;
}

// ArtifactKindStats matches commons-db artifact.KindStats: one kind of the organization's
// stored artifacts. bytes counts only artifacts that still hold content.
export interface ArtifactKindStats {
  kind: string;
  count: number;
  bytes: number;
  tombstoned: number;
  expiring: number;
}

// LatencyStat matches gitstate.LatencyStat: one labelled series of a
// gavel_git_* histogram.
export interface LatencyStat {
  labels: Record<string, string>;
  count: number;
  totalMs: number;
  avgMs: number;
  p50Ms: number;
  p95Ms: number;
}

export interface CountStat {
  labels: Record<string, string>;
  count: number;
}

// GitMetrics matches pr/ui.gitMetricsResponse (GET /api/git/metrics).
export interface GitMetrics {
  tracking: boolean;
  fsmonitor: boolean;
  untrackedCache: boolean;
  trackedRepos: number;
  hotWorktrees: number;
  idleWorktrees: number;
  backoffWorktrees: number;
  scansInFlight: number;
  rangesComputed: number;
  scanTriggers: CountStat[] | null;
  refsScans: LatencyStat[] | null;
  statusScans: LatencyStat[] | null;
  commands: LatencyStat[] | null;
  queueWait: LatencyStat[] | null;
  reads: LatencyStat[] | null;
}

export type Severity = 'ok' | 'degraded' | 'down';

// ComponentStatus matches pr/ui.ComponentStatus — one component (db / github)
// of the aggregated /api/status response. `detail` is component-specific
// extra data the UI can surface in a tooltip.
export interface ComponentStatus {
  severity: Severity;
  message: string;
  detail?: unknown;
}

// HealthStatus is the /api/status payload. Drives both the CLI
// (`gavel system status`) and the PR UI's header status indicator from a
// single source of truth.
export interface HealthStatus {
  overall: Severity;
  database: ComponentStatus;
  github: ComponentStatus;
  checkedAt: string;
}

// Org matches github.Org — a lightweight entry in the header's org chooser
// dropdown. AvatarURL comes straight from the GitHub API so it can be used
// as an <img src>.
export interface Org {
  login: string;
  avatarUrl: string;
}
