import { describe, expect, it } from 'vitest';
import type { JsonSchemaProperty } from '@flanksource/clicky-ui/components';
import { choice, readChoice, withChoices, writeChoice, type Choice } from './fixtureChoice';
import { withoutDefaults } from './schemaDefaults';

const sync: JsonSchemaProperty = { oneOf: [
  { type: 'string', enum: ['git', 'folder'] },
  { type: 'object', properties: { mode: { type: 'string', enum: ['git', 'folder'], default: 'git' }, up: { type: 'array', items: { type: 'string' } } } },
] };

describe('withChoices', () => {
  it('marks a name or an object, through references, and says which of its fields is the name', () => {
    const { sync: marked, checks, args, items } = withChoices(withoutDefaults<JsonSchemaProperty>({
      type: 'object', $defs: { cel: { type: 'object', properties: { $cel: { type: 'string' } } } },
      properties: {
        sync, checks: { oneOf: [{ enum: ['all', 'required'] }, { $ref: '#/$defs/cel' }] },
        args: { oneOf: [{ type: 'string' }, { type: 'object', properties: {} }] },
        items: { oneOf: [{ type: 'string', enum: ['none'] }, { type: 'array', items: {} }] },
      },
    })).properties!;
    const { object, ...named } = choice(marked!);
    expect([named, Object.keys(object!.properties!), args!.format, items!.format]).toEqual([{ options: ['git', 'folder'], key: 'mode', fallback: 'git' }, ['up'], undefined, undefined]);
    // An expression beside names is the form's to switch to, so only the names are marked.
    expect([checks!.format, choice(checks!.oneOf![0]!), checks!.oneOf![1]!.format]).toEqual([undefined, { options: ['all', 'required'] }, undefined]);
  });
});

describe('a choice', () => {
  const spec: Choice = { options: ['git', 'folder'], object: {}, key: 'mode', fallback: 'git' };
  it.each([
    [undefined, { settings: {} }], ['folder', { name: 'folder', settings: {} }],
    [{ mode: 'folder', up: ['a'] }, { name: 'folder', settings: { up: ['a'] } }],
  ])('reads and writes back %j', (value, read) => {
    expect(readChoice(spec, value)).toEqual(read);
    expect(writeChoice(spec, readChoice(spec, value).name, read.settings)).toEqual(value);
  });

  it('is the name alone once its last setting is cleared', () => {
    expect([writeChoice(spec, 'folder', { up: undefined }), readChoice(spec, { up: ['a'] }).name]).toEqual(['folder', 'git']);
  });
});
