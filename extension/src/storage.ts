import { SITE_SETTINGS_KEY, parseSiteSettings, serializeSiteSettings, withSiteSession, withSiteTarget, type SiteSettings, type SessionTarget } from "../host/site-settings";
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

function sitePattern(page: string): string {
  const url = new URL(page);
  if (!["http:", "https:", "file:"].includes(url.protocol)) throw new Error("Gavel cannot run on this page");
  // File documents have no distinct URL origin. Do not enable every local file together.
  return url.protocol === "file:" ? `file://${url.pathname}` : `${url.origin}/*`;
}

function siteScripts(page: string): [chrome.scripting.ContentScript, chrome.scripting.ContentScript] {
  const pattern = sitePattern(page);
  const matches = [pattern];
  return [
    { id: `bridge:${pattern}`, matches, js: ["bridge.js"], world: "ISOLATED", runAt: "document_start" },
    { id: `early:${pattern}`, matches, js: ["early.js"], world: "MAIN", runAt: "document_start" },
  ];
}

/** Called directly from the switch click. Chrome persists both the grant and registrations across restarts. */
export async function requestSiteAccess(page: string): Promise<void> {
  const scripts = siteScripts(page);
  const origins = page.startsWith("file:") ? ["file:///*"] : scripts[0].matches;
  if (!await chrome.permissions.request({ origins })) throw new Error("Allow site access to enable Gavel here.");
  const registered = await chrome.scripting.getRegisteredContentScripts({ ids: scripts.map(script => script.id) });
  const missing = scripts.filter(script => !registered.some(existing => existing.id === script.id));
  if (missing.length) await chrome.scripting.registerContentScripts(missing);
}

export async function unregisterSite(page: string) {
  const scripts = await chrome.scripting.getRegisteredContentScripts({ ids: siteScripts(page).map(script => script.id) });
  if (scripts.length) await chrome.scripting.unregisterContentScripts({ ids: scripts.map(script => script.id) });
}

// Older versions registered scripts even on disabled sites. Never import page-owned settings.
export async function removeInactiveScripts() {
  const scripts = await chrome.scripting.getRegisteredContentScripts();
  const ids = [];
  for (const script of scripts) {
    const pattern = script.matches[0]!;
    const stored = await readEntry(`${SITE_SETTINGS_KEY}:${pattern}`);
    if (!parseSiteSettings(stored).enabled || !await chrome.permissions.contains({ origins: script.matches })) ids.push(script.id);
  }
  if (ids.length) await chrome.scripting.unregisterContentScripts({ ids });
}

async function siteKey(tabId: number) {
  const { url } = await chrome.tabs.get(tabId);
  if (!url) throw new Error("Gavel cannot access this tab");
  return `${SITE_SETTINGS_KEY}:${sitePattern(url)}`;
}

async function readEntry(key: string): Promise<string | null> {
  const raw = (await chrome.storage.local.get(key))[key];
  if (raw === undefined) return null;
  if (typeof raw !== "string") throw new Error("Invalid stored site settings");
  return raw;
}

function storeEntry(key: string, raw: string | null) {
  return raw === null ? chrome.storage.local.remove(key) : chrome.storage.local.set({ [key]: raw });
}

export async function updatePanelSettings(tabId: number, change: { session: string | null } | { target: SessionTarget }) {
  const key = await siteKey(tabId);
  const raw = await readEntry(key);
  if (!parseSiteSettings(raw).enabled) throw new Error("Gavel is off on this site");
  await storeEntry(key, "session" in change ? withSiteSession(raw, change.session) : withSiteTarget(raw, change.target));
}

export async function readSiteSettings(tabId: number, page?: string): Promise<SiteSettings> {
  const site = parseSiteSettings(await readEntry(await siteKey(tabId)));
  if (site.server !== undefined) site.server = serverOrigin(site.server);
  // After an upgrade or permission revocation, let the user grant access again with the switch.
  if (site.enabled && page) {
    const scripts = siteScripts(page);
    const registered = await chrome.scripting.getRegisteredContentScripts({ ids: scripts.map(script => script.id) });
    if (registered.length !== scripts.length || !await chrome.permissions.contains({ origins: scripts[0].matches })) delete site.enabled;
  }
  return site;
}

/** Store overrides by origin, never by a key supplied by page scripts. */
export async function writeSiteSettings(tabId: number, site: SiteSettings | null, options: { preserveSession?: boolean } = {}): Promise<void> {
  const key = await siteKey(tabId);
  const raw = site === null ? null : serializeSiteSettings(site);
  const next = options.preserveSession ? withSiteSession(raw, parseSiteSettings(await readEntry(key)).session ?? null) : raw;
  await storeEntry(key, next);
}
