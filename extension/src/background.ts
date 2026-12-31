import type { UploadedAttachment } from "../comments/gavel-todo";
import { uploadAttachment } from "./attachment-upload";
import { createCaptureBadge } from "./capture-badge";
import { CommentSync } from "./comment-sync";
import { CLOSED_EVENT, type BackgroundRequest, type BackgroundResponse } from "./messages";
import { assertServerAccess } from "./server-access";
import { assertActivated, effectiveSettings, hostLaunch, type Activation, type HostLaunch } from "./settings";
import { setEnabled } from "./site-activation";
import { readGlobalDefaults, readSiteSettings, removeInactiveScripts, updatePanelSettings, writeGlobalSession } from "./storage";
import { todoRequest, warmTodoCatalog } from "./todos/background";
import { TodoStore } from "./todos/store";
import { TodoSync } from "./todos/sync";

const CAPTURE_SYNC_ALARM = "gavel-todo-sync";
const captureStore = new TodoStore(indexedDB, () => { void updateBadge(); });
const refreshBadge = createCaptureBadge({ store: captureStore, tabs: badgeTabs });
const updateBadge = () => refreshBadge().catch(cause => console.error("Gavel toolbar update failed", cause));
// A queued delivery can outlive the dashboard permission that allowed it.
const dashboardFetch: typeof fetch = async (input, init) => {
  await assertServerAccess(input instanceof Request ? input.url : String(input));
  return fetch(input, init);
};
const commentSync = new CommentSync({ store: captureStore, fetcher: dashboardFetch });
const todos = new TodoSync({ store: captureStore, fetcher: dashboardFetch });
const syncComments = () => commentSync.sync().catch(cause => console.error("Comment sync failed", cause));
function syncCaptures() {
  void todos.sync().catch(cause => console.error("Todo sync failed", cause));
  void syncComments();
}

// The tabs where the grabber is showing, with the settings it was opened with.
// The relay and panel frames in them may only act for these settings, and only
// they may ask for screenshots. A full navigation to a site that is enabled
// activates the tab again through the early script; closing the grabber or the
// tab removes the record.
const ACTIVATIONS_KEY = "activations";
type Activations = Record<string, Activation>;
const activationErrorKey = (tabId: number) => `activation-error:${tabId}`;

async function activations(): Promise<Activations> {
  const stored = (await chrome.storage.session.get(ACTIVATIONS_KEY))[ACTIVATIONS_KEY];
  if (stored === undefined) return {};
  if (typeof stored !== "object" || stored === null || Array.isArray(stored)) throw new Error(`Stored grabber activations are not an object: ${JSON.stringify(stored)}`);
  return stored as Activations;
}

async function setActive(tabId: number, activation: Activation | null) {
  const { [String(tabId)]: _previous, ...others } = await activations();
  await Promise.all([
    chrome.storage.session.set({ [ACTIVATIONS_KEY]: activation ? { ...others, [String(tabId)]: activation } : others }),
    chrome.storage.session.remove(activationErrorKey(tabId)),
  ]);
  await updateBadge();
}

async function badgeTabs() {
  const [tabs, active] = await Promise.all([chrome.tabs.query({}), activations()]);
  const ids = tabs.flatMap(tab => tab.id === undefined ? [] : [tab.id]);
  const errors = await chrome.storage.session.get(ids.map(activationErrorKey));
  return ids.map(id => {
    const error = errors[activationErrorKey(id)];
    return { id, active: String(id) in active, ...(typeof error === "string" ? { error } : {}) };
  });
}

// A popup switch and the early script's signal can both ask for the same tab
// while it loads; they share one activation instead of racing two.
const activating = new Map<number, Promise<void>>();

function activate(tabId: number): Promise<void> {
  const running = activating.get(tabId);
  if (running) return running;
  const work = install(tabId).finally(() => activating.delete(tabId));
  activating.set(tabId, work);
  return work;
}

async function install(tabId: number) {
  const settings = effectiveSettings(await readGlobalDefaults(), await readSiteSettings(tabId));
  if (!settings.enabled) throw new Error("Gavel is off on this site");
  await assertServerAccess(settings.server);
  warmTodoCatalog(settings.server, todos);
  const launch = hostLaunch(settings, { panel: chrome.runtime.getURL("panel.html"), todoRelay: chrome.runtime.getURL("todo-relay.html") });
  const target = { tabId };
  // Dynamic registration covers future navigations; inject the bridge into the current document too.
  await chrome.scripting.executeScript({ target, files: ["bridge.js"] });
  const [loaded] = await chrome.scripting.executeScript({ target, world: "MAIN", args: [], func: () => "GavelGrabber" in window });
  // Extension files run regardless of the page's script-src policy.
  if (!loaded?.result) await chrome.scripting.executeScript({ target, world: "MAIN", files: ["grabber.js"] });
  // The host frames the relay or panel as it installs, and they ask for this record as soon as they load, so it is written first and dropped again if installing fails.
  await setActive(tabId, { server: settings.server, ...(settings.project ? { project: settings.project } : {}) });
  try {
    await installHost(tabId, launch);
  } catch (cause) {
    await setActive(tabId, null);
    throw cause;
  }
}

