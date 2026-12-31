import { useCallback, useEffect, useLayoutEffect, useMemo, useRef, useState } from "react";
import type { Comment } from "@flanksource/clicky-ui";
import { ownLayerOf } from "@flanksource/clicky-ui/comments/gavel";
import type { CommentAgentPatch } from "../comments/gavel-delivery";
import type { RuntimeCatalog } from "../agents/runtime-families";
import { agentsUnsupported } from "./agents-unsupported";
import { pageTargetUri, type AgentSession, type CommentAgentSettings, type CommentEdits, type GavelClient, type PageRef } from "./gavel-client";
import { fetchRuntimeCatalog } from "./runtime-catalog";

const SESSION_POLL_MS = 5000;

function describe(cause: unknown): string {
  return cause instanceof Error ? cause.message : String(cause);
}

type SessionPoll = { controller: AbortController; flight: Promise<void> | undefined; again: boolean; timer: number | undefined };

/**
 * The agent sessions threads can be delivered to (live, plus ended managed ones
 * that a delivery resumes), refreshed while the panel is visible and on demand
 * through `refresh`, which settles once the reload has been applied.
 *
 * At most one request is in flight: a refresh asked for meanwhile is folded into
 * one reload after it, and the next poll is only scheduled once a reload ends,
 * so a slow gavel never accumulates requests. An unchanged list keeps its
 * identity, so what depends on it does not reload.
 */
export function useAgentSessions(client: GavelClient): { sessions: AgentSession[] | undefined; error: string | null; unsupported: boolean; refresh: () => Promise<void> } {
  const [sessions, setSessions] = useState<AgentSession[]>();
  const [error, setError] = useState<string | null>(null);
  const [unsupported, setUnsupported] = useState(false);
  const poll = useRef<SessionPoll | undefined>(undefined);
  const loaded = useRef("");

  const refresh = useCallback((): Promise<void> => {
    const state = poll.current;
    if (!state || state.controller.signal.aborted) return Promise.resolve();
    if (state.flight) {
      state.again = true;
      return state.flight;
    }
    const run = async () => {
      do {
        state.again = false;
        try {
          const next = await client.agentSessions({ all: true, signal: state.controller.signal });
          const key = JSON.stringify(next);
          if (key !== loaded.current) { loaded.current = key; setSessions(next); }
          setError(null);
        } catch (cause) {
          if (state.controller.signal.aborted) return;
          if (agentsUnsupported(cause)) {
            setUnsupported(true);
            setSessions([]);
            return;
          }
          setError(describe(cause));
        }
      } while (state.again && !state.controller.signal.aborted);
    };
    state.flight = run().finally(() => {
      state.flight = undefined;
      if (state.controller.signal.aborted) return;
      window.clearTimeout(state.timer);
      state.timer = window.setTimeout(() => { if (document.visibilityState === "visible") void refresh(); }, SESSION_POLL_MS);
    });
    return state.flight;
  }, [client]);

  useEffect(() => {
    const state: SessionPoll = { controller: new AbortController(), flight: undefined, again: false, timer: undefined };
    poll.current = state;
    const visible = () => { if (document.visibilityState === "visible") void refresh(); };
    void refresh();
    window.addEventListener("focus", visible);
    document.addEventListener("visibilitychange", visible);
    return () => {
      state.controller.abort();
      window.clearTimeout(state.timer);
      window.removeEventListener("focus", visible);
      document.removeEventListener("visibilitychange", visible);
    };
  }, [refresh]);
  return { sessions, error, unsupported, refresh };
}

type WatchedThread = { id: string; requestedAt: string | undefined };

/**
 * Gavel records a run's session on the delivered thread after the deliver
 * request has answered, so it arrives with the thread's comment stream, not in
 * the response. `watch` the delivered thread ids and `adopt` is called once with
 * the first session recorded by that hand-off (a hand-off is recognised by its
 * `requestedAt` differing from the one the thread had when watched, so a session
 * an earlier run left is never adopted). A thread whose hand-off failed stops
 * being watched; `cancel` stops all.
 */
