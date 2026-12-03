import type { Test } from '../types';
import { recordsRefOf } from './RecordsPanel';

/** One place on disk holding a node's evidence, as a copied brief or AI prompt cites it. */
export interface CopyReference {
  label: string;
  value: string;
}

/** The record store a step recorded into, read from its outputs.records ref; undefined for a step without one. */
function recordStoreReference(node: Test): CopyReference | undefined {
  const ref = recordsRefOf(node.detail);
  if (!ref?.path) return undefined;
  return { label: `Record store ${ref.store} (${ref.kind}, stream ${ref.stream})`, value: ref.path };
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
