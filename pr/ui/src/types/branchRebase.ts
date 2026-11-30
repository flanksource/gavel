export type RebaseStrategy = 'rebase' | 'merge';

// RebaseStart is how a new operation brings the branch up to date: rebasing
// onto the target, or merging the target in.
export interface RebaseStart {
  target: string;
  strategy: RebaseStrategy;
  rebaseMerges?: boolean;
  noFastForward?: boolean;
}

export interface RebaseOperation {
  id: string;
  worktree: string;
  branch: string;
  strategy: RebaseStrategy;
  rebaseMerges?: boolean;
  noFastForward?: boolean;
  target: string;
  targetSha: string;
  originalHead: string;
  stashSha: string;
  phase: string;
  error: string;
  conflicts: string[];
  aborted: boolean;
  // Set when an abort retired an operation whose rebase no longer existed in git: its saved edits stay in stash stashSha.
  stashKept?: boolean;
}

export interface RebaseContext {
  executable: string;
  branch: string;
  head: string;
  dirtyCount: number;
  targets: { ref: string; label: string }[];
  operation: RebaseOperation | null;
}

// ConflictSide is one version git holds for an unmerged path; present is false
// when that side added or deleted it.
export interface ConflictSide {
  label: string;
  content: string;
  present: boolean;
}

// ConflictFile is a conflicted path of a paused operation: the working file with
// its markers beside the base and both sides. ours is the line being built on
// (the target when rebasing, the branch when merging); theirs is being applied.
export interface ConflictFile {
  path: string;
  content: string;
  exists: boolean;
  base: ConflictSide;
  ours: ConflictSide;
  theirs: ConflictSide;
}
