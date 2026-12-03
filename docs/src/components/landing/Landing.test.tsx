import { existsSync } from "node:fs";
import { resolve } from "node:path";
import { render, screen, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { Landing } from "./Landing";

const INSTALL_COMMAND = "go install github.com/flanksource/gavel/cmd/gavel@latest";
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

  it("points every primary call to action at the docs quick start", () => {
    render(<Landing />);
    const ctas = screen.getAllByRole("link", { name: "Run your first test" });
    expect(ctas.map((link) => link.getAttribute("href"))).toEqual([QUICK_START, QUICK_START]);
  });

  it("copies the exact install command and confirms it", async () => {
    const writeText = vi.fn().mockResolvedValue(undefined);
    const user = setupClipboard(writeText);
    render(<Landing />);

    await user.click(screen.getByRole("button", { name: "Copy install command" }));

    expect(writeText).toHaveBeenCalledWith(INSTALL_COMMAND);
    expect(await screen.findByRole("button", { name: "Install command copied" })).toBeInTheDocument();
  });

  it("tells the visitor when the clipboard refuses the copy", async () => {
    const user = setupClipboard(vi.fn().mockRejectedValue(new DOMException("Write permission denied", "NotAllowedError")));
    vi.spyOn(console, "error").mockImplementation(() => {});
    render(<Landing />);

    await user.click(screen.getByRole("button", { name: "Copy install command" }));

    expect(await screen.findByRole("status")).toHaveTextContent("Copy blocked by the browser: select the command and copy it.");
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
  });
});
