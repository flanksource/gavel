import { describe, expect, it, vi } from "vitest";
import type { NativeComment } from "../comments/gavel-projection";
import { freshTarget } from "./agent-retry";
import {
  GavelClient,
  GavelError,
  REQUEST_TIMEOUT_MS,
  screenshotBase64,
  domSelector,
  listProjects,
  pageKey,
  pageTarget,
  projectScope,
} from "./gavel-client";
import { fetchRuntimeCatalog } from "./runtime-catalog";

const server = "http://localhost:9092";
const page = { url: "https://example.com/docs?b=2&a=1#intro", title: "Docs" };
const scope = projectScope("my site");
const targetUri = `${scope}/pages/${encodeURIComponent("https://example.com/docs#intro")}`;
const codex = { spec: { model: "codex-example", effort: "high" }, presets: ["fast"] };

type Call = { url: URL; method: string; headers: Record<string, string>; body: unknown };

/** A fake dashboard: answers each request with the next queued response and records what was asked. */
function fakeDashboard(...responses: (Response | ((call: Call) => Response))[]) {
  const calls: Call[] = [];
  const fetcher: typeof fetch = async (input, init) => {
    const headers = Object.fromEntries(new Headers(init?.headers).entries());
    const body = init?.body instanceof Uint8Array || init?.body instanceof Blob ? init.body : typeof init?.body === "string" ? JSON.parse(init.body) : undefined;
    const call = { url: new URL(String(input)), method: init?.method ?? "GET", headers, body };
    calls.push(call);
    const next = responses.shift();
    if (!next) throw new Error(`Unexpected request ${call.method} ${call.url.href}`);
    return typeof next === "function" ? next(call) : next;
  };
  return { calls, client: new GavelClient({ server, project: "my site", fetch: fetcher }) };
}
const json = (value: unknown, status = 200) => new Response(JSON.stringify(value), { status, headers: { "Content-Type": "application/json" } });

const native = (overrides: Partial<NativeComment> = {}): NativeComment => ({
  id: "c-1",
  bodyMarkdown: "Too small",
  author: { kind: "user", id: "u-1", label: "Ada" },
  target: { uri: targetUri, scopeUri: scope, kind: "web-page" },
  status: "open",
  version: 1,
  createdAt: "2026-11-01T10:00:00Z",
  updatedAt: "2026-11-01T10:00:00Z",
  content: { playground: { page: pageKey(page.url), anchor: "#hero", body: "Too small" }, page },
  ...overrides,
});

it("names the project scope the way gavel's path escaping does", () => {
  expect(projectScope("my site")).toBe("gavel://project/my%20site");
  expect(projectScope("a/b;c,d?e")).toBe("gavel://project/a%2Fb%3Bc%2Cd%3Fe");
  expect(projectScope("it's (x)*!")).toBe("gavel://project/it%27s%20%28x%29%2A%21");
  expect(projectScope("a+b=c:d@e&f$g")).toBe("gavel://project/a+b=c:d@e&f$g");
  expect(projectScope("héllo")).toBe("gavel://project/h%C3%A9llo");
});

it("targets a page by its URL without the query, and describes the commented element as a dom selector", () => {
  expect(pageKey(page.url)).toBe("https://example.com/docs#intro");
  const locators = [{ kind: "css" as const, selector: "#hero" }];
  const selector = domSelector({ anchor: "#hero", label: "Hero", element: { source: "https://example.com/docs", html: "<h1>Hi</h1>", locators, pageUrl: page.url } });
  expect(selector).toEqual({ kind: "dom", anchor: "#hero", locators, html: "<h1>Hi</h1>" });
  expect(pageTarget({ scope, page, selector })).toEqual({ uri: targetUri, scopeUri: scope, kind: "web-page", label: "Docs", selector });
  expect(pageTarget({ scope, page })).toEqual({ uri: targetUri, scopeUri: scope, kind: "web-page", label: "Docs" });
  expect(targetUri.startsWith(`${scope}/`)).toBe(true);
});

