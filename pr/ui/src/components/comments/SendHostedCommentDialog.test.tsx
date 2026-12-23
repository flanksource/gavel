// Tests the hosted comment dialog's model choice: a run waits for a model to be picked while no
// key of the organization's runs the default model's provider.
import { render, screen, waitFor } from '@testing-library/react';
import { afterEach, expect, it, vi } from 'vitest';
import type { InboxItem } from '@flanksource/clicky-ui/comments/gavel';
import { SendHostedCommentDialog } from './SendCommentDialog';
import { queryTestWrapper } from '../todos/queryTestWrapper';

// The preview is the server's answer for the repository's default model; this dialog only reads it.
vi.mock('./queries', async importOriginal => ({
  ...(await importOriginal<object>()),
  commentClient: () => ({
    previewDelivery: async () => ({ specHash: 'spec', model: 'claude-opus-5-5' }),
    deliver: vi.fn(),
  }),
}));

const item = { scope: 'acme/api', thread: { id: 'thread', version: 1, phase: 'active' } } as unknown as InboxItem;

function stubMenu(models: unknown[]) {
  vi.stubGlobal('fetch', vi.fn(async () => Response.json(models)));
}

afterEach(() => vi.unstubAllGlobals());

it('waits for a model to be picked while no key runs the default model\'s provider', async () => {
  stubMenu([{ id: 'qwen', label: 'Qwen3 Coder', provider: 'openrouter', runtime: { model: 'openrouter/qwen/qwen3-coder' } }]);
  render(<SendHostedCommentDialog item={item} onClose={vi.fn()} refresh={async () => {}} />, { wrapper: queryTestWrapper() });

  expect(await screen.findByText('Pick a model: this organization has no Anthropic key for the default model, claude-opus-5-5.')).toBeTruthy();
  expect(screen.getByRole<HTMLButtonElement>('button', { name: 'Start run' }).disabled).toBe(true);
});

it('starts a run on the default model when a key of its provider is in use', async () => {
  stubMenu([{ id: 'claude-opus-5-5', label: 'Claude Opus 5.5', provider: 'anthropic', runtime: { model: 'claude-opus-5-5' } }]);
  render(<SendHostedCommentDialog item={item} onClose={vi.fn()} refresh={async () => {}} />, { wrapper: queryTestWrapper() });

  await waitFor(() => expect(screen.getByRole<HTMLButtonElement>('button', { name: 'Start run' }).disabled).toBe(false));
  expect(screen.queryByText(/^Pick a model:/)).toBeNull();
});
