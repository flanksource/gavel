import { Badge, type BadgeTone } from '@flanksource/clicky-ui/data';
import type { TodoItem } from '../../types';

export function prStatusTone(status: string): BadgeTone {
  switch (status.toUpperCase()) {
    case 'OPEN': return 'info';
    case 'MERGED':
    case 'MERGEABLE':
    case 'APPROVED': return 'success';
    case 'CONFLICTING':
    case 'CHANGES_REQUESTED': return 'danger';
    case 'REVIEW_REQUIRED': return 'warning';
    default: return 'neutral';
  }
}

export function TodoPRBadge({ pr, link = false }: { pr: NonNullable<TodoItem['pr']>; link?: boolean }) {
  const badge = <Badge size="xs" tone="info">PR #{pr.number}</Badge>;
  return link
    ? <a href={pr.url} target="_blank" rel="noreferrer" title={pr.url} className="inline-flex shrink-0" onClick={event => event.stopPropagation()}>{badge}</a>
    : <span title={pr.url} className="inline-flex shrink-0">{badge}</span>;
}
