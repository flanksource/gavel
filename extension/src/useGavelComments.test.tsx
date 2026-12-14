import { act, renderHook, waitFor } from "@testing-library/react";
import { beforeEach, expect, it, vi } from "vitest";
import type { GitDiffPayload } from "@flanksource/clicky-ui/data";
import type { EventSourceFactory, EventSourceLike } from "@flanksource/clicky-ui/hooks";
import type { StoredComment } from "../contracts/comments-store";
import type { GavelClient } from "./gavel-client";
import { useGavelComments } from "./useGavelComments";

const page = { url: "https://example.com/docs", title: "Docs" };
const root: StoredComment = { id: "c-1", version: 4, body: "Too small", createdAt: "2026-11-01T10:00:00Z", author: { name: "You", kind: "user" }, status: "open", anchor: "#hero" };
const reply: StoredComment = { id: "m-1", rootId: "c-1", parentId: "c-1", version: 4, body: "Fixed", createdAt: "2026-11-01T10:01:00Z", author: { name: "Claude", kind: "agent" }, anchor: "#hero" };

const eventsUrl = (cursor: string) => `http://localhost:9092/api/cache-data/comments/changes?after=${cursor}`;
/** What `GavelClient.list` answers: the page's comments and the cursor of the change feed before they were read. */
const listing = (comments: StoredComment[], cursor = "cursor-1") => ({ comments, cursor });

/** One logical stream handed out by the fake hub; the test drives its frames. */
class FakeFeed implements EventSourceLike {
  readyState = 1;
  onopen: ((ev: Event) => unknown) | null = null;
  onmessage: ((ev: MessageEvent) => unknown) | null = null;
  onerror: ((ev: Event) => unknown) | null = null;
  closed = false;
  private readonly listeners = new Map<string, Set<EventListenerOrEventListenerObject>>();
  constructor(readonly url: string) {}
  addEventListener(type: string, listener: EventListenerOrEventListenerObject) {
    this.listeners.set(type, (this.listeners.get(type) ?? new Set()).add(listener));
  }
  removeEventListener(type: string, listener: EventListenerOrEventListenerObject) {
    this.listeners.get(type)?.delete(listener);
  }
  close() { this.closed = true; this.readyState = 2; }
  /** A frame of the cache change feed: `added`, `updated`, `removed`, `dropped` or `reset`. */
  emit(kind: string) {
    const frame = new MessageEvent(kind, { data: JSON.stringify({ kind, key: root.id }) });
    for (const listener of this.listeners.get(kind) ?? []) (typeof listener === "function" ? listener : listener.handleEvent.bind(listener))(frame);
  }
  fail(message: string) { this.onerror?.(new ErrorEvent("error", { message })); }
}

/** The panel's event hub: every stream the hook opens, in order. */
function fakeStreams() {
  const feeds: FakeFeed[] = [];
  const streams: EventSourceFactory = url => {
    const feed = new FakeFeed(url);
    feeds.push(feed);
    return feed;
  };
  return { feeds, streams };
}

/** A dashboard client whose event feed stays open and silent, as an idle project's does. */
function fakeClient(overrides: Record<string, unknown> = {}) {
  const client = {
    scope: "gavel://project/site",
    eventsUrl,
    list: vi.fn(async () => listing([root, reply])),
    act: vi.fn(async () => root),
    batch: vi.fn(async () => []),
    reply: vi.fn(async () => [root, reply]),
    create: vi.fn(async () => root),
    deliver: vi.fn(async () => root),
    deliverBatch: vi.fn(async (): Promise<StoredComment[]> => []),
    proposalDiff: vi.fn(async (): Promise<GitDiffPayload> => ({ diff: "" })),
    ...overrides,
  };
  return { client: client as unknown as GavelClient, calls: client };
}

async function loaded(client: GavelClient, streams: EventSourceFactory = fakeStreams().streams) {
  const hook = renderHook(() => useGavelComments({ client, page, streams }));
  await waitFor(() => expect(hook.result.current.loading).toBe(false));
  return hook;
}

