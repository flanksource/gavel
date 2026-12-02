import type { Test } from '../types';

/** One place on disk holding a node's evidence, as a copied brief or AI prompt cites it. */
export interface CopyReference {
  label: string;
  value: string;
}

/** The record store a step recorded into, read from its outputs.records ref; undefined for a step without one. */
function recordStoreReference(node: Test): CopyReference | undefined {
  const ref = (node.detail as { outputs?: { records?: { store?: unknown; path?: unknown; kind?: unknown; stream?: unknown } | null } } | undefined)?.outputs?.records;
  if (!ref || typeof ref.path !== 'string' || ref.path === '') return undefined;
  const scope = [typeof ref.kind === 'string' ? ref.kind : undefined, typeof ref.stream === 'string' ? `stream ${ref.stream}` : undefined].filter(Boolean).join(', ');
  const store = typeof ref.store === 'string' && ref.store ? ref.store : 'records';
  return { label: `Record store ${store}${scope ? ` (${scope})` : ''}`, value: ref.path };
}

/**
 * Where a node's evidence lives on disk: the record stores it and its
 * descendants recorded into, each once. The run's own results file is the
 * brief's `source`, cited separately.
 */
export function recordStoreReferences(node: Test): CopyReference[] {
  const seen = new Set<string>();
  const refs: CopyReference[] = [];
  const visit = (current: Test) => {
    const ref = recordStoreReference(current);
    if (ref && !seen.has(ref.value)) {
      seen.add(ref.value);
      refs.push(ref);
    }
    current.children?.forEach(visit);
  };
  visit(node);
  return refs;
}

/** The references an AI prompt for `node` (or the whole run, without one) cites: the run's results file, then record stores. */
export function promptReferences(runFile: string | undefined, node?: Test): CopyReference[] {
  return [...(runFile ? [{ label: 'Full results', value: runFile }] : []), ...(node ? recordStoreReferences(node) : [])];
}
