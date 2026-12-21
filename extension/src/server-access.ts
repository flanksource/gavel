import { serverOrigin } from "./settings";

/** Dashboard access is separate from access to the page being reviewed. */
export function serverAccessPattern(server: string): string {
  return `${serverOrigin(server)}/*`;
}

export function hasServerAccess(server: string): Promise<boolean> {
  return chrome.permissions.contains({ origins: [serverAccessPattern(server)] });
}

/** Must be called from a user gesture (a click in the popup). */
export function requestServerAccess(server: string): Promise<boolean> {
  return chrome.permissions.request({ origins: [serverAccessPattern(server)] });
}

export async function assertServerAccess(server: string): Promise<void> {
  if (await hasServerAccess(server)) return;
  throw new Error(`Chrome is withholding this extension's access to ${serverOrigin(server)}. Grant access by opening Gavel and choosing "Allow access".`);
}
