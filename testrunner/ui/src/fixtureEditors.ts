import type { JsonSchemaObject, JsonSchemaProperty } from '@flanksource/clicky-ui/components';
import { withChoices } from './fixtureChoice';
import { numberRange } from './fixtureNumbers';
import { PICKERS } from './fixturePickers';
import { withValuePicker } from './fixtureValue';
import { DEFAULT_KEY, mapSchema, withoutDefaults } from './schemaDefaults';
import type { Test } from './types';

type Values = Record<string, unknown>;

export const ENV_FORMAT = 'fixture-env';
export const TEXT_MAP_FORMAT = 'fixture-text-map';
export const ENV_VARS_FORMAT = 'fixture-env-vars';
export const PROMPT_FORMAT = 'fixture-prompt';
export const CONNECTIONS_FORMAT = 'fixture-connections';
/** Settings behind a switch, and a value that is either set or not. */
export const SECTION_FORMAT = 'fixture-section';
export const FLAG_FORMAT = 'fixture-flag';
export const OPTIONAL_FORMAT = 'fixture-optional';
export const CRITERIA_FORMAT = 'fixture-criteria';
export const COMMANDS_FORMAT = 'fixture-commands';
export const QUESTIONS_FORMAT = 'fixture-questions';
export const ACTION_FORMAT = 'fixture-pr-action';
export const PR_URL_FORMAT = 'fixture-pr-url';
export const DATA_FORMAT = 'fixture-data';
export const PICKER_FORMAT = 'fixture-picker';
export const OPERATION_PARAMS_FORMAT = 'fixture-operation-params';
export const RANGE_FORMAT = 'fixture-range';
export const SINCE_FORMAT = 'fixture-since';
export const SERVICES_FORMAT = 'fixture-services';
export const RECORDS_FORMAT = 'fixture-records';
/** A switch that is on unless the file turns it off. */
export const ON_FORMAT = 'fixture-on';
/** The format of every CEL field in the fixture schema. */
export const CEL_FORMAT = 'cel';

// What most steps and documents leave out.
const SECTIONS = ['retry', 'wait', 'backoff', 'defaults', 'group', 'runtime', 'connection', 'migrations'];

/** The one value an enum has besides none. */
export function flagValue(schema: JsonSchemaProperty): string | undefined {
  const values = (schema.enum ?? []).filter(value => value !== '');
  return schema.type === 'string' && values.length === 1 ? String(values[0]) : undefined;
}

// A service entry with the definitions it refers to in place, and its maps of text marked as such.
function serviceSchema(entry: JsonSchemaProperty, definitions: Record<string, JsonSchemaProperty>): JsonSchemaProperty {
  return mapSchema(entry, node => {
    const target = typeof node.$ref === 'string' ? node.$ref.replace('#/definitions/', '') : undefined;
    return target && definitions[target] ? { ...definitions[target], ...node, $ref: undefined, ...(target === 'stringMap' ? { format: TEXT_MAP_FORMAT } : {}) } : node;
  });
}

// The fields of one kind of step with an editor of their own, for the kind its other fields give away.
const KIND_FORMATS: { has: string[]; formats: Record<string, string> }[] = [
  { has: ['page', 'schema'], formats: { page: OPTIONAL_FORMAT, runtime: OPTIONAL_FORMAT, schema: QUESTIONS_FORMAT } },
  { has: ['criteria', 'checklist'], formats: { criteria: CRITERIA_FORMAT, checklist: CRITERIA_FORMAT } },
  { has: ['commands', 'session'], formats: { commands: COMMANDS_FORMAT } },
  { has: ['action', 'headSha'], formats: { action: ACTION_FORMAT, url: PR_URL_FORMAT } },
];

/** Marks the fields of a step of this kind whose values the page's server can list. */
export function withPickers(schema: JsonSchemaObject, kind: string): JsonSchemaObject {
  const properties = Object.fromEntries(Object.entries(schema.properties ?? {}).map(([name, field]) => {
    if (kind === 'telltale' && name === 'params') return [name, { ...field, format: OPERATION_PARAMS_FORMAT }];
    return [name, PICKERS[`${kind}.${name}`] ? { ...field, format: PICKER_FORMAT, 'x-picker': `${kind}.${name}` } : field];
  }));
  return { ...schema, properties };
}

const picker = (field: JsonSchemaProperty, id: string): JsonSchemaProperty => ({ ...field, format: PICKER_FORMAT, 'x-picker': id });

