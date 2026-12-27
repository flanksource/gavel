import type { JsonSchemaObject, JsonSchemaProperty } from '@flanksource/clicky-ui/components';
import { withoutDefaults } from './schemaDefaults';

/** One armed trace: a kind, with settings when it is not armed as it comes. */
export interface TraceEntry {
  kind: string;
  params?: Record<string, unknown>;
  scope?: string;
  require?: string;
}

/** Whether a fixture leaves its traces to the run, arms none, or names them. */
export type TraceMode = 'default' | 'none' | 'chosen';

export interface TraceKind {
  kind: string;
  /** The trace catalog's title for the kind. */
  label: string;
  description: string;
  /** What a capture of the kind can be shared with. */
  scopes: string[];
  /** The catalog's schema of the kind's params, or null when it takes none. */
  params: JsonSchemaObject | null;
}

const names = (value: unknown): string[] => (Array.isArray(value) ? value.map(String) : []);

/** The trace kinds a `traces:` schema offers a fixture, as the run's trace catalog describes them. */
export function traceKinds(schema: JsonSchemaProperty): TraceKind[] {
  const entry = schema.anyOf?.find(branch => branch.type === 'array')?.items?.anyOf?.find(branch => branch.properties?.kind);
  const kind = entry?.properties?.kind;
  const rules = new Map((entry?.allOf ?? []).map(rule => [rule.if?.properties?.kind?.const, rule.then?.properties]));
  const filledByRun = names(kind?.['x-run-kinds']);
  return names(kind?.enum).filter(name => !filledByRun.includes(name)).map(name => {
    const own = rules.get(name);
    return {
      kind: name,
      label: kind?.['x-enum-labels']?.[name] ?? name,
      description: kind?.['x-enum-descriptions']?.[name] ?? '',
      scopes: names(own?.scope?.enum ?? entry?.properties?.scope?.enum),
      params: Object.keys(own?.params?.properties ?? {}).length > 0 ? withoutDefaults({ ...own!.params, type: 'object', title: '' } as JsonSchemaObject) : null,
    };
  });
}

/** Reads the forms `traces:` takes: a comma-separated list, or a list of kinds and settings. */
export function parseTraces(value: unknown): { mode: TraceMode; entries: TraceEntry[] } {
  if (value === undefined || value === null) return { mode: 'default', entries: [] };
  const items = typeof value === 'string' ? value.split(',').map(item => item.trim()).filter(Boolean) : Array.isArray(value) ? value : [value];
  if (items.length === 0 || (items.length === 1 && items[0] === 'none')) return { mode: 'none', entries: [] };
  return { mode: 'chosen', entries: items.map(item => (typeof item === 'string' ? { kind: item } : item as TraceEntry)) };
}

/** Writes the entries back, each as its bare kind unless it has settings, in the compact form when the file used it. */
export function formatTraces(entries: readonly TraceEntry[], previous: unknown): unknown {
  const items = entries.map(({ kind, params, scope, require, ...rest }) => {
    const settings = { ...rest, ...(params && Object.keys(params).length > 0 ? { params } : {}), ...(scope ? { scope } : {}), ...(require ? { require } : {}) };
    return Object.keys(settings).length > 0 ? { kind, ...settings } : kind;
  });
  if (items.length === 0) return undefined;
  return typeof previous === 'string' && items.every(item => typeof item === 'string') ? items.join(',') : items;
}