/** One page of a cached listing: its rows, the exact total in Content-Range and the change feed's cursor. */
const cachePage = (rows: unknown[], options: { total: number; cursor?: string | null }) => {
  const headers = new Headers({ "Content-Type": "application/json", "Content-Range": `0-${Math.max(rows.length - 1, 0)}/${options.total}` });
  if (options.cursor !== null) headers.set("X-Change-Cursor", options.cursor ?? "cursor-1");
  return new Response(JSON.stringify(rows), { headers });
};

it("lists a page's comments from the cached listing across its pages, with the change cursor, and projects them with direct attachment URLs", async () => {
  const row = (id: string) => ({ ...native({ id, attachments: [{ id: "a-1", name: "screenshot.png" }], content: { playground: { page: pageKey(page.url), anchor: "#hero", element: { source: "s", html: "<h1/>" } }, page } }), scopeUri: scope, targetUri, readVersion: 0, unread: true });
  const first = Array.from({ length: 1000 }, (_, index) => row(`c-${index}`));
  const { calls, client } = fakeDashboard(cachePage(first, { total: 1001, cursor: "cursor-7" }), cachePage([row("c-1000")], { total: 1001, cursor: "cursor-9" }));
  const { comments, cursor } = await client.list(page);
  expect(comments).toHaveLength(1001);
  expect(cursor).toBe("cursor-7");
  expect(comments[0]?.element?.screenshot).toEqual({ status: "captured", filename: "screenshot.png", url: `${server}/api/v1/comments/c-0/attachments/a-1` });
  expect(calls.map(call => call.url.pathname)).toEqual(["/api/cache-data/comments", "/api/cache-data/comments"]);
  expect(calls.map(call => Object.fromEntries(call.url.searchParams))).toEqual([
    { scopeUri: `eq.${scope}`, targetUri: `eq.${targetUri}`, limit: "1000", offset: "0" },
    { scopeUri: `eq.${scope}`, targetUri: `eq.${targetUri}`, limit: "1000", offset: "1000" },
  ]);
  expect(calls[0]?.headers).toMatchObject({ accept: "application/json", prefer: "count=exact" });
  expect(calls[0]?.headers).not.toHaveProperty("x-gavel-comment-actor");
});

it("refuses a comments listing that sends no change cursor, since the live feed could not resume from it", async () => {
  const { client } = fakeDashboard(cachePage([], { total: 0, cursor: null }));
  await expect(client.list(page)).rejects.toThrow(/no change cursor/);
});

it("surfaces gavel's refusal of a listing with the cache endpoint", async () => {
  const { client } = fakeDashboard(new Response("scope is required", { status: 403 }));
  await expect(client.list(page)).rejects.toMatchObject({ status: 403, message: expect.stringContaining("/api/cache-data/comments") });
});

it("creates a human-review comment on the page target, carrying page, selector and element capture", async () => {
  const { calls, client } = fakeDashboard(json(native({ version: 1 })));
  const element = { source: "https://example.com/docs", html: "<h1>Hi</h1>", locators: [{ kind: "css" as const, selector: "#hero" }], pageUrl: page.url };
  const created = await client.create({ page, comment: { id: "req-1", body: "Too small", createdAt: "2026-11-01T10:00:00Z", author: { name: "You", kind: "user" }, anchor: "#hero" }, selection: { anchor: "#hero", label: "Hero", element } });
  expect(created.id).toBe("c-1");
  expect(calls).toHaveLength(1);
  expect(calls[0]).toMatchObject({ method: "POST", body: {
    target: { uri: targetUri, scopeUri: scope, kind: "web-page", label: "Docs", selector: { kind: "dom", anchor: "#hero", html: "<h1>Hi</h1>" } },
    bodyMarkdown: "Too small",
    workflowId: "human-review",
    requestId: "req-1",
    content: { page, playground: { page: pageKey(page.url), anchor: "#hero", body: "Too small", element: { html: "<h1>Hi</h1>" } } },
  } });
});

