import type { PageLocation } from "@flanksource/facet/browser-preview";
import type { RuntimeLink } from "./preview-links";
import type { RuntimeBuild } from "./preview-timing";

/** A 1-based position in a workspace file, named by its path in the file tree. */
export type SourceLocation = { file: string; line?: number | undefined; column?: number | undefined };

/**
 * The workspace location of a runtime failure in the preview's own files.
 * `path` is the previewed file's tree path and `page` its path relative to the
 * preview root; `paths` are the root's source files. A failure in a file the
 * preview generated (its layout, header, footer) has no workspace location.
 */
export function workspaceLocation(location: PageLocation, preview: { path: string; page: string; paths: readonly string[] }): SourceLocation | undefined {
  if (!preview.path.endsWith(preview.page)) throw new Error(`preview page ${preview.page} is not the end of its file path ${preview.path}`);
  if (location.file !== preview.page && !preview.paths.includes(location.file)) return undefined;
  return { ...location, file: preview.path.slice(0, preview.path.length - preview.page.length) + location.file };
}

export const formatLocation = (location: SourceLocation): string =>
  `${location.file}${location.line ? `:${location.line}` : ""}${location.line && location.column ? `:${location.column}` : ""}`;

/**
 * A react-dev-overlay style excerpt of `source` around `line`: numbered lines,
 * the failing one marked `>`, and a `^` under `column` when it falls on that line.
 */
export function codeFrame(source: string, at: { line: number; column?: number | undefined }, context = 3): string {
  const lines = source.split("\n");
  if (at.line < 1 || at.line > lines.length) throw new Error(`line ${at.line} is outside the ${lines.length}-line source`);
  const first = Math.max(1, at.line - context);
  const last = Math.min(lines.length, at.line + context);
  const width = String(last).length;
  const frame: string[] = [];
  for (let number = first; number <= last; number++) {
    const text = lines[number - 1]!;
    frame.push(`${number === at.line ? ">" : " "} ${String(number).padStart(width)} | ${text}`.trimEnd());
    if (number === at.line && at.column && at.column <= text.length + 1) {
      frame.push(`  ${" ".repeat(width)} | ${text.slice(0, at.column - 1).replace(/[^\t]/g, " ")}^`);
    }
  }
  return frame.join("\n");
}

export type PreviewErrorContext = {
  error: string;
  location?: SourceLocation | undefined;
  /** The {@link codeFrame} of the failing source, when it was loaded. */
  snippet?: string | undefined;
  url: string;
  page: string;
  status: string;
  runtime: string;
  runtimeOrigin?: string | undefined;
  runtimeBuild?: RuntimeBuild | undefined;
  links?: RuntimeLink[] | undefined;
  dependencies?: Record<string, string> | undefined;
  at: Date;
};

/** A self-contained Markdown report of a preview failure, for pasting into an issue or agent session. */
export function previewErrorReport(context: PreviewErrorContext): string {
  const git = context.runtimeBuild?.git;
  const build = [
    context.runtimeBuild?.builtAt && `built ${context.runtimeBuild.builtAt}`,
    git?.commit && `commit ${git.commit}${git.dirty ? " (dirty)" : ""}`,
  ].filter(Boolean).join(", ");
  const lines = [
    "## Facet preview error",
    "",
    "```",
    context.error,
    "```",
    "",
    ...(context.snippet ? ["```", context.snippet, "```", ""] : []),
    ...(context.location ? [`- Location: ${formatLocation(context.location)}`] : []),
    `- Page: ${context.page}`,
    `- URL: ${context.url}`,
    `- Status: ${context.status}`,
    `- Runtime: ${context.runtime}${build ? ` (${build})` : ""}`,
    ...(context.runtimeOrigin ? [`- Runtime origin: ${context.runtimeOrigin}`] : []),
    `- Time: ${context.at.toISOString()}`,
  ];
  if (context.links?.length) {
    lines.push("", "### Linked checkouts", "", ...context.links.map((link) => `- ${link.library}: ${link.checkout}`));
  }
  const dependencies = Object.entries(context.dependencies ?? {}).sort(([a], [b]) => a.localeCompare(b));
  if (dependencies.length) {
    lines.push("", "### Dependencies", "", ...dependencies.map(([name, version]) => `- ${name}@${version}`));
  }
  return `${lines.join("\n")}\n`;
}
