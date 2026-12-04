import { useCallback, useEffect, useLayoutEffect, useRef, useState } from "react";
import {
  DEFAULT_COMMENT_STATUSES,
  type CommentAuthor,
  type CommentConfig,
  type CommentReplyInput,
} from "@flanksource/clicky-ui/comments";
import type { GitDiffPayload } from "@flanksource/clicky-ui/data";
import type { EventSourceFactory, EventSourceLike } from "@flanksource/clicky-ui/hooks";
import type { StoredComment } from "../contracts/comments-store";
import { commentActor, localUser, type Action } from "../comments/gavel-projection";
import { parseEvent, type DeliverTarget, type GavelClient, type PageRef } from "./gavel-client";

export const GAVEL_COMMENT_CONFIG: CommentConfig = {
  statuses: DEFAULT_COMMENT_STATUSES,
  canEditThread: root => root.status !== "closed",
  // Agents are not listed: assigning a thread to one delivers it, which the panel's own Assign… entries do.
  assignees: [{ id: "you", name: localUser.name, kind: "user" }],
};

const REFRESH_DEBOUNCE_MS = 200;
const RECONNECT_MS = 3000;

function describe(cause: unknown): string {
  return cause instanceof Error ? cause.message : String(cause);
}

// The event cursor only spares replaying the project's whole history on every
// open; storage that is unavailable just means starting from the beginning.
function listenForComments(feed: EventSourceLike, onComment: (frame: Event) => void): () => void {
  feed.addEventListener("comment", onComment);
  return () => feed.removeEventListener("comment", onComment);
}

function readCursor(key: string): number {
  try {
    const stored = window.localStorage.getItem(key);
    return stored === null ? 0 : Number(stored) || 0;
  } catch {
    return 0;
  }
}

function writeCursor(key: string, sequence: number) {
  try {
    window.localStorage.setItem(key, String(sequence));
  } catch {
    // See readCursor.
  }
}

export type GavelComments = {
  comments: StoredComment[];
  loading: boolean;
  /** A broken backend or event stream must never look like "no comments". */
  error: string | null;
  refresh: () => Promise<void>;
  reply: (input: CommentReplyInput) => Promise<void>;
  edit: (id: string, body: string) => Promise<void>;
  editReply: (rootId: string, messageId: string, body: string) => Promise<void>;
  updateStatus: (id: string, status: string) => Promise<void>;
  acknowledge: (id: string) => Promise<void>;
  assign: (id: string, assignee: CommentAuthor | null) => Promise<void>;
  close: (id: string) => Promise<void>;
  /** Applies the patch proposed in reply `id` to the working tree, or stages it in the index. */
  applyProposal: (id: string, mode: "apply" | "stage") => Promise<void>;
  rejectProposal: (id: string, reason?: string) => Promise<void>;
  /** Asks the proposer to revise; gavel hands the thread back to its agent session. */
  requestRevision: (id: string, feedback: string) => Promise<void>;
  loadProposalDiff: (id: string) => Promise<GitDiffPayload>;
  remove: (id: string) => Promise<void>;
  /** Hands a thread to an agent and returns gavel's recorded hand-off. */
  deliver: (id: string, target: DeliverTarget) => Promise<StoredComment>;
  /** Hands several open thread roots to one target in a single batch; gavel refuses the whole batch if one is stale or closed. */
  deliverAll: (ids: string[], target: DeliverTarget) => Promise<StoredComment[]>;
};

/**
 * The comments of one page held in gavel: loaded through the client, kept
 * current by the project's event stream, mutated with the version the thread
 * was last seen at.
 */
