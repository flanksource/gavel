import { fireEvent, render, screen } from '@testing-library/react';
import { describe, expect, it, vi } from 'vitest';
import type { WorktreeRecovery } from './sessionChat';
import { WorktreeRecoveryPrompt } from './WorktreeRecoveryPrompt';

const MESSAGE = 'Send session message: session worktree /repo/wt was removed and cannot be recreated';
const OFFER = { path: '/repo/wt', branch: 'shell/1', head: 'abc1234def5678', recoveries: ['new', 'head'] as WorktreeRecovery[] };

function renderPrompt(recoveries: WorktreeRecovery[] = OFFER.recoveries) {
  const recover = vi.fn();
  const dismiss = vi.fn();
  render(<WorktreeRecoveryPrompt message={MESSAGE} offer={{ ...OFFER, recoveries }} recover={recover} dismiss={dismiss} />);
  return { recover, dismiss };
}

describe('WorktreeRecoveryPrompt', () => {
  it('explains the refusal and offers each recovery Captain lists', () => {
    renderPrompt();

    expect(screen.getByRole('alert').textContent).toContain(MESSAGE);
    expect(screen.getAllByRole('button').map(button => button.textContent)).toEqual([
      'New worktree from HEAD',
      'Restore last commit abc1234d',
      'Cancel',
    ]);
  });

  it.each([
    ['New worktree from HEAD', 'new'],
    ['Restore last commit abc1234d', 'head'],
  ])('recovers with %s', (label, recovery) => {
    const { recover } = renderPrompt();

    fireEvent.click(screen.getByRole('button', { name: label }));

    expect(recover).toHaveBeenCalledWith(recovery);
  });

  it('offers only a new worktree when the last commit is gone', () => {
    renderPrompt(['new']);

    expect(screen.queryByRole('button', { name: /Restore last commit/ })).toBeNull();
  });

  it('dismisses on cancel', () => {
    const { dismiss, recover } = renderPrompt();

    fireEvent.click(screen.getByRole('button', { name: 'Cancel' }));

    expect(dismiss).toHaveBeenCalledOnce();
    expect(recover).not.toHaveBeenCalled();
  });
});
