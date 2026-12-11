import { useCallback, useEffect, useLayoutEffect, useRef, useState } from "react";
import {
  BrowserRuntimeError,
  type BrowserExports,
  type PageLocation,
  type RenderOptions,
} from "@flanksource/facet/browser-preview";
import { Button, CopyButton, DropdownMenu, type WorkspaceAccessClient } from "@flanksource/clicky-ui/components";
import {
  formatServerTimingDuration,
  parseServerTiming,
  StatusDot,
  type BadgeStatus,
  type ServerTimingMetric,
} from "@flanksource/clicky-ui/data";
import {
  UiCheck,
  UiCursorClick,
  UiDownload,
  UiExport,
  UiRefresh,
} from "@flanksource/clicky-ui/icons";
import {
  isElementAnchor,
  elementAnchor,
  parseElementAnchor,
  type FileReviewPreviewContext,
} from "@flanksource/clicky-ui/file-findings";
import type { PageLock } from "@flanksource/page-runtime/schema";
import { ApiError, request } from "./api";
import { codeFrame, formatLocation, previewErrorReport, workspaceLocation, type SourceLocation } from "./preview-error";
import { attachPreview, sharedPreview, type SharedPreview } from "./preview-host";
import { previewDataOf } from "./data-preview";
import { PreviewTiming, trackPreviewBuild, type RuntimeBuild } from "./preview-timing";
import { startPreviewLinks, type PreviewLinks, type RuntimeLink } from "./preview-links";
import { deniedWorkspaceFolder, forgetPreviewFolder, PreviewWorkspaceAccess, readPreviewPreference, writePreviewPreference, type ManagePreviewAccess } from "./preview-workspace-access";

type Context = {
  page: string;
  paths: string[];
  dependencies: Record<string, string>;
  runtimeOrigin: string;
  runtime?: string;
  runtimeBuild?: RuntimeBuild;
  runtimeLinks?: RuntimeLink[];
};
type InstalledRuntime = { selector: string; build: RuntimeBuild; links?: RuntimeLink[] };
type Catalog =
  | { pinnedRuntime: string }
  | { installed: InstalledRuntime[] }
  | {
      versions: Record<string, { version: string }>;
      cached: string[];
    };

/** The runtime picker label of an installed build: linked builds show their checkouts' commit. */
function installedLabel(runtime: InstalledRuntime): string {
  if (!runtime.links?.length) return runtime.selector;
  const git = runtime.build.git;
  return `${runtime.selector} (linked${git?.commit ? ` ${git.commit.slice(0, 7)}${git.dirty ? " dirty" : ""}` : ""})`;
}

/** A JSON or YAML document rendered through the preview-root-relative component it declares. */
export type DataPreview = { component: string; path: string };

/**
 * The Facet preview of file `id`: the page itself, or for a data document
 * (`data`) its declared component, given the parsed document as its data.
 */
