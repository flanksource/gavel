import { describe, expect, it } from "vitest";
import { assertActivated, effectiveSettings, hostLaunch, panelTarget, parseGlobalDefaults, sameJson, serverOrigin, type EffectiveSettings, type GlobalDefaults } from "./settings";
import { parseSiteSettings } from "../host/site-settings";

it("allows first-run settings and offline todo capture before selecting a comment project", () => {
  expect(effectiveSettings(parseGlobalDefaults({ server: "http://localhost:9092" }), {})).toEqual({ server: "http://localhost:9092", target: "ai" });
});

it("requires a project before activating the comment panel", () => {
  expect(() => hostLaunch({ server: "http://localhost:9092" }, { panel: "chrome-extension://example/panel.html", todoRelay: "chrome-extension://example/todo-relay.html" })).toThrow(/project/i);
});

it("refuses removed playground configuration explicitly", () => {
  expect(() => parseGlobalDefaults({ backend: "playground", server: "http://localhost:5274" })).toThrow(/playground.*removed/i);
  expect(() => parseSiteSettings(JSON.stringify({ backend: "playground" }))).toThrow(/playground.*removed/i);
});

const server = "http://localhost:9092";
const runtime = { spec: { model: "example-model", effort: "high" }, presets: ["fast"] };
const defaults: GlobalDefaults = { server, project: "acme", runtime };

it("normalizes server addresses and allows HTTP only on loopback", () => {
  expect(serverOrigin(` ${server}/path?query=1 `)).toBe(server);
  for (const valid of ["https://example.com", "http://127.0.0.1:9092", "http://[::1]:9092"]) {
    expect(serverOrigin(valid)).toBe(valid);
  }
  for (const invalid of ["file:///docs/example.html", "https://user:password@example.com", "localhost:9092", "http://example.com"]) {
    expect(() => serverOrigin(invalid)).toThrow();
  }
});

it("merges site settings while keeping sessions and enablement per site", () => {
  expect(effectiveSettings(defaults, {})).toEqual({ ...defaults, target: "ai" });
  expect(effectiveSettings(defaults, { project: "docs", session: "session-1", enabled: true })).toEqual({ ...defaults, project: "docs", session: "session-1", pageSession: "session-1", target: "page", enabled: true });
  expect(() => effectiveSettings(defaults, { server: "not a URL" })).toThrow();
});

describe("which session comments go to", () => {
  const withGlobal: GlobalDefaults = { ...defaults, session: "global-1" };
  it.each([
    { name: "the page's session when the site has one and no target", global: withGlobal, site: { session: "page-1" }, session: "page-1", target: "page" },
    { name: "the page's session over another default target", global: { ...withGlobal, target: "global" as const }, site: { session: "page-1" }, session: "page-1", target: "page" },
    { name: "the default target for a site that follows it despite its own session", global: { ...withGlobal, target: "global" as const }, site: { session: "page-1", target: "default" as const }, session: "global-1", target: "global" },
    { name: "the default target for a site without a session or target", global: { ...withGlobal, target: "global" as const }, site: { project: "docs" }, session: "global-1", target: "global" },
    { name: "no session when AI chooses, though both exist", global: withGlobal, site: { session: "page-1", target: "ai" as const }, session: undefined, target: "ai" },
    { name: "the page's session when the target is page", global: withGlobal, site: { session: "page-1", target: "page" as const }, session: "page-1" },
    { name: "the global session when the target is global, whatever the page's own session is", global: withGlobal, site: { session: "page-1", target: "global" as const }, session: "global-1" },
    { name: "the global session when the target is global and the page has none", global: withGlobal, site: { target: "global" as const }, session: "global-1" },
    { name: "no session when the target is global and none was started", global: defaults, site: { session: "page-1", target: "global" as const }, session: undefined },
    { name: "AI when nothing is set, even with a global session", global: withGlobal, site: {}, session: undefined, target: "ai" },
    { name: "no session when the global one exists but the target is page and the page has none", global: withGlobal, site: { target: "page" as const }, session: undefined },
    { name: "no session when the target is auto, though the page remembers one", global: withGlobal, site: { session: "page-1", target: "auto" as const }, session: undefined },
  ])("resolves $name", ({ global, site, session, target }) => {
    const effective = effectiveSettings(global, site);
    expect(effective.session).toBe(session);
    expect(effective.pageSession).toBe(site.session);
    expect(effective.globalSession).toBe(global.session);
    expect(effective.target).toBe(target ?? site.target);
  });

  it("launches the panel with the resolved session and both candidates, so the panel can show and switch between them", () => {
    const settings = effectiveSettings(withGlobal, { session: "page-1", target: "global" });
    expect(panelTarget(framed(frameParams, page, settings))).toMatchObject({ agentSession: "global-1", sessionTarget: "global", pageSession: "page-1", globalSession: "global-1" });
  });

  it("launches an auto site without a session while still reporting both candidates", () => {
    const launch = panelTarget(framed(frameParams, page, effectiveSettings(withGlobal, { session: "page-1", target: "auto" })));
    expect(launch).toMatchObject({ sessionTarget: "auto", pageSession: "page-1", globalSession: "global-1" });
    expect(launch).not.toHaveProperty("agentSession");
  });
});

describe("a site on its own dashboard", () => {
  const other = "https://other.example.com";
  it("never uses the default dashboard's project", () => {
    const effective = effectiveSettings(defaults, { server: other });
    expect(effective).toEqual({ server: other, runtime, target: "ai" });
    expect(effective).not.toHaveProperty("project");
  });

  it("uses its own project", () => {
    expect(effectiveSettings(defaults, { server: other, project: "docs" })).toEqual({ server: other, project: "docs", runtime, target: "ai" });
  });

  it("still inherits the default project on the default dashboard", () => {
    expect(effectiveSettings(defaults, {}).project).toBe("acme");
    expect(effectiveSettings(defaults, { project: "docs" }).project).toBe("docs");
  });
});