it("creates the comment and screenshot in one idempotent request", async () => {
  const png = "data:image/png;base64,iVBORw0KGgo=";
  const { calls, client } = fakeDashboard(json(native({ version: 2, attachments: [{ id: "a-9", name: "screenshot.png" }] })));
  const element = { source: "s", html: "<h1/>", pageUrl: page.url, screenshot: { status: "captured" as const, dataUrl: png } };
  await client.create({ page, comment: { id: "req-2", body: "Look", createdAt: "t", author: null, anchor: "#hero" }, selection: { anchor: "#hero", label: "Hero", element } });
  expect(calls).toHaveLength(1);
  expect(calls[0]?.body).toMatchObject({ requestId: "req-2", attachments: [{ filename: "screenshot.png", contentType: "image/png", data: "iVBORw0KGgo=" }] });
  expect(JSON.stringify(calls[0]?.body)).not.toContain(png);
});

it("round-trips the framed anchor through the outer page's comment target", async () => {
  const frameUrl = "https://example.com/iframe.html?id=git-gitpickers--docs";
  const anchor = 'iframe:{"frames":[{"selector":"#preview","url":"' + frameUrl + '"}],"anchor":"#repository"}';
  const element = { source: page.url, pageUrl: page.url, html: "<button>Repository</button>", locators: [{ kind: "css" as const, selector: "#repository" }] };
  const { calls, client } = fakeDashboard(call => json(native(call.body as Partial<NativeComment>)), cachePage(
    [native({ content: { page, playground: { page: pageKey(page.url), anchor, element } } })],
    { total: 1 },
  ));
  const created = await client.create({ page, comment: { id: "framed-comment", anchor, body: "Check this picker", createdAt: "2026-11-01T10:00:00Z", author: null }, selection: { anchor, label: "Repository", element } });
  const [listed] = (await client.list(page)).comments;
  expect(calls[0]?.body).toMatchObject({ target: { uri: targetUri, selector: { anchor, locators: element.locators } }, content: { page, playground: { anchor, element } } });
  expect([created, listed]).toEqual([expect.objectContaining({ anchor, element }), expect.objectContaining({ anchor, element })]);
});

it("surfaces a rejected screenshot from the atomic create", async () => {
  const { calls, client } = fakeDashboard(json({ error: "attachment too large" }, 413));
  const element = { source: "s", html: "<h1/>", pageUrl: page.url, screenshot: { status: "captured" as const, dataUrl: "data:image/png;base64,iVBORw0KGgo=" } };
  await expect(client.create({ page, comment: { id: "req-3", body: "x", createdAt: "t", author: null, anchor: "#hero" }, selection: { anchor: "#hero", label: "Hero", element } })).rejects.toThrow(/attachment too large/);
  expect(calls).toHaveLength(1);
});

it("sends lifecycle actions with the expected version and reports gavel's refusal with the endpoint", async () => {
  const { calls, client } = fakeDashboard(json(native({ version: 3, status: "resolved" })), json({ error: "comment version or request conflict" }, 409));
  const resolved = await client.act({ id: "c-1", version: 2, action: "resolve" });
  expect(resolved.status).toBe("resolved");
  expect(calls[0]).toMatchObject({ method: "POST", body: { expectedVersion: 2 } });
  expect(calls[0]?.url.pathname).toBe("/api/v1/comments/c-1/resolve");
  const failure = await client.act({ id: "c-1", version: 2, action: "close" }).catch((cause: unknown) => cause);
  expect(failure).toBeInstanceOf(GavelError);
  expect(failure).toMatchObject({ status: 409, message: expect.stringContaining("version or request conflict") });
  expect((failure as GavelError).message).toContain("/api/v1/comments/c-1/close");
});

