import { describe, expect, it } from 'vitest';
import type { JsonSchemaProperty } from '@flanksource/clicky-ui/components';
import { valueMode, withValuePicker } from './fixtureValue';

const cel: JsonSchemaProperty = { type: 'object', properties: { $cel: { type: 'string' } } };
const file: JsonSchemaProperty = { type: 'object', properties: { $file: { type: 'string' } } };

describe('withValuePicker', () => {
  it('marks values that take text or CEL, through references too, and only names the choices of others', () => {
    const marked: NonNullable<JsonSchemaProperty["properties"]> = withValuePicker<JsonSchemaProperty>({
      type: 'object',
      $defs: { cel },
      properties: {
        args: { type: 'array', items: { oneOf: [{ type: 'string' }, cel, file] } },
        sha: { oneOf: [{ type: 'string' }, { $ref: '#/$defs/cel' }] },
        flag: { oneOf: [{ type: 'boolean' }, cel] },
        mode: { oneOf: [{ type: 'string', enum: ['all'] }, cel] },
      },
    }).properties!;
    expect([marked.args!.items!, marked.sha!, marked.flag!, marked.mode!].map((node: JsonSchemaProperty) => [node.format, node['x-value-modes']])).toEqual([
      ['fixture-value', ['text', 'cel', 'file']], ['fixture-value', ['text', 'cel']], [undefined, undefined], [undefined, undefined],
    ]);
    expect(marked.flag!.oneOf![1]!.title).toBe('CEL');
  });
});

describe('valueMode', () => {
  it.each([[undefined, 'text'], ['a', 'text'], [{ $cel: '1' }, 'cel'], [{ $file: 'a.txt', format: 'json' }, 'file']])('reads %j as %s', (value, mode) => {
    expect(valueMode(value)).toBe(mode);
  });
});