async function installHost(tabId: number, launch: HostLaunch) {
  const [installed] = await chrome.scripting.executeScript({
    target: { tabId },
    world: "MAIN",
    args: [launch, CLOSED_EVENT],
    func: (launch: HostLaunch, closed: string) => {
      const grabber = (window as { GavelGrabber?: { installBookmarklet(options: HostLaunch & { onClose: () => void; capture: unknown; upload: unknown }): void; extensionCapture: unknown; extensionUpload: unknown } }).GavelGrabber;
      if (!grabber) return "grabber.js did not define GavelGrabber";
      try {
        grabber.installBookmarklet({ ...launch, capture: grabber.extensionCapture, upload: grabber.extensionUpload, onClose: () => window.dispatchEvent(new CustomEvent(closed)) });
        return null;
      } catch (cause) {
        return cause instanceof Error ? cause.message : String(cause);
      }
    },
  });
  if (installed?.result) throw new Error(installed.result);
}

/** Closes the tab's grabber (restoring the page's own react-grab state) and forgets the activation. */
async function deactivate(tabId: number) {
  await chrome.scripting.executeScript({ target: { tabId }, world: "MAIN", args: [], func: () => (window as { __GAVEL_GRABBER__?: { close(): void } }).__GAVEL_GRABBER__?.close() });
  await setActive(tabId, null);
}

/** A PNG of what the tab shows, for a frame of the tab's own active grabber. */
async function captureTab(sender: chrome.runtime.MessageSender): Promise<string> {
  const tab = sender.tab;
  if (tab?.id === undefined || tab.windowId === undefined) throw new Error("Only a page inside a tab can ask for a screenshot");
  if (!(String(tab.id) in (await activations()))) throw new Error("The grabber is not active on this tab");
  if (!tab.active) throw new Error("Only the visible tab can be captured; switch to this tab and try again");
  try {
    return await chrome.tabs.captureVisibleTab(tab.windowId, { format: "png" });
  } catch (cause) {
    if (cause instanceof Error && cause.message.includes("activeTab"))
      throw new Error("Click Gavel in the Chrome toolbar to allow screenshots in this tab, then try again.");
    throw cause;
  }
}

/** Uploads a screenshot for a tab's gavel-backed grabber, to the server the tab was activated with (never one the page names). */
async function uploadForTab(sender: chrome.runtime.MessageSender, request: { dataUrl: unknown; name: unknown }): Promise<UploadedAttachment> {
  const tabId = sender.tab?.id;
  if (tabId === undefined) throw new Error("Only a page inside a tab can upload a screenshot");
  const activation = (await activations())[String(tabId)];
  if (!activation) throw new Error("The grabber is not active on this tab");
  if (typeof request.dataUrl !== "string" || typeof request.name !== "string" || request.name === "") throw new Error("A screenshot upload needs a PNG data URL and a file name");
  return uploadAttachment({ server: activation.server, dataUrl: request.dataUrl, name: request.name, fetcher: dashboardFetch });
}

async function report(tabId: number, cause: unknown) {
  const message = cause instanceof Error ? cause.message : String(cause);
  console.error(`Gavel failed on tab ${tabId}:`, cause);
  await chrome.storage.session.set({ [activationErrorKey(tabId)]: message });
  await updateBadge();
}

chrome.tabs.onRemoved.addListener(tabId => {
  void Promise.all([
    activations().then(({ [String(tabId)]: _closed, ...others }) => chrome.storage.session.set({ [ACTIVATIONS_KEY]: others })),
    chrome.storage.session.remove(activationErrorKey(tabId)),
  ]).catch(cause => console.error("Could not clear Gavel's tab state", cause));
});

function answer<T>(sendResponse: (response: BackgroundResponse<T>) => void, work: Promise<T>) {
  work.then(
    value => sendResponse({ ok: true, value }),
    (cause: unknown) => sendResponse({ ok: false, error: cause instanceof Error ? cause.message : String(cause) }),
  );
  return true;
}

async function handleComment(request: Extract<BackgroundRequest, { type: `comment-${string}` }>, sender: chrome.runtime.MessageSender) {
  const tabId = sender.tab?.id;
  if (tabId === undefined || sender.url?.split("?")[0] !== chrome.runtime.getURL("panel.html"))
    throw new Error("Comment storage is only available to an active Gavel panel");
  const activation = (await activations())[String(tabId)];
  if (!activation?.project) throw new Error("The Gavel panel has no active project");
  const destination = { server: activation.server, project: activation.project };
  if (request.type === "comment-queue") return commentSync.list(destination, request.pageUrl);
  if (request.type === "comment-capture") {
    const id = await commentSync.capture(destination, request.draft);
    void syncComments();
    return id;
  }
  await commentSync.retry(destination, request.pageUrl, request.id);
  void syncComments();
}

