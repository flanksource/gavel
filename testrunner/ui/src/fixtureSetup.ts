type Values = Record<string, unknown>;

/** Where a fixture's files come from. */
export type CheckoutMode = 'none' | 'local' | 'remote';
export type WorktreeMode = 'none' | 'new' | 'existing' | 'branch';

export const CHECKOUT_MODES: { id: CheckoutMode; label: string; hint: string }[] = [
  { id: 'none', label: 'In place', hint: 'Runs in the fixture’s own directory.' },
  { id: 'local', label: 'Local repository', hint: 'Runs in a repository on this machine.' },
  { id: 'remote', label: 'Clone', hint: 'Clones a repository before the first step.' },
];

export const WORKTREE_MODES: { id: WorktreeMode; label: string; hint: string }[] = [
  { id: 'none', label: 'None', hint: 'Runs in the checkout itself.' },
  { id: 'new', label: 'New', hint: 'Creates a disposable worktree and removes it afterwards.' },
  { id: 'existing', label: 'Existing', hint: 'Reuses the worktree at a path.' },
  { id: 'branch', label: 'Branch', hint: 'Checks out an existing branch as it is, and keeps it.' },
];

/** The settings each mode reads, in order. */
export const CHECKOUT_FIELDS: Record<CheckoutMode, string[]> = {
  none: [],
  local: ['path', 'ref', 'since'],
  remote: ['url', 'ref', 'connection', 'depth', 'since'],
};
export const WORKTREE_FIELDS: Record<WorktreeMode, string[]> = {
  none: [],
  new: ['base', 'uncommitted', 'ignored', 'keep', 'prefix'],
  existing: ['path'],
  branch: ['branch', 'path'],
};

const values = (value: unknown): Values => (value !== null && typeof value === 'object' && !Array.isArray(value) ? value as Values : {});

/** The checkout's mode; one that names none is read from its url, connection or path, as the runner does. */
export function checkoutMode(checkout: unknown): CheckoutMode {
  const { mode, url, path, connection } = values(checkout);
  if (mode === 'none' || mode === 'local' || mode === 'remote') return mode;
  return url || connection ? 'remote' : path ? 'local' : 'none';
}

export function worktreeMode(worktree: unknown): WorktreeMode {
  const { mode } = values(worktree);
  return mode === 'new' || mode === 'existing' || mode === 'branch' ? mode : 'none';
}

const keep = (from: Values, fields: string[]) => Object.fromEntries(Object.entries(from).filter(([key]) => fields.includes(key)));

/** The checkout in another mode, without the settings that mode does not read. */
export function withCheckoutMode(checkout: unknown, mode: CheckoutMode): Values | undefined {
  if (mode === 'none') return undefined;
  const kept = keep(values(checkout), [...CHECKOUT_FIELDS[mode], 'worktree', 'dirty']);
  return { mode, ...(mode === 'local' ? { path: '.' } : {}), ...kept };
}

export function withWorktreeMode(worktree: unknown, mode: WorktreeMode): Values | undefined {
  return mode === 'none' ? undefined : { mode, ...keep(values(worktree), WORKTREE_FIELDS[mode]) };
}

/** `value` with one key set, or removed when there is nothing to set. */
export function withKey(value: Values, key: string, next: unknown): Values {
  const { [key]: _previous, ...rest } = value;
  return next === undefined || (next !== null && typeof next === 'object' && !Array.isArray(next) && Object.keys(next).length === 0) ? rest : { ...value, [key]: next };
}