it.each([
  { name: "applying", extra: { action: "accept-proposal", messageId: "m-2", mode: "apply" as const }, body: { expectedVersion: 2, messageId: "m-2", mode: "apply" } },
  { name: "rejecting with a reason", extra: { action: "reject-proposal", messageId: "m-2", bodyMarkdown: "Too broad" }, body: { expectedVersion: 2, messageId: "m-2", bodyMarkdown: "Too broad" } },
  { name: "requesting a revision", extra: { action: "request-revision", messageId: "m-2", bodyMarkdown: "Keep the API" }, body: { expectedVersion: 2, messageId: "m-2", bodyMarkdown: "Keep the API" } },
])("posts a proposal decision to the thread root when $name", async ({ extra, body }) => {
  const { calls, client } = fakeDashboard(json(native({ version: 3 })));
  await client.act({ id: "c-1", version: 2, ...extra });
  expect(calls[0]?.method).toBe("POST");
  expect(calls[0]?.url.pathname).toBe(`/api/v1/comments/c-1/${extra.action}`);
  expect(calls[0]?.body).toEqual(body);
});

it("fetches a proposal's diff for a reply on a thread and reports gavel's refusal", async () => {
  const diff = { diff: "diff --git a/x b/x\n", commit: "def456" };
  const { calls, client } = fakeDashboard(json(diff), json({ error: "proposal not found" }, 404));
  expect(await client.proposalDiff("c-1", "m 2")).toEqual(diff);
  expect(calls[0]?.method).toBe("GET");
  expect(calls[0]?.url.pathname).toBe("/api/v1/comments/c-1/proposals/m%202/diff");
  await expect(client.proposalDiff("c-1", "m-9")).rejects.toMatchObject({ status: 404, message: expect.stringContaining("proposal not found") });
});

it("replies on the thread root with the reply stored as the playground shape", async () => {
  const { calls, client } = fakeDashboard(json(native({ version: 2, messages: [{ id: "m-1", bodyMarkdown: "Fixed", author: { kind: "user", id: "u-1" }, createdAt: "2026-11-01T10:01:00Z", content: { playground: { page: pageKey(page.url) } } }] })));
  const thread = await client.reply({ page, root: "c-1", version: 1, body: "Fixed" });
  expect(thread.map(comment => comment.id)).toEqual(["c-1", "m-1"]);
  expect(calls[0]?.url.pathname).toBe("/api/v1/comments/c-1/reply");
  expect(calls[0]?.body).not.toHaveProperty("parentId");
  expect(calls[0]?.body).toMatchObject({ expectedVersion: 1, bodyMarkdown: "Fixed", content: { playground: { page: pageKey(page.url), body: "Fixed", author: { name: "You", kind: "user" } } } });
});

it("posts a follow-up to the root endpoint with the agent message as its parent", async () => {
  const updated = native({ version: 3, messages: [
    { id: "m-1", bodyMarkdown: "Fixed", author: { kind: "agent", id: "reviewer" }, createdAt: "2026-11-01T10:01:00Z" },
    { id: "m-2", parentId: "m-1", bodyMarkdown: "Please check mobile too", author: { kind: "user", id: "u-1" }, createdAt: "2026-11-01T10:02:00Z" },
  ] });
  const { calls, client } = fakeDashboard(json(updated), cachePage([updated], { total: 1 }));
  await client.reply({ page, root: "c-1", parentId: "m-1", version: 2, body: "Please check mobile too" });
  expect(calls[0]?.url.pathname).toBe("/api/v1/comments/c-1/reply");
  expect(calls[0]?.body).toMatchObject({ expectedVersion: 2, parentId: "m-1", bodyMarkdown: "Please check mobile too" });
  expect((await client.list(page)).comments[2]).toMatchObject({ id: "m-2", parentId: "c-1", replyToId: "m-1" });
});

