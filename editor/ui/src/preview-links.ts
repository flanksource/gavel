import { connectLinkRuntime, createLinkHost } from "@flanksource/page-runtime/host/link";
import type { PageLock, RuntimeProfile } from "@flanksource/page-runtime/schema";

/** A linked Facet runtime's developer library link, as the preview context lists it (base first). */
export type RuntimeLink = { id: string; library: string; checkout: string; build: string };

/** A frame's live link session: the lock to open it with, and its teardown. */
export type PreviewLinks = { lock: PageLock; close(): Promise<void> };

/**
 * Installs a linked runtime's checkouts, served by its origin at /links/{id}/,
 * into the runtime's service worker, composes the frame's published lock with
 * them, registers the frame for reloads and watches each checkout. The runtime
 * frame must have activated the service worker first.
 */
export async function startPreviewLinks(options: {
  runtimeOrigin: string;
  links: RuntimeLink[];
  publishedLock: PageLock;
  frameId: string;
  reload: () => Promise<void>;
  onError: (error: unknown) => void;
}): Promise<PreviewLinks> {
  const { runtimeOrigin } = options;
  const response = await fetch(`${runtimeOrigin}/profile.json`, { cache: "no-store" });
  if (!response.ok) throw new Error(`${runtimeOrigin}/profile.json: HTTP ${response.status}`);
  const profile = await response.json() as Pick<RuntimeProfile, "links">;
  const connection = await connectLinkRuntime({ runtimeOrigin, profile, developerOverrides: true });
  const host = createLinkHost({ profile, developerOverrides: true, transport: connection.request });
  const watchers: ReturnType<typeof host.watch>[] = [];
  let unregister = () => {};
  const close = async () => {
    for (const watcher of watchers) await watcher.stop();
    unregister();
    await host.close();
    connection.close();
  };
  try {
    for (const link of options.links)
      await host.server({ id: link.id, url: `${runtimeOrigin}/links/${encodeURIComponent(link.id)}/`, manifestPath: link.build });
    const ids = options.links.map((link) => link.id);
    const lock = host.override({ lock: options.publishedLock, ids });
    unregister = host.registerFrame({ id: options.frameId, links: ids, reload: options.reload });
    for (const id of ids) {
      const watcher = host.watch(id);
      watchers.push(watcher);
      await watcher.start({ onError: options.onError });
    }
    return { lock, close };
  } catch (error) {
    await close();
    throw error;
  }
}
