import type { Filters, FilterMode } from './components/FilterBar';

// Hide bots on first run; a saved empty authors facet opts back in.
export const defaultPRFilters: Filters = { state: {}, checks: {}, repos: {}, authors: { '@bots': 'exclude' }, age: {} };
export const prFilterKeys = ['state', 'checks', 'repos', 'authors', 'age'] as const;

export function splitCSV(value: string | null): string[] {
  if (!value) return [];
  return value.split(',').map(v => v.trim()).filter(Boolean);
}

// Tri-state facets are encoded in the URL as a CSV where excluded keys carry a
// leading "-" (e.g. repos=foo,-bar means include foo, exclude bar).
export function parseFacet(value: string | null): Record<string, FilterMode> {
  const out: Record<string, FilterMode> = {};
  for (const raw of splitCSV(value)) {
    if (raw.startsWith('-')) out[raw.slice(1)] = 'exclude';
    else out[raw] = 'include';
  }
  return out;
}

export function buildFacet(modes: Record<string, FilterMode>): string {
  return Object.entries(modes)
    .map(([k, m]) => (m === 'exclude' ? `-${k}` : k))
    .join(',');
}

export function parsePRFilters(params: URLSearchParams): Filters {
  return {
    state: parseFacet(params.get('state')),
    checks: parseFacet(params.get('checks')),
    repos: parseFacet(params.get('repos')),
    authors: parseFacet(params.get('authors')),
    age: parseFacet(params.get('age')),
  };
}

export function setPRFilters(params: URLSearchParams, filters: Filters) {
  for (const key of prFilterKeys) {
    if (Object.keys(filters[key]).length) params.set(key, buildFacet(filters[key]));
  }
}
