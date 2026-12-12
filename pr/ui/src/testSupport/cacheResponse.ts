import type { ListingResource } from '../cacheListings';

// Not imported from cacheListings: that loads clicky-ui's real hooks entry, which defeats a test's clicky-ui mocks.
const CACHE_BASE = '/api/cache-data';

/** Whether a fetch URL reads a cached listing (a page of it, not its change feed). */
export function isListingRequest(url: string, resource: ListingResource): boolean {
  return url === `${CACHE_BASE}/${resource}` || url.startsWith(`${CACHE_BASE}/${resource}?`);
}

/**
 * A listing page as the clicky cache registry answers it: the rows, with the
 * exact count of everything the filters match in Content-Range and, when the
 * resource has a change feed, its cursor.
 */
export function listingResponse(rows: readonly unknown[], { total = rows.length, cursor }: { total?: number; cursor?: string } = {}): Response {
  return Response.json(rows, {
    headers: {
      'Content-Range': `${rows.length === 0 ? '*' : `0-${rows.length - 1}`}/${total}`,
      ...(cursor === undefined ? {} : { 'X-Change-Cursor': cursor }),
    },
  });
}

/** The query string of a listing request, as decoded PostgREST parameters. */
export function listingParams(url: string): URLSearchParams {
  return new URL(url, 'http://gavel.test').searchParams;
}

/** The values of a PostgREST `in.(…)` operand whose values are all quoted. */
export function quotedInValues(operand: string): string[] {
  const list = /^(?:not\.)?in\.\((.*)\)$/.exec(operand)?.[1];
  if (list === undefined) throw new Error(`not an in list: ${operand}`);
  return [...list.matchAll(/"((?:[^"\\]|\\.)*)"/g)].map(match => JSON.parse(`"${match[1]}"`) as string);
}
