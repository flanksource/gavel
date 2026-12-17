import type { QueryClient } from '@tanstack/react-query';
import { cacheResourceKey, useCacheResource, type CacheResourcePage, type CacheResourceParams } from '@flanksource/clicky-ui/hooks';
import { currentAuthMode } from './query';

// The dashboard's four listings (projects, PRs, todos, comments) are served by
// the server's clicky cache registry: PostgREST-filterable rows plus one change
// feed per resource. Every read goes through useCacheResource, which opens the
// feed (through the event hub) and refetches on each change.

export const CACHE_BASE = '/api/cache-data';

export function changeRecordID(key: string): string | undefined {
  const slash = key.indexOf('/');
  if (slash < 0) return;
  try {
    return decodeURIComponent(key.slice(slash + 1).replaceAll('+', ' '));
  } catch {
    return;
  }
}

export type ListingResource = 'projects' | 'prs' | 'todos' | 'comments';

/** Prefix of every cached query of a resource, whatever its filters. */
export function listingKey(resource: ListingResource) {
  return cacheResourceKey(CACHE_BASE, resource);
}

/**
 * Refetches every query of a resource. The change feed already does this when
 * the server's rows change; a mutation calls it for what the feed cannot see,
 * such as a per-caller field (hidden, unread) or a write it wants reflected now.
 */
export function invalidateListing(client: QueryClient, resource: ListingResource) {
  return client.invalidateQueries({ queryKey: listingKey(resource) });
}

/** Rewrites the rows of every cached query of a resource, for an optimistic update. */
export function patchListingRows<T>(client: QueryClient, resource: ListingResource, patch: (rows: T[]) => T[]) {
  client.setQueriesData<CacheResourcePage<T>>({ queryKey: listingKey(resource) }, page => page && { ...page, rows: patch(page.rows) });
}

/** The cached pages of a resource as they are now, to restore after a failed optimistic update. */
export function snapshotListing<T>(client: QueryClient, resource: ListingResource) {
  const pages = client.getQueriesData<CacheResourcePage<T>>({ queryKey: listingKey(resource) });
  return () => {
    for (const [key, page] of pages) if (page !== undefined) client.setQueryData(key, page);
  };
}

/** Every row of a resource matching params, kept current by the resource's change feed. */
export function useListing<T>(resource: ListingResource, { params, enabled = true }: { params?: CacheResourceParams; enabled?: boolean } = {}) {
  const follow = resource !== 'todos' || currentAuthMode() !== 'clerk';
  return useCacheResource<T>({ base: CACHE_BASE, resource, params, enabled, all: true, follow });
}

/** A PostgREST operand: always quoted, so a value holding a comma, parenthesis or dot still parses as one value. */
function operand(value: string) {
  return JSON.stringify(value);
}

export const filterEq = (value: string) => `eq.${operand(value)}`;

export const filterIn = (values: readonly string[]) => `in.(${values.map(operand).join(',')})`;

export const filterNotIn = (values: readonly string[]) => `not.${filterIn(values)}`;
