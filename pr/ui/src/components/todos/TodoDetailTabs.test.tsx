import { fireEvent, render, screen } from '@testing-library/react';
import { describe, expect, it, vi } from 'vitest';
import { TodoDetailTabs, type TodoDetailTabKey } from './TodoDetailTabs';
import { verificationAttempts, verificationBadge } from './verificationReport';
import type { TodoSessionAttempt } from '../../types';
import { runUsage } from './runUsageFixture';

describe('verification failure tab', () => {
  const badgeTone = (count: string) => screen.getByText(count).closest('[data-markdown-kind="badge"]')?.getAttribute('data-markdown-tone');

  it.each<TodoDetailTabKey>(['session', 'verification'])('marks only the badge as an error while %s is selected', selected => {
    const onSelect = vi.fn();
    render(<TodoDetailTabs tab={selected} onSelect={onSelect} sessionAttempts={0} verification={{ count: 1, failing: true, title: 'Latest verification failed' }} />);
    const tab = screen.getByRole('button', { name: /Definition of done/ });
    expect(tab.className).not.toMatch(/red-/);
    expect(badgeTone('1')).toBe('danger');
    expect(tab.getAttribute('aria-pressed')).toBe(String(selected === 'verification'));
    expect(onSelect).not.toHaveBeenCalled();
    fireEvent.click(tab);
    expect(onSelect).toHaveBeenCalledWith('verification');
  });

  it('clears the badge error after a newer verification passes', () => {
    const failed: TodoSessionAttempt = {
      promptRunId: 'failed-run', admissionSessionId: 'admission', ordinal: 1, usage: runUsage(), step: 'run',
      requested: {}, resolved: {}, status: 'failed', processActive: false, state: 'failed', phase: 'verify',
      queuedAt: '2026-10-11T10:00:00Z', createdAt: '2026-10-11T10:00:00Z', updatedAt: '2026-10-11T10:01:00Z',
      verification: { kind: 'todo', ran: true, passed: false, state: 'failed', summary: { total: 1, passed: 0, failed: 1, warned: 0, skipped: 0, pending: 0, running: 0, timedout: 0 } },
    };
    const passed: TodoSessionAttempt = {
      ...failed, promptRunId: 'passed-run', ordinal: 2, usage: runUsage(), queuedAt: '2026-10-12T10:00:00Z',
      verification: { ...failed.verification!, passed: true, state: 'passed', summary: { ...failed.verification!.summary, passed: 1, failed: 0 } },
    };
    const props = { tab: 'session' as const, onSelect: vi.fn(), sessionAttempts: 0 };
    const { rerender } = render(<TodoDetailTabs {...props} verification={verificationBadge(verificationAttempts({ attempts: [failed] }))} />);
    expect(badgeTone('1')).toBe('danger');
    rerender(<TodoDetailTabs {...props} verification={verificationBadge(verificationAttempts({ attempts: [passed, failed] }))} />);
    expect(badgeTone('2')).toBe('neutral');
  });
});

describe('sandbox tab', () => {
  const verification = { count: 0, failing: false, title: '' };

  it('is offered on a hosted dashboard, where runs execute in sandboxes', () => {
    const onSelect = vi.fn();
    render(<TodoDetailTabs tab="overview" onSelect={onSelect} verification={verification} sessionAttempts={0} sandbox />);

    fireEvent.click(screen.getByRole('button', { name: /Sandbox/ }));
    expect(onSelect).toHaveBeenCalledWith('sandbox');
  });

  it('is left out where nothing runs in a sandbox', () => {
    render(<TodoDetailTabs tab="overview" onSelect={vi.fn()} verification={verification} sessionAttempts={0} />);

    expect(screen.queryByRole('button', { name: /Sandbox/ })).toBeNull();
  });
});
