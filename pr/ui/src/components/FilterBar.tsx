import { useEffect, useRef, type ReactNode } from 'react';
import { FilterBar as ClickyFilterBar } from '@flanksource/clicky-ui/components';
import type { FilterBarFilter, MultiSelectOption } from '@flanksource/clicky-ui/components';
import { UiFolderGit2, UiUser } from '@flanksource/clicky-ui/icons';
import { PR_AGE_OPTIONS } from '../prAge';

export type FilterMode = 'include' | 'exclude';

// Facets are tri-state: a key maps to 'include' or 'exclude'; absent = neutral.
// This is exactly clicky-ui's FilterBar `kind:"multi"` value shape.
export interface Filters {
  state: Record<string, FilterMode>;
  checks: Record<string, FilterMode>;
  repos: Record<string, FilterMode>;
  authors: Record<string, FilterMode>;
  age: Record<string, FilterMode>;
}

export const emptyFilters = (): Filters => ({
  state: {},
  checks: {},
  repos: {},
  authors: {},
  age: {},
});

interface Props {
  filters: Filters;
  onChange: (f: Filters) => void;
  counts: {
    open: number; merged: number; closed: number; draft: number;
    failing: number; passing: number; running: number;
  };
  repos: string[];
  authors: string[];
  leading?: ReactNode;
  trailing?: ReactNode;
}

// `always` keeps a chip visible even at count 0 so it can be used to opt in.
// Closed/Merged aren't synced by default (see App's showClosed wiring), so their
// counts start at 0 — the chip is what triggers the on-demand fetch.
const STATE_DEFS: { key: string; label: string; always?: boolean }[] = [
  { key: 'open', label: 'Open' },
  { key: 'merged', label: 'Merged', always: true },
  { key: 'closed', label: 'Closed', always: true },
  { key: 'draft', label: 'Draft' },
];

const CHECK_DEFS: { key: string; label: string }[] = [
  { key: 'failing', label: 'Failing' },
  { key: 'passing', label: 'Passing' },
  { key: 'running', label: 'Running' },
];

function shortName(repo: string): string {
  return repo.includes('/') ? repo.split('/')[1] : repo;
}

// authorLabel renders the synthetic @me / @bots keys verbatim and prefixes real
// logins with "@".
function authorLabel(author: string): string {
  if (author === '@me') return '@me';
  if (author === '@bots') return 'bots';
  return `@${author}`;
}

// FilterBar wraps clicky-ui's FilterBar with tri-state (include/exclude) facets.
// The project's record-based Filters contract flows straight through to each
// `kind:"multi"` filter's `value`/`onChange`, and on to filterPRs / routes /
// storage unchanged.
export function FilterBar({ filters, onChange, counts, repos, authors, leading, trailing }: Props) {
  const pendingFilters = useRef(filters);
  useEffect(() => { pendingFilters.current = filters; }, [filters]);
  const setFacet = (key: keyof Filters, value: Record<string, FilterMode>) => {
    pendingFilters.current = { ...pendingFilters.current, [key]: value };
    onChange(pendingFilters.current);
  };

  const c = counts as Record<string, number>;
  const stateOpts: MultiSelectOption[] = STATE_DEFS
    .filter(d => d.always || c[d.key] > 0)
    .map(d => ({ value: d.key, label: `${d.label} (${c[d.key]})` }));
  const checkOpts: MultiSelectOption[] = CHECK_DEFS
    .filter(d => c[d.key] > 0)
    .map(d => ({ value: d.key, label: `${d.label} (${c[d.key]})` }));
  const repoOpts: MultiSelectOption[] = repos.map(r => ({ value: r, label: shortName(r) }));
  const authorOpts: MultiSelectOption[] = authors.map(a => ({ value: a, label: authorLabel(a) }));

  // State stays narrow enough to sit beside Filters, except next to a title, where it folds like
  // the todos' filters do.
  const fb: FilterBarFilter[] = [
    { key: 'state', kind: 'multi', label: 'State', ...(leading ? {} : { className: 'min-w-24 max-w-32' }), options: stateOpts, value: filters.state, onChange: (v) => setFacet('state', v) },
    { key: 'age', kind: 'multi', label: 'Age since update', options: PR_AGE_OPTIONS, value: filters.age, onChange: (v) => setFacet('age', v) },
  ];
  if (checkOpts.length) fb.push({ key: 'checks', kind: 'multi', label: 'Checks', options: checkOpts, value: filters.checks, onChange: (v) => setFacet('checks', v) });
  if (repos.length > 1) fb.push({ key: 'repos', kind: 'multi', label: 'Repos', icon: <UiFolderGit2 />, options: repoOpts, value: filters.repos, onChange: (v) => setFacet('repos', v) });
  if (authors.length > 1) fb.push({ key: 'authors', kind: 'multi', label: 'Authors', icon: <UiUser />, options: authorOpts, value: filters.authors, onChange: (v) => setFacet('authors', v) });

  // Loading PRs can add facets without resizing the pane. Clicky only measures
  // overflow on mount and resize, so remeasure when the set of controls changes.
  return <ClickyFilterBar
    key={fb.map(filter => filter.key).join(':')}
    className="min-w-0 flex-1 flex-nowrap"
    overflowMode="responsive"
    filters={fb}
    leading={leading}
    trailing={trailing}
  />;
}
