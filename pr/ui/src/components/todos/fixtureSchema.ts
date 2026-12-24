import type { JsonSchemaObject } from '@flanksource/clicky-ui/components';
import type { FixtureFenceSchemas } from '@flanksource/clicky-ui/data';

type FixtureSchemaDocument = {
  document?: unknown;
  fences?: Record<
    string,
    {
      schema?: FixtureFenceSchemas[string];
      aliases?: string[];
    }
  >;
};

export function fixtureFenceSchemasFromDocument(doc: unknown): FixtureFenceSchemas {
  if (!isFixtureSchemaDocument(doc)) return {};

  const schemas: FixtureFenceSchemas = {};
  for (const [name, config] of Object.entries(doc.fences ?? {})) {
    if (!isSchemaObject(config.schema)) continue;
    schemas[name] = config.schema;
    for (const alias of config.aliases ?? []) {
      if (typeof alias === 'string' && alias.trim()) {
        schemas[alias] = config.schema;
      }
    }
  }
  return schemas;
}

// fixtureDocumentSchemaFromDocument is the `kind: Fixture` YAML document schema
// of the `gavel fixtures --schema` bundle, or null when the bundle has none.
export function fixtureDocumentSchemaFromDocument(doc: unknown): JsonSchemaObject | null {
  if (!isFixtureSchemaDocument(doc) || !isSchemaObject(doc.document)) return null;
  return doc.document as JsonSchemaObject;
}

function isFixtureSchemaDocument(value: unknown): value is FixtureSchemaDocument {
  return typeof value === 'object' && value != null && !Array.isArray(value);
}

function isSchemaObject(value: unknown): value is FixtureFenceSchemas[string] {
  return typeof value === 'object' && value != null && !Array.isArray(value);
}
