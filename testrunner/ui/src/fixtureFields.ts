import type { JsonSchemaObject, JsonSchemaProperty } from '@flanksource/clicky-ui/components';

export interface FieldTab {
  id: string;
  label: string;
  /** The tab's fields, in order. The first tab also takes every field no tab names. */
  fields: string[];
  /** The fields usually written, shown first; its others go at the bottom. */
  primary: string[];
}

export interface FieldTabView {
  id: string;
  label: string;
  fields: string[];
  /** How many of its fields the value sets. */
  set: number;
}

type Values = Record<string, unknown>;

// Flags the gavel test and lint commands share with every CLI command: how to
// print, log and serve a report, and which machine or model runs the command.
// A fixture reads results, not reports, and has its own fields for the rest, so
// the form shows one only where the file already sets it.
const COMMAND_FLAGS = [
  'csv', 'format', 'html', 'json', 'llm', 'markdown', 'markdown-shields', 'pdf', 'pretty', 'table', 'tree', 'yaml', 'filter', 'dump-schema',
  'json-logs', 'log-level', 'loglevel', 'log-to-stderr', 'report-caller', 'no-color', 'no-progress', 'timings', 'otel-collector', 'process-facets',
  'dev', 'ui-listener-fd', 'ui-token', 'interactive', 'dry-run', 'prepare', 'properties', 'db-url', 'graceful-timeout', 'max-retries', 'retry-delay',
  'remote', 'no-remote', 'access', 'api-url', 'fallback', 'mode', 'perms', 'resume-fallback', 'sandbox', 'failed', 'pr', 'nodes',
  'annotations', 'check-name', 'check-url', 'github-checks', 'max-annotations', 'max-findings', 'max-message-length', 'max-per-file',
  'uir-binary', 'uir-export', 'uir-input-context', 'uir-skip', 'uir-test-coverage',
  // The command's own way to name the step's cwd.
  'work-dir',
];
const HIDDEN: Record<string, string[]> = {
  test: COMMAND_FLAGS,
  lint: COMMAND_FLAGS,
  // Chrome is the only engine.
  browser: ['engine'],
  // Another name for criteria.
  ai: ['checklist'],
};
// How a step looks in the run's tree, not what it does.
const COSMETIC = ['icon'];

// A field that only means something once another is set is offered then.
const NEEDS: Record<string, string> = { concurrency: 'foreach', override: 'export', sync: 'runsOn', input: 'terminal', 'fixture-files': 'fixtures' };
// A field that cannot be set beside another is not offered while that one is.
const INSTEAD: Record<string, string> = { cwd: 'work-dir' };

export const DOCUMENT_TABS: FieldTab[] = [
  { id: 'steps', label: 'Steps', fields: ['name', 'steps', 'defaults'], primary: ['steps'] },
  { id: 'git', label: 'Setup', fields: ['setup'], primary: ['setup'] },
  { id: 'environment', label: 'Environment', fields: ['env', 'params', 'cwd', 'connections', 'records', 'runsOn'], primary: ['env', 'params'] },
  { id: 'flow', label: 'Flow', fields: ['id', 'needs', 'if', 'outputs', 'group', 'include', 'hooks', 'kind'], primary: ['id', 'needs', 'if'] },
  { id: 'traces', label: 'Traces', fields: ['traces', 'goProfiles', 'monitors'], primary: ['traces'] },
];

// `setup:` besides its checkout, which has an editor of its own.
export const PREPARE_TAB: FieldTab[] = [{ id: 'prepare', label: 'Setup', fields: ['cwd', 'dotenv', 'envVars', 'connections', 'baseDir'], primary: ['cwd', 'dotenv'] }];

// A Markdown file's steps are its body, so its frontmatter leads with the commands around them.
export const FRONTMATTER_TABS: FieldTab[] = [
  { id: 'fixture', label: 'Fixture', fields: ['name', 'build', 'daemon', 'exec', 'args', 'files'], primary: ['build', 'daemon', 'exec', 'args'] },
  ...DOCUMENT_TABS.slice(1),
];

