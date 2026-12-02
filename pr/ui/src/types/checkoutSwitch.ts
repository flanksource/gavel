// Wire shapes of /api/projects/{name}/checkout/switch (pr/ui/project_checkout_switch.go).

// promote rebases the checked-out branch onto the upstream and renames it over the target branch.
export type CheckoutSync = 'none' | 'fast-forward' | 'promote' | 'reset';

export interface CheckoutSwitchCommit {
  sha: string;
  subject: string;
}

// GET — read from the last-fetched upstream; the POST fetches before syncing.
export interface CheckoutSwitchPlan {
  repo: string;
  // Branch the primary checkout is on; "" when detached.
  current: string;
  head: string;
  branch: string;
  branchHead: string;
  // Absent when the branch tracks no upstream; upstreamHead is absent when it is gone.
  upstream?: string;
  upstreamHead?: string;
  ahead: number;
  behind: number;
  // Branch commits no other ref holds and the upstream has not landed: a reset orphans these.
  unpreserved: CheckoutSwitchCommit[];
  // Commits the branch has that the current branch lacks: a promote rebases onto the branch first, carrying these.
  branchOnly: CheckoutSwitchCommit[];
  // Commits the current branch has that the branch lacks.
  currentAhead: number;
  dirtyCount: number;
  checkedOutIn?: string;
}

export interface CheckoutSwitchRequest {
  branch: string;
  expectedHead: string;
  sync: CheckoutSync;
  // Retry a conflicted promote by merging instead of rebasing.
  fallback?: 'merge';
}

// 409 body of the POST when a promote conflicted; nothing in the checkout changed.
export interface CheckoutSwitchConflict {
  step: 'onto-branch' | 'onto-upstream';
  files: string[];
  // "merge" when the merge fallback was the attempt that conflicted.
  fallback: '' | 'merge';
}

// POST /checkout/switch/resolve — starts an agent run that resolves the conflict.
export interface CheckoutSwitchResolveRequest {
  branch: string;
  expectedHead: string;
}

// 202: the run is launched asynchronously, so sessionId is empty here; the
// run's stream (/api/captain/prompt/runs/{runId}/stream) names the session.
export interface CheckoutSwitchResolveRun {
  runId: string;
  sessionId: string;
}

// POST — the previous* fields say where to go back to.
export interface CheckoutSwitchResult {
  branch: string;
  head: string;
  sync: CheckoutSync;
  previousBranch: string;
  previousHead: string;
  previousBranchHead: string;
}
