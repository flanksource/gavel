// Shared schema machinery for the settings surface: the tab→section map, human
// labels, and the decorate/scope helpers that adapt the raw .gavel.yaml JSON
// Schema (from /api/settings/schema) for rendering. Extracted so both the page
// and its tests can import them without pulling in React.

import { rehydrateRefs } from "@flanksource/clicky-ui/components";
import type {
  JsonSchemaObject,
  JsonSchemaProperty,
} from "@flanksource/clicky-ui/components";

// A settings tab groups one or more top-level .gavel.yaml sections under a human
// label; the form for a tab is the schema scoped to just those sections.
export interface TabDef {
  id: string;
  label: string;
  sections: string[];
}

// The config tabs. `status` and `test` are folded into AI Defaults and Tests so
// every config section is reachable (they have no tab of their own but must not
// be silently uneditable).
export const TABS: TabDef[] = [
  { id: "ai", label: "AI Defaults", sections: ["ai", "status"] },
  { id: "commit", label: "Commit", sections: ["commit"] },
  { id: "pr", label: "Pull Requests", sections: ["pr"] },
  { id: "lint", label: "Linting", sections: ["lint", "secrets"] },
  { id: "tests", label: "Tests", sections: ["fixtures", "test"] },
  { id: "remote", label: "Remote runners", sections: ["remote"] },
  { id: "todos", label: "Todos", sections: ["todos", "checks"] },
  { id: "processes", label: "Processes", sections: ["procfile"] },
  { id: "hooks", label: "Hooks", sections: ["pre", "post", "ssh"] },
];

// The workspace-registration tab (project scope only) — edits the project
// record (dir/repos), not a .gavel.yaml section, so it is handled specially.
export const WORKSPACE_TAB = "workspace";

// The tag-taxonomy tab. Like WORKSPACE_TAB it is not a .gavel.yaml section —
// tag definitions are database rows — so it is rendered specially rather than
// through the schema-driven form, and it owns its own saving.
export const TAGS_TAB = "tags";

// The connections tab: the git connections in the connection catalog, which it reads and
// saves itself, like TAGS_TAB.
export const CONNECTIONS_TAB = "connections";

// Human labels for the top-level sections (used as in-form section headings) and
// for a handful of nested keys the automatic humanizer would render awkwardly.
export const SECTION_TITLES: Record<string, string> = {
  ai: "AI defaults",
  status: "Status summary",
  pr: "Pull requests",
  commit: "Commit",
  lint: "Lint rules",
  secrets: "Secret scanning",
  fixtures: "Fixture tests",
  test: "Test execution",
  remote: "Runners and offload rules",
  todos: "Todo runs",
  checks: "Post-run checks",
  procfile: "Processes",
  pre: "Pre-hooks",
  post: "Post-hooks",
  ssh: "SSH hook",
};

const FIELD_TITLES: Record<string, string> = {
  cmd: "Command",
  env: "Environment variables",
  addr: "Listen address",
  base: "Base branch",
  github: "GitHub",
  tsc: "TypeScript",
  autoRestart: "Restart policy",
  addMetadata: "Commit metadata",
  types: "Commit types",
  retry: "Retry condition",
  mem: "Memory limit",
  cpu: "CPU limit",
  gitignore: "Ignore globs",
  precommit: "Pre-commit gate",
  linkedDeps: "Linked dependencies",
  allow: "Allowlist",
};

const ACRONYMS = new Set([
  "ssh",
  "ai",
  "pr",
  "cpu",
  "id",
  "url",
  "ci",
  "yaml",
  "cel",
  "ui",
]);

// humanizeKey turns a config key (camelCase / snake / kebab) into a sentence-case
// label: "maxIterations" → "Max iterations", "prContentPrompt" → "PR content prompt".
export function humanizeKey(key: string): string {
  const words = key
    .replace(/([a-z0-9])([A-Z])/g, "$1 $2")
    .replace(/[_.-]+/g, " ")
    .trim()
    .split(/\s+/)
    .filter(Boolean);
  if (words.length === 0) return key;
  return words
    .map((w, i) => {
      const lower = w.toLowerCase();
      if (ACRONYMS.has(lower)) return lower.toUpperCase();
      return i === 0 ? lower.charAt(0).toUpperCase() + lower.slice(1) : lower;
    })
    .join(" ");
}

// PromptDescriptor mirrors prompts.Prompt from the Go registry: the embedded
// default and metadata for one overridable AI prompt, keyed by x-prompt-id.
export interface PromptDescriptor {
  id: string;
  title: string;
  description: string;
  configPath: string;
  default: string;
}

// promptIdOf returns a schema node's x-prompt-id extension, marking it an
// overridable prompt linked to a registry descriptor.
export function promptIdOf(
  node: JsonSchemaProperty | undefined
): string | undefined {
  const id = node?.["x-prompt-id"];
  return typeof id === "string" ? id : undefined;
}

