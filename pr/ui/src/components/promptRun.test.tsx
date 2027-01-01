import { act, renderHook } from '@testing-library/react';
import { afterEach, describe, expect, it, vi } from 'vitest';
import { usePromptRun } from './promptRun';

// The run stream is the tab's event hub; this double hands each test the
// listeners the hook registered so it can play Captain's frames.
const streams = vi.hoisted(() => [] as { url: string; listeners: Map<string, (event: Event) => void>; closed: boolean }[]);
vi.mock('../eventHub', () => ({
  openEventStream: (url: string) => {
    const stream = { url, listeners: new Map<string, (event: Event) => void>(), closed: false };
    streams.push(stream);
    return {
      addEventListener: (name: string, listener: (event: Event) => void) => stream.listeners.set(name, listener),
      removeEventListener: (name: string, listener: (event: Event) => void) => {
        if (stream.listeners.get(name) === listener) stream.listeners.delete(name);
      },
      close: () => { stream.closed = true; },
    };
  },
}));

const RUN_ID = 'run/1';
const SESSION_ID = 'sess-1';

function emit(name: string, data: unknown) {
  const stream = streams.at(-1);
  if (!stream) throw new Error('no run stream was opened');
  act(() => stream.listeners.get(name)?.(new MessageEvent(name, { data: JSON.stringify(data) })));
}

afterEach(() => { streams.length = 0; });

describe('usePromptRun.follow', () => {
  it('follows the given run on its stream and takes the session from the run frame', () => {
    const { result } = renderHook(() => usePromptRun({ label: 'conflict resolution' }));
    act(() => result.current.follow(RUN_ID));
    expect(result.current.state).toEqual({ status: 'running', runId: RUN_ID });
    expect(streams.at(-1)?.url).toBe('/api/captain/prompt/runs/run%2F1/stream');
    emit('run', { sessionId: SESSION_ID });
    expect(result.current.state).toEqual({ status: 'running', runId: RUN_ID, sessionId: SESSION_ID });
  });

  it('settles a followed run through onSuccess and onSettled when it succeeds', () => {
    const onSuccess = vi.fn();
    const onSettled = vi.fn();
    const { result } = renderHook(() => usePromptRun({ label: 'conflict resolution', onSuccess, onSettled }));
    act(() => result.current.follow(RUN_ID));
    const summary = { sessionId: SESSION_ID, success: true, structuredOutput: { title: 'Persist saved records' } };
    emit('done', summary);
    expect(result.current.state).toEqual({ status: 'idle' });
    expect([onSuccess.mock.calls, onSettled.mock.calls.length]).toEqual([[[summary]], 1]);
    expect(streams.at(-1)?.closed).toBe(true);
  });

  it('fails a followed run with the server error and fires only onSettled', () => {
    const onSuccess = vi.fn();
    const onSettled = vi.fn();
    const { result } = renderHook(() => usePromptRun({ label: 'conflict resolution', onSuccess, onSettled }));
    act(() => result.current.follow(RUN_ID));
    emit('error', { sessionId: SESSION_ID, success: false, error: 'rebase still conflicted' });
    expect(result.current.state).toEqual({ status: 'failed', runId: RUN_ID, sessionId: SESSION_ID, error: 'rebase still conflicted' });
    expect([onSuccess.mock.calls.length, onSettled.mock.calls.length]).toEqual([0, 1]);
  });

  it('refuses to follow an empty run id', () => {
    const { result } = renderHook(() => usePromptRun({ label: 'conflict resolution' }));
    expect(() => result.current.follow('')).toThrow('no run id');
  });

  it('refuses to start without a prompt', async () => {
    const { result } = renderHook(() => usePromptRun({ label: 'conflict resolution' }));
    await expect(result.current.start({})).rejects.toThrow('usePromptRun was given no prompt');
  });
});
