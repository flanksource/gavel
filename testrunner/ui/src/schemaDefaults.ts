import type { JsonSchemaProperty } from '@flanksource/clicky-ui/components';

/** Where withoutDefaults keeps the default it took out. */
export const DEFAULT_KEY = 'x-default';

const MAPS = ['properties', 'patternProperties', '$defs', 'definitions'];
const LISTS = ['oneOf', 'anyOf', 'allOf'];
const NODES = ['items', 'additionalProperties', 'if', 'then', 'else', 'not'];

const isNode = (value: unknown): value is JsonSchemaProperty => value !== null && typeof value === 'object' && !Array.isArray(value);
const seen = new WeakMap<object, JsonSchemaProperty>();

/** The schema with every schema inside it, then itself, passed through visit. */
export function mapSchema(schema: JsonSchemaProperty, visit: (node: JsonSchemaProperty) => JsonSchemaProperty): JsonSchemaProperty {
  const map = (node: unknown) => (isNode(node) ? mapSchema(node, visit) : node);
  const out: JsonSchemaProperty = { ...schema };
  for (const key of MAPS) {
    const nodes = out[key];
    if (isNode(nodes)) out[key] = Object.fromEntries(Object.entries(nodes).map(([name, node]) => [name, map(node)]));
  }
  for (const key of LISTS) {
    const nodes = out[key];
    if (Array.isArray(nodes)) out[key] = nodes.map(map);
  }
  for (const key of NODES) if (isNode(out[key])) out[key] = map(out[key]);
  return visit(out);
}

/**
 * The schema with each default shown rather than set. The form writes a
 * schema's defaults into the value as soon as it renders, so opening a step
 * would fill the file with every flag its command has; a default becomes the
 * field's example instead, which the form shows as its placeholder.
 */
export function withoutDefaults<T extends JsonSchemaProperty>(schema: T): T {
  const known = seen.get(schema);
  if (known) return known as T;
  const out = mapSchema(schema, ({ default: value, ...node }) => (value === undefined ? node : { ...node, [DEFAULT_KEY]: value, examples: [value] }));
  seen.set(schema, out);
  return out as T;
}
