import type { GitDiffPayload } from "@flanksource/clicky-ui/data";
import type { CommentMentionable } from "@flanksource/clicky-ui/comments";
import type { AgentSessionGrouping, AgentSessionRuntime } from "../contracts/agent-session-store";
import type { StoredComment } from "../contracts/comments-store";
import type { CacheResourceParams } from "@flanksource/clicky-ui/hooks";
import { externalUrl, type Selection } from "../host/model";
import { serverOrigin } from "./settings";
import { CACHE_DATA_PATH, CACHE_HEADERS, readCacheRows, type CacheRows } from "./cache-data";
import {
  bodyFor,
  contentFor,
  localUser,
  project,
  type Action,
  type Content,
  type NativeComment,
  type Target,
} from "../comments/gavel-projection";
import {
  DEFAULT_RUN_PROMPT,
  type CommentAgent,
  type CommentAgentPatch,
  type CommentAgentSettings,
  type CommentEdits,
  type CreateDeliveryChoice,
  type CreateDeliveryPreview,
  type DeliverBatchRequest,
  type DeliverTarget,
  type GavelAgentSession,
  type SaveCommentAgentRequest,
  type SettingsRef,
} from "../comments/gavel-delivery";

/*
 * Browser client for gavel's comments API (`/api/v1/comments`). The extension
 * page calls the dashboard directly with its host permissions, so gavel needs no
 * CORS configuration. Gavel is the source of truth for ordering, versions and
 * delivery; this file only shapes requests and projects responses.
 */

export { DEFAULT_RUN_PROMPT, type CommentAgent, type CommentAgentSettings, type CommentEdits, type DeliverBatchRequest, type DeliverTarget, type SettingsRef, type GavelAgentSession as AgentSession };
export type RunTarget = Extract<DeliverTarget, { kind: "run" }>;
const PNG_PREFIX = "data:image/png;base64,";

export type PageRef = { url: string; title: string };
export type DomSelector = { kind: "dom"; anchor: string; locators?: NonNullable<Selection["element"]["locators"]>; html: string };

export class GavelError extends Error {
  constructor(
    readonly status: number,
    message: string,
  ) {
    super(message);
  }
}

