// Tests the hosted model menu: which models the organization's keys run, and when a hosted run
// must name one because its default model's provider has no key.
import { render, renderHook, screen, waitFor } from '@testing-library/react';
import { afterEach, expect, it, vi } from 'vitest';
import { HostedModelPicker, useHostedModelCheck } from './HostedModelPicker';
import { queryTestWrapper } from './todos/queryTestWrapper';

const claude = { id: 'claude-opus-5-5', label: 'Claude Opus 5.5', provider: 'anthropic', runtime: { model: 'claude-opus-5-5' } };
const qwen = { id: 'openrouter/qwen/qwen3-coder', label: 'Qwen3 Coder', provider: 'openrouter', runtime: { model: 'openrouter/qwen/qwen3-coder' } };

// stubMenu answers /api/chat/models with the models the caller's keys run.
function stubMenu(models: unknown[]) {
  vi.stubGlobal('fetch', vi.fn(async (input: RequestInfo | URL) => {
    if (new URL(String(input), 'http://gavel').pathname === '/api/chat/models') return Response.json(models);
    throw new Error(`unexpected request ${String(input)}`);
  }));
}

afterEach(() => vi.unstubAllGlobals());

const reason = 'Pick a model: this organization has no Anthropic key for the default model, claude-opus-5-5.';

it('asks for a model when no key runs the default model\'s provider', async () => {
  stubMenu([qwen]);
  const { result } = renderHook(() => useHostedModelCheck(true), { wrapper: queryTestWrapper() });
  await waitFor(() => expect(result.current('claude-opus-5-5', undefined)).toBe(reason));
  expect(result.current('claude-opus-5-5', 'openrouter/qwen/qwen3-coder')).toBeUndefined();
  expect(result.current(undefined, undefined)).toBeUndefined();
  expect(result.current('openrouter/qwen/qwen3-coder', undefined)).toBeUndefined();
  expect(result.current('openrouter/z-ai/glm-5', undefined)).toBeUndefined();
});

it('runs the default model when a key of its provider is in use, and asks nothing outside hosted mode', async () => {
  stubMenu([claude]);
  const hosted = renderHook(() => useHostedModelCheck(true), { wrapper: queryTestWrapper() });
  await waitFor(() => expect(vi.mocked(fetch)).toHaveBeenCalled());
  await waitFor(() => expect(hosted.result.current('claude-sonnet-4-6', undefined)).toBeUndefined());
  expect(hosted.result.current('openrouter/qwen/qwen3-coder', undefined))
    .toBe('Pick a model: this organization has no OpenRouter key for the default model, openrouter/qwen/qwen3-coder.');

  vi.mocked(fetch).mockClear();
  const local = renderHook(() => useHostedModelCheck(false), { wrapper: queryTestWrapper() });
  expect(local.result.current('openrouter/qwen/qwen3-coder', undefined)).toBeUndefined();
  expect(fetch).not.toHaveBeenCalled();
});

it('says to pick a model in place of a default no key runs', async () => {
  stubMenu([qwen]);
  render(<HostedModelPicker label="Run model" placeholder="claude-opus-5-5" onChange={vi.fn()} />, { wrapper: queryTestWrapper() });
  expect(await screen.findByPlaceholderText('Pick a model')).toBeTruthy();
});
