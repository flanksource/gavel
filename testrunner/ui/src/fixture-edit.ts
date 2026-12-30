import type { OptionsRequest, PickerOption } from './fixturePickers';
import type { JsonSchemaObject } from '@flanksource/clicky-ui/components';
import { apiUrl } from './config';
import type { LibraryPrompt, RuntimeCatalog } from './components/fixtureContext';
import type { Test } from './types';

type Scope = { baseUrl?: string; runId?: string };

export type FixtureFormat = 'yaml' | 'json' | 'markdown';

/** One node of a file's outline, depth-first (Go testui.FixtureEditStep). */
export interface FixtureEditStep {
  /** A typed step's id, which a rerun resumes from. */
  id?: string;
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

function send({ method, path, body }: { method: string; path: string; body: unknown }, scope?: Scope): Promise<Response> {
  return fetch(apiUrl(`${FIXTURE_EDIT_MOUNT}${path}`, scope), {
    method,
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify(body),
  });
}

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
  const res = await send({ method: 'PUT', path: '/file', body: request }, scope);
  if (res.status === 409) throw new FixtureEditConflict((await res.text()).trim());
  if (!res.ok) throw await failure(res, `save ${request.path}`);
  return res.json() as Promise<FixtureEditDocument>;
}

/** The steps and problems of text that has not been saved. */
export interface FixtureEditCheck {
  steps?: FixtureEditStep[];
  diagnostics?: FixtureEditDiagnostic[];
}

export async function checkFixture(request: { path: string; content: string }, scope?: Scope): Promise<FixtureEditCheck> {
  const res = await send({ method: 'POST', path: '/check', body: request }, scope);
  if (!res.ok) throw await failure(res, `check ${request.path}`);
  return res.json() as Promise<FixtureEditCheck>;
}

/** Evaluates CEL on gavel's engine, once per sample. */
export async function evaluateFixtureCel(request: { cel: string; rows: unknown[] }, scope?: Scope): Promise<{ results: { index: number; value?: unknown; type?: string; error?: string }[] }> {
  const res = await send({ method: 'POST', path: '/cel', body: request }, scope);
  if (!res.ok) throw await failure(res, 'evaluate CEL');
  return res.json() as Promise<{ results: { index: number; value?: unknown; type?: string; error?: string }[] }>;
}

/** What a field of a step in this fixture can be. */
export async function fetchFixtureOptions(request: OptionsRequest & { path: string }, scope?: Scope): Promise<PickerOption[]> {
  const res = await send({ method: 'POST', path: '/options', body: { ...request } }, scope);
  if (!res.ok) throw await refusal(res, 'list options');
  return res.json() as Promise<PickerOption[]>;
}

/** The library prompts an ai step of this fixture can name. */
export async function fetchFixturePrompts(path: string, scope?: Scope): Promise<LibraryPrompt[]> {
  const res = await fetch(apiUrl(`${FIXTURE_EDIT_MOUNT}/prompts?${new URLSearchParams({ path })}`, scope));
  if (!res.ok) throw await failure(res, 'list prompts');
  return res.json() as Promise<LibraryPrompt[]>;
}

export async function fetchFixtureRuntimes(scope?: Scope): Promise<RuntimeCatalog> {
  const res = await fetch(apiUrl(`${FIXTURE_EDIT_MOUNT}/runtimes`, scope));
  if (!res.ok) throw await failure(res, 'list models');
  return res.json() as Promise<RuntimeCatalog>;
}

// refusal is why a file change was refused: a 4xx body is already a sentence for the reader.
async function refusal(res: Response, what: string): Promise<Error> {
  return res.status < 500 ? new Error((await res.text()).trim()) : failure(res, what);
}

export async function createFixture(request: { root: string; rel: string; content: string }, scope?: Scope): Promise<FixtureEditDocument> {
  const res = await send({ method: 'POST', path: '/file', body: request }, scope);
  if (!res.ok) throw await refusal(res, `create ${request.rel}`);
  return res.json() as Promise<FixtureEditDocument>;
}

