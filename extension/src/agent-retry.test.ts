import { describe, expect, it, vi } from "vitest";
import type { CommentAgentRun } from "@flanksource/clicky-ui/comments";
import type { DeliverTarget } from "../comments/gavel-delivery";
import { deliverAsking, freshTarget, retryTarget, withEdits } from "./agent-retry";

const GROUP = "gavel://project/demo/pages/https%3A%2F%2Fexample.test%2Fapp";
const RUN_TARGET: DeliverTarget = { kind: "run", prompt: "editor-comments", groupKey: GROUP, runOptions: { spec: { model: "example-model" } } };
const failed = (sessionId?: string): CommentAgentRun => ({
  requestedAt: "2026-11-11T10:00:00.000Z",
  state: "error",
  error: "session is gone",
  ...(sessionId ? { sessionId } : {}),
});

describe("retryTarget", () => {
  it("re-delivers to the session the failed run recorded when the panel sends to a session", () => {
    expect(retryTarget({ run: failed("recorded"), delivery: { kind: "session", sessionId: "chosen" } })).toEqual({ kind: "session", sessionId: "recorded" });
  });

  it("falls back to the panel's session when the failed run recorded none", () => {
    expect(retryTarget({ run: failed(), delivery: { kind: "session", sessionId: "chosen" } })).toEqual({ kind: "session", sessionId: "chosen" });
  });

  it("re-delivers a failed run to the same run target and group, never marking it fresh", () => {
    expect(retryTarget({ run: failed("managed-1"), delivery: RUN_TARGET })).toEqual(RUN_TARGET);
  });
});

describe("withEdits", () => {
  it("carries a proposal-only rule onto a session and a run target", () => {
    expect(withEdits({ kind: "session", sessionId: "chosen" }, "propose")).toEqual({ kind: "session", sessionId: "chosen", edits: "propose" });
    expect(withEdits(RUN_TARGET, "propose")).toEqual({ ...RUN_TARGET, edits: "propose" });
  });

  it("leaves the target as is when the page has no rule", () => {
    expect(withEdits(RUN_TARGET, undefined)).toEqual(RUN_TARGET);
  });
});

describe("freshTarget", () => {
  it("marks the run target fresh and keeps its group key and options", () => {
    expect(freshTarget(RUN_TARGET)).toEqual({ ...RUN_TARGET, fresh: true });
  });

  it("refuses a session target, which has no group to restart", () => {
    expect(() => freshTarget({ kind: "session", sessionId: "chosen" })).toThrow(/new session.*run target/i);
  });
});

describe("deliverAsking", () => {
  const busy = Object.assign(new Error("session first has not finished"), { status: 423 });

  it("takes a thread over from an agent that may still be working only once the person agrees", async () => {
    const send = vi.fn().mockRejectedValueOnce(busy).mockResolvedValueOnce("sent");
    const confirm = vi.fn(() => true);
    await expect(deliverAsking({ target: RUN_TARGET, send, confirm })).resolves.toBe("sent");
    expect(confirm).toHaveBeenCalledWith(expect.stringContaining("session first has not finished"));
    expect(send.mock.calls).toEqual([[RUN_TARGET], [{ ...RUN_TARGET, takeover: true }]]);
  });

  it("reports the refusal when the person declines, and any other failure without asking", async () => {
    const declined = vi.fn().mockRejectedValue(busy);
    await expect(deliverAsking({ target: RUN_TARGET, send: declined, confirm: () => false })).rejects.toBe(busy);
    expect(declined).toHaveBeenCalledTimes(1);
    const confirm = vi.fn(() => true);
    const stale = Object.assign(new Error("stale version"), { status: 409 });
    await expect(deliverAsking({ target: RUN_TARGET, send: vi.fn().mockRejectedValue(stale), confirm })).rejects.toBe(stale);
    expect(confirm).not.toHaveBeenCalled();
  });
});
