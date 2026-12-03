import type { EventSourceFactory, EventSourceLike } from "@flanksource/clicky-ui/hooks";
import { CLIENT_LOCK_PREFIX, type HubFrame, type HubRequest } from "./hub-worker";

const CONNECTING = 0;
const CLOSED = 2;
const BUILTIN_EVENTS = new Set(["open", "error", "message"]);

type Listener = EventListenerOrEventListenerObject;

/** One logical stream of the panel, carried by the extension's shared hub worker. */
class PortStream implements EventSourceLike {
  readyState = CONNECTING;
  onopen: ((ev: Event) => unknown) | null = null;
  onmessage: ((ev: MessageEvent) => unknown) | null = null;
  onerror: ((ev: Event) => unknown) | null = null;
  private readonly listeners = new Map<string, Set<Listener>>();
  private closed = false;

  constructor(
    readonly id: string,
    readonly url: string,
    private readonly hooks: { send(request: HubRequest): void; forget(id: string): void },
  ) {}

  addEventListener(type: string, listener: Listener): void {
    const set = this.listeners.get(type) ?? new Set();
    this.listeners.set(type, set.add(listener));
    if (!BUILTIN_EVENTS.has(type)) this.hooks.send({ type: "listen", sub: this.id, name: type });
  }

  removeEventListener(type: string, listener: Listener): void {
    this.listeners.get(type)?.delete(listener);
  }

  close(): void {
    if (this.closed) return;
    this.closed = true;
    this.readyState = CLOSED;
    this.listeners.clear();
    this.hooks.forget(this.id);
    this.hooks.send({ type: "close", sub: this.id });
  }

  receive(frame: HubFrame): void {
    this.readyState = frame.readyState;
    if (frame.name === "open") return this.dispatch("open", new Event("open"));
    if (frame.name === "error") return this.dispatch("error", frame.message === undefined ? new Event("error") : new ErrorEvent("error", { message: frame.message }));
    if (frame.data === undefined) throw new Error(`The hub worker sent ${frame.name} on ${this.url} without data`);
    this.dispatch(frame.name, new MessageEvent(frame.name, { data: frame.data, lastEventId: frame.lastEventId ?? "" }));
  }

  dispatch(name: string, event: Event): void {
    for (const listener of Array.from(this.listeners.get(name) ?? [])) {
      if (typeof listener === "function") listener(event);
      else listener.handleEvent(event);
    }
    if (name === "message") this.onmessage?.(event as MessageEvent);
    if (name === "error") this.onerror?.(event);
    if (name === "open") this.onopen?.(event);
  }
}

export type PortHub = {
  /** Streams on `server`; each behaves like `new EventSource(path)` to its caller, `path` being the server-relative path the worker's hub subscribes. */
  on(server: string): EventSourceFactory;
  /** Ends every open stream with `message`, as a worker that can no longer serve them does. */
  fail(message: string): void;
};

/** The panel's end of its port to the shared hub worker. */
export function portHub(port: MessagePort): PortHub {
  const streams = new Map<string, PortStream>();
  let counter = 0;
  const hooks = { send: (request: HubRequest) => port.postMessage(request), forget: (id: string) => void streams.delete(id) };
  port.addEventListener("message", ({ data }: MessageEvent<HubFrame>) => {
    if (data.type !== "event") throw new Error(`Unknown hub frame ${JSON.stringify(data)}`);
    streams.get(data.sub)?.receive(data);
  });
  port.start();
  return {
    on: server => path => {
      const stream = new PortStream(`p${++counter}`, path, hooks);
      streams.set(stream.id, stream);
      hooks.send({ type: "open", sub: stream.id, server, path });
      return stream;
    },
    fail: message => {
      for (const stream of streams.values()) {
        stream.readyState = CLOSED;
        stream.dispatch("error", new ErrorEvent("error", { message }));
      }
    },
  };
}

let shared: PortHub | undefined;

/**
 * The panel's streams on `server`, all carried by the extension's one SharedWorker hub. The
 * panel holds a lifetime lock the worker waits on, so the worker closes this panel's subs as
 * soon as its document goes away.
 */
export function sharedHub(server: string): EventSourceFactory {
  if (!shared) {
    if (typeof SharedWorker === "undefined" || !navigator.locks)
      throw new Error("This browser lacks SharedWorker or Web Locks, which the Gavel panel needs to share one connection to gavel across tabs");
    const worker = new SharedWorker(chrome.runtime.getURL("hub-worker.js"), { name: "gavel-hub" });
    const hub = portHub(worker.port);
    worker.onerror = event => hub.fail(`The Gavel connection worker failed: ${event instanceof ErrorEvent && event.message ? event.message : "unknown error"}`);
    const client = crypto.randomUUID();
    // The id is announced only once the lock is held, so the worker can never acquire it before this panel does.
    void navigator.locks.request(`${CLIENT_LOCK_PREFIX}${client}`, () => {
      worker.port.postMessage({ type: "client", id: client } satisfies HubRequest);
      return new Promise<never>(() => {});
    });
    shared = hub;
  }
  return shared.on(new URL(server).origin);
}
