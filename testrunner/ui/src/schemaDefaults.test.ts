import { describe, expect, it } from 'vitest';
import { withoutDefaults } from './schemaDefaults';

describe('withoutDefaults', () => {
  it('turns defaults into examples at every depth, and leaves a property named default alone', () => {
    expect(withoutDefaults({
      type: 'object',
      properties: { default: { type: 'object' }, level: { type: 'string', default: 'info' }, tree: { type: 'object', properties: { base: { type: 'string', default: 'HEAD' } } } },
      allOf: [{ then: { properties: { on: { type: 'boolean', default: false } } } }],
    })).toEqual({
      type: 'object',
      properties: {
        default: { type: 'object' }, level: { type: 'string', 'x-default': 'info', examples: ['info'] },
        tree: { type: 'object', properties: { base: { type: 'string', 'x-default': 'HEAD', examples: ['HEAD'] } } },
      },
      allOf: [{ then: { properties: { on: { type: 'boolean', 'x-default': false, examples: [false] } } } }],
    });
  });
});
