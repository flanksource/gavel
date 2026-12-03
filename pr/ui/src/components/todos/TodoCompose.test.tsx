import { cleanup, fireEvent, render, screen, waitFor } from '@testing-library/react';
import { afterEach, describe, expect, it, vi } from 'vitest';
import { TodoCommentBox } from './TodoCompose';

const COMMENT = 'Use the staging database instead';

afterEach(cleanup);

describe('TodoCommentBox', () => {
  it.each([
    [true, 'Comment & send', 'Leave a comment — also sent to the running session…'],
    [false, 'Comment', 'Leave a comment…'],
  ])('with sendsToSession=%s labels the submit "%s"', (sendsToSession, button, placeholder) => {
    render(<TodoCommentBox closed={false} busy={false} sendsToSession={sendsToSession} onComment={vi.fn()} />);
    expect(screen.getByRole('button', { name: button })).toBeTruthy();
    expect(screen.getByLabelText('Comment body').getAttribute('placeholder')).toBe(placeholder);
  });

  it('posts the trimmed comment and clears the draft once it is saved', async () => {
    const onComment = vi.fn(async () => true);
    render(<TodoCommentBox closed={false} busy={false} sendsToSession onComment={onComment} />);
    const input = screen.getByLabelText('Comment body') as HTMLInputElement;

    fireEvent.change(input, { target: { value: `  ${COMMENT}  ` } });
    fireEvent.click(screen.getByRole('button', { name: 'Comment & send' }));

    await waitFor(() => expect(input.value).toBe(''));
    expect(onComment).toHaveBeenCalledWith(COMMENT, false);
  });
});
