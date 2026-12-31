import type React from 'react';
import { fireEvent, render, screen } from '@testing-library/react';
import { describe, expect, it, vi } from 'vitest';
import type { ComboboxOption } from '@flanksource/clicky-ui/components';
import type { TodoSessionAttempt } from '../../types';
import { runUsage } from './runUsageFixture';
import { VerificationAttemptPicker } from './VerificationAttemptPicker';
import { verificationAttempts } from './verificationReport';

vi.mock('@flanksource/clicky-ui/components', () => ({
  Button: ({ children, onClick }: React.ButtonHTMLAttributes<HTMLButtonElement>) => (
    // oxlint-disable-next-line clicky-ui/prefer-clicky-components -- test mock for the Clicky Button itself.
    <button type="button" onClick={onClick}>{children}</button>
  ),
  Combobox: ({ ariaLabel, value, options, onChange }: { ariaLabel: string; value: string; options: ComboboxOption[]; onChange: (value: string) => void }) => (
    // oxlint-disable-next-line clicky-ui/prefer-clicky-components -- test mock for the Clicky Combobox itself.
    <select aria-label={ariaLabel} value={value} onChange={event => onChange(event.target.value)}>
      {options.map(option => <option key={option.value} value={option.value}>{option.label}</option>)}
    </select>
  ),
  Modal: ({ title, children }: { title: string; children: React.ReactNode }) => <section aria-label={title}>{children}</section>,
}));
vi.mock('./VerificationAttemptSession', () => ({ VerificationAttemptSession: ({ attempt }: { attempt: TodoSessionAttempt }) => <p>{attempt.executionSessionId}</p> }));

const attempt = (ordinal: number, over: Partial<TodoSessionAttempt>): TodoSessionAttempt => ({
  promptRunId: `run-${ordinal}`, ordinal, usage: runUsage(), step: 'verify', requested: {}, resolved: {}, status: 'succeeded', processActive: false, state: 'succeeded', phase: 'done',
  queuedAt: `2026-07-30T09:0${ordinal}:00Z`, admissionSessionId: '', createdAt: `2026-07-30T09:0${ordinal}:00Z`, updatedAt: '', verification: null, ...over,
});
const report = (failed: number): TodoSessionAttempt['verification'] => ({
  kind: 'fixture', ran: true, passed: failed === 0, state: failed ? 'failed' : 'passed',
  summary: { total: 5, passed: 5 - failed, failed, warned: 0, skipped: 0, pending: 0, running: 0, timedout: 0 },
});

describe('VerificationAttemptPicker', () => {
  it('lists the attempts newest first with how each went, and reports the one picked', () => {
    const { attempts } = verificationAttempts({ attempts: [attempt(1, { step: 'run', verification: report(0) }), attempt(2, { verification: report(4) })] });
    const onSelect = vi.fn();
    render(<VerificationAttemptPicker attempts={attempts} shown={attempts[0]!} loading={false} onSelect={onSelect} />);

    const picker = screen.getByLabelText<HTMLSelectElement>('Attempt');
    expect(picker.value).toBe('run-2');
    expect([...picker.options].map(option => option.text.split(' · ').slice(0, 2))).toEqual([['#2', '4 failing'], ['run #1', 'passed']]);
    fireEvent.change(picker, { target: { value: 'run-1' } });
    expect(onSelect.mock.calls).toEqual([['run-1']]);
    expect(screen.queryByRole('button', { name: 'Session' })).toBeNull();
  });

  it('opens the session of the attempt shown', () => {
    const { attempts } = verificationAttempts({ attempts: [attempt(1, { verification: report(0), executionSessionId: 'session-abc' })] });
    render(<VerificationAttemptPicker attempts={attempts} shown={attempts[0]!} loading={false} onSelect={() => {}} />);
    fireEvent.click(screen.getByRole('button', { name: 'Session' }));
    expect(screen.getByRole('region', { name: 'Session of attempt #1' }).textContent).toBe('session-abc');
  });

  it('says when nothing has run', () => {
    render(<VerificationAttemptPicker attempts={[]} shown={null} loading={false} onSelect={() => {}} />);
    expect([screen.queryByLabelText('Attempt'), !!screen.getByText('Not run yet')]).toEqual([null, true]);
  });
});
