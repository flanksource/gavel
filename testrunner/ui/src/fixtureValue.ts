import type { JsonSchemaProperty } from '@flanksource/clicky-ui/components';
import { mapSchema } from './schemaDefaults';

/** How a value is given: as it is, computed by a CEL expression, or read from a file. */
export type ValueMode = 'text' | 'cel' | 'file';

export const VALUE_FORMAT = 'fixture-value';
const MODES_KEY = 'x-value-modes';

const branchMode = (branch: JsonSchemaProperty): ValueMode | undefined => {
  if (branch.properties?.$cel) return 'cel';
  if (branch.properties?.$file) return 'file';
  return branch.type === 'string' && branch.enum === undefined ? 'text' : undefined;
};

/**
 * Marks each value that takes text or a CEL expression (or a file) for the
 * value picker, and names those choices where a value takes others besides.
 */
export function withValuePicker<T extends JsonSchemaProperty>(schema: T): T {
  const defs = (schema.$defs ?? {}) as Record<string, JsonSchemaProperty>;
  const resolve = (branch: JsonSchemaProperty) => (typeof branch.$ref === 'string' ? defs[branch.$ref.replace('#/$defs/', '')] ?? branch : branch);
  return mapSchema(schema, node => {
    const mode = branchMode(node);
    if ((mode === 'cel' || mode === 'file') && !node.title) return { ...node, title: mode === 'cel' ? 'CEL' : 'File' };
    const modes = (node.oneOf ?? node.anyOf)?.map(branch => branchMode(resolve(branch)));
    return modes?.includes('text') && modes.includes('cel') && !modes.includes(undefined) ? { ...node, format: VALUE_FORMAT, [MODES_KEY]: modes } : node;
  }) as T;
}

export const valueModes = (schema: JsonSchemaProperty): ValueMode[] => (schema[MODES_KEY] as ValueMode[] | undefined) ?? ['text'];

export function valueMode(value: unknown): ValueMode {
  if (value === null || typeof value !== 'object') return 'text';
  return '$file' in value ? 'file' : 'cel';
}