/** Go's `url.PathEscape`, which gavel compares against the scope it receives: it leaves `$&+=:@` alone and escapes `!'()*`. */
function goPathEscape(name: string): string {
  return encodeURIComponent(name)
    .replace(/[!'()*]/g, char => `%${char.charCodeAt(0).toString(16).toUpperCase()}`)
    .replace(/%(24|26|2B|3D|3A|40)/g, (_match, hex: string) => String.fromCharCode(parseInt(hex, 16)));
}

export function projectScope(name: string): string {
  return `gavel://project/${goPathEscape(name)}`;
}

/** A page is identified by its URL without the query string. */
export function pageKey(url: string): string {
  return externalUrl(url).base;
}

export function pageTargetUri(scope: string, page: PageRef): string {
  return `${scope}/pages/${encodeURIComponent(pageKey(page.url))}`;
}

export function domSelector(selection: Selection): DomSelector {
  return {
    kind: "dom",
    anchor: selection.anchor,
    ...(selection.element.locators ? { locators: selection.element.locators } : {}),
    html: selection.element.html,
  };
}

export function pageTarget(options: { scope: string; page: PageRef; selector?: DomSelector }): Target {
  return {
    uri: pageTargetUri(options.scope, options.page),
    scopeUri: options.scope,
    kind: "web-page",
    label: options.page.title,
    ...(options.selector ? { selector: options.selector } : {}),
  };
}

export function screenshotBase64(dataUrl: string): string {
  if (!dataUrl.startsWith(PNG_PREFIX)) throw new Error("Screenshots must be PNG data URLs");
  const data = dataUrl.slice(PNG_PREFIX.length);
  if (!data || data.length % 4 || !/^[A-Za-z0-9+/]+={0,2}$/.test(data)) throw new Error("Screenshot contains invalid base64 data");
  return data;
}

type ClientOptions = { server: string; project: string; fetch?: typeof fetch };
type ReadOptions = { signal?: AbortSignal };

/** How long any gavel request may take; a stalled server must surface as an error, not a request pending forever. */
export const REQUEST_TIMEOUT_MS = 15_000;

/**
 * Sends one request to gavel and reads its whole body, failing when the exchange takes longer
 * than REQUEST_TIMEOUT_MS. A caller's abort passes through as its AbortError.
 */
async function request(options: { url: URL; init?: RequestInit; fetch: typeof fetch; server: string }): Promise<{ status: number; text: string; headers: Headers }> {
  const { url, init = {}, server } = options;
  const method = init.method ?? "GET";
  const timeout = new AbortController();
  const timer = setTimeout(() => timeout.abort(), REQUEST_TIMEOUT_MS);
  const signal = init.signal ? AbortSignal.any([init.signal, timeout.signal]) : timeout.signal;
  try {
    serverOrigin(url.href);
    const response = await options.fetch(url, { ...init, signal, redirect: "error" });
    if (!response.ok) throw await failure(response, url, method);
    return { status: response.status, text: await response.text(), headers: response.headers };
  } catch (cause) {
    if (cause instanceof GavelError || init.signal?.aborted) throw cause;
    if (timeout.signal.aborted) throw new Error(`Gavel at ${server} did not answer ${method} ${url.pathname} within ${REQUEST_TIMEOUT_MS / 1000}s`);
    throw new Error(`Cannot reach gavel at ${server} (${method} ${url.pathname}): ${String(cause)}`);
  } finally {
    clearTimeout(timer);
  }
}

async function failure(response: Response, url: URL, method: string): Promise<GavelError> {
  const text = await response.text();
  let message = text;
  try {
    const body: unknown = JSON.parse(text);
    if (body && typeof body === "object" && "error" in body) message = String(body.error);
  } catch {
    // A non-JSON error body is reported verbatim.
  }
  return new GavelError(response.status, `${message || `HTTP ${response.status}`} (${method} ${url.pathname}, HTTP ${response.status})`);
}

export async function getGavelJson(options: { server: string; path: string; fetch?: typeof fetch }): Promise<{ url: URL; body: unknown }> {
  const url = new URL(options.path, options.server);
  const { status, text } = await request({ url, server: options.server, fetch: options.fetch ?? ((input, init) => fetch(input, init)) });
  try {
    return { url, body: JSON.parse(text) as unknown };
  } catch {
    throw new Error(`Gavel returned non-JSON from ${url.href} (HTTP ${status}): ${text}`);
  }
}

/** Every row of a cached gavel listing matching `params` (see cache-data.ts), with the cursor of its change feed. */
export async function listCacheRows<T>(options: { server: string; resource: string; params?: CacheResourceParams; fetch?: typeof fetch; signal?: AbortSignal }): Promise<CacheRows<T>> {
  const { server, resource, params, signal } = options;
  const fetcher = options.fetch ?? ((input, init) => fetch(input, init));
  return readCacheRows<T>({
    resource,
    ...(params ? { params } : {}),
    read: async path => {
      const { text, headers } = await request({ url: new URL(path, server), server, fetch: fetcher, init: { headers: CACHE_HEADERS, ...(signal ? { signal } : {}) } });
      return { body: text, headers };
    },
  });
}

/** The dashboard's project names, for choosing the scope comments are filed under. */
export async function listProjects(options: { server: string; fetch?: typeof fetch }): Promise<string[]> {
  const { rows: projects } = await listCacheRows<{ name?: unknown }>({ ...options, resource: "projects", params: { select: "name" } });
  if (!projects.every(entry => !!entry && typeof entry === "object" && typeof entry.name === "string"))
    throw new Error(`Gavel returned an invalid project list from ${options.server}${CACHE_DATA_PATH}/projects`);
  return projects.map(entry => entry.name as string);
}

export class GavelClient {
  readonly scope: string;
  private readonly server: string;
  private readonly fetcher: typeof fetch;

  constructor(options: ClientOptions) {
    this.server = options.server;
    this.scope = projectScope(options.project);
    this.fetcher = options.fetch ?? ((input, init) => fetch(input, init));
  }

  private attachmentUrl = (commentId: string, attachmentId: string) =>
    new URL(`/api/v1/comments/${encodeURIComponent(commentId)}/attachments/${encodeURIComponent(attachmentId)}`, this.server).href;

  private url(path: string, query?: Record<string, string>): URL {
    const url = new URL(`/api/v1/comments${path}`, this.server);
    if (query) url.search = new URLSearchParams(query).toString();
    return url;
  }

  private async json<T>(url: URL, init: RequestInit = {}): Promise<T> {
    const { status, text } = await request({
      url,
      server: this.server,
      fetch: this.fetcher,
      init: init.body && typeof init.body === "string" ? { ...init, headers: { "Content-Type": "application/json", ...init.headers } } : init,
    });
    try {
      return JSON.parse(text) as T;
    } catch {
      throw new Error(`Gavel returned non-JSON from ${url.href} (HTTP ${status}): ${text}`);
    }
  }

  private post<T>(path: string, body: unknown, options: { method?: string; signal?: AbortSignal } = {}): Promise<T> {
    return this.json<T>(this.url(path), { method: options.method ?? "POST", body: JSON.stringify(body), ...(options.signal ? { signal: options.signal } : {}) });
  }

  /**
   * The absolute URL of the comments cache's change feed after `cursor` (a listing's, or the
   * last change's), opened through the panel's event hub. The feed covers every comment of the
   * organization, not only this scope's: each change is a reason to reload the listing.
   */
  eventsUrl(cursor: string): string {
    const url = new URL(`${CACHE_DATA_PATH}/comments/changes`, this.server);
    if (cursor) url.search = new URLSearchParams({ after: cursor }).toString();
    return url.href;
  }

  /**
   * A new managed session started with `runtime` (gavel's default without one).
   * Threads share it through the `groupKey`: one per page, or with `shared`
   * grouping one for the whole project scope.
   */
  runTarget(options: { page: PageRef; runtime?: AgentSessionRuntime; grouping?: AgentSessionGrouping; prompt?: string }): RunTarget {
    const { runtime, grouping = "page" } = options;
    return {
      kind: "run",
      prompt: options.prompt ?? DEFAULT_RUN_PROMPT,
      groupKey: grouping === "shared" ? `extension:shared:${this.scope}` : pageTargetUri(this.scope, options.page),
      ...(runtime ? { runOptions: { spec: runtime.spec, ...(runtime.presets ? { presets: runtime.presets } : {}) } } : {}),
    };
  }

  /** AI delivery; a session it has to start runs on `runtime` (gavel's default without one). */
  aiTarget(runtime: AgentSessionRuntime | undefined): DeliverTarget {
    return { kind: "ai", ...(runtime ? { runOptions: { spec: runtime.spec, ...(runtime.presets ? { presets: runtime.presets } : {}) } } : {}) };
  }

  /**
   * Every comment on `page`, oldest first, from the cached comments listing, with the cursor of
   * the comment change feed as it stood before they were read: a feed opened after it misses none.
   */
  async list(page: PageRef, options: ReadOptions = {}): Promise<{ comments: StoredComment[]; cursor: string }> {
    const { rows, cursor } = await listCacheRows<NativeComment>({
      server: this.server,
      fetch: this.fetcher,
      resource: "comments",
      params: { scopeUri: `eq.${this.scope}`, targetUri: `eq.${pageTargetUri(this.scope, page)}` },
      ...(options.signal ? { signal: options.signal } : {}),
    });
    if (cursor === null) throw new Error(`Gavel's comments listing sent no change cursor (X-Change-Cursor), so live updates cannot follow it`);
    const comments = rows.flatMap(row => project(row, { attachmentUrl: this.attachmentUrl }));
    return { comments: comments.sort((left, right) => left.createdAt.localeCompare(right.createdAt)), cursor };
  }

  /** Creates a thread root and its screenshot atomically using the draft ID as the request ID. */
  async create(options: { page: PageRef; comment: StoredComment; selection?: Selection; deliver?: DeliverTarget; delivery?: CreateDeliveryChoice }): Promise<StoredComment> {
    const { page, selection } = options;
    let comment = options.comment;
    let screenshot: string | undefined;
    if (selection) {
      const { screenshot: capture, ...element } = selection.element;
      comment = { ...comment, element: { ...element, ...(capture?.status === "unavailable" ? { screenshot: { status: "unavailable" as const, reason: capture.reason } } : {}) } };
      if (capture?.status === "captured") screenshot = screenshotBase64(capture.dataUrl);
    }
    const content: Content = { ...contentFor(pageKey(page.url), comment), page };
    const created = await this.post<NativeComment>("", {
      target: pageTarget({ scope: this.scope, page, ...(selection ? { selector: domSelector(selection) } : {}) }),
      bodyMarkdown: bodyFor(comment),
      workflowId: "human-review",
      requestId: comment.id,
      content,
      ...(options.deliver ? { deliver: options.deliver } : {}),
      ...(options.delivery ? { delivery: options.delivery } : {}),
      ...(screenshot ? { attachments: [{ filename: "screenshot.png", contentType: "image/png", data: screenshot }] } : {}),
    });
    return project(created, { attachmentUrl: this.attachmentUrl })[0]!;
  }

  /** One lifecycle action (`resolve`, `reopen`, `close`, `acknowledge`, `assign`, `delete`, ...) on a thread root. */
  async act(options: { id: string; version: number; action: string } & Partial<Omit<Action, "id" | "expectedVersion" | "action">>): Promise<StoredComment> {
    const { id, version, action, ...extra } = options;
    // Clicky registers delete as POST /comments/{id}, without an action suffix.
    const path = `/${encodeURIComponent(id)}` + (action === "delete" ? "" : `/${action}`);
    const updated = await this.post<NativeComment>(path, { expectedVersion: version, ...extra });
    return project(updated, { attachmentUrl: this.attachmentUrl })[0]!;
  }

  /** The unified diff of the patch proposed in reply `replyId` on thread `rootId`. */
  async proposalDiff(rootId: string, replyId: string): Promise<GitDiffPayload> {
    const diff = await this.json<GitDiffPayload>(this.url(`/${encodeURIComponent(rootId)}/proposals/${encodeURIComponent(replyId)}/diff`));
    if (typeof diff?.diff !== "string") throw new Error(`Gavel returned an invalid proposal diff for reply ${replyId}`);
    return diff;
  }

  /** Replies on thread `root`; returns the thread, root first. */
  async reply(options: { page: PageRef; root: string; version: number; body: string }): Promise<StoredComment[]> {
    const reply: StoredComment = { id: crypto.randomUUID(), body: options.body, createdAt: new Date().toISOString(), author: localUser };
    const updated = await this.post<NativeComment>(`/${encodeURIComponent(options.root)}/reply`, {
      expectedVersion: options.version,
      bodyMarkdown: options.body,
      content: contentFor(pageKey(options.page.url), reply),
    });
    return project(updated, { attachmentUrl: this.attachmentUrl });
  }

  /** Hands a thread to an agent session; gavel records the outcome under the comment's `agentRun`. */
  async deliver(options: { id: string; version: number; requestId: string; target: DeliverTarget }): Promise<StoredComment> {
    const updated = await this.post<NativeComment>(`/${encodeURIComponent(options.id)}/deliver`, { expectedVersion: options.version, requestId: options.requestId, target: options.target });
    return project(updated, { attachmentUrl: this.attachmentUrl })[0]!;
  }

  /** Hands several open thread roots to one target in a single request; a stale or closed thread fails the whole batch. */
  async deliverBatch(options: DeliverBatchRequest): Promise<StoredComment[]> {
    const updated = await this.post<NativeComment[]>("/deliver", options);
    if (!Array.isArray(updated)) throw new Error("Gavel returned an invalid batch delivery response");
    return updated.flatMap(comment => project(comment, { attachmentUrl: this.attachmentUrl }));
  }

  /** The scope's live sessions plus the managed sessions that have ended and can be resumed; `all` adds the live sessions of other projects, marked `otherProject`. */
  async agentSessions({ all = false, ...options }: ReadOptions & { all?: boolean } = {}): Promise<GavelAgentSession[]> {
    const list = async (extra: Record<string, string> = {}) => {
      const sessions = await this.json<GavelAgentSession[]>(this.url("/agent-sessions", { scope: this.scope, ...extra }), options);
      if (!Array.isArray(sessions)) throw new Error("Gavel returned an invalid agent session list");
      return sessions;
    };
    if (!all) return list();
    const [own, every] = await Promise.all([list(), list({ all: "1" })]);
    const inProject = new Set(own.map(session => session.id));
    return every.map(session => inProject.has(session.id) ? session : { ...session, otherProject: true });
  }

  /**
   * Starts a new managed session without a comment. Gavel names it `<prefix>-<6 chars>`,
   * so the prefix is required, and answers once the session id is known.
   */
  async startSession(options: { page: PageRef; prefix: string; runtime?: AgentSessionRuntime; edits?: CommentEdits }): Promise<GavelAgentSession> {
    const { page, prefix, runtime, edits } = options;
    if (prefix.trim() === "") throw new Error("A session needs a name prefix");
    const session = await this.post<GavelAgentSession>("/agent-sessions", {
      scope: this.scope,
      target: pageTargetUri(this.scope, page),
      prefix: prefix.trim(),
      prompt: DEFAULT_RUN_PROMPT,
      ...(runtime ? { runOptions: { spec: runtime.spec, ...(runtime.presets ? { presets: runtime.presets } : {}) } } : {}),
      ...(edits ? { edits } : {}),
    });
    const valid = !!session && typeof session === "object" && !Array.isArray(session)
      && [session.id, session.title].every(field => typeof field === "string" && field !== "")
      // An ended managed session has no source: captain reports only its id and model when it starts.
      && typeof session.source === "string" && typeof session.inCmux === "boolean";
    if (!valid) throw new Error(`Gavel returned an invalid started session: ${JSON.stringify(session)}`);
    return session;
  }

  async mentionables(page: PageRef, options: ReadOptions = {}): Promise<CommentMentionable[]> {
    const items = await this.json<CommentMentionable[]>(this.url("/mentionables", { scope: this.scope, target: pageTargetUri(this.scope, page) }), options);
    if (!Array.isArray(items)) throw new Error("Gavel returned an invalid mentionables list");
    return items;
  }

  async previewDelivery(options: { page: PageRef; body?: string; deliver?: DeliverTarget; delivery?: CreateDeliveryChoice } & ReadOptions): Promise<CreateDeliveryPreview> {
    const { page, body, deliver, delivery, signal } = options;
    const preview = await this.post<CreateDeliveryPreview>("/delivery/preview", {
      target: pageTarget({ scope: this.scope, page }),
      ...(body ? { bodyMarkdown: body } : {}),
      ...(deliver ? { deliver } : {}),
      ...(delivery ? { delivery } : {}),
    }, signal ? { signal } : {});
    if (!preview || typeof preview !== "object" || Array.isArray(preview))
      throw new Error("Gavel returned an invalid delivery preview");
    return preview;
  }

  /** The comment agent gavel's settings layers resolve for `page`. */
  async commentAgent(page: PageRef, options: ReadOptions = {}): Promise<CommentAgentSettings> {
    const settings = await this.json<CommentAgentSettings>(this.url("/agent", { scope: this.scope, uri: pageTargetUri(this.scope, page) }), options);
    if (!settings?.agent?.agent || typeof settings.agent.agent !== "object") throw new Error("Gavel returned an invalid comment agent response");
    return settings;
  }

  /** Saves `agent` as `page`'s entry in the settings `layer` (`null` removes the entry) and returns the agent now resolved for the page. */
  async saveCommentAgent(options: { page: PageRef; layer: SettingsRef; agent: CommentAgentPatch | null }): Promise<CommentAgentSettings> {
    const body: SaveCommentAgentRequest = {
      target: { scopeUri: this.scope, uri: pageTargetUri(this.scope, options.page) },
      layer: options.layer,
      page: true,
      agent: options.agent,
    };
    const settings = await this.post<CommentAgentSettings>("/agent", body, { method: "PUT" });
    if (!settings?.agent?.agent || typeof settings.agent.agent !== "object") throw new Error("Gavel returned an invalid comment agent response");
    return settings;
  }
}