export function usesPromptPicker(
  node: JsonSchemaProperty | undefined
): boolean {
  return node?.["x-prompt-picker"] === true;
}

// decorateNode walks a schema node, forcing prompt-override nodes to object type
// (so the form resolves them as a section the post-extension replaces) and
// stamping a human-readable `title` on every property that lacks one.
function decorateNode(node: JsonSchemaProperty, topLevel: boolean): void {
  if (promptIdOf(node) && node.properties) node.type = "object";
  if (node.type === "integer") node.multipleOf ??= 1;
  if (node.type === "array") {
    // Clicky otherwise moves empty arrays into an Add menu after the third list.
    node["x-hidden"] ??= false;
    if (node.items?.properties) node["x-layout"] ??= "stack";
  }
  if (node.properties) {
    for (const [key, child] of Object.entries(node.properties)) {
      if (child.title == null) {
        child.title =
          (topLevel ? SECTION_TITLES[key] : undefined) ??
          FIELD_TITLES[key] ??
          humanizeKey(key);
      }
      decorateNode(child, false);
    }
  }
  if (node.items) decorateNode(node.items, false);
  if (
    node.additionalProperties &&
    typeof node.additionalProperties === "object"
  ) {
    decorateNode(node.additionalProperties, false);
  }
  for (const key of ["oneOf", "anyOf", "allOf"] as const) {
    const subs = node[key];
    if (Array.isArray(subs))
      for (const sub of subs) decorateNode(sub as JsonSchemaProperty, false);
  }
}

// The dotted config path (e.g. "commit.gitignore") stamped onto each property
// node so extensions can recover a field's full path. The form preserves x-*
// extension keys on FieldControl.schema (the same way it carries x-prompt-id),
// so reading this off field.schema is more robust than node identity.
const SETTINGS_PATH_KEY = "x-settings-path";

function stampPaths(
  node: JsonSchemaProperty | JsonSchemaObject,
  prefix: string
): void {
  if (!node.properties) return;
  for (const [key, child] of Object.entries(node.properties)) {
    const path = prefix ? `${prefix}.${key}` : key;
    (child as Record<string, unknown>)[SETTINGS_PATH_KEY] = path;
    if (path === "procfile.autoRestart" || path === "commit.precommit.mode") {
      const choice = child.oneOf?.find(branch => branch.type === "string");
      if (choice?.enum) {
        child.type = "string";
        child.enum = choice.enum;
        delete child.oneOf;
      }
    }
    if (["checks.retry", "pr.report.command", "ssh.cmd", "ssh.test", "ssh.lint"].includes(path)) {
      child.format = "textarea";
    }
    if (path === "todos.runtimeProfile") child["x-hidden"] = true;
    stampPaths(child, path);
  }
}

// pathOf returns the dotted config path stamped on a schema node by
// decorateSchema, or undefined for the (unstamped) root.
export function pathOf(
  node: JsonSchemaProperty | undefined
): string | undefined {
  const path = node?.[SETTINGS_PATH_KEY as keyof JsonSchemaProperty];
  return typeof path === "string" ? path : undefined;
}

export function decorateSchema(schema: JsonSchemaObject): JsonSchemaObject {
  const clone: JsonSchemaObject = structuredClone(schema);
  decorateNode(clone, true);
  stampPaths(clone, "");
  return rehydrateRefs(clone);
}

const GROUPS: Record<string, Record<string, string[]>> = {
  commit: {
    "File selection": ["gitignore", "allow"],
    "Commit checks": ["precommit", "lint", "tidy", "hooks"],
  },
  pr: { "Lifecycle": ["lifecycle", "steps"] },
  todos: { "Lifecycle": ["lifecycle", "steps"] },
  lint: {
    "Linter configuration": ["linters", "runtime"],
    "Lint options": ["options"],
  },
  test: {
    "Test frameworks": ["frameworks", "runtime"],
    "Test options": ["options"],
  },
  procfile: { "Resource limits": ["cpu", "mem"] },
};

export function settingsPanels(section: string, node: JsonSchemaProperty): { title: string; node: JsonSchemaProperty }[] {
  const title = SECTION_TITLES[section] ?? humanizeKey(section);
  if (!node.properties || usesPromptPicker(node)) return [{ title, node }];

  const remaining = new Map(Object.entries(node.properties));
  const prompts = [...remaining].filter(([, field]) => promptIdOf(field)).map(([key]) => key);
  const groups = { ...GROUPS[section], "AI prompts": prompts };
  const panels = Object.entries(groups).flatMap(([name, keys]) => {
    const order = keys.filter(key => remaining.delete(key));
    if (!order.length) return [];
    const properties = Object.fromEntries(order.map(key => [key, node.properties![key]]));
    return [{ title: name, node: { type: "object" as const, properties, "x-order": order } }];
  });
  if (!remaining.size) return [{ title, node }];
  return [{ title, node: { ...node, properties: Object.fromEntries(remaining) } }, ...panels];
}
