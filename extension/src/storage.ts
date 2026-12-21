import { SITE_SETTINGS_KEY, parseSiteSettings, serializeSiteSettings, type SiteSettings } from "../host/site-settings";
import { DEFAULT_GAVEL, parseGlobalDefaults, serverOrigin, type GlobalDefaults } from "./settings";

const GLOBAL_KEY = "globalDefaults";
const SEEDED: GlobalDefaults = { server: DEFAULT_GAVEL };

/** The extension-wide defaults. The first run uses the local Gavel dashboard. */
export async function readGlobalDefaults(): Promise<GlobalDefaults> {
  const stored = (await chrome.storage.local.get(GLOBAL_KEY))[GLOBAL_KEY];
  if (stored !== undefined) return parseGlobalDefaults(stored);
  await chrome.storage.local.set({ [GLOBAL_KEY]: SEEDED });
  return SEEDED;
}

/** Validates and stores global defaults, returning what was stored. */
export async function writeGlobalDefaults(defaults: GlobalDefaults): Promise<GlobalDefaults> {
  const checked = parseGlobalDefaults(defaults);
  await chrome.storage.local.set({ [GLOBAL_KEY]: checked });
  return checked;
}

/** Stores the global session (`null` clears it) and leaves the other defaults as they are. */
export async function writeGlobalSession(session: string | null): Promise<GlobalDefaults> {
  if (session === "") throw new Error("The global session must be a non-empty string");
  const { session: _previous, ...defaults } = await readGlobalDefaults();
  return writeGlobalDefaults(session === null ? defaults : { ...defaults, session });
}

/** Forgets the stored global defaults, e.g. a corrupt or outdated entry; the next read seeds them again. */
export async function discardGlobalDefaults(): Promise<void> {
  await chrome.storage.local.remove(GLOBAL_KEY);
}

type PageResult = { ok: true; value: string | null } | { ok: false; error: string };

// The two functions below run inside the page (ISOLATED world, which shares the
// page origin's localStorage), so they must not reference anything outside
// themselves. Storage can throw (blocked, sandboxed, file:// without access).
function readPageEntry(key: string): PageResult {
  try {
    return { ok: true, value: window.localStorage.getItem(key) };
  } catch (cause) {
    return { ok: false, error: cause instanceof Error ? cause.message : String(cause) };
  }
}

function writePageEntry(key: string, value: string | null, preserveSession: boolean): PageResult {
  try {
    if (preserveSession) {
      const current = JSON.parse(window.localStorage.getItem(key) ?? "{}") as { session?: unknown };
      if (current.session !== undefined && (typeof current.session !== "string" || !current.session))
        throw new Error("The saved session is invalid");
      const next = JSON.parse(value ?? "{}") as { session?: string };
      if (typeof current.session === "string") next.session = current.session;
      else delete next.session;
      value = Object.keys(next).length ? JSON.stringify(next) : null;
    }
    if (value === null) window.localStorage.removeItem(key);
    else window.localStorage.setItem(key, value);
    return { ok: true, value };
  } catch (cause) {
    return { ok: false, error: cause instanceof Error ? cause.message : String(cause) };
  }
}

function answer(tabId: number, results: { result?: PageResult }[]): string | null {
  const first = results[0]?.result;
  if (!first) throw new Error(`The page in tab ${tabId} did not answer; reload it and try again`);
  if (!first.ok) throw new Error(`This page's storage is not available to the grabber: ${first.error}`);
  return first.value;
}

function siteScripts(page: string): [chrome.scripting.ContentScript, chrome.scripting.ContentScript] {
  const url = new URL(page);
  if (!["http:", "https:", "file:"].includes(url.protocol)) throw new Error("Gavel cannot run on this page");
  const pattern = url.protocol === "file:" ? "file:///*" : `${url.origin}/*`;
  const matches = [pattern];
  return [
    { id: `bridge:${pattern}`, matches, js: ["bridge.js"], world: "ISOLATED", runAt: "document_start" },
    { id: `early:${pattern}`, matches, js: ["early.js"], world: "MAIN", runAt: "document_start" },
  ];
}

/** Called directly from the switch click. Chrome persists both the grant and registrations across restarts. */
export async function requestSiteAccess(page: string): Promise<void> {
  const scripts = siteScripts(page);
  if (!await chrome.permissions.request({ origins: scripts[0].matches })) throw new Error("Allow site access to enable Gavel here.");
  const registered = await chrome.scripting.getRegisteredContentScripts({ ids: scripts.map(script => script.id) });
  const missing = scripts.filter(script => !registered.some(existing => existing.id === script.id));
  if (missing.length) await chrome.scripting.registerContentScripts(missing);
}

/** The site's overrides, from the page's `localStorage`. */
async function readStoredSiteSettings(tabId: number): Promise<SiteSettings> {
  const results = await chrome.scripting.executeScript({ target: { tabId }, world: "ISOLATED", func: readPageEntry, args: [SITE_SETTINGS_KEY] });
  const site = parseSiteSettings(answer(tabId, results));
  if (site.server !== undefined) site.server = serverOrigin(site.server);
  return site;
}

export async function readSiteSettings(tabId: number, page?: string): Promise<SiteSettings> {
  const site = await readStoredSiteSettings(tabId);
  // After an upgrade or permission revocation, let the user grant access again with the switch.
  if (site.enabled && page) {
    const scripts = siteScripts(page);
    const registered = await chrome.scripting.getRegisteredContentScripts({ ids: scripts.map(script => script.id) });
    if (registered.length !== scripts.length || !await chrome.permissions.contains({ origins: scripts[0].matches })) delete site.enabled;
  }
  return site;
}

/** Stores the site's overrides in the page's `localStorage`; `null` removes the entry. */
export async function writeSiteSettings(tabId: number, site: SiteSettings | null, options: { preserveSession?: boolean } = {}): Promise<void> {
  const results = await chrome.scripting.executeScript({ target: { tabId }, world: "ISOLATED", func: writePageEntry, args: [SITE_SETTINGS_KEY, site === null ? null : serializeSiteSettings(site), options.preserveSession === true] });
  answer(tabId, results);
}