it("migrates stored Gavel defaults without dropping runtime or grouping", () => {
  expect(parseGlobalDefaults({ backend: "gavel", server: `${server}/path`, project: "acme", runtime, grouping: "shared" })).toEqual({ ...defaults, grouping: "shared" });
});

it("keeps the global session and target through a read of the stored defaults", () => {
  expect(parseGlobalDefaults({ server, target: "global" })).toEqual({ server, target: "global" });
  expect(parseGlobalDefaults({ server, project: "acme", session: "global-1" })).toEqual({ server, project: "acme", session: "global-1" });
});

it.each([
  { value: "invalid", error: /object/ },
  { value: { server, session: "" }, error: /session must be a non-empty string/ },
  { value: { server, session: 3 }, error: /session must be a non-empty string, got 3/ },
  { value: { server, target: "everywhere" }, error: /Global default target must be ai, global, page or auto/ },
  { value: { server, project: "" }, error: /non-empty string/ },
  { value: { server, runtime: { spec: {} } }, error: /spec.model/ },
  { value: { server, grouping: "all" }, error: /shared or page/ },
  { value: { server, agent: "codex" }, error: /re-pick the model/ },
])("rejects invalid stored defaults $value", ({ value, error }) => {
  expect(() => parseGlobalDefaults(value)).toThrow(error);
});

it("compares JSON settings by value while preserving array order", () => {
  expect(sameJson({ spec: { a: 1, b: [1, { c: 2 }] } }, { spec: { b: [1, { c: 2 }], a: 1 }, presets: undefined })).toBe(true);
  expect(sameJson({ a: [1, 2] }, { a: [2, 1] })).toBe(false);
  expect(sameJson(undefined, undefined)).toBe(true);
  expect(sameJson(undefined, { a: 1 })).toBe(false);
});

const page = "https://example.com";
const frameParams = { parentOrigin: page, bridgeSession: "bridge-1" };
const framed = (params: Record<string, string>, ancestorOrigin: string | undefined, settings: EffectiveSettings = { server, project: "acme" }) => ({ search: `?${new URLSearchParams(params)}`, ancestorOrigin, settings });
const without = (key: string) => Object.fromEntries(Object.entries(frameParams).filter(([name]) => name !== key));

it("accepts a bundled panel only for its framing document, including file pages", () => {
  expect(panelTarget(framed(frameParams, page, { ...defaults, grouping: "shared", session: "session-1", target: "page" }))).toEqual({ server, project: "acme", runtime, grouping: "shared", agentSession: "session-1", sessionTarget: "page", parentOrigin: page, bridgeSession: "bridge-1" });
  expect(panelTarget(framed({ server, project: "acme", parentOrigin: "null", bridgeSession: "bridge-1" }, "file://"))).toEqual({ server, project: "acme", grouping: "page", sessionTarget: "ai", parentOrigin: "null", bridgeSession: "bridge-1" });
});

it("reads sessions from the worker even if the page supplies its own URL settings", () => {
  const settings = effectiveSettings({ ...defaults, session: "session-1" }, { target: "global", session: "page-1" });
  expect(panelTarget(framed({ ...frameParams, session: "ignored", sessionTarget: "auto" }, page, settings))).toMatchObject({ agentSession: "session-1", sessionTarget: "global", pageSession: "page-1", globalSession: "session-1" });
});

it("keeps both candidate sessions when routing automatically", () => {
  const settings = effectiveSettings({ ...defaults, session: "session-1" }, { target: "auto", session: "page-1" });
  const target = panelTarget(framed(frameParams, page, settings));
  expect(target).toMatchObject({ sessionTarget: "auto", pageSession: "page-1", globalSession: "session-1" });
  expect(target).not.toHaveProperty("agentSession");
});

it.each([
  { name: "an unframed panel", options: framed(frameParams, undefined), error: /framed by a page/ },
  { name: "a panel for another page", options: framed(frameParams, "https://other.example"), error: /not the framing page/ },
  { name: "a missing project", options: framed(frameParams, page, { server }), error: /project/ },
  { name: "a missing bridge session", options: framed(without("bridgeSession"), page), error: /bridge session/ },
  { name: "an invalid server", options: framed(frameParams, page, { ...defaults, server: "invalid" }), error: /./ },
  { name: "an invalid parent origin", options: framed({ ...frameParams, parentOrigin: `${page}/path` }, `${page}/path`), error: /Invalid parent origin/ },
])("refuses $name", ({ options, error }) => expect(() => panelTarget(options)).toThrow(error));

it("keeps the site's runtime and session out of the page-world launch", () => {
  const urls = { panel: "chrome-extension://example/panel.html", todoRelay: "chrome-extension://example/todo-relay.html" };
  expect(hostLaunch({ ...defaults, grouping: "shared", session: "session-1" }, urls)).toEqual({ gavel: { url: urls.panel, todoRelay: urls.todoRelay, server } });
});

it("authorizes a frame only for the activated server and project", () => {
  const record = { server, project: "acme" };
  expect(() => assertActivated({ record, request: record })).not.toThrow();
  expect(() => assertActivated({ record: undefined, request: record })).toThrow(/not activated/);
  expect(() => assertActivated({ record, request: { ...record, project: "other" } })).toThrow(/different settings/);
  expect(() => assertActivated({ record, request: { ...record, server: "https://other.example" } })).toThrow(/different settings/);
});
