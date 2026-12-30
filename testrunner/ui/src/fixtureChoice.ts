import type { JsonSchemaProperty } from '@flanksource/clicky-ui/components';
import { DEFAULT_KEY, mapSchema } from './schemaDefaults';

/** A value that is one of a few names, or an object with more to set. */
export interface Choice {
  options: string[];
  /** Left out where the names are all there is. */
  object?: JsonSchemaProperty;
  /** The object's own field for the same names; without one, the object is a choice beside them. */
  key?: string;
  /** What the object means when it leaves key out. */
  fallback?: string;
}

type Values = Record<string, unknown>;

export const CHOICE_FORMAT = 'fixture-choice';
const CHOICE_KEY = 'x-choice';
const MOST = 6;

const names = (branch: JsonSchemaProperty): string[] => {
  const held = branch.enum ?? [];
  return held.length > 0 && held.length <= MOST && held.every(item => typeof item === 'string' && item !== '') ? held as string[] : [];
};

function choiceOf(branches: JsonSchemaProperty[]): Choice | undefined {
  if (branches.length !== 2) return undefined;
  const named = branches.find(branch => names(branch).length > 0);
  const object = branches.find(branch => branch !== named && branch.properties);
  if (!named || !object) return undefined;
  const options = names(named);
  const same = Object.entries(object.properties!).find(([, field]) => names(field).join() === options.join());
  if (!same) return { options, object };
  const { [same[0]]: _same, ...properties } = object.properties!;
  const { anyOf: _anyOf, required, ...rest } = object;
  const fallback = same[1][DEFAULT_KEY];
  return {
    options, key: same[0], ...(typeof fallback === 'string' ? { fallback } : {}),
    object: { ...rest, properties, ...(required ? { required: required.filter(name => name !== same[0]) } : {}) },
  };
}

/** Marks each value that is a name or an object, so that its names are the segments. */
export function withChoices<T extends JsonSchemaProperty>(schema: T): T {
  const defs = (schema.$defs ?? {}) as Record<string, JsonSchemaProperty>;
  const resolve = (branch: JsonSchemaProperty) => (typeof branch.$ref === 'string' ? defs[branch.$ref.replace('#/$defs/', '')] ?? branch : branch);
  return mapSchema(schema, node => {
    const branches = (node.oneOf ?? node.anyOf ?? []).map(resolve);
    const choice = node.format ? undefined : choiceOf(branches);
    // An expression is no choice beside the names: the form's icon switches to it.
    if (choice && !choice.key && choice.object?.properties?.$cel) {
      return { ...node, oneOf: branches.map(branch => (branch.properties ? branch : { ...branch, format: CHOICE_FORMAT, [CHOICE_KEY]: { options: choice.options } })) };
    }
    return choice ? { ...node, format: CHOICE_FORMAT, [CHOICE_KEY]: choice } : node;
  }) as T;
}

export const choice = (schema: JsonSchemaProperty): Choice => schema[CHOICE_KEY] as Choice;

const asObject = (value: unknown): Values | undefined => (value !== null && typeof value === 'object' ? value as Values : undefined);

/** The name a value stands for, and what else it sets. */
export function readChoice({ key, fallback }: Choice, value: unknown): { name?: string; settings: Values } {
  const object = asObject(value);
  if (!object) return { ...(typeof value === 'string' ? { name: value } : {}), settings: {} };
  if (!key) return { settings: object };
  const { [key]: own, ...settings } = object;
  const name = own ?? fallback;
  return { ...(typeof name === 'string' ? { name } : {}), settings };
}

/** The name alone where nothing else is set, else the object holding both. */
export function writeChoice({ key }: Choice, name: string | undefined, settings: Values): unknown {
  const set = Object.fromEntries(Object.entries(settings).filter(([, value]) => value !== undefined));
  if (Object.keys(set).length === 0) return name;
  return key && name !== undefined ? { [key]: name, ...set } : set;
}
