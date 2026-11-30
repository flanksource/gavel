import { afterEach, expect, it, vi } from "vitest";
import type { EventSourceFactory, EventSourceLike } from "@flanksource/clicky-ui/hooks";
import { hubsByServer, serveHubPort } from "./hub-worker";
import { portHub } from "./shared-hub";

const SERVER = "http://localhost:9092";
const FEED = "/api/v1/comments/events?scope=gavel%3A%2F%2Fproject%2Fsite&after=0";

/** A logical stream of the worker's event hub; the test drives its frames. */
class FakeSource implements EventSourceLike {
  readyState = 0;
  closed = false;
  onopen = null;
  onmessage = null;
  onerror = null;
  private readonly listeners = new Map<string, Set<EventListenerOrEventListenerObject>>();
  constructor(readonly url: string) {}
  addEventListener(type: string, listener: EventListenerOrEventListenerObject) {
    this.listeners.set(type, (this.listeners.get(type) ?? new Set()).add(listener));
  }
  removeEventListener(type: string, listener: EventListenerOrEventListenerObject) {
    this.listeners.get(type)?.delete(listener);
  }
  close() { this.closed = true; this.readyState = 2; }
  listening(type: string) { return (this.listeners.get(type)?.size ?? 0) > 0; }
  emit(name: string, event: Event, readyState = 1) {
    this.readyState = readyState;
    for (const listener of this.listeners.get(name) ?? []) (typeof listener === "function" ? listener : listener.handleEvent.bind(listener))(event);
  }
}

const ports: MessagePort[] = [];
afterEach(() => { for (const port of ports.splice(0)) port.close(); });

/** The worker's hub and one panel connected to it per call, each with a lifetime the test ends. */
function worker() {
  const sources: FakeSource[] = [];
  const servers: string[] = [];
  const hubFor = (server: string): EventSourceFactory => url => {
    servers.push(server);
    const source = new FakeSource(url);
    sources.push(source);
    return source;
  };
  const panel = () => {
    const channel = new MessageChannel();
    ports.push(channel.port1, channel.port2);
    let leave!: () => void;
    const gone = new Promise<void>(resolve => { leave = resolve; });
    serveHubPort({ port: channel.port1, hubFor, clientGone: () => gone });
    channel.port2.postMessage({ type: "client", id: crypto.randomUUID() });
    return { hub: portHub(channel.port2), leave };
  };
  return { sources, servers, panel };
}

it("opens a panel's stream on its server's hub and forwards the stream's named events with their ids", async () => {
  const { sources, servers, panel } = worker();
  const stream = panel().hub.on(SERVER)(FEED);
  const opened = vi.fn();
  const comments: { data: unknown; lastEventId: string }[] = [];
  stream.onopen = opened;
  stream.addEventListener("comment", event => comments.push({ data: (event as MessageEvent).data, lastEventId: (event as MessageEvent).lastEventId }));
  await vi.waitFor(() => expect(sources.map(source => source.url)).toEqual([FEED]));
  expect(servers).toEqual([SERVER]);
  await vi.waitFor(() => expect(sources[0]!.listening("comment")).toBe(true));
  sources[0]!.emit("open", new Event("open"));
  sources[0]!.emit("comment", new MessageEvent("comment", { data: '{"sequence":7}', lastEventId: "7" }));
  await vi.waitFor(() => expect(comments).toEqual([{ data: '{"sequence":7}', lastEventId: "7" }]));
  expect([opened.mock.calls.length, stream.readyState]).toEqual([1, 1]);
});

it("hands the panel the reason a hub sub failed", async () => {
  const { sources, panel } = worker();
  const stream = panel().hub.on(SERVER)(FEED);
  const errors: Event[] = [];
  stream.onerror = event => errors.push(event);
  await vi.waitFor(() => expect(sources).toHaveLength(1));
  sources[0]!.emit("error", new ErrorEvent("error", { message: "sub closed with status 403" }), 2);
  await vi.waitFor(() => expect(errors).toHaveLength(1));
  expect([errors[0] instanceof ErrorEvent && errors[0].message, stream.readyState]).toEqual(["sub closed with status 403", 2]);
});

it("closes the hub sub when the panel closes its stream", async () => {
  const { sources, panel } = worker();
  const stream = panel().hub.on(SERVER)(FEED);
  await vi.waitFor(() => expect(sources).toHaveLength(1));
  stream.close();
  await vi.waitFor(() => expect(sources[0]!.closed).toBe(true));
});

it("closes exactly the subs of a panel whose document is gone, leaving other panels' streams open", async () => {
  const { sources, panel } = worker();
  const gone = panel();
  const staying = panel();
  gone.hub.on(SERVER)(FEED);
  staying.hub.on(SERVER)(FEED);
  await vi.waitFor(() => expect(sources).toHaveLength(2));
  gone.leave();
  await vi.waitFor(() => expect(sources.map(source => source.closed)).toEqual([true, false]));
});

it("ends every open stream with the reason when the worker can no longer serve them", async () => {
  const { panel } = worker();
  const { hub } = panel();
  const stream = hub.on(SERVER)(FEED);
  const errors: string[] = [];
  stream.onerror = event => errors.push(event instanceof ErrorEvent ? event.message : "no reason");
  hub.fail("The Gavel connection worker failed: boom");
  expect([errors, stream.readyState]).toEqual([["The Gavel connection worker failed: boom"], 2]);
});

it("keeps one event hub per gavel server, at its events endpoint", () => {
  const created: string[] = [];
  const hubFor = hubsByServer(url => { created.push(url); return () => new FakeSource(url); });
  expect(hubFor(SERVER)).toBe(hubFor(`${SERVER}/`));
  hubFor("http://127.0.0.1:8050");
  expect(created).toEqual([`${SERVER}/api/events`, "http://127.0.0.1:8050/api/events"]);
});
