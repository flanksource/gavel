import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { fireEvent, render, screen, waitFor } from '@testing-library/react';
import { afterEach, expect, it, vi } from 'vitest';
import { projectScope, type InboxItem } from '@flanksource/clicky-ui/comments/gavel';
import { SendCommentDialog } from './SendCommentDialog';

afterEach(() => vi.unstubAllGlobals());

it('asks before handing a thread to another agent while the first may still be working, then takes it over', async () => {
  const scope = projectScope('Acme UI');
  const sent: Array<{ requestId: string; target: Record<string, unknown> }> = [];
  vi.stubGlobal('fetch', (input: string, init?: RequestInit) => {
    const { pathname } = new URL(input, 'http://localhost');
    if (!pathname.endsWith('/deliver')) return Promise.resolve(Response.json([{ id: 'editor-comments' }]));
    const body = JSON.parse(String(init?.body)) as (typeof sent)[number];
    sent.push(body);
    return Promise.resolve(body.target.takeover
      ? Response.json({ id: 'ui' })
      : Response.json({ error: 'session first is still working on comment ui' }, { status: 423 }));
  });
  const onClose = vi.fn();
  const item = { scope, project: 'Acme UI', thread: { id: 'ui', version: 7, phase: 'active' } } as unknown as InboxItem;
  render(<QueryClientProvider client={new QueryClient({ defaultOptions: { queries: { retry: false } } })}>
    <SendCommentDialog item={item} choice={{ kind: 'run', fresh: true }} onClose={onClose} refresh={() => Promise.resolve()} />
  </QueryClientProvider>);

  fireEvent.click(screen.getByRole('button', { name: 'Send comment' }));
  expect((await screen.findByRole('alert')).textContent).toContain('still working on comment ui');
  expect(onClose).not.toHaveBeenCalled();
  fireEvent.click(screen.getByRole('button', { name: 'Send to the new agent anyway' }));

  await waitFor(() => expect(onClose).toHaveBeenCalled());
  expect(sent.map(request => request.target)).toEqual([
    { kind: 'run', prompt: 'editor-comments', fresh: true }, { kind: 'run', prompt: 'editor-comments', fresh: true, takeover: true },
  ]);
  expect(sent[0]!.requestId).not.toBe(sent[1]!.requestId);
});
