import { useEffect, useMemo, useState } from 'react';
import type { DeferredDetail, Test } from '../types';

interface LoadedDetails {
  /** The ids the values were read by, in `deferredRefs` order. */
  key: string;
  /** The route path of the node they belong to. */
  path: string;
  byId: Map<string, unknown>;
}

function deferredRefs(node: Test | null): DeferredDetail[] {
  if (!node) return [];
  return [node.detail_deferred, ...(node.attempts ?? []).map(attempt => attempt.detail_deferred)]
    .filter((ref): ref is DeferredDetail => ref !== undefined);
}

async function readDetail(url: string, signal: AbortSignal): Promise<unknown> {
  const res = await fetch(url, { headers: { Accept: 'application/json' }, signal });
  if (!res.ok) throw new Error((await res.text()).trim() || `GET ${url}: ${res.status}`);
  return res.json();
}

function withDetail<T extends { detail?: unknown; detail_deferred?: DeferredDetail }>(holder: T, byId: Map<string, unknown>): T {
  const ref = holder.detail_deferred;
  if (!ref || !byId.has(ref.id)) return holder;
  const { detail_deferred: _ref, ...rest } = holder;
  return { ...rest, detail: byId.get(ref.id) } as T;
}

/** `node` with each deferred detail that has loaded in place of its reference, on itself and its attempts. */
function hydrate(node: Test, byId: Map<string, unknown>): Test {
  const hydrated = withDetail(node, byId);
  return node.attempts ? { ...hydrated, attempts: node.attempts.map(attempt => withDetail(attempt, byId)) } : hydrated;
}

export interface DeferredDetailState {
  /** The node with its details whole once they load; the node as given until then. */
  node: Test | null;
  loading: boolean;
  error?: string;
}

/**
 * Reads the details a snapshot left out of `node` (`detail_deferred`, by
 * useTestRun's `deferDetails`) and puts them back. Only the shown node's are
 * read, and only its own are kept, since one can be a hundred megabytes. An id
 * names the detail's content, so a new snapshot with the same detail reads nothing.
 */
export function useDeferredDetail(base: string, node: Test | null): DeferredDetailState {
  const refs = deferredRefs(node);
  const key = refs.map(ref => ref.id).join(',');
  const path = node?.route_path ?? '';
  const [loaded, setLoaded] = useState<LoadedDetails>();
  const [failure, setFailure] = useState<{ key: string; message: string }>();

  useEffect(() => {
    if (!key) {
      setLoaded(undefined);
      return;
    }
    const controller = new AbortController();
    const ids = key.split(',');
    Promise.all(ids.map(id => readDetail(`${base}/api/tests/detail/${id}`, controller.signal)))
      .then(values => {
        if (!controller.signal.aborted) setLoaded({ key, path, byId: new Map(ids.map((id, i) => [id, values[i]])) });
      })
      .catch((e: unknown) => {
        if (!controller.signal.aborted) setFailure({ key, message: e instanceof Error ? e.message : String(e) });
      });
    return () => controller.abort();
  }, [base, key, path]);

  const byId = loaded?.path === path ? loaded.byId : undefined;
  const shown = useMemo(() => (node && byId ? hydrate(node, byId) : node), [node, byId]);
  const error = key && failure?.key === key ? failure.message : undefined;
  return { node: shown, loading: !!key && loaded?.key !== key && !error, ...(error ? { error } : {}) };
}

/** `nodes` with the node at `replacement.route_path` replaced, copying only its ancestors. */
export function replaceNode(nodes: Test[], replacement: Test): Test[] {
  let changed = false;
  const next = nodes.map(node => {
    if (node.route_path === replacement.route_path) {
      changed = true;
      return replacement;
    }
    if (!node.children) return node;
    const children = replaceNode(node.children, replacement);
    if (children === node.children) return node;
    changed = true;
    return { ...node, children };
  });
  return changed ? next : nodes;
}