beforeEach(() => window.localStorage.clear());

it("loads the page's comments and refreshes after a lifecycle action at the version it last saw", async () => {
  const { client, calls } = fakeClient();
  const { result } = await loaded(client);
  expect(result.current.comments.map(comment => comment.id)).toEqual(["c-1", "m-1"]);
  await act(() => result.current.updateStatus("c-1", "resolved"));
  expect(calls.act).toHaveBeenCalledWith({ id: "c-1", version: 4, action: "resolve" });
  expect(calls.list).toHaveBeenCalledTimes(2);
  await act(() => result.current.updateStatus("c-1", "open"));
  expect(calls.act).toHaveBeenLastCalledWith({ id: "c-1", version: 4, action: "reopen" });
});

it("refuses a status gavel cannot set directly and lifecycle actions on replies", async () => {
  const { client } = fakeClient();
  const { result } = await loaded(client);
  expect(() => result.current.updateStatus("c-1", "in_progress")).toThrow(/cannot be set directly/);
  expect(() => result.current.close("m-1")).toThrow(/Only thread roots/);
  expect(() => result.current.close("missing")).toThrow(/not loaded/);
});

it("addresses an agent message and a root separately using the thread version", async () => {
  const { client, calls } = fakeClient();
  const { result } = await loaded(client);
  await act(() => result.current.reply({ parentId: "m-1", body: "Thanks" }));
  await act(() => result.current.reply({ parentId: "c-1", body: "Another point" }));
  expect(calls.reply.mock.calls).toEqual([
    [{ page, root: "c-1", parentId: "m-1", version: 4, body: "Thanks" }],
    [{ page, root: "c-1", version: 4, body: "Another point" }],
  ]);
});

it("deletes a reply through its root", async () => {
  const { client, calls } = fakeClient();
  const { result } = await loaded(client);
  await act(() => result.current.remove("m-1"));
  expect(calls.batch).toHaveBeenCalledWith([{ id: "c-1", expectedVersion: 4, action: "delete-reply", messageId: "m-1" }]);
  await act(() => result.current.remove("c-1"));
  expect(calls.act).toHaveBeenLastCalledWith({ id: "c-1", version: 4, action: "delete" });
});

it("edits a root and a reply at the root's version, reloading after each edit", async () => {
  const { client, calls } = fakeClient();
  const { result } = await loaded(client);
  const body = "Check the heading size";
  const replyBody = "Heading size updated";

  await act(() => result.current.edit(root.id, body));
  await act(() => result.current.editReply(root.id, reply.id, replyBody));

  expect(calls.act.mock.calls).toEqual([
    [{ id: root.id, version: root.version, action: "edit", bodyMarkdown: body }],
    [{ id: root.id, version: root.version, action: "edit-reply", messageId: reply.id, bodyMarkdown: replyBody }],
  ]);
  expect(calls.list).toHaveBeenCalledTimes(3);
});

it("decides a proposed patch through the thread root at the version it last saw, then refreshes", async () => {
  const { client, calls } = fakeClient();
  const { result } = await loaded(client);
  await act(() => result.current.applyProposal("m-1", "stage"));
  expect(calls.act).toHaveBeenLastCalledWith({ id: "c-1", version: 4, action: "accept-proposal", messageId: "m-1", mode: "stage" });
  await act(() => result.current.rejectProposal("m-1", "Too broad"));
  expect(calls.act).toHaveBeenLastCalledWith({ id: "c-1", version: 4, action: "reject-proposal", messageId: "m-1", bodyMarkdown: "Too broad" });
  await act(() => result.current.rejectProposal("m-1"));
  expect(calls.act).toHaveBeenLastCalledWith({ id: "c-1", version: 4, action: "reject-proposal", messageId: "m-1" });
  await act(() => result.current.requestRevision("m-1", "Keep the API"));
  expect(calls.act).toHaveBeenLastCalledWith({ id: "c-1", version: 4, action: "request-revision", messageId: "m-1", bodyMarkdown: "Keep the API" });
  expect(calls.list).toHaveBeenCalledTimes(5);
});