// What each kind of step cannot do without, or is usually written with. Its
// others follow: alternatives, tuning and where its server is.
const KIND_FIELDS: Record<string, string[]> = {
  exec: ['exec', 'script', 'args'],
  eval: ['eval', 'value'],
  test: ['cwd', 'work-dir', 'paths', 'framework', 'focus'],
  lint: ['cwd', 'work-dir', 'linters', 'files'],
  ai: ['prompt', 'criteria', 'checklist'],
  query: ['connection', 'query'],
  services: ['services'],
  go: ['run', 'args'],
  form: ['title', 'description', 'schema', 'page', 'runtime'],
  facet: ['template', 'data', 'mode', 'runtime', 'formats'],
  browser: ['headless', 'profile'],
  'agent-browser': ['commands'],
  playwright: ['file', 'script', 'url'],
  pull_request: ['action', 'url'],
  todo: ['ref', 'create'],
  todo_prompt: ['todo', 'step'],
  telltale: ['agent', 'operation', 'params', 'capture', 'duration'],
  http: ['connection', 'url', 'method', 'headers', 'body'],
  notification: ['connection', 'title', 'message'],
};
// A kind not listed above shows its own fields when it has no more than these.
const FEW_FIELDS = 8;

const SELECTION: FieldTab = {
  id: 'selection', label: 'Selection',
  fields: ['changed', 'since', 'changed-files', 'ignore', 'exclude', 'generated', 'recursive', 'tags', 'fixtures', 'fixture-files', 'baseline', 'cache', 'no-lint-cache', 'ref', 'cell', 'shard', 'no-matrix'],
  primary: ['changed', 'since'],
};
const REPORT: FieldTab = { id: 'report', label: 'Report', fields: ['show-passed', 'show-failed', 'show-stdout', 'show-stderr'], primary: ['show-passed', 'show-failed'] };

const STEP_TABS: FieldTab[] = [
  { id: 'checks', label: 'Checks', fields: ['cel', 'exitCode', 'stdout', 'stderr', 'findings'], primary: [] },
  { id: 'flow', label: 'Flow', fields: ['if', 'timeout', 'test-timeout', 'foreach', 'concurrency', 'max-concurrent', 'retry', 'wait', 'continueOnError', 'background', 'cleanup', 'runtime', 'hooks'], primary: ['if', 'timeout'] },
  { id: 'environment', label: 'Environment', fields: ['cwd', 'env', 'runsOn', 'sync', 'connections'], primary: ['cwd', 'env', 'runsOn'] },
  { id: 'outputs', label: 'Outputs', fields: ['export', 'override', 'records'], primary: ['export'] },
  { id: 'traces', label: 'Traces', fields: ['traces', 'goProfiles', 'monitors'], primary: ['traces'] },
];

/**
 * A test or lint step sets its processes' variables under `runtime`, beside
 * their limits. The form shows them as `env`, where every other step has them.
 */
export function liftRuntimeEnv(schema: JsonSchemaObject): JsonSchemaObject {
  const { runtime, ...properties } = schema.properties ?? {};
  if (!runtime?.properties?.env || properties.env) return schema;
  const { env, ...limits } = runtime.properties;
  return { ...schema, properties: { ...properties, env, runtime: { ...runtime, title: 'limits', description: 'What each of its processes may use.', properties: limits } } };
}

const held = (value: unknown): Values => (value ?? {}) as Values;
const unlessEmpty = (key: string, value: unknown): Values => (value !== undefined && Object.keys(held(value)).length > 0 ? { [key]: value } : {});

export function readRuntimeEnv({ runtime, ...step }: Values): Values {
  const { env, ...limits } = held(runtime);
  return { ...step, ...unlessEmpty('env', env), ...unlessEmpty('runtime', limits) };
}

