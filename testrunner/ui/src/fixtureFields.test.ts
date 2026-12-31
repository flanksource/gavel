import { describe, expect, it } from 'vitest';
import type { JsonSchemaObject } from '@flanksource/clicky-ui/components';
import { changeStepKind, fieldTabViews, hiddenFields, liftRuntimeEnv, readRuntimeEnv, stepKind, stepTabs, writeRuntimeEnv } from './fixtureFields';

const schema = (kind: string, keys: string[]): JsonSchemaObject => ({
  type: 'object', properties: { kind: { const: kind }, ...Object.fromEntries(keys.map(key => [key, { type: 'string' }])) },
});

describe('runtime.env', () => {
  const step = { kind: 'test', runtime: { env: { A: '1' }, mem: '2GiB' } };
  it('is shown as the step’s env and written back where it was', () => {
    expect(readRuntimeEnv(step)).toEqual({ kind: 'test', env: { A: '1' }, runtime: { mem: '2GiB' } });
    expect([writeRuntimeEnv(readRuntimeEnv(step)), writeRuntimeEnv({ kind: 'test', env: undefined })]).toEqual([step, { kind: 'test' }]);
  });
  it('is not taken from a step that has an env, or a runtime of another sort', () => {
    const facet = { properties: { runtime: { type: 'string' } } } as JsonSchemaObject;
    expect(liftRuntimeEnv(facet)).toBe(facet);
  });
});

describe('fixture fields', () => {
  it('puts the usual fields first on their tab and the rest at the bottom', () => {
    const exec = schema('exec', ['args', 'cel', 'cleanup', 'env', 'exec', 'exitCode', 'id', 'if', 'name', 'stdin', 'traces']);
    expect(fieldTabViews({ tabs: stepTabs('exec', exec), schema: exec, value: { exec: 'ls', cleanup: 'rm x' } })).toEqual([
      { id: 'step', label: 'Step', fields: ['name', 'id', 'exec', 'args', 'stdin'], set: 1 },
      { id: 'checks', label: 'Checks', fields: ['cel', 'exitCode'], set: 0 },
      { id: 'flow', label: 'Flow', fields: ['if', 'cleanup'], set: 1 },
      { id: 'environment', label: 'Environment', fields: ['env'], set: 0 },
      { id: 'traces', label: 'Traces', fields: ['traces'], set: 0 },
    ]);
  });

  it('shows a field that depends on another only once that one is set', () => {
    const exec = schema('exec', ['exec', 'foreach', 'concurrency', 'icon']);
    const flow = (value: Record<string, unknown>) => fieldTabViews({ tabs: stepTabs('exec', exec), schema: exec, value, hidden: hiddenFields('exec') }).map(view => view.fields);
    expect([flow({}), flow({ foreach: '[1]' })]).toEqual([[['exec'], ['foreach']], [['exec'], ['foreach', 'concurrency']]]);
  });

  it('leaves report and logging flags out, except one the file sets', () => {
    const lint = schema('lint', ['linters', 'pretty', 'no-color', 'json', 'since', 'show-passed']);
    const views = fieldTabViews({ tabs: stepTabs('lint', lint), schema: lint, value: { json: true }, hidden: hiddenFields('lint') });
    expect(views.map(view => [view.id, view.fields])).toEqual([['step', ['linters', 'json']], ['selection', ['since']], ['report', ['show-passed']]]);
  });

  it('keeps shared fields when the kind changes, and leaves out the kind exec does not need', () => {
    const step = { kind: 'test', name: 'a', paths: ['.'] };
    expect([
      changeStepKind({ step, kind: 'lint', schema: schema('lint', ['name', 'files']) }), changeStepKind({ step, kind: 'exec', schema: schema('exec', ['name', 'exec']) }),
      stepKind({}), stepKind({ value: 1 }),
    ]).toEqual([{ kind: 'lint', name: 'a' }, { name: 'a' }, 'exec', 'eval']);
  });
});
