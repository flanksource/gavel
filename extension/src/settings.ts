import type { AgentSessionGrouping, AgentSessionRuntime } from "../contracts/agent-session-store";
import { validateParentOrigin } from "../host/bridge-parse";
import { matchesBookmarkletParent, type GavelPanelFrame } from "../host/origin";
import { DEFAULT_TARGET, parseGrouping, parseRuntime, parseSessionTarget, removedAgentError, siteTarget, type SessionTarget, type SiteSettings } from "../host/site-settings";

export const DEFAULT_GAVEL = "http://localhost:9092";
/** How agent sessions are grouped when neither the site nor the global defaults say. */
export const DEFAULT_GROUPING: AgentSessionGrouping = "page";

/**
 * Global defaults and per-site overrides are separate entries in `chrome.storage.local`.
 * `session` is the global session: the one agent session every site that targets "global" sends its comments to.
 * `target` is where comments go on every site that does not choose for itself, `DEFAULT_TARGET` when unset.
 */
export type GlobalDefaults = { server: string; project?: string; runtime?: AgentSessionRuntime; grouping?: AgentSessionGrouping; session?: string; target?: SessionTarget };
/**
 * What a tab's grabber runs with: global defaults with the site's entry on top, validated.
 * `session` is the one comments go to by default, resolved from `target` (none for `ai` and `auto`, where Gavel routes); `pageSession` and
 * `globalSession` are the two candidates it was resolved from.
 */
export type EffectiveSettings = Omit<GlobalDefaults, "session"> & { session?: string; pageSession?: string; globalSession?: string; target?: SessionTarget; enabled?: true };

function canonical(value: unknown): unknown {
  if (Array.isArray(value)) return value.map(canonical);
  if (value && typeof value === "object") return Object.fromEntries(Object.entries(value).sort(([left], [right]) => (left < right ? -1 : 1)).map(([key, entry]) => [key, canonical(entry)]));
  return value;
}

/** Deep equality of JSON-shaped values: key order does not matter, `undefined` members are absent. */
export function sameJson(left: unknown, right: unknown): boolean {
  return JSON.stringify(canonical(left)) === JSON.stringify(canonical(right));
}

/** Validates a Gavel dashboard address and returns its origin. */
export function serverOrigin(input: string): string {
  const url = new URL(input.trim());
  if (!["http:", "https:"].includes(url.protocol) || url.username || url.password)
    throw new Error(`Server address must be an HTTP(S) URL without credentials, got ${input}`);
  if (url.protocol === "http:" && !["localhost", "127.0.0.1", "[::1]"].includes(url.hostname))
    throw new Error("Use HTTPS for remote Gavel dashboards. HTTP is only allowed for localhost, 127.0.0.1 and [::1].");
  return url.origin;
}

/** Settings may omit the comment project until the panel is activated. */
function usable(settings: EffectiveSettings): EffectiveSettings {
  const server = serverOrigin(settings.server);
  return { ...settings, server };
}

/** A project belongs to a dashboard: a site on its own dashboard has its own project or none, never the default dashboard's. */
export function effectiveSettings(global: GlobalDefaults, site: SiteSettings): EffectiveSettings {
  const merged: EffectiveSettings = { server: site.server ?? global.server };
  const project = site.server === undefined ? site.project ?? global.project : site.project;
  const runtime = site.runtime ?? global.runtime;
  const grouping = site.grouping ?? global.grouping;
  if (project !== undefined) merged.project = project;
  if (runtime !== undefined) merged.runtime = runtime;
  if (grouping !== undefined) merged.grouping = grouping;
  if (site.session !== undefined) merged.pageSession = site.session;
  if (global.session !== undefined) merged.globalSession = global.session;
  const target = siteTarget(site) ?? global.target ?? DEFAULT_TARGET;
  merged.target = target;
  const session = target === "global" ? global.session : target === "page" ? site.session : undefined;
  if (session !== undefined) merged.session = session;
  if (site.enabled) merged.enabled = true;
  return usable(merged);
}