export function writeRuntimeEnv({ env, runtime, ...step }: Values): Values {
  return { ...step, ...unlessEmpty('runtime', { ...held(runtime), ...unlessEmpty('env', env) }) };
}

/** The tabs of one kind of step: what it runs first, then what every kind shares. */
export function stepTabs(kind: string, schema: JsonSchemaObject): FieldTab[] {
  const shared = kind === 'test' || kind === 'lint' ? [SELECTION, ...STEP_TABS, REPORT] : STEP_TABS;
  const elsewhere = new Set([...shared.flatMap(tab => tab.fields), ...hiddenFields(kind), 'kind', 'name', 'id']);
  const own = Object.keys(schema.properties ?? {}).filter(key => !elsewhere.has(key));
  const lead = KIND_FIELDS[kind] ?? (own.length <= FEW_FIELDS ? own : schema.required ?? []);
  return [{ id: 'step', label: 'Step', fields: ['name', 'id', ...lead], primary: ['name', 'id', ...lead] }, ...shared.map(tab => ({ ...tab, fields: tab.fields.filter(key => !lead.includes(key)) }))];
}

/** The kind's fields the form leaves to Source unless the file sets them. */
export const hiddenFields = (kind: string): readonly string[] => [...COSMETIC, ...(HIDDEN[kind] ?? [])];

/** The fields of each tab: the ones usually written first, the rest at the bottom. */
export function fieldTabViews({ tabs, schema, value, hidden = [] }: {
  tabs: readonly FieldTab[]; schema: JsonSchemaObject; value: Values; hidden?: readonly string[];
}): FieldTabView[] {
  const properties = schema.properties ?? {};
  // A const says which schema this is; it is not a field to fill in.
  const keys = Object.keys(properties).filter(key => properties[key]!.const === undefined && properties[key]!['x-hidden'] !== true
    && (value[key] !== undefined || !(hidden.includes(key) || value[INSTEAD[key] ?? ''] !== undefined)));
  const claimed = new Set(tabs.flatMap(tab => tab.fields));
  return tabs.map((tab, i) => {
    const own = [...tab.fields.filter(key => keys.includes(key)), ...(i === 0 ? keys.filter(key => !claimed.has(key)) : [])];
    const usable = own.filter(key => NEEDS[key] === undefined || value[NEEDS[key]!] !== undefined || value[key] !== undefined);
    const fields = [...usable.filter(key => tab.primary.includes(key)), ...usable.filter(key => !tab.primary.includes(key))];
    return { id: tab.id, label: tab.label, fields, set: fields.filter(key => value[key] !== undefined).length };
  }).filter(view => view.fields.length > 0);
}

/** The step's kind: `kind`, or what a step without one runs as. */
export function stepKind(step: Values): string {
  if (typeof step.kind === 'string' && step.kind) return step.kind;
  return step.eval !== undefined || step.value !== undefined ? 'eval' : 'exec';
}

const branchKind = (branch: JsonSchemaProperty): string => {
  const kind = branch.properties?.kind?.const;
  return typeof kind === 'string' ? kind : branch.title ?? '';
};

/** Each kind's schema, from the `oneOf` of the document's steps. */
export function stepKinds(items: JsonSchemaProperty | undefined): Map<string, JsonSchemaObject> {
  return new Map((items?.oneOf ?? []).map(branch => [branchKind(branch), branch as JsonSchemaObject]));
}

/** The step as another kind, keeping the fields both kinds have. */
export function changeStepKind({ step, kind, schema }: { step: Values; kind: string; schema: JsonSchemaObject }): Values {
  const kept = Object.entries(step).filter(([key]) => key !== 'kind' && schema.properties?.[key] !== undefined);
  return { ...(kind === 'exec' ? {} : { kind }), ...Object.fromEntries(kept) };
}