export async function renameFixture(request: { path: string; rel: string; base_mod_time: string }, scope?: Scope): Promise<FixtureEditDocument> {
  const res = await send({ method: 'POST', path: '/rename', body: request }, scope);
  if (!res.ok) throw await refusal(res, `rename ${request.path}`);
  return res.json() as Promise<FixtureEditDocument>;
}

export async function deleteFixture(request: { path: string; base_mod_time: string }, scope?: Scope): Promise<void> {
  const res = await send({ method: 'DELETE', path: '/file', body: request }, scope);
  if (!res.ok) throw await refusal(res, `delete ${request.path}`);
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

/** What the page asks before it drops a file's unsaved edits. */
export const discardMessage = (rel: string) => `Discard unsaved changes to ${rel}?`;

/** What names a step in the editor's URL: its id, or its 1-based place in the file's outline. */
export function stepKey(steps: readonly FixtureEditStep[], index: number): string {
  return steps[index]?.id || String(index + 1);
}

export function findStep(steps: readonly FixtureEditStep[], key: string): number {
  const byId = steps.findIndex(step => step.id === key);
  if (byId >= 0) return byId;
  const index = /^\d+$/.test(key) ? Number(key) - 1 : -1;
  return index < steps.length ? index : -1;
}

/**
 * An outline entry's place in a YAML or JSON document's `steps:`, or -1 when it
 * is not one of them: a monitor, or a step of a file with several documents.
 */
export function documentStep(steps: readonly FixtureEditStep[], index: number): number {
  const isStep = (step: FixtureEditStep) => step.type === 'test' && step.depth === 0;
  if (!steps[index] || !isStep(steps[index])) return -1;
  return steps.slice(0, index).filter(isStep).length;
}

export function resultFile(node: Test): string {
  if (!node.file || node.file.startsWith('/') || !node.work_dir) return node.file ?? '';
  return `${node.work_dir.replace(/\/$/, '')}/${node.file.replace(/^\.\//, '')}`;
}

/** The editor's file a fixture step ran from, when the editor offers it. */
export function editableFixture(listing: FixtureEditListing | null, node: Test): FixtureEditFile | undefined {
  if (!listing || node.framework !== 'fixture' || !node.file) return undefined;
  const path = resultFile(node);
  return listing.files.find(file => file.path === path);
}

/** Whether the run on screen holds results of this file for a rerun to resume from. */
export function hasFixtureResults(tests: readonly Test[], path: string): boolean {
  return tests.some(test => (test.framework === 'fixture' && test.detail != null && resultFile(test) === path) || hasFixtureResults(test.children ?? [], path));
}

/** The results of this file's steps, from the run on screen. */
export function fixtureResults(tests: readonly Test[], path: string): Test[] {
  return tests.flatMap(test => (test.framework === 'fixture' && resultFile(test) === path ? [test] : fixtureResults(test.children ?? [], path)));
}

/** What a new fixture starts from: one step that runs and passes. */
export function newFixtureContent(rel: string): string {
  if (/\.md$/i.test(rel)) return '# New fixture\n\n### command: say hello\n\n```bash\necho hello\n```\n';
  if (/\.json$/i.test(rel)) return `${JSON.stringify({ kind: 'Fixture', steps: [{ id: 'hello', name: 'say hello', exec: 'echo hello' }] }, null, 2)}\n`;
  return 'kind: Fixture\nsteps:\n  - id: hello\n    name: say hello\n    exec: echo hello\n';
}

/** A free name beside a file: checks.fixture.yaml, checks-copy.fixture.yaml, checks-copy-2.fixture.yaml. */
export function copyName(file: Pick<FixtureEditFile, 'rel' | 'root'>, files: readonly Pick<FixtureEditFile, 'rel' | 'root'>[]): string {
  const [, stem = file.rel, suffix = ''] = /^(.*?)(\.fixture\.[^.]+)$/i.exec(file.rel) ?? [];
  const taken = new Set(files.filter(f => f.root === file.root).map(f => f.rel));
  for (let n = 1; ; n++) {
    const rel = `${stem}-copy${n > 1 ? `-${n}` : ''}${suffix}`;
    if (!taken.has(rel)) return rel;
  }
}