it("delivers a thread to a session or as a new run grouped by its page, and records the hand-off", async () => {
  const sent = native({ version: 2, content: { playground: { page: pageKey(page.url) }, page, agentRun: { sessionId: "s-1", requestedAt: "2026-11-01T10:02:00Z", state: "sent", target: { label: "claude: site", channel: "cmux" } } } });
  const { calls, client } = fakeDashboard(json(sent), json(sent));
  const result = await client.deliver({ id: "c-1", version: 1, requestId: "r-1", target: { kind: "session", sessionId: "s-1" } });
  expect(result.agentRun).toEqual({ sessionId: "s-1", requestedAt: "2026-11-01T10:02:00Z", state: "sent", target: { label: "claude: site", channel: "cmux" } });
  await client.deliver({ id: "c-1", version: 1, requestId: "r-2", target: client.runTarget({ page, runtime: codex, prompt: "web-page-comments" }) });
  expect(calls[0]?.url.pathname).toBe("/api/v1/comments/c-1/deliver");
  expect(calls[0]?.body).toEqual({ expectedVersion: 1, requestId: "r-1", target: { kind: "session", sessionId: "s-1" } });
  expect(calls[1]?.body).toEqual({ expectedVersion: 1, requestId: "r-2", target: { kind: "run", prompt: "web-page-comments", groupKey: targetUri, runOptions: { spec: { model: "codex-example", effort: "high" }, presets: ["fast"] } } });
  expect(client.runTarget({ page, prompt: "p" })).toEqual({ kind: "run", prompt: "p", groupKey: targetUri });
});

it("groups a run by the page, or by the whole project's shared session when grouping is shared", () => {
  const { client } = fakeDashboard();
  expect(client.runTarget({ page, grouping: "page" })).toMatchObject({ groupKey: targetUri });
  expect(client.runTarget({ page, grouping: "shared" })).toMatchObject({ groupKey: `extension:shared:${scope}` });
  expect(client.runTarget({ page: { ...page, url: "https://example.com/other" }, grouping: "shared" })).toMatchObject({ groupKey: `extension:shared:${scope}` });
});

it("posts a fresh run target with its group key so gavel starts a new session for the group", async () => {
  const { calls, client } = fakeDashboard(json(native({ version: 3 })));
  await client.deliver({ id: "c-1", version: 2, requestId: "r-3", target: freshTarget(client.runTarget({ page, runtime: { spec: { model: "codex-example" } } })) });
  expect(calls[0]?.body).toEqual({ expectedVersion: 2, requestId: "r-3", target: { kind: "run", prompt: "editor-comments", groupKey: targetUri, runOptions: { spec: { model: "codex-example" } }, fresh: true } });
});

it("lists the scope's agent sessions, live and ended managed ones", async () => {
  const ended = { id: "s-2", source: "claude", title: "old run", inCmux: false, status: "ended", managed: true, resumable: true };
  const { calls, client } = fakeDashboard(json([{ id: "s-1", source: "claude", title: "site work", inCmux: true }, ended]));
  expect(await client.agentSessions()).toEqual([{ id: "s-1", source: "claude", title: "site work", inCmux: true }, ended]);
  expect(calls[0]?.url.pathname).toBe("/api/v1/comments/agent-sessions");
  expect(calls[0]?.url.searchParams.get("scope")).toBe(scope);
});

