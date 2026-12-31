import { Badge } from '@flanksource/clicky-ui/data';
import { UiDiff } from '@flanksource/clicky-ui/icons';

// GitChangesBadge surfaces a workspace's uncommitted change count (staged,
// unstaged, untracked). Rendered only when there is at least one change.
export function GitChangesBadge({ count }: { count?: number }) {
  if (!count || count <= 0) return null;
  return (
    <span title={`${count} uncommitted change${count === 1 ? '' : 's'}`}>
      <Badge size="xs" tone="warning" icon={UiDiff} className="tabular-nums">{count}</Badge>
    </span>
  );
}
