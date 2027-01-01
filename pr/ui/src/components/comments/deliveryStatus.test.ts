import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import type { NativeListItem } from '@flanksource/clicky-ui/comments/gavel';
import { deliveryStatus } from './deliveryStatus';

const requestedAt = '2026-12-16T19:33:29Z';
type Run = Record<string, unknown>;

function threadWith(run: Run | undefined, extra: Partial<NativeListItem> = {}): NativeListItem {
  return { phase: 'active', content: run ? { agentRun: { requestedAt, target: { label: 'Diagram review' }, ...run } } : {}, ...extra } as NativeListItem;
}

describe('deliveryStatus', () => {
  beforeEach(() => { vi.useFakeTimers(); });
  afterEach(() => { vi.useRealTimers(); });
  const after = (minutes: number) => vi.setSystemTime(Date.parse(requestedAt) + minutes * 60_000);

  it.each([
    ['a failed delivery', { state: 'error', error: 'session ended' }, 1, 'Delivery failed', 'danger'],
    ['a failed delivery Gavel retries', { state: 'error', error: 'no channel', retryAt: '2026-12-16T19:34:00Z' }, 1, 'Retrying delivery', 'warning'],
    ['a delivery just queued', { state: 'queued' }, 1, 'Delivering', 'neutral'],
    ['a delivery nothing picked up', { state: 'queued' }, 5, 'Not started · 5m', 'warning'],
    ['a delivered thread left unanswered', { state: 'sent' }, 17, 'No reply · 17m', 'warning'],
    ['a run that finished silently', { state: 'done' }, 3, 'Ended, no reply', 'warning'],
  ])('reports %s', (_name, run, minutes, label, tone) => {
    after(minutes);
    expect(deliveryStatus(threadWith(run))).toMatchObject({ label, tone });
  });

  it('stays quiet while an agent works, once it replied, when resolved, and without a hand-off', () => {
    after(5);
    const working = deliveryStatus(threadWith({ state: 'sent' }));
    after(60);
    const messages = [{ id: 'm', bodyMarkdown: 'Done', author: { kind: 'agent', id: 'claude:1' }, createdAt: '2026-12-16T19:40:00Z' }] as NativeListItem['messages'];
    expect([working, deliveryStatus(threadWith({ state: 'sent' }, { messages })), deliveryStatus(threadWith({ state: 'sent' }, { phase: 'awaiting_outcome' })), deliveryStatus(threadWith(undefined))])
      .toEqual([undefined, undefined, undefined, undefined]);
  });

  it('still reports no reply when the only agent message predates this hand-off', () => {
    after(20);
    const messages = [{ id: 'm', bodyMarkdown: 'Earlier', author: { kind: 'agent', id: 'claude:1' }, createdAt: '2026-12-16T19:00:00Z' }] as NativeListItem['messages'];
    expect(deliveryStatus(threadWith({ state: 'sent' }, { messages }))?.label).toBe('No reply · 20m');
  });
});
