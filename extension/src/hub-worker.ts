import { createEventHub, type EventSourceFactory, type EventSourceLike } from "@flanksource/clicky-ui/hooks";

/*
 * The extension's one connection to each gavel server. Every panel frame, in
 * every tab, is the extension's own origin, so they all reach this one
 * SharedWorker and multiplex their streams onto its event hub: the browser
 * holds one long-lived connection per gavel server however many tabs show
 * the panel, instead of one per tab against a six-connection limit.
 */

/** A panel's request to the worker. Sub ids are the panel's own; `client` names the panel's lifetime lock. */
export type HubRequest =
  | { type: "client"; id: string }
  | { type: "open"; sub: string; server: string; path: string }
  | { type: "listen"; sub: string; name: string }
  | { type: "close"; sub: string };

/** A frame of one of the panel's subs, with the sub's state after it. */
export type HubFrame = { type: "event"; sub: string; name: string; readyState: number; data?: string; lastEventId?: string; message?: string };

export const CLIENT_LOCK_PREFIX = "gavel-hub-client:";
const BUILTIN_EVENTS = ["open", "error", "message"];

/**
 * Serves one panel's port: opens its subs on `hubFor(server)`, forwards their frames, and closes
 * every one of them once `clientGone` reports that the panel's document is gone.
 */
export function serveHubPort(options: { port: MessagePort; hubFor: (server: string) => EventSourceFactory; clientGone: (client: string) => Promise<unknown> }): void {
  const { port, hubFor, clientGone } = options;
  const subs = new Map<string, { source: EventSourceLike; names: Set<string> }>();
  const listen = (sub: string, name: string) => {
    const entry = subs.get(sub);
    if (!entry || entry.names.has(name)) return;
    entry.names.add(name);
    entry.source.addEventListener(name, event => {
      const frame: HubFrame = { type: "event", sub, name, readyState: entry.source.readyState };
      if (event instanceof MessageEvent) Object.assign(frame, { data: String(event.data), lastEventId: event.lastEventId });
      if (event instanceof ErrorEvent) frame.message = event.message;
      port.postMessage(frame);
    });
  };
  const close = (sub: string) => {
    subs.get(sub)?.source.close();
    subs.delete(sub);
  };
  port.onmessage = ({ data }: MessageEvent<HubRequest>) => {
    switch (data.type) {
      case "client":
        void clientGone(data.id).then(() => {
          for (const sub of subs.keys()) close(sub);
          port.close();
        });
        return;
      case "open":
        if (subs.has(data.sub)) throw new Error(`Sub ${data.sub} is already open on this port`);
        subs.set(data.sub, { source: hubFor(data.server)(data.path), names: new Set() });
        for (const name of BUILTIN_EVENTS) listen(data.sub, name);
        return;
      case "listen":
        listen(data.sub, data.name);
        return;
      case "close":
        close(data.sub);
        return;
      default:
        throw new Error(`Unknown hub request ${JSON.stringify(data)}`);
    }
  };
}

/** One event hub per gavel server, shared by every panel port. */
export function hubsByServer(create: (url: string) => EventSourceFactory = url => createEventHub({ url })): (server: string) => EventSourceFactory {
  const hubs = new Map<string, EventSourceFactory>();
  return server => {
    const origin = new URL(server).origin;
    let hub = hubs.get(origin);
    if (!hub) {
      hub = create(new URL("/api/events", origin).href);
      hubs.set(origin, hub);
    }
    return hub;
  };
}

const scope = globalThis as unknown as { onconnect?: ((event: MessageEvent) => void) | null; navigator: Navigator };

// Only a SharedWorker global has `onconnect`; importing this module elsewhere (tests, the panel's types) starts nothing.
if ("onconnect" in scope) {
  const hubFor = hubsByServer();
  scope.onconnect = event => {
    const port = event.ports[0];
    if (!port) throw new Error("A hub connection arrived without a port");
    // The panel holds this lock for its document's whole life, so it is granted here only once the panel is gone.
    serveHubPort({ port, hubFor, clientGone: client => scope.navigator.locks.request(`${CLIENT_LOCK_PREFIX}${client}`, () => undefined) });
  };
}