/** Reads stored global defaults; a value that is not exactly this shape is a corrupt store, not something to default over. */
export function parseGlobalDefaults(stored: unknown): GlobalDefaults {
  if (!stored || typeof stored !== "object" || Array.isArray(stored)) throw new Error(`Stored global defaults must be an object, got ${JSON.stringify(stored)}`);
  const value = stored as Record<string, unknown>;
  if ("agent" in value) throw removedAgentError("Stored global defaults");
  for (const key of Object.keys(value))
    if (!["backend", "server", "project", "runtime", "grouping", "session", "target"].includes(key)) throw new Error(`Stored global defaults have unknown field "${key}"`);
  if (value["backend"] !== undefined && value["backend"] !== "gavel") throw new Error("The playground backend was removed; discard these defaults and configure Gavel");
  if (typeof value["server"] !== "string") throw new Error(`Global default server must be a string, got ${JSON.stringify(value["server"])}`);
  const project = value["project"];
  if (project !== undefined && (typeof project !== "string" || project === "")) throw new Error(`Global default project must be a non-empty string, got ${JSON.stringify(project)}`);
  const runtime = value["runtime"] === undefined ? undefined : parseRuntime(value["runtime"], "Global default");
  const grouping = value["grouping"] === undefined ? undefined : parseGrouping(value["grouping"], "Global default");
  const target = value["target"] === undefined ? undefined : parseSessionTarget(value["target"], "Global default");
  const session = value["session"];
  if (session !== undefined && (typeof session !== "string" || session === "")) throw new Error(`Global default session must be a non-empty string, got ${JSON.stringify(session)}`);
  const checked = usable({ server: value["server"], ...(project ? { project } : {}) });
  return { server: checked.server, ...(project ? { project } : {}), ...(runtime ? { runtime } : {}), ...(grouping ? { grouping } : {}), ...(session ? { session } : {}), ...(target ? { target } : {}) };
}

/** The bundled panel and TODO form the injected host frames. */
export type HostLaunch = { gavel: GavelPanelFrame };

export function hostLaunch(settings: EffectiveSettings, urls: { panel: string; todoRelay: string }): HostLaunch {
  if (!settings.project) throw new Error("The gavel backend needs a project");
  return {
    gavel: {
      url: urls.panel,
      todoRelay: urls.todoRelay,
      server: settings.server,
    },
  };
}

/** What the background recorded when the user activated the grabber on a tab. */
export type Activation = { server: string; project?: string };

/** An extension frame may only act for the settings the user activated its tab's grabber with. */
export function assertActivated(options: { record: Activation | undefined; request: Activation }) {
  const { record, request } = options;
  if (!record) throw new Error("The grabber was not activated on this tab");
  if (record.server !== request.server || record.project !== request.project)
    throw new Error("The grabber was activated with different settings than this frame requested");
}

/** Only the bridge identity comes from the frame URL; settings come from the worker. */
export type PanelTarget = { server: string; project: string; runtime?: AgentSessionRuntime; grouping: AgentSessionGrouping; agentSession?: string; sessionTarget: SessionTarget; pageSession?: string; globalSession?: string; parentOrigin: string; bridgeSession: string };

/**
 * Like the relay, the panel is web-accessible: it only serves the page that
 * actually frames it, and only with a complete, valid configuration.
 */
export function panelTarget(options: { search: string; ancestorOrigin: string | undefined; settings: EffectiveSettings }): PanelTarget {
  if (!options.ancestorOrigin) throw new Error("Grabber panel must be framed by a page");
  const params = new URLSearchParams(options.search);
  const parentOrigin = params.get("parentOrigin");
  if (!parentOrigin) throw new Error("Grabber panel requires the origin of the page that frames it");
  validateParentOrigin(parentOrigin);
  if (!matchesBookmarkletParent({ expected: parentOrigin, received: options.ancestorOrigin }))
    throw new Error(`Grabber panel belongs to ${parentOrigin}, not the framing page ${options.ancestorOrigin}`);
  const { server, project, runtime, grouping = DEFAULT_GROUPING, session: agentSession, target: sessionTarget = DEFAULT_TARGET, pageSession, globalSession } = options.settings;
  if (!project) throw new Error("Grabber panel requires a gavel project");
  const bridgeSession = params.get("bridgeSession");
  if (!bridgeSession) throw new Error("Grabber panel requires a bridge session");
  return {
    server: serverOrigin(server), project, ...(runtime ? { runtime } : {}), grouping, ...(agentSession ? { agentSession } : {}),
    sessionTarget, ...(pageSession ? { pageSession } : {}), ...(globalSession ? { globalSession } : {}), parentOrigin, bridgeSession,
  };
}