describe("starting a named session without a comment", () => {
  const started = { id: "s-9", source: "claude", title: "gavel-localhost:9092-a1b2c3", inCmux: false, managed: true };

  it("posts the page's target, the prefix, the default prompt and the chosen runtime and edits, and returns the session", async () => {
    const { calls, client } = fakeDashboard(json(started, 201));
    expect(await client.startSession({ page, prefix: " gavel-localhost:9092 ", runtime: codex, edits: "propose" })).toEqual(started);
    expect(calls[0]?.method).toBe("POST");
    expect(calls[0]?.url.pathname).toBe("/api/v1/comments/agent-sessions");
    expect(calls[0]?.body).toEqual({
      scope, target: targetUri, prefix: "gavel-localhost:9092", prompt: "editor-comments",
      runOptions: { spec: { model: "codex-example", effort: "high" }, presets: ["fast"] }, edits: "propose",
    });
  });

  it("leaves out the runtime and edits it was not given, so gavel uses its defaults", async () => {
    const { calls, client } = fakeDashboard(json(started, 201));
    await client.startSession({ page, prefix: "gavel-global" });
    expect(calls[0]?.body).toEqual({ scope, target: targetUri, prefix: "gavel-global", prompt: "editor-comments" });
  });

  it("refuses an empty prefix without calling gavel", async () => {
    const { calls, client } = fakeDashboard();
    await expect(client.startSession({ page, prefix: "  " })).rejects.toThrow(/name prefix/);
    expect(calls).toEqual([]);
  });

  it("reports gavel's rejection with its status", async () => {
    const { client } = fakeDashboard(json({ error: "prefix is required" }, 400));
    const failed = client.startSession({ page, prefix: "x" });
    await expect(failed).rejects.toBeInstanceOf(GavelError);
    await expect(failed).rejects.toThrow(/prefix is required.*HTTP 400/);
  });

  it("accepts a session that ended before gavel learned its source, as gavel lists ended managed sessions", async () => {
    // Captain reports a session's id and model when it starts, but not its source.
    const ended = { id: "s-9", source: "", title: "gavel-localhost:9092-a1b2c3", model: "claude-example", status: "ended", inCmux: false, managed: true, resumable: true };
    const { client } = fakeDashboard(json(ended, 201));
    expect(await client.startSession({ page, prefix: "gavel-localhost:9092" })).toEqual(ended);
  });

  it.each([
    { name: "a session without an id", body: { source: "claude", title: "t", inCmux: false } },
    { name: "a session without a title", body: { id: "s-1", source: "claude", inCmux: false } },
    { name: "a session whose source is not a string", body: { id: "s-1", title: "t", source: null, inCmux: false } },
    { name: "a session without inCmux", body: { id: "s-1", source: "claude", title: "t" } },
    { name: "a list instead of a session", body: [started] },
    { name: "null", body: null },
  ])("refuses $name", async ({ body }) => {
    const { client } = fakeDashboard(json(body, 201));
    await expect(client.startSession({ page, prefix: "x" })).rejects.toThrow(/invalid started session/);
  });
});

it("delivers several threads to one target in one request and projects the updated threads", async () => {
  const sent = (id: string) => native({ id, version: 2, content: { playground: { page: pageKey(page.url) }, page, agentRun: { sessionId: "s-1", requestedAt: "2026-11-01T10:02:00Z", state: "sent" } } });
  const { calls, client } = fakeDashboard(json([sent("c-1"), sent("c-2")]));
  const threads = [{ id: "c-1", expectedVersion: 1 }, { id: "c-2", expectedVersion: 3 }];
  const updated = await client.deliverBatch({ requestId: "r-9", target: { kind: "session", sessionId: "s-1" }, threads });
  expect(updated.map(comment => [comment.id, comment.agentRun?.sessionId])).toEqual([["c-1", "s-1"], ["c-2", "s-1"]]);
  expect(calls[0]?.method).toBe("POST");
  expect(calls[0]?.url.pathname).toBe("/api/v1/comments/deliver");
  expect(calls[0]?.body).toEqual({ requestId: "r-9", target: { kind: "session", sessionId: "s-1" }, threads });
});

it("surfaces gavel's refusal of a batch with a stale thread", async () => {
  const { client } = fakeDashboard(json({ error: "comment c-2 changed (version 4, expected 3)" }, 409));
  const failed = client.deliverBatch({ requestId: "r-9", target: { kind: "session", sessionId: "s-1" }, threads: [{ id: "c-2", expectedVersion: 3 }] });
  await expect(failed).rejects.toMatchObject({ status: 409, message: expect.stringContaining("comment c-2 changed") });
  await expect(failed).rejects.toBeInstanceOf(GavelError);
});

