import type { NativeListItem } from '@flanksource/clicky-ui/comments/gavel';
import { ageShort } from '../../utils';

/** The HTTP status Gavel answers when another agent may still be working on the thread. */
export const AGENT_BUSY_STATUS = 423;

const QUEUED_GRACE_MS = 2 * 60_000;
const REPLY_GRACE_MS = 10 * 60_000;

export type DeliveryStatus = { label: string; tone: 'neutral' | 'warning' | 'danger'; title: string };

/**
 * What an active thread's hand-off needs a person to know: it failed, has not
 * reached an agent, or has gone unanswered. Undefined while it runs normally.
 */
export function deliveryStatus(thread: Pick<NativeListItem, 'phase' | 'content' | 'messages'>): DeliveryStatus | undefined {
  const run = thread.content?.agentRun as (NonNullable<NonNullable<NativeListItem['content']>['agentRun']> & { retryAt?: string }) | undefined;
  if (!run || thread.phase !== 'active') return undefined;
  const requested = Date.parse(run.requestedAt);
  const waited = Date.now() - requested;
  const target = run.target?.label ?? run.sessionId ?? 'an agent';
  if (run.state === 'error') {
    const cause = run.error ?? 'The delivery failed';
    return run.retryAt
      ? { label: 'Retrying delivery', tone: 'warning', title: `${cause}. Gavel retries at ${new Date(run.retryAt).toLocaleTimeString()}` }
      : { label: 'Delivery failed', tone: 'danger', title: cause };
  }
  const replied = thread.messages?.some(message => message.author.kind === 'agent' && Date.parse(message.createdAt) > requested);
  if (replied) return undefined;
  const age = ageShort(run.requestedAt);
  if (run.state === 'queued') {
    return waited < QUEUED_GRACE_MS
      ? { label: 'Delivering', tone: 'neutral', title: `Waiting for ${target} to start` }
      : { label: `Not started · ${age}`, tone: 'warning', title: `${target} has not started on this thread` };
  }
  if (run.state === 'done') return { label: 'Ended, no reply', tone: 'warning', title: `${target} finished without replying` };
  return waited < REPLY_GRACE_MS
    ? undefined
    : { label: `No reply · ${age}`, tone: 'warning', title: `${target} received this thread ${age} ago and has not replied` };
}
