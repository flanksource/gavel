import { existsSync } from "node:fs";
import { resolve } from "node:path";
import { render, screen, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { Landing } from "./Landing";

const REPORT_COMMAND = "gavel test --lint --fixtures";
const QUICK_START = "/docs/getting-started";

// The approved messaging (gtm/products/gavel/messaging.md) names these runners and linters.
const TEST_RUNNERS = ["go test", "ginkgo", "jest", "vitest", "playwright"];
const LINTERS = ["golangci-lint", "ruff", "pyright", "eslint", "oxlint", "tsc", "vale", "jscpd", "betterleaks"];

class NoopResizeObserver {
  observe() {}
  unobserve() {}
  disconnect() {}
}

function docExists(href: string) {
  const slug = href.replace(/^\/docs\//, "").replace(/\/$/, "") || "index";
  const docs = resolve(__dirname, "../../../content/docs");
  return [`${slug}.mdx`, `services/${slug.replace(/^service-/, "")}.mdx`].some((file) => existsSync(resolve(docs, file)));
}

describe("Landing", () => {
  beforeEach(() => {
    vi.stubGlobal("ResizeObserver", NoopResizeObserver);
  });

  // userEvent.setup() installs its own clipboard stub, so the mock goes on afterwards.
  function setupClipboard(writeText: ReturnType<typeof vi.fn>) {
    const user = userEvent.setup();
    Object.defineProperty(navigator, "clipboard", { configurable: true, value: { writeText } });
    return user;
  }

  afterEach(() => {
    vi.unstubAllGlobals();
    vi.restoreAllMocks();
  });

  it("offers installation, runner setup and a real report", () => {
    render(<Landing />);
    expect(screen.getByRole("link", { name: "Install Gavel" })).toHaveAttribute("href", QUICK_START);
    expect(screen.getByRole("link", { name: "Set up a runner" })).toHaveAttribute("href", "/docs/remote-runners");
    expect(screen.getByRole("link", { name: "See a sample report" })).toHaveAttribute("href", "/docs/reporting#live-and-replayed-reports");
  });

  it("shows where the same checks run under rules, forced local and forced cloud execution", async () => {
    const user = userEvent.setup();
    render(<Landing />);
    const example = within(screen.getByRole("region", { name: "Example run" }));
    expect(example.getAllByText("remote:builder")).toHaveLength(2);
    expect(example.getByText("local")).toBeVisible();
    await user.click(example.getByRole("button", { name: "Local only" }));
    expect(example.getAllByText("local")).toHaveLength(3);
    expect(example.getByText("gavel test --lint --no-remote")).toBeVisible();
    await user.click(example.getByRole("button", { name: "Gavel Cloud" }));
    expect(example.getAllByText("remote:cloud")).toHaveLength(3);
    expect(example.getByText("gavel test --lint --remote=cloud")).toBeVisible();
    await user.click(example.getByRole("button", { name: "Split run" }));
    expect(example.getByText("gavel test --lint")).toBeVisible();
  });

  it("copies the combined report command and confirms it", async () => {
    const writeText = vi.fn().mockResolvedValue(undefined);
    const user = setupClipboard(writeText);
    render(<Landing />);

    await user.click(screen.getByRole("button", { name: "Copy report command" }));

    expect(writeText).toHaveBeenCalledWith(REPORT_COMMAND);
    expect(await screen.findByRole("button", { name: "Report command copied" })).toBeInTheDocument();
  });

  it("tells the visitor when the clipboard refuses the copy", async () => {
    const user = setupClipboard(vi.fn().mockRejectedValue(new DOMException("Write permission denied", "NotAllowedError")));
    vi.spyOn(console, "error").mockImplementation(() => {});
    render(<Landing />);

    await user.click(screen.getByRole("button", { name: "Copy report command" }));

    expect(await screen.findByRole("status")).toHaveTextContent("Select the command and copy it manually.");
  });

  it("lists every test runner and linter named in the approved messaging", () => {
    render(<Landing />);
    const strip = screen.getByRole("region", { name: "Supported test runners, linters and fixtures" });
    const missing = [...TEST_RUNNERS, ...LINTERS].filter((name) => within(strip).queryAllByText(name, { exact: true }).length === 0);
    expect(missing).toEqual([]);
  });

  it("links every feature tile to a docs page that exists", () => {
    render(<Landing />);
    const grid = screen.getByRole("list", { name: "Features" });
    const hrefs = within(grid).getAllByRole("link").map((link) => link.getAttribute("href") ?? "");
    expect(hrefs).toHaveLength(6);
    expect(hrefs.filter((href) => !docExists(href))).toEqual([]);
    for (const path of ["remote-runners", "test-slots", "verify-todo", "chrome-extension"]) {
      expect(docExists("/docs/" + path), path).toBe(true);
      expect(screen.getAllByRole("link").some((link) => link.getAttribute("href") === "/docs/" + path), path).toBe(true);
    }
  });
});
