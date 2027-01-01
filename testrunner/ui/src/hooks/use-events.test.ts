import { act, cleanup, renderHook, waitFor } from '@testing-library/react';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { fetchEvents, type EventFileStatus } from '../events';
import { useEvents } from './use-events';

vi.mock('../events', async original => ({ ...(await original<typeof import('../events')>()), fetchEvents: vi.fn() }));

const file = (pending: number) => ({ file: 'deploy.fixture.yaml', pending }) as unknown as EventFileStatus;

class FakeStream {
  static opened: FakeStream[] = [];
  onmessage?: (event: { data: string }) => void;
  onerror?: () => void;
  close = vi.fn();
  constructor(readonly url: string) { FakeStream.opened.push(this); }
}

describe('useEvents', () => {
  beforeEach(() => {
    FakeStream.opened = [];
    vi.stubGlobal('EventSource', FakeStream);
  });
  afterEach(() => {
    cleanup();
    vi.unstubAllGlobals();
  });

  it('follows one stream and closes it on unmount', async () => {
    vi.mocked(fetchEvents).mockResolvedValue([file(0)]);
    const { result, unmount } = renderHook(() => useEvents());
    await waitFor(() => expect(FakeStream.opened).toHaveLength(1));
    const [stream] = FakeStream.opened;

    act(() => stream.onerror?.());
    expect(result.current.error).toContain('reconnecting');
    act(() => stream.onmessage?.({ data: JSON.stringify({ files: [file(3)] }) }));
    expect(result.current).toEqual({ files: [file(3)] });
    expect(FakeStream.opened).toHaveLength(1);

    unmount();
    expect(stream.close).toHaveBeenCalledOnce();
  });

  it('opens no stream for a host without event fixtures', async () => {
    vi.mocked(fetchEvents).mockResolvedValue([]);
    const { result } = renderHook(() => useEvents());
    await act(async () => { await Promise.resolve(); });
    expect(result.current).toEqual({ files: [] });
    expect(FakeStream.opened).toHaveLength(0);
  });
});