export function useAdoptRunSession(options: { comments: Pick<Comment, "id" | "agentRun">[]; adopt: (sessionId: string) => void }) {
  const { comments } = options;
  const [watched, setWatched] = useState<WatchedThread[]>([]);
  const latest = useRef(comments);
  const adopt = useRef(options.adopt);
  useLayoutEffect(() => {
    latest.current = comments;
    adopt.current = options.adopt;
  }, [comments, options.adopt]);

  useEffect(() => {
    if (watched.length === 0) return;
    const recorded = new Map(comments.map(comment => [comment.id, comment.agentRun]));
    const handedOff = (thread: WatchedThread) => {
      const run = recorded.get(thread.id);
      return run && run.requestedAt !== thread.requestedAt ? run : undefined;
    };
    const adopted = watched.map(handedOff).find(run => run?.sessionId && run.state !== "error");
    if (adopted?.sessionId) {
      setWatched([]);
      adopt.current(adopted.sessionId);
      return;
    }
    const pending = watched.filter(thread => handedOff(thread)?.state !== "error");
    if (pending.length !== watched.length) setWatched(pending);
  }, [comments, watched]);

  const watch = useCallback((ids: string[]) => {
    setWatched(ids.map(id => ({ id, requestedAt: latest.current.find(comment => comment.id === id)?.agentRun?.requestedAt })));
  }, []);
  const watchNew = useCallback((id: string) => setWatched([{ id, requestedAt: undefined }]), []);
  const cancel = useCallback(() => setWatched([]), []);
  return { watch, watchNew, cancel };
}

/** The models and agent runtimes a new session can start with, loaded once from the dashboard. */
export function useRuntimeCatalog(server: string): { catalog: RuntimeCatalog | undefined; error: string | null } {
  const [catalog, setCatalog] = useState<RuntimeCatalog>();
  const [error, setError] = useState<string | null>(null);
  useEffect(() => {
    let cancelled = false;
    fetchRuntimeCatalog({ server }).then(
      next => { if (!cancelled) setCatalog(next); },
      (cause: unknown) => { if (!cancelled) setError(describe(cause)); },
    );
    return () => { cancelled = true; };
  }, [server]);
  return { catalog, error };
}

/** Reads the page's effective comment agent rule and patches only the settings the user changes. */
export function useCommentAgent(options: { client: GavelClient; page: PageRef | undefined }) {
  const { client } = options;
  const { url, title } = options.page ?? {};
  const page = useMemo(() => url === undefined || title === undefined ? undefined : { url, title }, [url, title]);
  const prefix = page ? pageTargetUri(client.scope, page) : undefined;
  const [loaded, setLoaded] = useState<{ settings: CommentAgentSettings; prefix: string }>();
  const [error, setError] = useState<string | null>(null);
  const generation = useRef(0);
  const revision = useRef(0);
  const writes = useRef(Promise.resolve());
  const current = loaded?.prefix === prefix ? loaded?.settings : undefined;
  const agent = current?.agent;

  useEffect(() => {
    const mine = ++generation.current;
    setLoaded(undefined);
    setError(null);
    if (!page || !prefix) return;
    const controller = new AbortController();
    void writes.current.then(async () => {
      if (generation.current !== mine) return;
      try {
        const settings = await client.commentAgent(page, { signal: controller.signal });
        if (generation.current === mine) setLoaded({ settings, prefix });
      } catch (cause) {
        if (generation.current === mine && !agentsUnsupported(cause)) setError(describe(cause));
      }
    });
    return () => { generation.current++; controller.abort(); };
  }, [client, page, prefix]);

  const save = (patch: CommentAgentPatch) => {
    if (!page || !prefix || !current) throw new Error("The page's comment agent settings have not loaded");
    const mine = generation.current;
    const change = ++revision.current;
    writes.current = writes.current.then(async () => {
      if (generation.current !== mine) return;
      try {
        const settings = await client.saveCommentAgent({ page, layer: ownLayerOf(current.settings), agent: patch });
        if (generation.current !== mine || revision.current !== change) return;
        setLoaded({ settings, prefix });
        setError(null);
      } catch (cause) {
        if (generation.current === mine && revision.current === change) setError(describe(cause));
      }
    });
    return writes.current;
  };

  return {
    agent,
    edits: agent?.agent.edits ?? "direct",
    ready: current !== undefined,
    error,
    setEdits: (edits: CommentEdits) => save({ edits }),
  };
}
