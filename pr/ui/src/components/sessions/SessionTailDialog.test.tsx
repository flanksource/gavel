import { cleanup, fireEvent, render, screen, within } from '@testing-library/react';
import { afterEach, describe, expect, it, vi } from 'vitest';
import { SessionDialogButton, SessionTailDialog } from './SessionTailDialog';

vi.mock('@flanksource/clicky-ui/ai', async (importOriginal) => ({
  ...await importOriginal<typeof import('@flanksource/clicky-ui/ai')>(),
  SessionTail: ({ src }: { src: string }) => <span>tail {src}</span>,
  SessionInspector: ({ src }: { src: string }) => <span data-testid="full-session">{src}</span>,
}));

afterEach(cleanup);

describe('session dialog', () => {
  it.each([
    { name: 'the compact line', element: <SessionTailDialog sessionId="sess/1" />, trigger: 'tail /api/v1/sessions/sess%2F1' },
    { name: 'the View session button', element: <SessionDialogButton sessionId="sess/1" />, trigger: 'View session' },
  ])('opens the full session from $name and closes it again', ({ element, trigger }) => {
    render(element);
    expect(screen.queryByRole('dialog')).toBeNull();

    fireEvent.click(screen.getByRole('button', { name: trigger }));
    const dialog = screen.getByRole('dialog', { name: 'Session' });
    expect(within(dialog).getByTestId('full-session').textContent).toBe('/api/v1/sessions/sess%2F1');

    fireEvent.keyDown(document, { key: 'Escape' });
    expect(screen.queryByRole('dialog')).toBeNull();
  });
});
