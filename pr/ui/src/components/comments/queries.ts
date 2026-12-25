import { useMemo } from 'react';
import { queryOptions, type QueryClient } from '@tanstack/react-query';
import type { CacheResourceParams } from '@flanksource/clicky-ui/hooks';
import {
  createGavelCommentsClient, inboxItems, matchesFacet, projectScope,
  type InboxFilters, type InboxItem, type InboxListing, type NativeListItem,
} from '@flanksource/clicky-ui/comments/gavel';
import { filterIn, filterNotIn, invalidateListing, useListing } from '../../cacheListings';
import { dashboardFetch, fetchJSON } from '../../query';
import type { Project } from '../../types';

export function linkedTodo({ thread }: InboxItem) {
  return (thread as InboxItem['thread'] & { todoId?: string }).todoId;
}

export function canSendToTodo({ thread }: InboxItem) {
  const state = thread.content?.agentRun?.state;
  return thread.phase === 'active' && state !== 'queued' && state !== 'sent';
}

export function commentClient(scope: string, signal?: AbortSignal) {
  return createGavelCommentsClient({ baseUrl: '', scope, fetch: (url, init) => dashboardFetch(url, signal ? { ...init, signal } : init) });
}

export function capabilitiesQuery(id: string, version: number) {
  return queryOptions({
    queryKey: ['comments', 'capabilities', id, version] as const,
    queryFn: async ({ signal }) => {
      const data = await fetchJSON<{ actions: string[] }>({ url: `/api/v1/comments/${encodeURIComponent(id)}/capabilities`, signal, context: 'Load comment actions' });
      if (!Array.isArray(data?.actions)) throw new Error('The comment response omitted its actions');
      return data.actions;
    },
  });
}

export function commentSessionsQuery(scope: string) {
  return queryOptions({
    queryKey: ['comments', 'agent-sessions', scope] as const,
    queryFn: ({ signal }) => commentClient(scope, signal).agentSessions(),
    staleTime: 15_000,
  });
}

/** Refetches the comment listing: the caller's read state is not in the rows' change feed. */
export function invalidateCommentListings(client: QueryClient) {
  return invalidateListing(client, 'comments');
}

// The cache registry filters top-level row fields; the author's id is `authorId`.
const facetFields = [['status', 'status'], ['phase', 'phase'], ['author', 'authorId'], ['kind', 'kind']] as const;

/**
 * The cache query for the threads of `scopes` under filters' facets: one
 * `in` filter on the scope, then per facet an `in` for its included values and
 * a `not.in` for its excluded ones (the registry ANDs repeated filters).
 */
export function commentListParams({ scopes, filters }: { scopes: readonly string[]; filters: InboxFilters }): CacheResourceParams {
  const params: Record<string, string | string[]> = { scopeUri: filterIn(scopes) };
  for (const [facet, field] of facetFields) {
    const modes = Object.entries(filters[facet]);
    const include = modes.flatMap(([value, mode]) => mode === 'include' ? [value] : []);
    const exclude = modes.flatMap(([value, mode]) => mode === 'exclude' ? [value] : []);
    const terms = [...(include.length ? [filterIn(include)] : []), ...(exclude.length ? [filterNotIn(exclude)] : [])];
    if (terms.length) params[field] = terms;
  }
  if (filters.unread) params.unread = 'is.true';
  return params;
}

interface CommentSource { scope: string; project: string }

/** Groups the rows of a comments query under the project each belongs to; every project keeps a listing, empty or not. */
export function commentListingsFromRows(sources: readonly CommentSource[], rows: readonly (NativeListItem & { scopeUri: string })[]): InboxListing[] {
  const byScope = new Map(sources.map(source => [source.scope, [] as NativeListItem[]]));
  for (const row of rows) {
    const threads = byScope.get(row.scopeUri);
    if (!threads) throw new Error(`Comment ${row.id} belongs to ${row.scopeUri}, which was not asked for`);
    threads.push(row);
  }
  return sources.map(source => ({ ...source, threads: byScope.get(source.scope)! }));
}

/**
 * The threads of every project the project facet leaves in, from one cache
 * query: the registry's change feed keeps it current, so there is no
 * per-project subscription. A facet that leaves no project asks nothing.
 */
export function useCommentListings({ projects, filters, enabled }: { projects: Project[]; filters: InboxFilters; enabled: boolean }) {
  const sources = useMemo(
    () => enabled ? projects.filter(({ name }) => matchesFacet(name, filters.project)).map(({ name }) => ({ scope: projectScope(name), project: name })) : [],
    [projects, filters.project, enabled],
  );
  const params = useMemo(() => commentListParams({ scopes: sources.map(({ scope }) => scope), filters }), [sources, filters]);
  const query = useListing<NativeListItem & { scopeUri: string }>('comments', { params, enabled: sources.length > 0 });
  return useMemo(() => {
    const failure = query.error?.message ?? '';
    if (sources.length === 0 || !query.data) {
      return { items: [], listings: [], errors: failure ? [failure] : [], pending: sources.length > 0 && query.isPending };
    }
    try {
      const listings = commentListingsFromRows(sources, query.data.rows);
      return { items: inboxItems(listings), listings, errors: failure ? [failure] : [], pending: false };
    } catch (cause) {
      return { items: [], listings: [], errors: [cause instanceof Error ? cause.message : String(cause)], pending: false };
    }
  }, [sources, query.data, query.error, query.isPending]);
}

export type CommentListings = ReturnType<typeof useCommentListings>;
