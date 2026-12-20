import type { JsonSchemaObject } from '@flanksource/clicky-ui/components';
import { apiUrl } from './config';

type Scope = { baseUrl?: string; runId?: string };

export type FixtureFormat = 'yaml' | 'json' | 'markdown';

/** One node of a file's outline, depth-first (Go testui.FixtureEditStep). */
export interface FixtureEditStep {
  name: string;
  /** test for a step; section or table for a markdown group of steps. */
  type: string;
  kind?: string;
  /** The kind's icon name. */
  icon?: string;
  line?: number;
  depth: number;
}

/** One fixture file the editor offers, with its steps or why it does not parse (Go testui.FixtureEditFile). */
export interface FixtureEditFile {
  path: string;
  rel: string;
  root: string;
  format: FixtureFormat;
  size: number;
  mod_time: string;
  steps?: FixtureEditStep[];
  parse_error?: string;
}

export interface FixtureEditListing {
  roots: { path: string; dir: boolean }[];
  files: FixtureEditFile[];
}

export interface FixtureEditDiagnostic {
  line?: number;
  column?: number;
  path?: string;
  message: string;
}

/** A fixture file's content and its parse problems (Go testui.FixtureEditDocument). */
export interface FixtureEditDocument extends FixtureEditFile {
  content: string;
  diagnostics?: FixtureEditDiagnostic[];
}

/** The `gavel fixtures --schema` bundle, as far as the editor reads it. */
export interface FixtureSchemaBundle {
  document?: JsonSchemaObject;
  frontmatter?: JsonSchemaObject;
}

/** A save refused because the file changed on disk since the editor read it. */
export class FixtureEditConflict extends Error {}

export const FIXTURE_EDIT_MOUNT = '/api/fixtures';

async function failure(res: Response, what: string): Promise<Error> {
  const body = (await res.text()).trim();
  return new Error(`${what}: ${res.status} ${body || res.statusText}`);
}

/** The editor's files, or null when the server was not started with `--edit`. */
export async function fetchFixtureListing(scope?: Scope): Promise<FixtureEditListing | null> {
  const res = await fetch(apiUrl(FIXTURE_EDIT_MOUNT, scope));
  if (res.status === 404) return null;
  if (!res.ok) throw await failure(res, 'list fixtures');
  return res.json() as Promise<FixtureEditListing>;
}

export async function readFixture(path: string, scope?: Scope): Promise<FixtureEditDocument> {
  const res = await fetch(apiUrl(`${FIXTURE_EDIT_MOUNT}/file?${new URLSearchParams({ path })}`, scope));
  if (!res.ok) throw await failure(res, `read ${path}`);
  return res.json() as Promise<FixtureEditDocument>;
}

export async function saveFixture(
  request: { path: string; content: string; base_mod_time: string },
  scope?: Scope,
): Promise<FixtureEditDocument> {
  const res = await fetch(apiUrl(`${FIXTURE_EDIT_MOUNT}/file`, scope), {
    method: 'PUT',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify(request),
  });
  if (res.status === 409) throw new FixtureEditConflict((await res.text()).trim());
  if (!res.ok) throw await failure(res, `save ${request.path}`);
  return res.json() as Promise<FixtureEditDocument>;
}

export async function fetchFixtureSchema(scope?: Scope): Promise<FixtureSchemaBundle> {
  const res = await fetch(apiUrl(`${FIXTURE_EDIT_MOUNT}/schema`, scope));
  if (!res.ok) throw await failure(res, 'fixture schema');
  return res.json() as Promise<FixtureSchemaBundle>;
}

/**
 * The schema the editor's form edits a file with: the YAML/JSON fixture
 * document schema, or a markdown fixture's frontmatter schema.
 */
export function editorSchema(bundle: FixtureSchemaBundle | null, format: FixtureFormat): JsonSchemaObject | null {
  if (!bundle) return null;
  return (format === 'markdown' ? bundle.frontmatter : bundle.document) ?? null;
}

export interface FixtureFolder {
  key: string;
  label: string;
  files: FixtureEditFile[];
}

/** Groups files by root and folder, in listing order. */
export function fixtureFolders(files: readonly FixtureEditFile[], roots: number): FixtureFolder[] {
  const folders = new Map<string, FixtureFolder>();
  for (const file of files) {
    const slash = file.rel.lastIndexOf('/');
    const dir = slash < 0 ? '' : file.rel.slice(0, slash);
    const key = `${file.root}\u0000${dir}`;
    const rootLabel = roots > 1 ? file.root.split('/').filter(Boolean).pop() ?? file.root : '';
    const label = [rootLabel, dir].filter(Boolean).join('/') || '.';
    const folder = folders.get(key) ?? { key, label, files: [] };
    folder.files.push(file);
    folders.set(key, folder);
  }
  return [...folders.values()];
}

/** A node of the editor's fixture tree: a folder, a file, or one of a file's steps. */
export interface FixtureTreeNode {
  key: string;
  label: string;
  type: 'folder' | 'file' | 'step';
  /** An icon name the page's icon provider resolves. */
  icon: string;
  file?: FixtureEditFile;
  step?: FixtureEditStep;
  children: FixtureTreeNode[];
}

const FORMAT_ICONS: Record<FixtureFormat, string> = { markdown: 'file-text', yaml: 'file-code', json: 'file-code' };

/**
 * The fixture tree: folders holding files holding their steps, each step
 * under the markdown section it belongs to. A single unnamed folder is left
 * out, so a lone root lists its files at the top.
 */
export function fixtureTree(files: readonly FixtureEditFile[], roots: number): FixtureTreeNode[] {
  const folders = fixtureFolders(files, roots).map((folder): FixtureTreeNode => ({
    key: folder.key, label: folder.label, type: 'folder', icon: 'folder', children: folder.files.map(fileNode),
  }));
  return folders.length === 1 && folders[0]!.label === '.' ? folders[0]!.children : folders;
}

function fileNode(file: FixtureEditFile): FixtureTreeNode {
  return {
    key: file.path, label: file.rel.slice(file.rel.lastIndexOf('/') + 1), type: 'file',
    icon: file.parse_error ? 'warning-triangle' : FORMAT_ICONS[file.format], file, children: stepNodes(file),
  };
}

function stepNodes(file: FixtureEditFile): FixtureTreeNode[] {
  const roots: FixtureTreeNode[] = [];
  const open: { depth: number; node: FixtureTreeNode }[] = [];
  (file.steps ?? []).forEach((step, i) => {
    const node: FixtureTreeNode = {
      key: `${file.path}#${i}`, label: step.name, type: 'step',
      icon: step.icon ?? (step.type === 'test' ? 'file-text' : 'list-tree'), file, step, children: [],
    };
    while (open.length > 0 && open[open.length - 1]!.depth >= step.depth) open.pop();
    (open.length > 0 ? open[open.length - 1]!.node.children : roots).push(node);
    open.push({ depth: step.depth, node });
  });
  return roots;
}
