import { describe, expect, it } from "vitest";
import { TodoApi, TodoHttpError } from "./api";

const server = "http://localhost:19092";
const dir = "/work/acme & co";

/** A fake dashboard: answers each request with the next queued response and records what was asked. */
function fakeDashboard(...responses: Response[]) {
  const calls: { url: URL; headers: Record<string, string> }[] = [];
  const fetcher: typeof fetch = async (input, init) => {
    calls.push({ url: new URL(String(input)), headers: Object.fromEntries(new Headers(init?.headers).entries()) });
    const next = responses.shift();
    if (!next) throw new Error(`Unexpected request ${String(input)}`);
    return next;
  };
  return { calls, api: new TodoApi(fetcher) };
}

const cachePage = (rows: unknown[], total = rows.length) =>
  new Response(JSON.stringify(rows), { headers: { "Content-Range": `0-${Math.max(rows.length - 1, 0)}/${total}` } });

describe("TodoApi cached listings", () => {
  it("lists the projects a todo can be filed under from the cached projects listing", async () => {
    const projects = [{ name: "acme", dir: "/work/acme", repos: ["acme/api"] }, { name: "docs", dir: "/work/docs" }];
    const { calls, api } = fakeDashboard(cachePage(projects));
    expect(await api.projects(server)).toEqual(projects);
    expect(calls[0]?.url.pathname).toBe("/api/cache-data/projects");
    expect(Object.fromEntries(calls[0]!.url.searchParams)).toEqual({ select: "name,dir,repos", limit: "1000", offset: "0" });
    expect(calls[0]?.headers).toMatchObject({ prefer: "count=exact", accept: "application/json" });
  });

  it("refuses a projects listing whose rows lack a name or dir", async () => {
    const { api } = fakeDashboard(cachePage([{ name: "acme" }]));
    await expect(api.projects(server)).rejects.toThrow("Gavel returned invalid projects");
  });

  it("lists one workspace's todos by exact dir across every page of the cached todos listing", async () => {
    const todo = (index: number) => ({ ref: `t-${index}`, title: `Todo ${index}`, status: "pending", shortId: `s${index}` });
    const first = Array.from({ length: 1000 }, (_, index) => todo(index));
    const { calls, api } = fakeDashboard(cachePage(first, 1001), cachePage([todo(1000)], 1001));
    const todos = await api.todos(server, dir);
    expect(todos).toHaveLength(1001);
    expect(todos[1000]).toEqual(todo(1000));
    expect(calls.map(call => call.url.pathname)).toEqual(["/api/cache-data/todos", "/api/cache-data/todos"]);
    expect(calls.map(call => Object.fromEntries(call.url.searchParams))).toEqual([
      { dir: `eq.${dir}`, select: "ref,title,status,shortId", limit: "1000", offset: "0" },
      { dir: `eq.${dir}`, select: "ref,title,status,shortId", limit: "1000", offset: "1000" },
    ]);
  });

  it("refuses todos without a ref, title and status", async () => {
    const { api } = fakeDashboard(cachePage([{ ref: "t-1", title: "Todo" }]));
    await expect(api.todos(server, dir)).rejects.toThrow("Gavel returned invalid todos");
  });

  it("reports a refused listing as an http error naming the cache endpoint", async () => {
    const { api } = fakeDashboard(new Response("no org", { status: 403 }));
    const failure = await api.todos(server, dir).catch((cause: unknown) => cause);
    expect(failure).toBeInstanceOf(TodoHttpError);
    expect(failure).toMatchObject({ status: 403, message: expect.stringContaining("/api/cache-data/todos") });
  });
});