it("rejects a batch response that is not a list of threads", async () => {
  const { client } = fakeDashboard(json({ ok: true }));
  await expect(client.deliverBatch({ requestId: "r-9", target: { kind: "session", sessionId: "s-1" }, threads: [] })).rejects.toThrow(/invalid batch delivery response/);
});

it("reads and saves the page's comment agent through gavel's settings, never naming a session", async () => {
  const resolved = { settings: { positions: [], layers: [], provenance: {} }, agent: { agent: { enabled: true, prompt: "editor-comments" }, provenance: {}, found: true } };
  const { calls, client } = fakeDashboard(json(resolved), json(resolved), json(resolved));
  expect(await client.commentAgent(page)).toEqual(resolved);
  const agent = { enabled: true, prompt: "web-page-comments", presets: ["fast"], spec: { model: "codex-example", effort: "high" }, group: targetUri };
  expect(await client.saveCommentAgent({ page, layer: { kind: "project" }, agent })).toEqual(resolved);
  await client.saveCommentAgent({ page, layer: { kind: "project" }, agent: null });
  expect(`${calls[0]?.url.pathname}?${calls[0]?.url.searchParams.toString()}`).toBe(`/api/v1/comments/agent?${new URLSearchParams({ scope, uri: targetUri }).toString()}`);
  expect(calls[1]).toMatchObject({
    method: "PUT",
    body: {
      target: { scopeUri: scope, uri: targetUri },
      layer: { kind: "project" },
      page: true,
      agent: { enabled: true, prompt: "web-page-comments", presets: ["fast"], spec: { model: "codex-example", effort: "high" }, group: targetUri },
    },
  });
  expect(calls[1]?.url.pathname).toBe("/api/v1/comments/agent");
  expect(JSON.stringify(calls[1]?.body)).not.toContain("sessionId");
  expect(calls[2]?.body).toEqual({ target: { scopeUri: scope, uri: targetUri }, layer: { kind: "project" }, page: true, agent: null });
});

it("reports a gavel host without comment agent settings with the endpoint", async () => {
  const { client } = fakeDashboard(json({ error: "comment agent settings are not available" }, 501));
  const failure = await client.commentAgent(page).catch((cause: unknown) => cause);
  expect(failure).toMatchObject({ status: 501, message: expect.stringContaining("/api/v1/comments/agent") });
});

it.each([
  { cursor: "cursor-6", search: { after: "cursor-6" } },
  { cursor: "", search: {} },
])("addresses the comments cache feed after the listing's cursor $cursor", ({ cursor, search }) => {
  const { client } = fakeDashboard();
  const feed = new URL(client.eventsUrl(cursor));
  expect(`${feed.origin}${feed.pathname}`).toBe(`${server}/api/cache-data/comments/changes`);
  expect(Object.fromEntries(feed.searchParams)).toEqual(search);
});

/** A dashboard that never answers until the request is aborted, as a stalled gavel does. */
const stalled: typeof fetch = (_input, init) => new Promise((_resolve, reject) => {
  init?.signal?.addEventListener("abort", () => reject(init.signal?.reason));
});

it("fails a request gavel does not answer in time, naming the endpoint, instead of leaving it pending", async () => {
  vi.useFakeTimers();
  try {
    const client = new GavelClient({ server, project: "my site", fetch: stalled });
    const failure = client.agentSessions().catch((cause: unknown) => cause);
    await vi.advanceTimersByTimeAsync(REQUEST_TIMEOUT_MS);
    expect(await failure).toMatchObject({ message: `Gavel at ${server} did not answer GET /api/v1/comments/agent-sessions within ${REQUEST_TIMEOUT_MS / 1000}s` });
  } finally {
    vi.useRealTimers();
  }
});

