import type { TodoCounts } from '../types';
import { Badge } from '@flanksource/clicky-ui/data';
import { UiCheck, UiPlay } from '@flanksource/clicky-ui/icons';

export function TodoBadge({ counts }: { counts?: TodoCounts }) {
  if (!counts || counts.open <= 0) return null;
  return (
    <span
      title={`${counts.open} open todo${counts.open === 1 ? '' : 's'}${counts.inProgress > 0 ? `, ${counts.inProgress} in progress` : ''}`}
    >
      <Badge size="xs" tone="info" icon={UiCheck} className="tabular-nums">
        {counts.open}
        {counts.inProgress > 0 && (
          <span className="ml-1 inline-flex items-center gap-0.5">
            <UiPlay className="text-[10px]" />{counts.inProgress}
          </span>
        )}
      </Badge>
    </span>
  );
}