// A hook names its kind, one the document declares, and the steps it wraps.
function hookPickers(hook: Record<string, JsonSchemaProperty>): Record<string, JsonSchemaProperty> {
  const on = hook.on!.properties!;
  return {
    ...hook, ...(hook.enabled ? { enabled: { ...hook.enabled, format: ON_FORMAT } } : {}), kind: picker(hook.kind!, 'hook.kind'), name: picker(hook.name!, 'hook.name'),
    on: { ...hook.on!, properties: { ...on, kinds: picker(on.kinds!, 'hook.kinds'), steps: picker(on.steps!, 'hook.steps') } },
  };
}

const usesConnections = (node: JsonSchemaProperty) =>
  node.type === 'array' && (node.items?.oneOf ?? []).some(branch => branch.properties?.connection && branch.properties.mode);

/** Marks the fields that have an editor of their own: variables, the connections given to a step, and values given more than one way. */
export function withFixtureEditors<T extends JsonSchemaProperty>(schema: T): T {
  return withChoices(withValuePicker(mapSchema(schema, node => {
    if (node.type === 'boolean' && node[DEFAULT_KEY] === true) return { ...node, format: ON_FORMAT };
    if (!node.properties) return node;
    const { env, envVars, connections, prompt, export: exported } = node.properties;
    const properties = { ...node.properties };
    for (const [name, field] of Object.entries(properties)) {
      const range = numberRange(name, field);
      if (range) properties[name] = { ...field, format: RANGE_FORMAT, 'x-range': range };
    }
    if (properties.cwd && properties['work-dir'] && properties['changed-files']) {
      properties.cwd = { ...properties.cwd, title: 'Working directory', examples: ['The root of the repository'] };
      properties['work-dir'] = { ...properties['work-dir'], description: 'Where the step runs and its paths start. A relative one starts from the folder gavel is run in.' };
    }
    if (properties.kind && properties.name && properties.on?.properties?.kinds && properties.on.properties.steps) Object.assign(properties, hookPickers(properties));
    if (properties.since && properties['changed-files']) properties.since = { ...properties.since, format: SINCE_FORMAT, 'x-picker': 'since' };
    for (const name of SECTIONS) if (properties[name]?.properties) properties[name] = { ...properties[name], format: SECTION_FORMAT };
    for (const { has, formats } of KIND_FORMATS) {
      if (has.every(name => properties[name])) for (const [name, format] of Object.entries(formats)) if (properties[name]) properties[name] = { ...properties[name], format };
    }
    if (properties.data && properties.template) properties.data = { ...properties.data, format: DATA_FORMAT };
    const readiness = properties.readiness?.oneOf?.find(branch => branch.properties && !branch.properties.$cel);
    if (readiness) properties.readiness = { ...readiness, format: SECTION_FORMAT };
    const service = (node.definitions as Values | undefined)?.entry;
    if (properties.services && service) properties.services = { ...properties.services, format: SERVICES_FORMAT, 'x-service': serviceSchema(service as JsonSchemaProperty, node.definitions as Record<string, JsonSchemaProperty>) };
    if (properties.terminal && flagValue(properties.terminal)) properties.terminal = { ...properties.terminal, format: FLAG_FORMAT };
    if (properties.records?.properties?.format?.const === 'ndjson') properties.records = { ...properties.records, format: RECORDS_FORMAT };
    if (env?.type === 'object') properties.env = { ...env, format: ENV_FORMAT };
    if (exported?.type === 'object') properties.export = { ...exported, format: TEXT_MAP_FORMAT };
    if (prompt?.oneOf?.some(branch => branch.properties?.name && branch.properties.args)) properties.prompt = { ...prompt, format: PROMPT_FORMAT };
    if (envVars?.type === 'array') properties.envVars = { ...envVars, format: ENV_VARS_FORMAT };
    if (connections && usesConnections(connections)) properties.connections = { ...connections, format: CONNECTIONS_FORMAT };
    if (connections?.oneOf?.some(usesConnections)) {
      properties.connections = { ...connections, oneOf: connections.oneOf.map(branch => (usesConnections(branch) ? { ...branch, format: CONNECTIONS_FORMAT } : branch)) };
    }
    return { ...node, properties };
  }) as T));
}

/** What a step of the last run gave, which its CEL can be tried on. */
export interface StepResult {
  id?: string;
  name: string;
  outputs: Values;
  exports: Values;
}

const asValues = (value: unknown): Values => (value !== null && typeof value === 'object' && !Array.isArray(value) ? value as Values : {});

/** The results of a fixture file's steps, in the order they ran. */
export function stepResults(tests: readonly Test[], isFile: (test: Test) => boolean): StepResult[] {
  return tests.flatMap(test => {
    const detail = asValues(test.detail);
    const step = asValues(detail.step);
    if (test.framework === 'fixture' && detail.outputs && isFile(test)) {
      const exports = Object.fromEntries(Object.entries(asValues(detail.exports)).map(([name, item]) => [name, asValues(item).value ?? item]));
      return [{ ...(typeof step.id === 'string' ? { id: step.id } : {}), name: test.name, outputs: asValues(detail.outputs), exports }];
    }
    return stepResults(test.children ?? [], isFile);
  });
}