it("passes a caller's abort through as its AbortError", async () => {
  const client = new GavelClient({ server, project: "my site", fetch: stalled });
  const controller = new AbortController();
  const failure = client.mentionables(page, { signal: controller.signal }).catch((cause: unknown) => cause);
  controller.abort();
  expect(await failure).toMatchObject({ name: "AbortError" });
});

it("accepts the base64 payload of PNG data URLs", () => {
  expect(screenshotBase64("data:image/png;base64,iVBORw0KGgo=")).toBe("iVBORw0KGgo=");
  expect(() => screenshotBase64("data:image/jpeg;base64,AAAA")).toThrow(/PNG/);
  expect(() => screenshotBase64("data:image/png;base64,????")).toThrow(/base64/);
});

it("lists the dashboard's projects by name from the cached projects listing", async () => {
  const urls: string[] = [];
  const fetcher: typeof fetch = async input => {
    urls.push(String(input));
    return cachePage([{ name: "alpha" }, { name: "my site" }], { total: 2, cursor: null });
  };
  expect(await listProjects({ server, fetch: fetcher })).toEqual(["alpha", "my site"]);
  expect(urls).toEqual([`${server}/api/cache-data/projects?limit=1000&offset=0&select=name`]);
  await expect(listProjects({ server, fetch: async () => cachePage([{ short: "a" }], { total: 1 }) })).rejects.toThrow(/project list/);
});

const models = [{ id: "claude-example", name: "Claude Example", provider: "anthropic" }];
const runtimes = [
  { family: "claude", provider: "anthropic", catalogPrefix: "anthropic", modes: [{ mode: "api", defaultModel: "claude-api", availability: { state: "available" } }, { mode: "agent", defaultModel: "claude-example", availability: { state: "available" } }] },
  { family: "codex", provider: "openai", catalogPrefix: "openai", modes: [{ mode: "agent", defaultModel: "codex-example", availability: { state: "missing_credentials" } }] },
];

it("loads the model and agent runtime catalogs from the dashboard's chat API", async () => {
  const paths: string[] = [];
  const fetcher: typeof fetch = async input => {
    const { pathname } = new URL(String(input));
    paths.push(pathname);
    return json(pathname === "/api/chat/models" ? models : runtimes);
  };
  const catalog = await fetchRuntimeCatalog({ server, fetch: fetcher });
  expect(paths.sort()).toEqual(["/api/chat/models", "/api/chat/runtimes"]);
  expect(catalog.models).toEqual(models);
  expect(catalog.families.map(family => [family.id, family.modes.map(mode => mode.id)])).toEqual([["claude", ["agent"]]]);
});

it.each([
  { name: "an empty model catalog", models: [], runtimes, error: /model catalog is empty or invalid/ },
  { name: "a runtime catalog that is not a list", models, runtimes: { claude: {} }, error: /runtime catalog is empty or invalid/ },
  { name: "a runtime family without modes", models, runtimes: [{ family: "claude", provider: "anthropic", catalogPrefix: "anthropic" }], error: /runtime catalog is empty or invalid/ },
  { name: "no available agent runtime", models, runtimes: [runtimes[1]], error: /no available agent runtime/ },
])("refuses $name instead of offering built-in runtimes", async ({ models: modelBody, runtimes: runtimeBody, error }) => {
  const fetcher: typeof fetch = async input => json(new URL(String(input)).pathname === "/api/chat/models" ? modelBody : runtimeBody);
  await expect(fetchRuntimeCatalog({ server, fetch: fetcher })).rejects.toThrow(error);
});

it("reports a failing catalog request with its status", async () => {
  await expect(fetchRuntimeCatalog({ server, fetch: async () => json({ error: "chat disabled" }, 503) })).rejects.toThrow(/chat disabled.*HTTP 503/);
});