it("loads a proposal's diff for its reply and refuses a proposal decision on a comment that is not a loaded reply", async () => {
  const payload = { diff: "diff --git a/x b/x\n", commit: "def456" };
  const { client, calls } = fakeClient({ proposalDiff: vi.fn(async () => payload) });
  const { result } = await loaded(client);
  expect(await result.current.loadProposalDiff("m-1")).toEqual(payload);
  expect(calls.proposalDiff).toHaveBeenCalledWith("c-1", "m-1");
  expect(() => result.current.applyProposal("c-1", "apply")).toThrow(/not a reply/);
  expect(() => result.current.rejectProposal("missing")).toThrow(/not loaded/);
  expect(() => result.current.loadProposalDiff("missing")).toThrow(/not loaded/);
});

it("assigns a thread with the assignee as gavel's actor, or clears it", async () => {
  const { client, calls } = fakeClient();
  const { result } = await loaded(client);
  await act(() => result.current.assign("c-1", { id: "claude", name: "Claude", kind: "agent" }));
  expect(calls.act).toHaveBeenLastCalledWith({ id: "c-1", version: 4, action: "assign", assignee: { kind: "agent", id: "claude", label: "Claude" } });
  await act(() => result.current.assign("c-1", null));
  expect(calls.act).toHaveBeenLastCalledWith({ id: "c-1", version: 4, action: "assign", assignee: null });
});

it("reloads the thread after a failed delivery so the recorded hand-off error shows", async () => {
  const { client, calls } = fakeClient({ deliver: vi.fn(async () => { throw new Error("no live agent session"); }) });
  const { result } = await loaded(client);
  await act(async () => {
    await expect(result.current.deliver("c-1", { kind: "session", sessionId: "s-1" })).rejects.toThrow(/no live agent session/);
  });
  expect(calls.deliver).toHaveBeenCalledWith({ id: "c-1", version: 4, requestId: expect.any(String), target: { kind: "session", sessionId: "s-1" } });
  expect(calls.list).toHaveBeenCalledTimes(2);
});

it("delivers several threads in one batch at the versions last seen, then reloads", async () => {
  const other: StoredComment = { ...root, id: "c-2", version: 7 };
  const { client, calls } = fakeClient({ list: vi.fn(async () => listing([root, other])), deliverBatch: vi.fn(async () => [root, other]) });
  const { result } = await loaded(client);
  await act(() => result.current.deliverAll(["c-1", "c-2"], { kind: "session", sessionId: "s-1" }));
  expect(calls.deliverBatch).toHaveBeenCalledWith({
    requestId: expect.any(String),
    target: { kind: "session", sessionId: "s-1" },
    threads: [{ id: "c-1", expectedVersion: 4 }, { id: "c-2", expectedVersion: 7 }],
  });
  expect(calls.list).toHaveBeenCalledTimes(2);
});

it("refuses a batch naming a thread that is not loaded and reloads after a refused batch", async () => {
  const { client, calls } = fakeClient({ deliverBatch: vi.fn(async () => { throw new Error("comment c-1 changed (409)"); }) });
  const { result } = await loaded(client);
  await act(async () => {
    await expect(result.current.deliverAll(["c-1", "missing"], { kind: "session", sessionId: "s-1" })).rejects.toThrow(/not loaded/);
    await expect(result.current.deliverAll(["c-1"], { kind: "session", sessionId: "s-1" })).rejects.toThrow(/409/);
  });
  expect(calls.list).toHaveBeenCalledTimes(2);
});

it("surfaces a failed load instead of showing no comments", async () => {
  const { client } = fakeClient({ list: vi.fn(async () => { throw new Error("Cannot reach gavel"); }) });
  const { result } = renderHook(() => useGavelComments({ client, page, streams: fakeStreams().streams }));
  await waitFor(() => expect(result.current.error).toBe("Cannot reach gavel"));
  expect(result.current.loading).toBe(false);
});