// What a command's outputs look like before it has run.
const NOT_RUN: Values = { stdout: '', stderr: '', exitCode: 0 };
const COMMANDS = ['exec', 'go'];

/**
 * The variables a step's CEL sees, from the last run: earlier steps' outputs by
 * id, its own unless the expression runs before it does, `env` and `steps`. A
 * step that ran once per item gives a sample for each.
 */
export function celSamples({ results, document, step, kind, before }: {
  results: readonly StepResult[]; document: Values; step: Values; kind: string; before: boolean;
}): Values[] {
  const at = results.findIndex(result => (step.id ? result.id === step.id : result.name === step.name));
  const earlier = at < 0 ? results : results.slice(0, at);
  const steps = Object.fromEntries(earlier.flatMap(result => (result.id ? [[result.id, result.outputs]] : [])));
  const env = Object.fromEntries(Object.entries({ ...asValues(document.env), ...Object.assign({}, ...earlier.map(result => result.exports)), ...asValues(step.env) })
    .map(([name, value]) => [name, String(value)]));
  const sample = (own: Values): Values => ({ ...steps, ...own, outputs: own, env, steps });
  if (before) return [sample({})];
  const own = results[at]?.outputs ?? (COMMANDS.includes(kind) ? NOT_RUN : {});
  if (step.foreach && Array.isArray(own.items) && own.items.length > 0) return own.items.map((item, index) => ({ ...sample(asValues(item)), index }));
  return [sample(own)];
}

/** The names a fixture's own `connections:` declares. */
export function declaredConnections(document: Values): string[] {
  return Array.isArray(document.connections)
    ? document.connections.filter((item): item is string => typeof item === 'string')
    : Object.keys(asValues(document.connections));
}

export type ConnectionUse = { name: string; cel: boolean; settings: Values };

/** Reads an entry of `connections:`: a name, `{$cel}`, or an object holding either beside its settings. */
export function parseConnection(entry: unknown): ConnectionUse {
  const { connection, ...settings } = typeof entry === 'string' || '$cel' in asValues(entry) ? { connection: entry } : asValues(entry);
  const cel = asValues(connection).$cel;
  return { name: String(cel ?? connection ?? ''), cel: cel !== undefined, settings };
}

/** Writes the shortest form that holds the entry. */
export function formatConnection({ name, cel, settings }: ConnectionUse): unknown {
  const connection = cel ? { $cel: name } : name;
  const kept = Object.fromEntries(Object.entries(settings).filter(([, value]) => value !== undefined && value !== ''));
  return Object.keys(kept).length > 0 ? { connection, ...kept } : connection;
}

/** The form of a prompt's inputs. Of the pickers its schema asks for, only connections have a server here; the rest take text. */
export function promptArgsSchema(input: JsonSchemaObject): JsonSchemaObject {
  return mapSchema({ ...withoutDefaults(input), title: '', description: '' }, node => {
    const { 'x-clicky-lookup': lookup, ...rest } = node;
    return lookup === undefined || lookup.url === '/api/v1/connection' ? node : rest;
  }) as JsonSchemaObject;
}

/** The names a prompt's structured reply has. */
export const replyFields = (output: JsonSchemaObject | undefined): string[] => Object.keys(output?.properties ?? {});

/** A step's runtime as captain's spec: its `spec`, or its `model` alone. */
export function readRuntime(step: Values): Values {
  const spec = asValues(step.spec);
  if (typeof step.model !== 'string' || !step.model) return spec;
  const [, mode, name] = /^(api|agent|cli|cmux):(.+)$/.exec(step.model) ?? [];
  return { ...spec, model: name ?? step.model, ...(mode ? { mode } : {}) };
}

/**
 * Writes a runtime as briefly as it can be: `model` when that is all it sets,
 * which keeps the project's other settings, else `spec`, which replaces them.
 */
export function writeRuntime(step: Values, runtime: Values, hasModel: boolean): Values {
  const { model: _model, spec: _spec, ...rest } = step;
  const keys = Object.keys(runtime);
  if (keys.length === 0) return rest;
  if (hasModel && typeof runtime.model === 'string' && keys.every(key => key === 'model' || key === 'mode')) {
    return { ...rest, model: runtime.mode && !runtime.model.includes(':') ? `${String(runtime.mode)}:${runtime.model}` : runtime.model };
  }
  return { ...rest, spec: runtime };
}
