import { describe, expect, it } from "vitest";
import { todoPRLink } from "../../contracts/todo-pr";
import { captureFromParams } from "./model";

describe("todo capture parameters", () => {
  it("preserves the hosted form's prefilled fields and Markdown whitespace", () => {
    const body = "  indented code\n\nparagraph\n";
    const params = new URLSearchParams({ title: "Card issue", body, dir: "/work/acme", priority: "high", status: "pending", labels: "ui,bug", pr: "https://github.com/acme/repo/pull/123", sourceUrl: "https://acme.example/card" });
    params.append("label", "ui");
    expect(captureFromParams(params)).toEqual({ mode: "new", title: "Card issue", body, dir: "/work/acme", priority: "high", status: "pending", labels: ["ui", "bug"], pr: "https://github.com/acme/repo/pull/123", sourceUrl: "https://acme.example/card", ref: "", attachments: [] });
  });

  it("recognizes existing issue aliases and autosave's pending default", () => {
    expect(captureFromParams(new URLSearchParams({ issue: "t-card", description: "comment", workspace: "/work/acme", autoSave: "1" }))).toMatchObject({ mode: "existing", ref: "t-card", body: "comment", dir: "/work/acme", status: "pending" });
    expect(captureFromParams(new URLSearchParams())).toMatchObject({ mode: "new", priority: "medium", status: "draft" });
  });

  it.each([{ priority: "urgent" }, { status: "in_progress" }])("rejects invalid prefilled choices: %j", params => {
    expect(() => captureFromParams(new URLSearchParams(params))).toThrow(/Invalid/);
  });

  it.each(["https://github.com/acme/repo/pull/123", "https://dev.azure.com/acme/project/_git/repo/pullrequest/123", "https://acme.visualstudio.com/DefaultCollection/project/_git/repo/pullrequest/123"])("accepts a supported pull request: %s", url => {
    expect(todoPRLink(url + "/")).toEqual({ number: 123, url });
  });

  it.each([
    "https://github.com/acme/repo/pull/123#discussion",
    "https://dev.azure.com/acme/project/_git/repo/pullrequest/123?view=files",
    "https://acme.visualstudio.com/project/_git/repo/PULLREQUEST/123",
    "https://github.com/acme/repo%2Fextra/pull/123",
    "https://example.com/acme/repo/pull/123",
    "http://github.com/acme/repo/pull/123",
  ])("rejects unsupported URLs before queueing: %s", url => {
    expect(() => todoPRLink(url)).toThrow(/pull request/i);
  });
});