it("opens the cache change feed as one hub stream after the listing's cursor, reloading once per burst of changes", async () => {
  const { client, calls } = fakeClient();
  const { feeds, streams } = fakeStreams();
  await loaded(client, streams);
  await waitFor(() => expect(feeds.map(feed => feed.url)).toEqual([eventsUrl("cursor-1")]));
  act(() => { feeds[0]!.emit("added"); feeds[0]!.emit("updated"); feeds[0]!.emit("removed"); feeds[0]!.emit("dropped"); });
  await waitFor(() => expect(calls.list).toHaveBeenCalledTimes(2));
  expect(feeds).toHaveLength(1);
});

it("opens no feed until a listing has loaded, and retries a failed listing until it does", async () => {
  vi.useFakeTimers({ shouldAdvanceTime: true });
  try {
    const list = vi.fn()
      .mockRejectedValueOnce(new Error("Cannot reach gavel"))
      .mockResolvedValue(listing([root, reply]));
    const { client } = fakeClient({ list });
    const { feeds, streams } = fakeStreams();
    const { result } = renderHook(() => useGavelComments({ client, page, streams }));
    await waitFor(() => expect(result.current.error).toBe("Cannot reach gavel"));
    expect(feeds).toHaveLength(0);
    await act(() => vi.advanceTimersByTimeAsync(3000));
    await waitFor(() => expect(result.current.comments).toHaveLength(2));
    expect(result.current.error).toBeNull();
    expect(feeds.map(feed => feed.url)).toEqual([eventsUrl("cursor-1")]);
  } finally {
    vi.useRealTimers();
  }
});

it("reloads and follows the feed from the new listing's cursor when its cursor expires (reset)", async () => {
  const list = vi.fn()
    .mockResolvedValueOnce(listing([root, reply], "cursor-1"))
    .mockResolvedValue(listing([root, reply], "cursor-5"));
  const { client } = fakeClient({ list });
  const { feeds, streams } = fakeStreams();
  await loaded(client, streams);
  await waitFor(() => expect(feeds).toHaveLength(1));
  act(() => feeds[0]!.emit("reset"));
  await waitFor(() => expect(feeds.map(feed => feed.url)).toEqual([eventsUrl("cursor-1"), eventsUrl("cursor-5")]));
  expect(feeds[0]!.closed).toBe(true);
  expect(list).toHaveBeenCalledTimes(2);
});

it("reports a dropped feed, then reloads and reopens it from the new listing's cursor rather than the stale one", async () => {
  vi.useFakeTimers({ shouldAdvanceTime: true });
  try {
    const list = vi.fn()
      .mockResolvedValueOnce(listing([root, reply], "cursor-1"))
      .mockResolvedValue(listing([root, reply], "cursor-12"));
    const { client } = fakeClient({ list });
    const { feeds, streams } = fakeStreams();
    const { result } = await loaded(client, streams);
    await waitFor(() => expect(feeds).toHaveLength(1));
    act(() => feeds[0]!.fail("sub closed with status 410"));
    expect(result.current.error).toBe("Live updates stopped: sub closed with status 410; reconnecting");
    expect(feeds[0]!.closed).toBe(true);
    expect(list).toHaveBeenCalledTimes(1);
    await act(() => vi.advanceTimersByTimeAsync(3000));
    await waitFor(() => expect(feeds.map(feed => feed.url)).toEqual([eventsUrl("cursor-1"), eventsUrl("cursor-12")]));
    act(() => feeds[1]!.onopen?.(new Event("open")));
    expect(result.current.error).toBeNull();
  } finally {
    vi.useRealTimers();
  }
});

it("closes its feed when unmounted", async () => {
  const { client } = fakeClient();
  const { feeds, streams } = fakeStreams();
  const { unmount } = await loaded(client, streams);
  await waitFor(() => expect(feeds).toHaveLength(1));
  unmount();
  expect(feeds[0]!.closed).toBe(true);
});
