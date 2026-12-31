import type { JsonSchemaObject, JsonSchemaProperty } from '@flanksource/clicky-ui/components';

type Values = Record<string, unknown>;

/** An optional choice of a few names, with one for leaving it to gavel. */
export const SEGMENTS_FORMAT = 'fixture-segments';

/** One sort of service: what to ask for first, and what most leave out. */
export interface ServiceType {
  /** The entry's key that makes it one. */
  id: 'deps' | 'exec' | 'dbtest' | 'git';
  label: string;
  description: string;
  name: string;
  start: Values;
  first: string[];
  more: string[];
}

export const SERVICE_TYPES: ServiceType[] = [
  { id: 'deps', label: 'Ready-made service', description: 'A database, queue or other server gavel installs and starts, such as Postgres.', name: 'service', start: { deps: '' }, first: ['deps', 'version'], more: ['connection', 'env', 'parameters', 'runtime', 'wait', 'export'] },
  { id: 'exec', label: 'Your own server', description: 'A command that keeps running while the steps after it use it.', name: 'server', start: { exec: '', ready: { http: 'http://127.0.0.1:{{.port}}/' } }, first: ['exec', 'ready'], more: ['env', 'cwd', 'wait', 'export'] },
  { id: 'dbtest', label: 'Test database', description: 'An empty Postgres database of its own, with migrations run on it if you like.', name: 'database', start: { dbtest: {} }, first: ['dbtest'], more: ['export'] },
  { id: 'git', label: 'Git repository', description: 'A throwaway repository holding the files you write here.', name: 'repository', start: { git: { files: { 'README.md': '' }, commit: true } }, first: ['git'], more: ['export'] },
];

export interface ServiceRow { name: string; entry: Values }

export const serviceType = (entry: Values): ServiceType | undefined => SERVICE_TYPES.find(type => entry[type.id] !== undefined);

/** Reads `services:`, a map by name or a list whose entries carry theirs. */
export function readServices(value: unknown): ServiceRow[] {
  if (Array.isArray(value)) return value.map(item => { const { name, ...entry } = (item ?? {}) as Values; return { name: String(name ?? ''), entry }; });
  return Object.entries((value ?? {}) as Values).map(([name, entry]) => ({ name, entry: (entry ?? {}) as Values }));
}

/** Writes the rows back in the form the file used. A map leaves out a row without a name of its own. */
export function writeServices(rows: readonly ServiceRow[], asList: boolean): unknown {
  if (asList) return rows.map(({ name, entry }) => ({ name, ...entry }));
  return Object.fromEntries(rows.filter((row, i) => row.name !== '' && rows.findIndex(other => other.name === row.name) === i).map(row => [row.name, row.entry]));
}

const NAME = /^[A-Za-z][A-Za-z0-9_]*$/;

/** Why a service cannot be called name, or undefined. */
export function nameProblem(name: string, others: readonly string[]): string | undefined {
  if (!NAME.test(name)) return 'Start with a letter, then letters, digits or _.';
  if (name === 'services' || name === 'ready') return `${name} is reserved.`;
  return others.includes(name) ? `${name} is already used.` : undefined;
}

/** name, or name with the first number that makes it new. */
export function freeName(name: string, taken: readonly string[]): string {
  if (!taken.includes(name)) return name;
  let next = 2;
  while (taken.includes(`${name}${next}`)) next += 1;
  return `${name}${next}`;
}

/** The entry's schema narrowed to keys. A ready-made service's own health check allows only a time limit. */
export function serviceFields(entry: JsonSchemaProperty, type: ServiceType, keys: readonly string[]): JsonSchemaObject {
  const properties = Object.fromEntries(keys.flatMap(key => {
    const field = entry.properties?.[key];
    if (!field) return [];
    if (key === 'runtime') return [[key, { ...field, format: SEGMENTS_FORMAT }]];
    return [[key, type.id === 'deps' && key === 'wait' ? { ...field, properties: { timeout: field.properties!.timeout! } } : field]];
  }));
  return { type: 'object', properties, 'x-order': [...keys] } as JsonSchemaObject;
}
