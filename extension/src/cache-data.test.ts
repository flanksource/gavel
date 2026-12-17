import { describe, expect, it } from "vitest";
import { CACHE_HEADERS, readCacheRows, type CacheRead } from "./cache-data";

type Page = { rows: unknown[]; total: number | string | null; cursor?: string };

/** A fake cache registry: answers each page request in turn and records the paths asked. */
function fakeRegistry(...pages: Page[]) {
  const paths: string[] = [];
  const read: CacheRead = async path => {
    paths.push(path);
    const page = pages.shift();
    if (!page) throw new Error(`Unexpected request ${path}`);
    const headers = new Headers();
    if (page.total !== null) headers.set("Content-Range", `0-0/${page.total}`);
    if (page.cursor !== undefined) headers.set("X-Change-Cursor", page.cursor);
    return { body: JSON.stringify(page.rows), headers };
  };
  return { paths, read };
}

const rowsOf = (count: number, from = 0) => Array.from({ length: count }, (_, index) => ({ id: `r-${from + index}` }));

describe("readCacheRows", () => {
  it("reads every page of a resource by offset until the exact total is reached, keeping the first page's cursor", async () => {
    const { paths, read } = fakeRegistry(
      { rows: rowsOf(2), total: 5, cursor: "c-1" },
      { rows: rowsOf(2, 2), total: 5, cursor: "c-2" },
      { rows: rowsOf(1, 4), total: 5, cursor: "c-3" },
    );
    const result = await readCacheRows<{ id: string }>({ resource: "comments", params: { scopeUri: "eq.gavel://project/site", limit: "2" }, read });
    expect(result.rows.map(row => row.id)).toEqual(["r-0", "r-1", "r-2", "r-3", "r-4"]);
    expect(result.cursor).toBe("c-1");
    expect(paths).toEqual([
      "/api/cache-data/comments?limit=2&offset=0&scopeUri=eq.gavel%3A%2F%2Fproject%2Fsite",
      "/api/cache-data/comments?limit=2&offset=2&scopeUri=eq.gavel%3A%2F%2Fproject%2Fsite",
      "/api/cache-data/comments?limit=2&offset=4&scopeUri=eq.gavel%3A%2F%2Fproject%2Fsite",
    ]);
  });

  it("asks the registry's largest page when no limit is given and stops after one page that holds the total", async () => {
    const { paths, read } = fakeRegistry({ rows: rowsOf(3), total: 3 });
    const result = await readCacheRows({ resource: "projects", params: { select: "name" }, read });
    expect(result).toEqual({ rows: rowsOf(3), cursor: null });
    expect(paths).toEqual(["/api/cache-data/projects?limit=1000&offset=0&select=name"]);
  });

  it("stops at an empty page when rows were deleted while paging, rather than looping on the stale total", async () => {
    const { paths, read } = fakeRegistry({ rows: rowsOf(2), total: 4 }, { rows: [], total: 2 });
    const result = await readCacheRows({ resource: "todos", params: { limit: "2" }, read });
    expect(result.rows).toEqual(rowsOf(2));
    expect(paths).toHaveLength(2);
  });

  it("repeats a list parameter's key", async () => {
    const { paths, read } = fakeRegistry({ rows: [], total: 0 });
    await readCacheRows({ resource: "todos", params: { labels: ["cs.a", "cs.b"] }, read });
    expect(paths[0]).toBe("/api/cache-data/todos?labels=cs.a&labels=cs.b&limit=1000&offset=0");
  });

  it.each([
    { name: "has no Content-Range", total: null },
    { name: "has a Content-Range without an exact count", total: "*" },
  ])("fails when a response $name, since the extension cannot know whether it read every row", async ({ total }) => {
    const { read } = fakeRegistry({ rows: rowsOf(1), total });
    await expect(readCacheRows({ resource: "projects", read })).rejects.toThrow(/projects: .*exact count in Content-Range/);
  });

  it("fails on a body that is not a list of rows", async () => {
    const read: CacheRead = async () => ({ body: JSON.stringify({ error: "nope" }), headers: new Headers({ "Content-Range": "0-0/1" }) });
    await expect(readCacheRows({ resource: "projects", read })).rejects.toThrow(/projects: .*not a list of rows/);
  });

  it("asks for JSON and an exact count on every request", () => {
    expect(CACHE_HEADERS).toEqual({ Accept: "application/json", Prefer: "count=exact" });
  });
});