type PanelRequest = Extract<BackgroundRequest, { type: "panel-settings" | "global-session" | "site-session" | "site-target" | "disable-site" }>;

async function handlePanel(request: PanelRequest, sender: chrome.runtime.MessageSender) {
  const tabId = sender.tab?.id;
  const page = sender.tab?.url;
  if (tabId === undefined || !page || sender.url?.split("?")[0] !== chrome.runtime.getURL("panel.html"))
    throw new Error("Only the active Gavel panel can access site settings");
  const settings = effectiveSettings(await readGlobalDefaults(), await readSiteSettings(tabId));
  if (!settings.enabled) throw new Error("Gavel is off on this site");
  assertActivated({ record: (await activations())[String(tabId)], request: settings });
  switch (request.type) {
    case "panel-settings": return settings;
    case "disable-site": return setEnabled({ type: "set-enabled", tabId, page, enabled: false }, deactivate);
    case "global-session": await writeGlobalSession(request.session); return;
    case "site-session": case "site-target": return updatePanelSettings(tabId, request);
  }
}

async function retrySavedComment(id: string, sender: chrome.runtime.MessageSender) {
  if (sender.frameId !== 0 || sender.url?.split("?")[0] !== chrome.runtime.getURL("todo-relay.html"))
    throw new Error("Only the saved captures page may retry a stored comment");
  const row = (await captureStore.commentQueue()).find(entry => entry.id === id);
  if (!row || row.state !== "error") throw new Error("This comment is not awaiting a retry");
  await commentSync.retry({ server: row.server, project: row.project }, row.draft.page.url, id);
  void syncComments();
}

chrome.runtime.onMessage.addListener((message, sender, sendResponse) => {
  const backgroundRequest = message as BackgroundRequest | null;
  const todo = todoRequest({ request: message as BackgroundRequest, sender, todos });
  if (todo) return answer(sendResponse, todo);
  if (backgroundRequest?.type === "retry-saved-comment") return answer(sendResponse, retrySavedComment(backgroundRequest.id, sender));
  if (backgroundRequest?.type === "comment-capture" || backgroundRequest?.type === "comment-queue" || backgroundRequest?.type === "comment-retry")
    return answer(sendResponse, handleComment(backgroundRequest, sender));
  switch (backgroundRequest?.type) {
    case "panel-settings": case "site-session": case "site-target": case "global-session": case "disable-site":
      return answer(sendResponse, handlePanel(backgroundRequest, sender));
  }
  if (backgroundRequest?.type === "set-enabled" && sender.url === chrome.runtime.getURL("popup.html"))
    return answer(sendResponse, setEnabled(backgroundRequest, backgroundRequest.enabled ? activate : deactivate));
  const request = message as { type?: BackgroundRequest["type"] | typeof CLOSED_EVENT; tabId?: unknown } | null;
  const senderTab = sender.tab?.id;
  if (request?.type === CLOSED_EVENT) {
    if (senderTab !== undefined) setActive(senderTab, null).catch(cause => report(senderTab, cause));
    return;
  }
  if (request?.type === "activate") {
    const tabId = request.tabId;
    if (typeof tabId !== "number") return answer(sendResponse, Promise.reject(new Error("Activation requires a tab id")));
    return answer(sendResponse, activate(tabId).catch(async (cause: unknown) => { await report(tabId, cause); throw cause; }));
  }
  if (request?.type === "page-enabled") {
    if (senderTab === undefined || sender.frameId !== 0) return answer(sendResponse, Promise.reject(new Error("Only the top frame of a tab can ask to be activated")));
    return answer(sendResponse, activate(senderTab).catch(async (cause: unknown) => { await report(senderTab, cause); throw cause; }));
  }
  if (request?.type === "capture") return answer(sendResponse, captureTab(sender));
  if (request?.type === "upload-attachment") return answer(sendResponse, uploadForTab(sender, request as { dataUrl: unknown; name: unknown }));
  if (request?.type === "activation") {
    if (senderTab === undefined) return answer(sendResponse, Promise.reject(new Error("Only a frame inside a tab can ask for its activation")));
    return answer(sendResponse, activations().then(active => active[String(senderTab)]));
  }
  console.error("Grabber background received an unknown message", message);
});

// A temporary activeTab grant can otherwise keep old registrations running after revocation.
chrome.runtime.onInstalled.addListener(removeInactiveScripts);
chrome.permissions.onRemoved.addListener(({ origins }) => { if (origins?.length) void removeInactiveScripts(); });

chrome.alarms.onAlarm.addListener(alarm => { if (alarm.name === CAPTURE_SYNC_ALARM) syncCaptures(); });
void chrome.alarms.create(CAPTURE_SYNC_ALARM, { periodInMinutes: 1 });
void updateBadge();
syncCaptures();
