import { describe, expect, it, vi } from "vitest";
import { capturePatch } from "@flanksource/clicky-ui/file-findings";
import { ApiError } from "./api";
import { deliverAsking, threadItems, type NativeComment } from "./file-comments";

const proposal = { ref: "refs/gavel/proposals/c-1/m-2", base: "abc123", commit: "def456", files: [{ path: "docs/a.mdx", additions: 3, deletions: 1 }], state: "proposed" as const };

const row: NativeComment = {
  id: "c-1",
  bodyMarkdown: "Tighten this paragraph",
  version: 4,
  status: "open",
  createdAt: "2026-11-01T10:00:00Z",
  author: { id: "u-1", label: "Ada", kind: "user" },
  target: { selector: { kind: "document", version: 1, view: "preview" }, revision: "r1" },
  messages: [
    { id: "m-1", bodyMarkdown: "On it", createdAt: "2026-11-01T10:01:00Z", author: { id: "claude", label: "Claude", kind: "agent" } },
    { id: "m-2", bodyMarkdown: "Here is a patch", createdAt: "2026-11-01T10:02:00Z", author: { id: "claude", label: "Claude", kind: "agent" }, content: { proposal } },
    {
      id: "m-3",
      bodyMarkdown: "Revised",
      createdAt: "2026-11-01T10:03:00Z",
      author: { id: "claude", label: "Claude", kind: "agent" },
      content: { proposal: { ...proposal, state: "rejected", decidedBy: { kind: "user", id: "u-1", label: "Ada" }, decidedAt: "2026-11-01T10:04:00Z", feedback: "Too broad" } },
    },
  ],
};

describe("threadItems", () => {
  it("carries a reply's proposed patch and converts who decided it into a comment author", () => {
    const [, plain, open, decided] = threadItems(row);
    expect(plain).not.toHaveProperty("proposal");
    expect(open).toMatchObject({ id: "m-2", parentId: "c-1", proposal });
    expect(decided?.proposal).toEqual({ ...proposal, state: "rejected", decidedBy: { id: "u-1", name: "Ada", kind: "user" }, decidedAt: "2026-11-01T10:04:00Z", feedback: "Too broad" });
  });

  it("hands FileReview the quote and table cell stored beside a code range, on the root only", () => {
    const patch = capturePatch("a\n| Bob | 25 |\nc", 2, 2);
    const quote = { prefix: "", exact: "25", suffix: "" };
    const cell = { keyColumn: "Name", key: "Bob", column: "Age", row: 0, col: 1 };
    const [root, reply] = threadItems({ ...row, target: { revision: "r1", selector: { kind: "code-range", version: 1, view: "preview", patch, quote, cell } } });
    expect({ root: { quote: root?.quote, cell: root?.cell }, reply: [reply && "quote" in reply, reply && "cell" in reply] }).toEqual({
      root: { quote, cell },
      reply: [false, false],
    });
  });
});

describe("deliverAsking", () => {
  const busy = new ApiError(423, JSON.stringify({ code: "agent_busy", error: "session first has not finished" }));

  it("takes a thread from an agent that may still be working only once the person agrees", async () => {
    const send = vi.fn().mockRejectedValueOnce(busy).mockResolvedValueOnce(undefined);
    const confirm = vi.fn(() => true);
    await deliverAsking(send, confirm);
    expect(confirm).toHaveBeenCalledWith(expect.stringContaining("session first has not finished"));
    expect(send.mock.calls).toEqual([[], [{ takeover: true }]]);
  });

  it("sends nothing more when the person declines, and reports any other failure without asking", async () => {
    const declined = vi.fn().mockRejectedValue(busy);
    await expect(deliverAsking(declined, () => false)).rejects.toBe(busy);
    expect(declined).toHaveBeenCalledTimes(1);
    const confirm = vi.fn(() => true);
    const stale = new ApiError(409, "stale version");
    await expect(deliverAsking(vi.fn().mockRejectedValue(stale), confirm)).rejects.toBe(stale);
    expect(confirm).not.toHaveBeenCalled();
  });
});
