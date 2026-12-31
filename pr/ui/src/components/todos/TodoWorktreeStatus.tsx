import { Badge } from '@flanksource/clicky-ui/data';
import type { TodoRunWorktree } from '../../types';
import { useProjectRows } from '../../projectRows';
import { useProjectGit } from '../../projectGitQueries';
import { useGitFocus } from '../../useGitFocus';

export function TodoWorktreeStatus({ dir, worktree }: { dir: string; worktree: TodoRunWorktree }) {
  return (
    <div className="flex flex-col gap-1.5 border-b border-border px-3 py-2 text-xs text-muted-foreground">
      {worktree.path && <span className="break-all font-mono">{worktree.path}</span>}
      {worktree.removed
        ? <span>Worktree removed</span>
        : worktree.path ? <LiveWorktreeStatus dir={dir} path={worktree.path} /> : <span>Worktree path was not recorded</span>}
    </div>
  );
}

function LiveWorktreeStatus({ dir, path }: { dir: string; path: string }) {
  const projects = useProjectRows();
  const project = projects.data?.rows.find(candidate => candidate.dir.replace(/\/+$/, '') === dir.replace(/\/+$/, ''));
  const git = useProjectGit(project?.name ?? '', { enabled: !!project });
  const focus = useGitFocus({ project: project?.name ?? '', worktree: path, enabled: !!project });
  const worktree = git.data?.worktrees.find(candidate => candidate.path === path);
  const error = projects.error?.message || git.error?.message || git.data?.error || worktree?.statusError || focus.error;
  if (error) return <span role="alert">{error}</span>;
  if (projects.isPending || (project && git.isPending)) return <span>Loading worktree status…</span>;
  if (!project) return <span role="alert">No configured project for {dir}</span>;
  if (!worktree) return <span>Worktree unavailable</span>;
  if (!worktree.statusScannedAt) return <span>Waiting for Git status…</span>;
  const changes = worktree.changes;
  const staged = changes.staged + changes.both;
  const unstaged = changes.unstaged + changes.both;
  if (staged + unstaged + changes.untracked + changes.conflict === 0) return <span>Working tree clean</span>;
  return (
    <span className="flex flex-wrap gap-x-3 gap-y-1 tabular-nums">
      <Badge size="xs">{staged} staged</Badge>
      <Badge size="xs">{unstaged} unstaged</Badge>
      <Badge size="xs">{changes.untracked} untracked</Badge>
      {changes.conflict > 0 && <Badge size="xs" tone="danger">{changes.conflict} conflicts</Badge>}
      <Badge size="xs" tone="success">+{changes.adds}</Badge>
      <Badge size="xs" tone="danger">−{changes.dels}</Badge>
    </span>
  );
}