export function FacetPreview({
  id,
  path,
  review,
  data,
  accessClient,
  onManageAccess,
  onOpenSource,
}: {
  id: string;
  /** The previewed file's path in the file tree. */
  path: string;
  review: FileReviewPreviewContext;
  data?: DataPreview | undefined;
  accessClient: WorkspaceAccessClient;
  onManageAccess: ManagePreviewAccess;
  /** Opens a workspace file's Source tab at a runtime failure's position. */
  onOpenSource: (location: SourceLocation) => void;
}) {
  const source = review.source;
  const latest = useRef(review);
  useLayoutEffect(() => { latest.current = review; }, [review]);
  const bridge =
    useRef<Parameters<NonNullable<RenderOptions["onBridge"]>>[0]>(null);
  const agentReady = useRef(false);
  /** Where the shared preview is laid over this file's view. */
  const placeholder = useRef<HTMLDivElement>(null);
  const preview = useRef<SharedPreview["preview"] | null>(null);
  const serial = useRef(Promise.resolve());
  const revision = useRef(0);
  const [status, setStatus] = useState("connecting");
  const [error, setError] = useState("");
  /** Where the runtime failure whose message is `message` happened in the page's files; stale once `error` changes. */
  const [failedAt, setFailedAt] = useState<{ message: string; location: PageLocation }>();
  const [blockedFolder, setBlockedFolder] = useState<string>();
  const [context, setContext] = useState<Context | null>(null);
  const [serverTiming, setServerTiming] = useState<ServerTimingMetric[]>([]);
  const [buildTiming, setBuildTiming] = useState<ServerTimingMetric[]>([]);
  const [retry, setRetry] = useState(0);
  const [exports, setExports] = useState<BrowserExports | null>(null);
  const [catalogRevision, setCatalogRevision] = useState(0);
  const [catalog, setCatalog] = useState<Catalog | null>(null);
  const [selection, setSelection] = useState(
    () =>
      new URLSearchParams(location.search).get("facet") ??
      readPreviewPreference(`gavel-edit:facet:${id}`) ??
      "",
  );
  const linkSession = useRef<Promise<PreviewLinks | undefined> | null>(null);
  const readyWaiters = useRef<Array<() => void>>([]);
  /** The lock composed with a linked runtime's checkout overrides; the frame re-opens with it. */
  const [linkedLock, setLinkedLock] = useState<PageLock>();

  useEffect(() => () => {
    const session = linkSession.current;
    linkSession.current = null;
    setLinkedLock(undefined);
    void session?.then((links) => links?.close()).catch((cause) => setError(String(cause)));
  }, [context?.runtimeOrigin]);

  /** Reloads the frame through its bridge, resolving when it is ready again. */
  const reloadFrame = useCallback(
    (): Promise<void> =>
      new Promise((resolve, reject) => {
        if (!bridge.current) {
          reject(new Error("Preview bridge is missing"));
          return;
        }
        readyWaiters.current.push(resolve);
        bridge.current.send({ type: "reload" });
      }),
    [],
  );

  /** Starts a linked runtime's link session once its frame has published its lock. */
  const linkFrame = useCallback(
    (next: Context, publishedLock: PageLock) => {
      if (!next.runtimeLinks?.length || linkSession.current) return;
      linkSession.current = startPreviewLinks({
        runtimeOrigin: next.runtimeOrigin,
        links: next.runtimeLinks,
        publishedLock,
        frameId: `gavel-edit-${id}`,
        reload: reloadFrame,
        onError: (cause) => setError(`Linked runtime ${next.runtime}: ${String(cause)}`),
      })
        .then((session) => {
          setLinkedLock(session.lock);
          return session;
        })
        .catch((cause) => {
          setError(`Linked runtime ${next.runtime}: ${String(cause)}`);
          return undefined;
        });
    },
    [id, reloadFrame],
  );

  const reportPreviewError = useCallback(
    (cause: unknown) => {
      const folder = deniedWorkspaceFolder(cause);
      if (!folder) {
        setError(String(cause));
        return;
      }
      forgetPreviewFolder(id, folder);
      setContext(null);
      setBlockedFolder(folder);
      setError("");
    },
    [id],
  );

  function sendPins() {
    if (!agentReady.current) return;
    bridge.current?.send({
      type: "pins",
      focus: latest.current.focusedAnchor,
      anchors: latest.current.comments
        .filter((comment) => comment.anchor && isElementAnchor(comment.anchor))
        .map((comment) => ({
          anchor: comment.anchor!,
          count: 1,
          locators: parseElementAnchor(comment.anchor!),
        })),
    });
  }
  useEffect(sendPins, [review.comments, review.focusedAnchor]);

  useEffect(() => {
    preview.current = sharedPreview().preview;
    const release = attachPreview(placeholder.current!);
    return () => {
      revision.current++;
      release();
      preview.current = null;
    };
  }, []);

  useEffect(() => {
    let cancelled = false;
    void request<Catalog>(
      `/api/preview/runtimes${catalogRevision ? "?refresh=1" : ""}`,
    )
      .then((catalog) => {
        if (!cancelled) setCatalog(catalog);
      })
      .catch((cause) => {
        if (!cancelled) setError(String(cause));
      });
    return () => {
      cancelled = true;
    };
  }, [catalogRevision]);

  useEffect(() => {
    let cancelled = false;
    setContext(null);
    setBlockedFolder(undefined);
    setStatus("connecting");
    setServerTiming([]);
    preview.current?.invalidate();
    const parameter = selection.includes("@") ? "runtime" : "facet";
    void fetch(
      `/api/file/${id}/preview${selection ? `?${parameter}=${encodeURIComponent(selection)}` : ""}`,
    )
      .then(async (response) => {
        if (!cancelled) setServerTiming(parseServerTiming(response.headers.get("Server-Timing")));
        if (!response.ok) throw new ApiError(response.status, await response.text());
        return response.json() as Promise<Context>;
      })
      .then((next) => {
        if (!cancelled) {
          setContext(next);
          setError("");
        }
      })
      .catch((cause) => {
        if (!cancelled) reportPreviewError(cause);
      });
    return () => {
      cancelled = true;
    };
  }, [id, selection, retry, reportPreviewError]);

  /** The text of the file a located runtime failure happened in, for its code frame. */
  const [failedSource, setFailedSource] = useState<{ file: string; text: string }>();
  useEffect(() => {
    setFailedSource(undefined);
    const file = failedAt?.location.file;
    if (!file || !context) return;
    if (file === context.page && !data) {
      setFailedSource({ file, text: source });
      return;
    }
    let cancelled = false;
    void fetch(`${context.runtimeOrigin}/sources/${id}/${file}`)
      .then(async (response) => {
        const text = await response.text();
        if (!response.ok) throw new ApiError(response.status, text);
        if (!cancelled) setFailedSource({ file, text });
      })
      .catch((cause) => {
        if (!cancelled) setError((current) => `${current}\n\nCould not load ${file} for its code frame: ${String(cause)}`);
      });
    return () => {
      cancelled = true;
    };
  }, [failedAt, context, id, data, source]);

  const [componentCode, setComponentCode] = useState<string | null>(null);
  useEffect(() => {
    setComponentCode(null);
    if (!context || !data) return;
    let cancelled = false;
    void fetch(`${context.runtimeOrigin}/sources/${id}/${data.component}`)
      .then(async (response) => {
        const text = await response.text();
        if (!response.ok) throw new ApiError(response.status, text);
        if (!cancelled) setComponentCode(text);
      })
      .catch((cause) => {
        if (!cancelled) reportPreviewError(cause);
      });
    return () => {
      cancelled = true;
    };
  }, [context, id, data?.component, reportPreviewError]);

  useEffect(() => {
    const current = ++revision.current;
    setBuildTiming([]);
    preview.current?.invalidate();
    if (!context) return;
    let page = context.page;
    let code = source;
    let pageData: RenderOptions["data"] = {};
    if (data) {
      if (componentCode === null) return;
      page = data.component;
      code = componentCode;
      try {
        pageData = previewDataOf(source, data.path);
      } catch (cause) {
        setError(`${data.path}: ${String(cause)}`);
        return;
      }
    }
    const timer = setTimeout(() => {
      serial.current = serial.current
        .then(async () => {
          const instance = preview.current;
          if (!instance || current !== revision.current) return;
          setStatus("rendering");
          const build = trackPreviewBuild(performance.timeOrigin + performance.now(), setBuildTiming);
          await instance.render({
            container: sharedPreview().container,
            runtimeOrigin: context.runtimeOrigin,
            code,
            ext: page.split(".").pop()!,
            page,
            sourceProvider: {
              url: `${context.runtimeOrigin}/sources/${id}`,
              paths: context.paths,
            },
            header: "",
            footer: "",
            css: "",
            data: pageData,
            dependencies: context.dependencies,
            ...(linkedLock ? { lock: linkedLock } : {}),
            format: "pdf",
            onStatus: (state) => {
              if (current !== revision.current) return;
              setStatus(state);
              if (state === "ready") build.ready(performance.timeOrigin + performance.now());
            },
            onError: (cause) => {
              if (current === revision.current) showRenderFailure(cause);
            },
            onExports: setExports,
            onBridge: (next) => {
              bridge.current = next;
              agentReady.current = false;
            },
            onMessage: (message) => {
              if (message.type === "activity" && current === revision.current) build.activity(message);
              if (message.type === "lock") linkFrame(context, message.lock);
              if (message.type === "status") {
                if (message.state === "ready") for (const resolve of readyWaiters.current.splice(0)) resolve();
                agentReady.current = message.state === "ready";
                if (agentReady.current) sendPins();
              }
              if (message.type === "error") agentReady.current = false;
              if (message.type === "focus")
                latest.current.onFocus(message.anchor);
              if (message.type === "selection") {
                const frame = sharedPreview().container
                  .querySelector("iframe")
                  ?.getBoundingClientRect();
                const origin = placeholder.current
                  ?.closest("[data-file-review-preview]")
                  ?.getBoundingClientRect();
                if (!frame || !origin)
                  throw new Error(
                    "Preview comment selection has no mounted frame",
                  );
                const rect = message.selection.rect;
                latest.current.onSelectElement({
                  anchor: elementAnchor(message.selection.element.locators),
                  label: message.selection.label,
                  position: {
                    top: frame.top - origin.top + rect.top,
                    bottom: frame.top - origin.top + rect.top + rect.height,
                    left: frame.left - origin.left + rect.left + rect.width / 2,
                  },
                });
              }
            },
          });
          if (current !== revision.current) instance.invalidate();
          else setError("");
        })
        .catch((cause) => {
          if (current === revision.current) showRenderFailure(cause);
        });
    }, 300);
    return () => {
      clearTimeout(timer);
      revision.current++;
    };
  }, [context, source, id, componentCode, data?.component, data?.path, linkedLock, linkFrame]);

  /** Shows a render failure, keeping where in the page's files a runtime failure happened. */
  function showRenderFailure(cause: unknown) {
    setError(cause instanceof Error ? cause.message : String(cause));
    setFailedAt(cause instanceof BrowserRuntimeError && cause.location ? { message: cause.message, location: cause.location } : undefined);
  }

  const retryPreview = () => setRetry((value) => value + 1);

  function chooseRuntime(next: string) {
    writePreviewPreference(`gavel-edit:facet:${id}`, next);
    const url = new URL(location.href);
    if (next) url.searchParams.set("facet", next);
    else url.searchParams.delete("facet");
    history.replaceState(null, "", url);
    setSelection(next);
  }
  const runtimeItem = (label: string, value: string, active: boolean) => ({
    label,
    icon: UiCheck,
    iconClassName: active ? undefined : "invisible",
    group: "Facet runtime",
    onSelect: () => chooseRuntime(value),
  });
  const installed = catalog && "installed" in catalog ? catalog.installed : [];
  const pinnedRuntime =
    catalog && "pinnedRuntime" in catalog ? catalog.pinnedRuntime : undefined;
  const namedRuntime =
    context?.runtime ?? (selection.includes("@") ? selection : installed[0]?.selector);
  const runtimeLabel =
    pinnedRuntime ?? namedRuntime ?? `Facet ${selection || "default"}`;
  const runtimeItems = installed.map((runtime, index) =>
    runtimeItem(
      index === 0 ? `${installedLabel(runtime)} (default)` : installedLabel(runtime),
      index === 0 ? "" : runtime.selector,
      runtime.selector === namedRuntime,
    ),
  );
  if (catalog && "versions" in catalog) {
    runtimeItems.push(runtimeItem("Project default", "", selection === ""));
    for (const version of Object.keys(catalog.versions).reverse()) {
      const source = catalog.cached.includes(version) ? "cached" : "npm";
      runtimeItems.push(runtimeItem(`${version} (${source})`, version, version === selection));
    }
  }
  const clickyUI = context?.dependencies["@flanksource/clicky-ui"];
  const buildTotal = buildTiming.find((metric) => metric.name === "total");
  const statusLabel = blockedFolder ? "Access required" : status;
  const errorLocation = failedAt && failedAt.message === error && context
    ? workspaceLocation(failedAt.location, { path, page: context.page, paths: context.paths })
    : undefined;
  // The file may have been edited shorter since it failed; its old line then has no excerpt.
  const snippet = errorLocation?.line && failedSource && failedSource.file === failedAt?.location.file && errorLocation.line <= failedSource.text.split("\n").length
    ?codeFrame(failedSource.text, { line: errorLocation.line, column: errorLocation.column })
    : undefined;

  return (
    <div className="relative flex h-full min-h-0 flex-col">
      <DropdownMenu
        align="right"
        className="absolute right-3 top-3 z-10"
        menuLabel="Preview"
        trigger={
          <Button
            variant="outline"
            size="sm"
            className="rounded-full bg-background shadow-md"
            aria-label={`Preview ${statusLabel}`}
            title={`Preview ${statusLabel} · ${runtimeLabel}`}
          >
            <StatusDot status={previewTone(status, error || blockedFolder || "")} label={statusLabel} />
            {buildTotal ? <span className="tabular-nums text-muted-foreground">{formatServerTimingDuration(buildTotal.duration)}</span> : null}
          </Button>
        }
        header={
          <div className="px-3 py-1 text-xs text-muted-foreground">
            {runtimeLabel}
            {clickyUI && ` · Clicky UI ${clickyUI}`}
            <PreviewTiming origin={context?.runtimeOrigin} runtimeBuild={context?.runtimeBuild} server={serverTiming} build={buildTiming} />
          </div>
        }
        items={[
          ...runtimeItems,
          ...(catalog && "versions" in catalog
            ? [{
                label: "Refresh versions",
                icon: UiRefresh,
                group: "Facet runtime",
                onSelect: () => setCatalogRevision((value) => value + 1),
              }]
            : []),
          {
            label: "Comment on element",
            icon: UiCursorClick,
            group: "Preview",
            disabled: Boolean(blockedFolder) || status !== "ready",
            onSelect: () => bridge.current?.send({ type: "pick" }),
          },
          {
            label: "Download HTML",
            icon: UiDownload,
            group: "Export",
            disabled: Boolean(blockedFolder) || !exports,
            onSelect: () => {
              const link = document.createElement("a");
              link.href = exports!.htmlUrl;
              link.download = `${(data?.path ?? context?.page ?? "report").split("/").pop()!.replace(/\.[^.]+$/, "")}.html`;
              link.click();
            },
          },
          {
            label: "Save PDF…",
            icon: UiExport,
            group: "Export",
            title: "One continuous page. Choose Save as PDF in the print dialog.",
            disabled: Boolean(blockedFolder) || !exports?.print,
            onSelect: () => exports!.print!(),
          },
        ]}
      />
      {blockedFolder ? (
        <PreviewWorkspaceAccess key={`${id}:${blockedFolder}`} fileId={id} folder={blockedFolder} client={accessClient} onApproved={retryPreview} onManage={onManageAccess} />
      ) : error && (
        // pr-36 keeps the error's actions clear of the floating status pill in the top-right corner.
        <div className="flex items-start gap-2 border-b border-border p-2 pr-36">
          <div className="min-w-0 flex-1">
            {errorLocation && (
              <Button
                variant="link"
                size="sm"
                className="h-auto p-0 font-mono"
                title="Open in Source"
                onClick={() => onOpenSource(errorLocation)}
              >
                {formatLocation(errorLocation)}
              </Button>
            )}
            <pre
              role="alert"
              className="whitespace-pre-wrap text-sm text-destructive"
            >
              {error}
            </pre>
            {snippet && (
              <pre
                aria-label="Source excerpt"
                className="mt-2 overflow-x-auto rounded-md bg-muted p-2 font-mono text-xs leading-5 text-foreground"
              >
                {snippet.split("\n").map((line, index) => (
                  <div key={index} className={line.startsWith(">") || line.endsWith("^") ?"bg-destructive/10 text-destructive" : undefined}>
                    {line || " "}
                  </div>
                ))}
              </pre>
            )}
          </div>
          <CopyButton
            label="Copy error with context"
            value={() => previewErrorReport({
              error,
              location: errorLocation,
              snippet,
              url: location.href,
              page: path,
              status,
              runtime: runtimeLabel,
              runtimeOrigin: context?.runtimeOrigin,
              runtimeBuild: context?.runtimeBuild,
              links: context?.runtimeLinks,
              dependencies: context?.dependencies,
              at: new Date(),
            })}
          />
          <Button
            variant="outline"
            size="sm"
            onClick={retryPreview}
          >
            Retry preview
          </Button>
        </div>
      )}
      <div ref={placeholder} className={blockedFolder ? "hidden" : "flex min-h-0 flex-1 flex-col"} />
    </div>
  );
}

/** The status-dot tone of a preview runtime state. */
function previewTone(state: string, error: string): BadgeStatus {
  if (error || state === "error") return "error";
  if (state === "ready") return "success";
  return "info";
}
