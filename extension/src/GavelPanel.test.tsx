import { cleanup, fireEvent, render, screen, within } from "@testing-library/react";
import { afterEach, describe, expect, it, vi } from "vitest";
import { EnableCard } from "../agents/EnableCard";
import { GavelRail, type GavelRailProps } from "./GavelPanel";
import { GAVEL_COMMENT_CONFIG } from "./useGavelComments";

afterEach(() => { cleanup(); localStorage.clear(); });

function renderRail(comments: GavelRailProps["comments"]["comments"] = []) {
  const onClose = vi.fn();
  const onTarget = vi.fn();
  const onAssignAll = vi.fn();
  const props: GavelRailProps = {
    host: { send: vi.fn(), requestMode: vi.fn(), maximize: vi.fn() },
    state: { url: "https://example.test/review", title: "Review" },
    comments: {
      comments, loading: false, error: null,
      refresh: vi.fn(), reply: vi.fn(), edit: vi.fn(), editReply: vi.fn(), updateStatus: vi.fn(), acknowledge: vi.fn(),
      assign: vi.fn(), close: vi.fn(), remove: vi.fn(), applyProposal: vi.fn(),
      rejectProposal: vi.fn(), requestRevision: vi.fn(), loadProposalDiff: vi.fn(),
      deliver: vi.fn(), deliverAll: vi.fn(),
    },
    config: GAVEL_COMMENT_CONFIG,
    create: vi.fn(), floating: false, presentation: "rail", anchors: [], alerts: null,
    renderRunDetails: () => null,
    session: { sessionId: undefined, session: undefined },
    sessionContent: <p>Session transcript</p>,
    renderSettings: assignment => <EnableCard
      host="example.test"
      enabled={{ value: true, onChange: onClose }}
      target={{ value: "page", onChange: onTarget }}
      runtime={{ value: undefined, catalog: undefined, onChange: vi.fn() }}
      sessions={{ items: [], state: "ready" }}
      onStart={vi.fn()}
      onUse={vi.fn()}
    >
      {assignment}
    </EnableCard>,
    extraAssignItems: () => [], assignAll: { label: "Assign all to review session", onSelect: onAssignAll },
  };
  return { ...render(<GavelRail {...props} />), onClose, onTarget, onAssignAll };
}

it("offers Reply on the agent's message in the comments rail", () => {
  const root = { id: "thread", body: "Check the layout", status: "open", createdAt: "2026-11-01T10:00:00Z", author: { name: "You" } };
  const message = { id: "answer", rootId: root.id, parentId: root.id, body: "Fixed the heading", createdAt: "2026-11-01T10:01:00Z" };
  renderRail([root, { ...message, author: { name: "Reviewer", kind: "agent" } },
    { ...message, id: "follow-up", replyToId: message.id, body: "Thanks", author: { name: "You", kind: "user" } }]);
  const cards = screen.getAllByTestId("comment-card");
  expect(cards.filter(card => within(card).queryByRole("button", { name: "Reply" })).map(card => card.dataset.commentId))
    .toEqual(["thread", "answer"]);
  expect(cards[2]?.textContent).toContain("In reply to Reviewer");
  expect(cards[2]?.textContent).toContain("Fixed the heading");
});

describe("GavelRail settings menu", () => {
  it("opens the enable card over the transcript without adding a settings tab, and has no auto-run switch", () => {
    const { onTarget } = renderRail();
    fireEvent.click(screen.getByRole("tab", { name: "New session" }));
    expect([screen.getByText("Session transcript") !== null, screen.queryByRole("switch")]).toEqual([true, null]);

    fireEvent.click(screen.getByRole("button", { name: "Settings" }));
    expect(screen.getByRole("switch", { name: "Gavel on example.test" })).toBeTruthy();
    expect(screen.queryByRole("switch", { name: "Auto-run new comments on this page" })).toBeNull();
    fireEvent.click(screen.getByRole("radio", { name: "Global session" }));
    expect([onTarget.mock.calls, screen.queryByRole("tab", { name: "Settings" }), screen.getByText("Session transcript") !== null]).toEqual([[["global"]], null, true]);

    fireEvent.click(screen.getByRole("button", { name: "Settings" }));
    fireEvent.click(screen.getByRole("tab", { name: /^Comments/ }));
    expect([screen.queryByRole("switch"), screen.getByTestId("comment-compose-input") !== null]).toEqual([null, true]);
  });

  it("switches the enabled switch off to close the grabber from the card", () => {
    const { onClose } = renderRail();
    fireEvent.click(screen.getByRole("button", { name: "Settings" }));
    fireEvent.click(screen.getByRole("switch", { name: "Gavel on example.test" }));
    expect(onClose.mock.calls).toEqual([[false]]);
  });

  it("keeps bulk assignment in the settings menu and closes after assigning", () => {
    const { onAssignAll } = renderRail();
    fireEvent.click(screen.getByRole("button", { name: "Settings" }));
    fireEvent.click(screen.getByRole("button", { name: "Assign all to review session" }));
    expect([onAssignAll.mock.calls.length, screen.queryByRole("switch"), screen.getByRole("button", { name: "Settings" }).getAttribute("aria-expanded")]).toEqual([1, null, "false"]);
  });

  it("keeps the selected session tab when settings is opened and the sidebar is reopened", () => {
    const { unmount } = renderRail();
    fireEvent.click(screen.getByRole("tab", { name: "New session" }));
    fireEvent.click(screen.getByRole("button", { name: "Settings" }));
    unmount();
    renderRail();
    expect([screen.getByRole("tab", { name: "New session" }).getAttribute("aria-selected"), screen.queryByRole("switch")]).toEqual(["true", null]);
  });
});
