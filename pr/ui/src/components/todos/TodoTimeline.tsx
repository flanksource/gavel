import { useMemo, useState } from 'react';
import { Button } from '@flanksource/clicky-ui/components';
import { Badge, Markdown, Timeline, type TimelineItem } from '@flanksource/clicky-ui/data';
import { UiAdd, UiCheck, UiChevronDown, UiChevronUp, UiCircleFilled, UiComment, UiDiff, UiGitMerge, UiHistory, UiRefresh } from '@flanksource/clicky-ui/icons';
import type { TodoEvent } from '../../types';
import { COMMENT_RESOLVED_KIND, lineComments, type LineComment } from './lineComments';
import { landingFromPayload, TodoRunLandingSummary } from './TodoRunLandingSummary';
import { timeAgo } from '../../utils';
import { RelativeTime } from '../RelativeTime';

type EventVisual = Pick<TimelineItem, 'icon' | 'tone'> & { action: string };

// Imported and native events may use CamelCase kinds. Map the known ones to an
// icon + disc tone + verb phrase; anything else falls
// back to a neutral dot with the kind humanized ("StatusChanged" -> "status changed").
function eventVisual(kind?: string): EventVisual {
  switch (kind) {
    case 'IssueCreated':
      return { icon: UiAdd, tone: 'success', action: 'created this issue' };
    case 'IssueUpdated':
      return { icon: UiDiff, tone: 'info', action: 'updated this issue' };
    case 'comment':
      return { icon: UiComment, tone: 'neutral', action: 'commented' };
    case 'run_landed':
      return { icon: UiGitMerge, tone: 'success', action: 'landed the run' };
    default:
      return { icon: UiCircleFilled, tone: 'neutral', action: humanizeKind(kind) };
  }
}

function humanizeKind(kind?: string): string {
  if (!kind) return 'logged an event';
  return kind.replace(/([a-z0-9])([A-Z])/g, '$1 $2').toLowerCase();
}

// Imported events may record the actor as an opaque id. Those carry no meaning
// in the timeline, so surface the
// actor only when it's a human-readable name; an id renders nothing.
const OPAQUE_ACTOR_ID = /^[0-9a-f]{32}$|^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$/i;

function actorName(actor?: string): string | undefined {
  const name = actor?.trim();
  if (!name || OPAQUE_ACTOR_ID.test(name)) return undefined;
  return name;
}

// Imported events may carry a zero-time sentinel when the source omitted a timestamp.
// Returns the epoch ms (null when absent, used to sort), a relative age for
// display ("2h ago"), and the absolute timestamp for the hover title.
function eventTime(timestamp?: string): { ms: number | null; age: string; full: string } {
  if (!timestamp || timestamp.startsWith('0001-01-01')) return { ms: null, age: '', full: '' };
  const parsed = new Date(timestamp);
  const ms = parsed.getTime();
  if (Number.isNaN(ms)) return { ms: null, age: '', full: '' };
  return { ms, age: timeAgo(timestamp), full: parsed.toLocaleString() };
}

// Sort by timestamp (desc = newest first by default). Events without a usable
// timestamp keep their original relative order, pinned to the bottom either way.
function sortEvents(events: TodoEvent[], desc: boolean) {
  return events
    .map((event, index) => ({ event, index, ms: eventTime(event.timestamp).ms }))
    .sort((a, b) => {
      if (a.ms === null || b.ms === null) {
        if (a.ms === b.ms) return a.index - b.index;
        return a.ms === null ? 1 : -1;
      }
      return desc ? b.ms - a.ms : a.ms - b.ms;
    });
}

const labelChip = (text: string, extra = '') => (
  <span className={`rounded bg-muted px-1.5 py-0.5 font-mono text-[11px] text-foreground ${extra}`}>{text}</span>
);

// A run_landed event's detail lives in its payload (via, target branch, landed
// sha, PR); a payload that does not read as a landing says what is wrong.
function landedBody(event: TodoEvent): TimelineItem['body'] {
  const landing = landingFromPayload(event.payload);
  if (typeof landing === 'string') {
    return <span className="text-xs text-red-600">Unreadable landing payload: {landing}</span>;
  }
  return <TodoRunLandingSummary landing={landing} />;
}

// Timeline only renders the body bubble when `body` is set, so a title with
// no body content is surfaced in the body slot rather than the header.
function eventBody(event: TodoEvent): Pick<TimelineItem, 'bodyHeader' | 'body'> {
  if (event.kind === 'run_landed') return { body: landedBody(event) };
  const title = event.title?.trim();
  const body = event.body?.trim();
  if (body) return { bodyHeader: title || undefined, body: <Markdown text={body} className="text-xs" /> };
  return { body: title || undefined };
}

const anchorChip = (comment: LineComment) => (
  <span className="rounded bg-muted px-1.5 py-0.5 font-mono text-[11px] text-foreground" title={comment.anchor.lineText}>
    {comment.anchor.path}:{comment.anchor.line}
  </span>
);

// A comment_resolved event reads as "resolved/reopened a comment" on the line
// it targeted; its payload.resolved says which way the comment moved.
function resolutionVisual(event: TodoEvent): EventVisual {
  return event.payload?.resolved === false
    ? { icon: UiRefresh, tone: 'neutral', action: 'reopened a comment' }
    : { icon: UiCheck, tone: 'success', action: 'resolved a comment' };
}

