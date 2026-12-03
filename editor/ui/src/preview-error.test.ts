import { describe, expect, it } from "vitest";
import { codeFrame, formatLocation, previewErrorReport, workspaceLocation } from "./preview-error";

describe("codeFrame", () => {
  const source = ["import React from 'react';", "", "export default function Boom() {", "  const totals = undefined;", "  return <div>{totals.count}</div>;", "}", ""].join("\n");
  const column = "  return <div>{".length + 1;

  it("numbers the surrounding lines, marks the failing one and puts a caret under its column", () => {
    expect(codeFrame(source, { line: 5, column }, 2)).toBe([
      "  3 | export default function Boom() {",
      "  4 |   const totals = undefined;",
      "> 5 |   return <div>{totals.count}</div>;",
      `    | ${" ".repeat("  return <div>{".length)}^`,
      "  6 | }",
      "  7 |",
    ].join("\n"));
  });

  it("omits the caret when the column is past the end of the line", () => {
    expect(codeFrame(source, { line: 6, column: 130 }, 0)).toBe("> 6 | }");
  });

  it("clips the excerpt at the start of the file", () => {
    expect(codeFrame(source, { line: 1 }, 1)).toBe("> 1 | import React from 'react';\n  2 |");
  });

  it("keeps tab indentation under the caret aligned", () => {
    expect(codeFrame("\tbad()", { line: 1, column: 2 }, 0)).toBe("> 1 | \tbad()\n    | \t^");
  });

  it("rejects a line outside the source", () => {
    expect(() => codeFrame(source, { line: 99 })).toThrow(/outside the 7-line source/);
  });
});

describe("workspaceLocation", () => {
  const preview = { path: "examples/quickstart/Report.tsx", page: "Report.tsx", paths: ["Report.tsx", "parts/Chart.tsx"] };

  it.each([
    ["the page itself", { file: "Report.tsx", line: 10, column: 5 }, { file: "examples/quickstart/Report.tsx", line: 10, column: 5 }],
    ["a file the page imports", { file: "parts/Chart.tsx", line: 3 }, { file: "examples/quickstart/parts/Chart.tsx", line: 3 }],
    ["a file the preview generated", { file: "layout.tsx", line: 1 }, undefined],
  ])("maps a failure in %s to its tree path", (_, location, expected) => {
    expect(workspaceLocation(location, preview)).toEqual(expected);
  });

  it("rejects a page that is not the previewed file's root-relative path", () => {
    expect(() => workspaceLocation({ file: "Report.tsx" }, { ...preview, page: "Other.tsx" })).toThrow(/not the end of its file path/);
  });
});

describe("formatLocation", () => {
  it.each([
    [{ file: "a.tsx" }, "a.tsx"],
    [{ file: "a.tsx", line: 4 }, "a.tsx:4"],
    [{ file: "a.tsx", line: 4, column: 9 }, "a.tsx:4:9"],
  ])("formats %j as %s", (location, expected) => {
    expect(formatLocation(location)).toBe(expected);
  });
});

const linkError = "/src/report.tsx:10: link: /src/report.tsx:10: import @example is outside the library set; allowed packages: react";

describe("previewErrorReport", () => {
  it("includes the full error, page, runtime build, linked checkouts and sorted dependencies", () => {
    expect(previewErrorReport({
      error: linkError,
      location: { file: "examples/report.tsx", line: 10, column: 3 },
      snippet: "> 10 | import x from '@example';\n     |   ^",
      url: "http://127.0.0.1:4000/?file=report.tsx&view=preview",
      page: "report.tsx",
      status: "error",
      runtime: "@acme/facet@1.2.3",
      runtimeOrigin: "http://127.0.0.1:4001",
      runtimeBuild: { builtAt: "2026-12-01T10:00:00Z", git: { commit: "abc1234", dirty: true } },
      links: [{ id: "l1", library: "@acme/ui", checkout: "/work/acme-ui", build: "b1" }],
      dependencies: { react: "19.0.0", "@acme/ui": "2.0.0" },
      at: new Date("2026-12-01T12:00:00Z"),
    })).toBe([
      "## Facet preview error",
      "",
      "```",
      linkError,
      "```",
      "",
      "```",
      "> 10 | import x from '@example';",
      "     |   ^",
      "```",
      "",
      "- Location: examples/report.tsx:10:3",
      "- Page: report.tsx",
      "- URL: http://127.0.0.1:4000/?file=report.tsx&view=preview",
      "- Status: error",
      "- Runtime: @acme/facet@1.2.3 (built 2026-12-01T10:00:00Z, commit abc1234 (dirty))",
      "- Runtime origin: http://127.0.0.1:4001",
      "- Time: 2026-12-01T12:00:00.000Z",
      "",
      "### Linked checkouts",
      "",
      "- @acme/ui: /work/acme-ui",
      "",
      "### Dependencies",
      "",
      "- @acme/ui@2.0.0",
      "- react@19.0.0",
      "",
    ].join("\n"));
  });

  it("omits build, links and dependency sections that are unknown", () => {
    const report = previewErrorReport({ error: "boom", url: "http://x/", page: "a.tsx", status: "connecting", runtime: "Facet default", at: new Date(0) });
    expect(report).toBe("## Facet preview error\n\n```\nboom\n```\n\n- Page: a.tsx\n- URL: http://x/\n- Status: connecting\n- Runtime: Facet default\n- Time: 1970-01-01T00:00:00.000Z\n");
  });
});
