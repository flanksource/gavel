import { cacheQueryString, type CacheResourceParams } from "@flanksource/clicky-ui/hooks";

/*
 * Gavel's cached listings (projects, todos, comments, prs): PostgREST-style
 * filters, exact totals in Content-Range and a change cursor per response, served
 * under /api/cache-data. clicky-ui's fetchCacheResource speaks the same protocol
 * but reads through the global fetch with no timeout, abort or injected fetcher,
 * which every extension request needs, so this reads through the caller's own
 * request function and shares only the query encoding.
 */

export const CACHE_DATA_PATH = "/api/cache-data";
export const CACHE_HEADERS = { Accept: "application/json", Prefer: "count=exact" } as const;

/** The registry's largest page. */
const MAX_PAGE = 1000;

/** Reads one server-relative path, sending CACHE_HEADERS, and answers its whole body with its headers; it throws on a non-2xx status. */
export type CacheRead = (path: string) => Promise<{ body: string; headers: Headers }>;

export type CacheRows<T> = {
  rows: T[];
  /** The change feed's cursor as it stood before the first page was read; null when the resource has none. */
  cursor: string | null;
};

function exactTotal(resource: string, headers: Headers): number {
  const range = headers.get("Content-Range");
  const total = Number(range?.split("/")[1]);
  if (!Number.isInteger(total)) throw new Error(`${resource}: the response has no exact count in Content-Range ${JSON.stringify(range)}`);
  return total;
}

/**
 * Every row of `resource` matching `params`, read a page of `limit` (default the registry's largest) at a time.
 * The cursor is the first page's, so a change made while later pages are read is after it and a feed opened from it reports it.
 */
export async function readCacheRows<T>(options: { resource: string; params?: CacheResourceParams; read: CacheRead }): Promise<CacheRows<T>> {
  const { resource, params = {}, read } = options;
  const limit = Number(params.limit ?? MAX_PAGE);
  const rows: T[] = [];
  let cursor: string | null = null;
  for (let total = Infinity; rows.length < total; ) {
    const query = cacheQueryString({ ...params, limit: String(limit), offset: String(rows.length) });
    const { body, headers } = await read(`${CACHE_DATA_PATH}/${encodeURIComponent(resource)}?${query}`);
    const page: unknown = JSON.parse(body);
    if (!Array.isArray(page)) throw new Error(`${resource}: the response is not a list of rows: ${body}`);
    total = exactTotal(resource, headers);
    if (rows.length === 0) cursor = headers.get("X-Change-Cursor");
    // Rows deleted while paging leave later pages empty, so an empty page ends the read.
    if (page.length === 0) break;
    rows.push(...(page as T[]));
  }
  return { rows, cursor };
}
