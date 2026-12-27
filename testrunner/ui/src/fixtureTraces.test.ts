import { describe, expect, it } from 'vitest';
import type { JsonSchemaProperty } from '@flanksource/clicky-ui/components';
import { formatTraces, parseTraces, traceKinds } from './fixtureTraces';

const rule = (kind: string, properties: Record<string, JsonSchemaProperty>) => ({ if: { properties: { kind: { const: kind } } }, then: { properties } });
const schema: JsonSchemaProperty = {
  anyOf: [{ type: 'string' }, { type: 'array', items: { anyOf: [{ enum: [] }, {
    type: 'object',
    properties: {
      kind: {
        enum: ['http_proxy', 'stacks', 'terminal'], 'x-run-kinds': ['stacks'],
        'x-enum-labels': { http_proxy: 'HTTP proxy traffic', terminal: 'Terminal' }, 'x-enum-descriptions': { http_proxy: 'What commands send.' },
      },
      scope: { enum: ['test', 'file', 'run'] },
    },
    allOf: [
      rule('http_proxy', { params: { type: 'object', properties: { mode: { type: 'string', default: 'connect' }, rootPid: { type: 'integer' } } } }),
      rule('terminal', { params: { type: 'object', properties: {} }, scope: { enum: ['test'] } }),
    ],
  }] } }],
};

describe('fixture traces', () => {
  it('describes each kind as the catalog does, with all its params and only the scopes it allows', () => {
    expect(traceKinds(schema).map(({ params, ...kind }) => ({ ...kind, params: params && params.properties }))).toEqual([
      {
        kind: 'http_proxy', label: 'HTTP proxy traffic', description: 'What commands send.', scopes: ['test', 'file', 'run'],
        params: { mode: { type: 'string', 'x-default': 'connect', examples: ['connect'] }, rootPid: { type: 'integer' } },
      },
      { kind: 'terminal', label: 'Terminal', description: '', scopes: ['test'], params: null },
    ]);
  });

  it.each([
    ['unset', undefined, 'default', []],
    ['an empty list', [], 'none', []],
    ['none', 'none', 'none', []],
    ['the compact form', 'http_proxy, terminal', 'chosen', [{ kind: 'http_proxy' }, { kind: 'terminal' }]],
    ['kinds and settings', ['terminal', { kind: 'pg_proxy', require: 'errors == 0' }], 'chosen', [{ kind: 'terminal' }, { kind: 'pg_proxy', require: 'errors == 0' }]],
  ])('reads %s', (_name, value, mode, entries) => {
    expect(parseTraces(value)).toEqual({ mode, entries });
  });

  it('writes bare kinds unless they have settings, and the compact form only where it was used and still fits', () => {
    const plain = [{ kind: 'http_proxy' }, { kind: 'terminal', params: {}, require: '', scope: '' }];
    expect([formatTraces(plain, 'http_proxy'), formatTraces(plain, []), formatTraces([{ kind: 'terminal', require: 'count > 0' }], 'terminal'), formatTraces([], 'terminal')])
      .toEqual(['http_proxy,terminal', ['http_proxy', 'terminal'], [{ kind: 'terminal', require: 'count > 0' }], undefined]);
  });
});
