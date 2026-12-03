import { afterEach, expect, it, vi } from "vitest";
import type { PageLock } from "@flanksource/page-runtime/schema";

const calls: string[] = [];
const boundary = vi.hoisted(() => ({ connectLinkRuntime: vi.fn(), createLinkHost: vi.fn() }));
vi.mock("@flanksource/page-runtime/host/link", () => boundary);

import { startPreviewLinks } from "./preview-links";

const runtimeOrigin = "http://127.0.0.1:9100";
const profile = { links: "allow" };
const published = { lock: 2, page: "report.tsx" } as PageLock;
const composed = { lock: 2, page: "report.tsx", versions: { linked: "yes" } } as unknown as PageLock;
const links = [
  { id: "clicky-ui", library: "@flanksource/clicky-ui", checkout: "/src/clicky-ui/packages/ui", build: "dist/runtime/link.json" },
  { id: "facet", library: "@flanksource/facet", checkout: "/src/facet", build: "dist/runtime/facet-link.json" },
];

function linkHost() {
  const record = (name: string) => vi.fn(async (...args: unknown[]) => { calls.push(`${name} ${JSON.stringify(args)}`); });
  return {
    server: record("server"),
    override: vi.fn((settings: unknown) => { calls.push(`override ${JSON.stringify(settings)}`); return composed; }),
    registerFrame: vi.fn((frame: { id: string; links: string[]; reload: () => Promise<void> }) => { calls.push(`registerFrame ${frame.id} ${frame.links.join(",")}`); return () => calls.push("unregister"); }),
    watch: vi.fn((id: string) => ({ start: record(`start ${id}`), stop: record(`stop ${id}`) })),
    close: record("close"),
  };
}

afterEach(() => { calls.length = 0; vi.unstubAllGlobals(); vi.clearAllMocks(); });

it("installs each link from the runtime origin in order, composes the frame lock, then watches; close tears down in reverse", async () => {
  vi.stubGlobal("fetch", vi.fn(async (url: string) => { calls.push(`fetch ${url}`); return new Response(JSON.stringify(profile)); }));
  boundary.connectLinkRuntime.mockImplementation(async (options: unknown) => { calls.push(`connect ${JSON.stringify(options)}`); return { request: "transport", close: () => calls.push("disconnect") }; });
  const host = linkHost();
  boundary.createLinkHost.mockImplementation((options: unknown) => { calls.push(`createLinkHost ${JSON.stringify(options)}`); return host; });
  const reload = vi.fn(async () => {});
  const onError = vi.fn();

  const session = await startPreviewLinks({ runtimeOrigin, links, publishedLock: published, frameId: "frame-1", reload, onError });

  expect(session.lock).toBe(composed);
  expect(host.registerFrame.mock.calls[0]![0].reload).toBe(reload);
  expect(host.watch.mock.results.map((result) => (result.value as { start: { mock: { calls: unknown[][] } } }).start.mock.calls[0]![0])).toEqual([{ onError }, { onError }]);
  await session.close();
  expect(calls).toEqual([
    `fetch ${runtimeOrigin}/profile.json`,
    `connect {"runtimeOrigin":"${runtimeOrigin}","profile":{"links":"allow"},"developerOverrides":true}`,
    `createLinkHost {"profile":{"links":"allow"},"developerOverrides":true,"transport":"transport"}`,
    `server [{"id":"clicky-ui","url":"${runtimeOrigin}/links/clicky-ui/","manifestPath":"dist/runtime/link.json"}]`,
    `server [{"id":"facet","url":"${runtimeOrigin}/links/facet/","manifestPath":"dist/runtime/facet-link.json"}]`,
    `override {"lock":{"lock":2,"page":"report.tsx"},"ids":["clicky-ui","facet"]}`,
    "registerFrame frame-1 clicky-ui,facet",
    `start clicky-ui [{}]`,
    `start facet [{}]`,
    "stop clicky-ui []",
    "stop facet []",
    "unregister",
    "close []",
    "disconnect",
  ]);
});

it("closes the connection and rethrows when a link fails to install", async () => {
  vi.stubGlobal("fetch", vi.fn(async () => new Response(JSON.stringify(profile))));
  boundary.connectLinkRuntime.mockResolvedValue({ request: "transport", close: () => calls.push("disconnect") });
  const host = linkHost();
  host.server.mockRejectedValueOnce(new Error("dist/runtime/link.json: HTTP 404"));
  boundary.createLinkHost.mockReturnValue(host);

  await expect(startPreviewLinks({ runtimeOrigin, links, publishedLock: published, frameId: "frame-1", reload: vi.fn(), onError: vi.fn() }))
    .rejects.toThrow("dist/runtime/link.json: HTTP 404");
  expect(host.override).not.toHaveBeenCalled();
  expect(calls).toEqual(["close []", "disconnect"]);
});

it("fails when the runtime profile cannot be read", async () => {
  vi.stubGlobal("fetch", vi.fn(async () => new Response("runtime closed", { status: 404 })));
  await expect(startPreviewLinks({ runtimeOrigin, links, publishedLock: published, frameId: "frame-1", reload: vi.fn(), onError: vi.fn() }))
    .rejects.toThrow(`${runtimeOrigin}/profile.json: HTTP 404`);
  expect(boundary.connectLinkRuntime).not.toHaveBeenCalled();
});