export function useGavelComments(options: { client: GavelClient; page: PageRef | undefined; streams: EventSourceFactory }): GavelComments {
  const { client, page, streams } = options;
  const pageKey = page?.url;
  const [stored, setStored] = useState<StoredComment[]>([]);
  const [loading, setLoading] = useState(page !== undefined);
  const [error, setError] = useState<string | null>(null);
  const [streamError, setStreamError] = useState<string | null>(null);
  const latest = useRef(stored);
  const pageRef = useRef(page);
  useLayoutEffect(() => {
    latest.current = stored;
    pageRef.current = page;
  }, [stored, page]);

  const refresh = useCallback(async () => {
    const current = pageRef.current;
    if (!current) return;
    try {
      const comments = await client.list(current);
      if (pageRef.current?.url !== current.url) return;
      setStored(comments);
      setError(null);
    } catch (cause) {
      setError(describe(cause));
    } finally {
      setLoading(false);
    }
  }, [client]);

  useEffect(() => {
    setStored([]);
    setLoading(pageKey !== undefined);
    void refresh();
  }, [refresh, pageKey]);

  // The feed is one sub on the panel's shared event hub, never a connection of its own. Every
  // drop reopens it from the latest cursor, so a reconnect never replays from where it first opened.
  useEffect(() => {
    const cursorKey = `gavel.events.${client.scope}`;
    let after = readCursor(cursorKey);
    let refreshTimer: number | undefined;
    let reconnectTimer: number | undefined;
    let feed: EventSourceLike | undefined;
    let unlisten: (() => void) | undefined;
    const onComment = (frame: Event) => {
      try {
        after = parseEvent((frame as MessageEvent<string>).data).sequence;
      } catch (cause) {
        setStreamError(`Live updates stopped: ${describe(cause)}`);
        return;
      }
      writeCursor(cursorKey, after);
      window.clearTimeout(refreshTimer);
      refreshTimer = window.setTimeout(() => void refresh(), REFRESH_DEBOUNCE_MS);
    };
    const open = () => {
      const current = streams(client.eventsUrl(after));
      feed = current;
      current.onopen = () => setStreamError(null);
      unlisten = listenForComments(current, onComment);
      current.onerror = frame => {
        if (feed !== current) return;
        setStreamError(`Live updates stopped: ${frame instanceof ErrorEvent && frame.message ? frame.message : "the connection to gavel dropped"}; reconnecting`);
        unlisten?.();
        current.close();
        feed = undefined;
        reconnectTimer = window.setTimeout(open, RECONNECT_MS);
      };
    };
    open();
    return () => {
      unlisten?.();
      feed?.close();
      feed = undefined;
      window.clearTimeout(refreshTimer);
      window.clearTimeout(reconnectTimer);
    };
  }, [client, streams, refresh]);

  const root = (id: string): StoredComment => {
    const comment = latest.current.find(entry => entry.id === id);
    if (!comment) throw new Error(`Comment ${id} is not loaded; refresh and try again`);
    if (comment.parentId) throw new Error("Only thread roots can change lifecycle stage");
    if (comment.version === undefined) throw new Error(`Comment ${id} has no gavel version`);
    return comment;
  };
  const mutate = async (work: () => Promise<unknown>) => {
    await work();
    await refresh();
  };
  const requirePage = (): PageRef => {
    if (!pageRef.current) throw new Error("The grabber has not reported the page yet");
    return pageRef.current;
  };
  const act = (id: string, action: string, extra: Pick<Action, "assignee" | "mode" | "messageId" | "bodyMarkdown"> = {}) => {
    const comment = root(id);
    return mutate(() => client.act({ id, version: comment.version!, action, ...extra }));
  };
  /** The loaded reply `id` and the thread root a proposal decision is addressed to. */
  const proposalReply = (id: string) => {
    const reply = latest.current.find(entry => entry.id === id);
    if (!reply) throw new Error(`Comment ${id} is not loaded; refresh and try again`);
    if (!reply.parentId) throw new Error(`Comment ${id} is not a reply, so it carries no proposal`);
    return { rootId: reply.rootId ?? reply.parentId };
  };
  const decideProposal = (id: string, action: string, extra: Pick<Action, "mode" | "bodyMarkdown"> = {}) =>
    act(proposalReply(id).rootId, action, { messageId: id, ...extra });

  return {
    comments: stored,
    loading,
    error: error ?? streamError,
    refresh,
    reply: async input => {
      const parent = latest.current.find(entry => entry.id === input.parentId);
      if (!parent) throw new Error(`Comment ${input.parentId} is not loaded; refresh and try again`);
      const rootId = parent.rootId ?? parent.id;
      const thread = root(rootId);
      await mutate(() => client.reply({ page: requirePage(), root: rootId, version: thread.version!, body: input.body }));
    },
    edit: async (id, body) => act(id, "edit", { bodyMarkdown: body }),
    editReply: async (rootId, messageId, body) => act(rootId, "edit-reply", { messageId, bodyMarkdown: body }),
    updateStatus: (id, status) => {
      if (status === "resolved") return act(id, "resolve");
      if (status === "open") return act(id, "reopen");
      throw new Error(`Status ${JSON.stringify(status)} cannot be set directly; use acknowledge, assign, resolve or reopen`);
    },
    acknowledge: id => act(id, "acknowledge"),
    assign: (id, assignee) => act(id, "assign", { assignee: assignee ? commentActor(assignee) : null }),
    close: id => act(id, "close"),
    applyProposal: (id, mode) => decideProposal(id, "accept-proposal", { mode }),
    rejectProposal: (id, reason) => decideProposal(id, "reject-proposal", reason ? { bodyMarkdown: reason } : {}),
    requestRevision: (id, feedback) => decideProposal(id, "request-revision", { bodyMarkdown: feedback }),
    loadProposalDiff: id => client.proposalDiff(proposalReply(id).rootId, id),
    remove: async id => {
      const comment = latest.current.find(entry => entry.id === id);
      if (!comment) throw new Error(`Comment ${id} is not loaded; refresh and try again`);
      if (!comment.parentId) return act(id, "delete");
      const thread = root(comment.rootId ?? comment.parentId);
      await mutate(() => client.batch([{ id: thread.id, expectedVersion: thread.version!, action: "delete-reply", messageId: id }]));
    },
    deliver: async (id, target) => {
      const comment = root(id);
      try {
        return await client.deliver({ id, version: comment.version!, requestId: crypto.randomUUID(), target });
      } finally {
        // A failed delivery is recorded on the thread's agentRun, so it is reloaded either way.
        await refresh();
      }
    },
    deliverAll: async (ids, target) => {
      const threads = ids.map(id => ({ id, expectedVersion: root(id).version! }));
      try {
        return await client.deliverBatch({ requestId: crypto.randomUUID(), target, threads });
      } finally {
        await refresh();
      }
    },
  };
}