function toTimelineItem(event: TodoEvent, index: number, anchored: Map<string, LineComment>): TimelineItem {
  const visual = event.kind === COMMENT_RESOLVED_KIND ? resolutionVisual(event) : eventVisual(event.kind);
  const lineComment = event.kind === COMMENT_RESOLVED_KIND ? anchored.get(String(event.payload?.commentId)) : event.id ? anchored.get(event.id) : undefined;
  const time = eventTime(event.timestamp);
  const label = event.label?.trim();
  const oldLabel = event.old_label?.trim();
  const newLabel = event.new_label?.trim();
  const { bodyHeader: eventHeader, body: bodyNode } = eventBody(event);
  const bodyHeader = lineComment && event.kind !== COMMENT_RESOLVED_KIND
    ? (
      <span className="inline-flex items-center gap-1.5">
        {anchorChip(lineComment)}
        {lineComment.resolved && <Badge variant="outline" size="sm">Resolved</Badge>}
      </span>
    )
    : eventHeader;

  return {
    id: event.id || index,
    icon: visual.icon,
    tone: visual.tone,
    actor: actorName(event.actor),
    action: (
      <>
        {visual.action}
        {oldLabel || newLabel ? (
          <span className="ml-1.5 inline-flex items-center gap-1">
            {oldLabel && labelChip(oldLabel, 'line-through opacity-70')}
            <span className="text-muted-foreground">→</span>
            {newLabel && labelChip(newLabel)}
          </span>
        ) : (
          label && <span className="ml-1.5">{labelChip(label)}</span>
        )}
        {event.kind === COMMENT_RESOLVED_KIND && lineComment && <span className="ml-1.5">{anchorChip(lineComment)}</span>}
        {event.short_id && <span className="ml-1.5 font-mono text-[11px]">{event.short_id}</span>}
      </>
    ),
    timestamp: time.age && event.timestamp ? <RelativeTime iso={event.timestamp} title={time.full} /> : undefined,
    bodyHeader,
    body: bodyNode,
  };
}

function activitySummary(event: TodoEvent) {
  const status = event.payload?.status;
  switch (event.kind) {
    case 'created': return 'Created this todo';
    case 'prompt_run_activated': return 'Activated the session';
    case 'attempt': return typeof status === 'string' ? `Run ${status}` : 'Recorded a run';
    case 'lifecycle_outcome':
      if (status === 'keep') return 'Kept the current status';
      return typeof status === 'string' ? `Set status to ${status.replaceAll('_', ' ')}` : 'Recorded the run outcome';
    case 'comment': return event.actor === 'gavel' && event.body?.startsWith('**Todo run started**') ? 'Started a run' : null;
    default: return null;
  }
}

export function TodoTimeline({ events, compact }: { events: TodoEvent[]; compact?: boolean }) {
  const [desc, setDesc] = useState(true);
  const [expanded, setExpanded] = useState<TimelineItem['id']>();
  const items = useMemo(() => {
    const anchored = new Map(lineComments(events).map(comment => [comment.event.id!, comment]));
    return sortEvents(events, desc).map(({ event, index }) => {
      const item = toTimelineItem(event, index, anchored);
      if (!compact || anchored.has(event.id ?? '')) return item;
      const summary = activitySummary(event);
      const bodyHeader = event.title === event.kind ? undefined : item.bodyHeader;
      if (!summary) return { ...item, bodyHeader };
      const body = event.body?.trim() || event.title !== event.kind ? item.body : null;
      const open = expanded === item.id;
      return {
        ...item,
        actor: event.actor === 'gavel' ? undefined : item.actor,
        action: body ? (
          <button type="button" className="inline-flex items-center gap-1 text-foreground hover:text-primary" title={event.id}
            aria-expanded={open} onClick={() => setExpanded(open ? undefined : item.id)}>
            {summary}<UiChevronDown className={`text-xs text-muted-foreground ${open ? '' : '-rotate-90'}`} />
          </button>
        ) : <span title={event.id}>{summary}</span>,
        bodyHeader,
        body: open ? body : undefined,
      };
    });
  }, [events, desc, compact, expanded]);

  return (
    <section className="overflow-hidden rounded-lg border border-border bg-card shadow-sm">
      <div className="flex items-center gap-2 border-b border-border bg-muted/30 px-3 py-2.5">
        <span className="inline-flex h-6 w-6 shrink-0 items-center justify-center rounded-md border border-border bg-background text-muted-foreground">
          <UiHistory className="text-xs" />
        </span>
        <span className="min-w-0 flex-1 truncate text-xs font-semibold uppercase tracking-wide text-muted-foreground">History</span>
        <span className="rounded-full border border-border bg-background px-1.5 py-0.5 text-[11px] tabular-nums text-muted-foreground">{events.length}</span>
        <Button
          variant="ghost"
          type="button"
          onClick={() => setDesc(d => !d)}
          className="inline-flex h-auto items-center gap-1 rounded px-1.5 py-0.5 text-[11px] text-muted-foreground hover:bg-muted hover:text-foreground"
          title={desc ? 'Newest first' : 'Oldest first'}
          aria-label="Toggle timeline sort order"
        >
          {desc ? <UiChevronDown className="text-xs" /> : <UiChevronUp className="text-xs" />}
          {desc ? 'Newest' : 'Oldest'}
        </Button>
      </div>
      <div className="px-3 py-3">
        <Timeline items={items} />
      </div>
    </section>
  );
}
