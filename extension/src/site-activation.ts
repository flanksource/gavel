import type { BackgroundRequest } from "./messages";
import { readSiteSettings, requestSiteAccess, writeSiteSettings } from "./storage";

// Run in the worker: Chrome can close the popup while the user answers the permission prompt.
export async function setEnabled({ tabId, page, enabled }: Extract<BackgroundRequest, { type: "set-enabled" }>, apply: (tabId: number) => Promise<void>) {
  if (enabled) await requestSiteAccess(page);
  const [tab] = await chrome.tabs.query({ active: true, currentWindow: true });
  if (tab?.id !== tabId || tab.url !== page) throw new Error("The active page changed. Open Gavel again.");
  const site = await readSiteSettings(tabId);
  const { enabled: _previous, ...others } = site;
  const save = (value: typeof site) => writeSiteSettings(tabId, Object.keys(value).length ? value : null, { preserveSession: true });
  await save(enabled ? { ...others, enabled: true } : others);
  try {
    await apply(tabId);
  } catch (cause) {
    await save(site);
    throw cause;
  }
}
