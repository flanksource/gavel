import { afterEach, describe, expect, it, vi } from 'vitest';
import { renderHook, waitFor } from '@testing-library/react';
import type { Test } from '../types';
import { replaceNode, useDeferredDetail } from './use-deferred-detail';

function serveDetails(details: Record<string, unknown>) {
  const fetched = vi.fn(async (url: string) => {
    const id = url.split('/').pop()!;
    return id in details ? new Response(JSON.stringify(details[id])) : new Response(`no detail "${id}"\n`, { status: 404 });
  });
  vi.stubGlobal('fetch', fetched);
  return fetched;
}

const step = (over: Partial<Test> = {}): Test => ({
  name: 'lint', route_path: 'purge/lint', detail: { step: 1 }, detail_deferred: { id: 'a', bytes: 9 }, ...over,
});

describe('useDeferredDetail', () => {
  afterEach(() => vi.unstubAllGlobals());

  it('replaces the kept values and the reference with the whole detail, on the node and its attempts', async () => {
    serveDetails({ a: { step: 1, rows: [1] }, b: { step: 1, rows: [2] } });
    const node = step({ attempts: [{ sequence: 1, detail_deferred: { id: 'b', bytes: 9 } }] });
    const { result } = renderHook(() => useDeferredDetail('/run', node));

    expect(result.current).toEqual({ node, loading: true });
    await waitFor(() => expect(result.current.loading).toBe(false));
    expect(result.current.node).toEqual({
      name: 'lint', route_path: 'purge/lint', detail: { step: 1, rows: [1] },
      attempts: [{ sequence: 1, detail: { step: 1, rows: [2] } }],
    });
  });

  it('reads nothing again for a new snapshot with the same detail', async () => {
    const fetched = serveDetails({ a: { rows: [1] } });
    const { result, rerender } = renderHook(({ node }) => useDeferredDetail('', node), { initialProps: { node: step() } });
    await waitFor(() => expect(result.current.loading).toBe(false));

    rerender({ node: step({ duration: 5 }) });

    expect(result.current.node).toEqual({ name: 'lint', route_path: 'purge/lint', duration: 5, detail: { rows: [1] } });
    expect(fetched).toHaveBeenCalledTimes(1);
  });

  it('keeps the node as listed and reports why its detail did not load', async () => {
    serveDetails({});
    const node = step();
    const { result } = renderHook(() => useDeferredDetail('', node));

    await waitFor(() => expect(result.current).toEqual({ node, loading: false, error: 'no detail "a"' }));
  });

  it('returns a node with nothing deferred as it is, without a request', () => {
    const fetched = serveDetails({});
    const node: Test = { name: 'ok', route_path: 'ok', detail: { rows: [] } };
    const { result } = renderHook(() => useDeferredDetail('', node));

    expect(result.current).toEqual({ node, loading: false });
    expect(result.current.node).toBe(node);
    expect(fetched).not.toHaveBeenCalled();
  });
});

describe('replaceNode', () => {
  it('replaces the node at the route path and copies only its ancestors', () => {
    const sibling: Test = { name: 'other', route_path: 'other', children: [{ name: 'x', route_path: 'other/x' }] };
    const replacement = step({ detail: 'whole' });
    const next = replaceNode([{ name: 'purge', route_path: 'purge', children: [step()] }, sibling], replacement);

    expect(next[0]!.children![0]).toBe(replacement);
    expect(next[1]).toBe(sibling);
  });
});
