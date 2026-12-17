import type { CommentAgentRun } from "@flanksource/clicky-ui/comments";
import type { CommentEdits, DeliverTarget } from "../comments/gavel-delivery";

type RunTarget = Extract<DeliverTarget, { kind: "run" }>;

/**
 * Where to re-deliver a thread whose hand-off failed: the session the failed run
 * recorded when the panel sends to a session, otherwise the panel's run target
 * (gavel resolves its group's session from the same `groupKey`).
 */
export function retryTarget(options: { run: CommentAgentRun; delivery: DeliverTarget }): DeliverTarget {
  const { run, delivery } = options;
  return delivery.kind === "session" ? { kind: "session", sessionId: run.sessionId ?? delivery.sessionId } : delivery;
}

/** `target` carrying the page rule's edits policy, so a manual hand-off honours a proposal-only rule like auto-run does. */
export function withEdits(target: DeliverTarget, edits: CommentEdits | undefined): DeliverTarget {
  return edits ? { ...target, edits } : target;
}

/** The run target that skips the group's recorded session and starts a new one. */
export function freshTarget(runTarget: DeliverTarget): RunTarget {
  if (runTarget.kind !== "run") throw new Error("A new session can only be started from a run target; a session target has no group to restart");
  return { ...runTarget, fresh: true };
}

/** The HTTP status gavel answers when the agent a thread was handed to may still be working on it. */
const AGENT_BUSY_STATUS = 423;

/** Sends a hand-off; when another agent may still be working on the thread, asks before taking it over. */
export async function deliverAsking<T>(options: {
  target: DeliverTarget;
  send: (target: DeliverTarget) => Promise<T>;
  confirm: (question: string) => boolean;
}): Promise<T> {
  const { target, send, confirm } = options;
  try {
    return await send(target);
  } catch (cause) {
    if (!(cause instanceof Error && "status" in cause && cause.status === AGENT_BUSY_STATUS)) throw cause;
    if (!confirm(`${cause.message}\n\nSend it to the other agent anyway? Gavel stops the first one only if it started it for this comment alone.`)) throw cause;
    const takeover: DeliverTarget & { takeover: true } = { ...target, takeover: true };
    return send(takeover);
  }
}
