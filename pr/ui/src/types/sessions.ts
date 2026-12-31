import type { ApprovalKind, ApprovalRequest } from '@flanksource/clicky-ui/ai';
import type { VerifyReport } from '@flanksource/clicky-ui/data';

// Rolled-up stats for a TODO's agent session (see /api/todos/session/stats):
// identity (agent/model/effort), elapsed time, token usage and derived cost.
// Mirrors cmux.SessionStats. found=false means the session produced no log yet.
export interface SessionStats {
  sessionId?: string;
  agent?: string;
  model?: string;
  effort?: string;
  startedAt?: string;
  updatedAt?: string;
  durationMs: number;
  inputTokens: number;
  outputTokens: number;
  cacheReadTokens: number;
  cacheCreationTokens: number;
  totalTokens: number;
  // Live context-window occupancy (latest turn's input + cache), reset by each
  // compaction — surfaced as the token figure instead of the ever-growing total.
  contextTokens: number;
  // Total context-window size (tokens) for the model, from captain's pricing
  // registry; 0 when the model is unknown. Denominator for the context bar.
  contextWindow: number;
  turns: number;
  // Number of context compactions seen so far; each shrinks contextTokens.
  compactions: number;
  costUsd: number;
  inProgress: boolean;
  found: boolean;
  // Agent activity, pending approval, or the terminal runtime/verification state.
  state?: 'thinking' | 'working' | 'ask' | 'approval' | 'completed' | 'error' | 'verification_failed';
  // Operational failure reason when state === 'error'.
  error?: string;
  verification?: VerifyReport;
  // Pending tool-permission requests awaiting the user's approve/deny/respond.
  // Non-empty (and state === 'approval') only while a driver is blocked on at
  // least one. Also served standalone by GET /api/todos/session/approvals.
  approvals?: TodoSessionApproval[];
}

export interface SessionRuntimeSelection {
  provider?: string;
  // mode is the runtime mechanism: api | agent | cli | cmux.
  mode?: string;
  model?: string;
  effort?: string;
}

// What became of the git worktree a run was isolated in — captain's
// api.WorktreeState. The agent's own work is setup..head; base..setup is the
// setup snapshot of work-in-progress copied from the source checkout.
export interface TodoRunWorktree {
  repo?: string;
  path?: string;
  branch?: string;
  base?: string;
  setup?: string;
  head?: string;
  // kept: teardown left the worktree in place for keptReason, holding the
  // uncommitted `dirty` paths.
  kept?: boolean;
  keptReason?: string;
  dirty?: string[];
  removed?: boolean;
  // branchDeleted: teardown also deleted a branch that held nothing past setup.
  branchDeleted?: boolean;
}

// One commit a run made (captain's api.CommitRecord).
export interface TodoRunCommit {
  sha: string;
  message?: string;
}

// A run's recorded workspace (captain's api.WorkspaceRecord): where it ran, the
// worktree it was isolated in (absent when it worked in the checkout itself),
// and the commits it made.
export interface TodoRunWorkspace {
  cwd?: string;
  worktree?: TodoRunWorktree;
  commits?: TodoRunCommit[];
}

// How a run's worktree commits reached a branch (gavel's native.RunLanding):
// cherry-picked onto the checkout's branch (`merge`), or opened as a pull
// request (`pr`). landedSha is the tip that carries the run's commits — the
// checkout's HEAD after a merge, the PR's topic head after a PR.
export interface TodoRunLanding {
  promptRunId: string;
  via: 'merge' | 'pr';
  targetBranch: string;
  landedSha: string;
  prNumber?: number;
  prUrl?: string;
  // How many commits the landing carried (setup..head at land time).
  commitCount: number;
  // When the run's worktree branch was deleted, once every commit was
  // confirmed landed; absent while the branch is kept.
  branchDeletedAt?: string;
  landedAt: string;
}

// POST /api/todos/land: 200 {landing}; 500 {landing, error} when the landing
// was recorded but the worktree cleanup after it failed.
export interface TodoLandResponse {
  landing: TodoRunLanding;
  error?: string;
}

// What one run spent (gavel's native.RunUsage). Runs that resumed one another
// share an agent session; each still counts only its own model calls, so the
// runs of a todo add up to its runTotals.
export interface TodoRunUsage {
  // The time the run worked, without the time it waited for an answer or an
  // approval (waitedMs).
  durationMs: number;
  waitedMs: number;
  costUsd: number;
  inputTokens: number;
  outputTokens: number;
  reasoningTokens: number;
  cacheReadTokens: number;
  cacheWriteTokens: number;
  totalTokens: number;
  // The run's last model call; 0 when no call reported its context.
  contextTokens: number;
  contextWindow: number;
}

export interface TodoSessionAttempt {
  promptRunId: string;
  ordinal: number;
  step: string;
  mode?: string;
  driver?: string;
  requested: SessionRuntimeSelection;
  resolved: SessionRuntimeSelection;
  provider?: string;
  // runtimeMode is the mechanism the model ran on; `mode` above is the run mode
  // (run/plan) — two different axes that share a word.
  runtimeMode?: string;
  model?: string;
  effort?: string;
  status: string;
  pid?: number;
  processActive: boolean;
  state: string;
  phase: string;
  queuedAt: string;
  startedAt?: string;
  finishedAt?: string;
  durationMs?: number;
  error?: string;
  resultText?: string;
  resultJson?: Record<string, unknown>;
  // The step's captain VerifyReport — a running snapshot while the attempt is
  // live, the terminal result once it finishes. Always sent now (null for an
  // attempt that was never verified) — see todo_session_detail.go's
  // todoAttemptDetail.Verification.
  verification: VerifyReport | null;
  usage: TodoRunUsage;
  // Recorded after setup, before the first turn; updated with the final outcome.
  workspace?: TodoRunWorkspace;
  // How the run's commits were landed; absent until `todo land` records one.
  landing?: TodoRunLanding;
  // Why gavel could not persist the outcome of a run Captain had finished. The
  // attempt failed: `status` reads failed and `error` carries this, while
  // `state` stays the run state Captain filed.
  outcomeError?: string;
  admissionSessionId: string;
  executionSessionId?: string;
  providerSessionId?: string;
  canStop?: boolean;
  stopping?: boolean;
  createdAt: string;
  updatedAt: string;
}

// GET /api/todos/session/detail: the todo's attempts, newest first. The
// transcript behind each is Captain's, loaded from /api/v1/sessions/{id}.
export interface TodoSessionDetailResponse {
  attempts: TodoSessionAttempt[];
}

// TodoSessionApproval is a tool-permission request a driver surfaced for human
// review; the dashboard answers it via POST /api/todos/session/approve with
// `{approvalId, action: "approve" | "deny" | "respond" | "cancel", message?,
// input?, scope?, grants?}`. Form content and question answers travel as
// `input` on a respond; cancel is a deny that also interrupts the turn.
export interface TodoSessionApproval {
  approvalId: string;
  sessionId: string;
  toolUseId?: string;
  tool: string;
  input?: Record<string, unknown>;
  // What kind of approval this is, and the stored request document behind it
  // (Captain's ApprovalRequest). Both absent on an untyped tool approval.
  kind?: ApprovalKind;
  request?: ApprovalRequest;
}
