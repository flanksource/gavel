// Wire shapes of the project git endpoints (pr/ui/project_git.go).

// GET /api/projects/git-summary — one entry per project. adds/dels are the
// primary checkout's uncommitted changes only.
export interface ProjectGitSummary {
  name: string;
  base: string;
  adds: number;
  dels: number;
  worktrees: number;
  branches: number;
  // Distinct named branches with uncommitted files in any live worktree,
  // including the primary checkout and base branch.
  uncommittedBranches: number;
  // The primary checkout's current branch.
  branch?: string;
  // Newest commit or uncommitted edit across the live worktrees (RFC 3339);
  // absent when none is dated.
  lastActivityAt?: string;
  // Set when this project's git state could not be read; the other fields are
  // then not meaningful and must not be shown as zero work.
  error?: string;
}

export interface GitWorktreeChanges {
  staged: number;
  unstaged: number;
  both: number;
  untracked: number;
  conflict: number;
  adds: number;
  dels: number;
}

export interface GitWorktree {
  path: string;
  branch: string;
  head: string;
  primary: boolean;
  detached: boolean;
  prunable: boolean;
  changes: GitWorktreeChanges;
  // Commits on the worktree's branch that are not in the base branch.
  ahead: number;
  // Committer date of head (RFC 3339); Go's zero time for a prunable worktree.
  lastCommitAt: string;
  // Newest mtime among the uncommitted files; absent when there are none.
  touchedAt?: string;
  // When this worktree's status was last scanned, changed or not (RFC 3339);
  // absent before its first scan.
  statusScannedAt?: string;
  // Set when the last working-tree scan of this worktree failed; the counts
  // above are then stale.
  statusError?: string;
}

export interface GitBranchDiff {
  commits: number;
  files: number;
  adds: number;
  dels: number;
}

export interface GitBranchInfo {
  name: string;
  head: string;
  ahead: number;
  behind: number;
  // Path of the worktree this branch is checked out in, "" when it has none.
  worktree: string;
  diff: GitBranchDiff;
  // Committer date of head (RFC 3339).
  lastCommitAt: string;
}

// GET /api/projects/{name}/git
export interface ProjectGit {
  base: string;
  currentBranch: string;
  // Whether the primary checkout is on the base branch; merging needs it.
  baseCheckedOut: boolean;
  // The ref the primary checkout tracks (e.g. origin/main); absent when it
  // tracks none or that ref is gone. The counts are the checkout's commits not
  // in it (ahead) and its commits not in the checkout (behind).
  upstream?: string;
  upstreamAhead: number;
  upstreamBehind: number;
  worktrees: GitWorktree[];
  branches: GitBranchInfo[];
  // When the repo's refs (branches, worktree list) were last scanned (RFC
  // 3339); each worktree carries its own statusScannedAt.
  computedAt: string;
  // Advances on every change to this project's git rows; /api/git/stream
  // pushes it so the UI refetches instead of polling.
  generation: number;
  // Set when the last ref scan failed; everything else is then stale.
  error?: string;
}

export type BranchMergeMode = 'squash' | 'incremental';

export interface BranchMergeRequest {
  branch: string;
  mode: BranchMergeMode;
  message?: string;
  /** Local branch to land onto; the base branch when omitted. Must be checked out in a project checkout. */
  target?: string;
}

// POST /api/projects/{name}/branch/merge
export interface BranchMergeResult {
  targetBranch: string;
  // "" when the branch-merge prompt landed it: its post-verify git steps report no SHA.
  landedSha: string;
  mode: BranchMergeMode;
  commits: number;
  worktreeRemoved: boolean;
  branchDeleted: boolean;
}

export interface BranchPRRequest {
  branch: string;
  draft: boolean;
}

// POST /api/projects/{name}/branch/pr
export interface BranchPRResult {
  number: number;
  url: string;
  topicBranch: string;
}

/** A commit offered for cherry-picking: one of a branch's commits not on the target. */
export interface BranchCherryPickCommit {
  hash: string;
  subject: string;
  body?: string;
  authorName: string;
  authorEmail: string;
  authorDate: string;
}

// GET /api/projects/{name}/branch/cherry-pick?branch=&remote=&target=
export interface BranchCherryPickCandidates {
  /** The resolved target: the PR base (origin) or the project's base branch (local) when none was asked for. */
  target: string;
  remote: boolean;
  /** Origin branches, or the local branches checked out in a project checkout. */
  targets: string[];
  /** Newest first. */
  commits: BranchCherryPickCommit[];
}

export interface BranchCherryPickRequest {
  branch: string;
  target: string;
  remote: boolean;
  commits: string[];
  draft?: boolean;
}

// POST /api/projects/{name}/branch/cherry-pick: landedSha for a local target, the PR otherwise.
export interface BranchCherryPickResult {
  targetBranch: string;
  commits: number;
  landedSha?: string;
  number?: number;
  url?: string;
  topicBranch?: string;
}
