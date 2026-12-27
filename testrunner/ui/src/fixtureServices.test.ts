import { describe, expect, it } from 'vitest';
import { SERVICE_TYPES, freeName, nameProblem, readServices, serviceFields, serviceType, writeServices } from './fixtureServices';

describe('services', () => {
  it.each([[{ db: { deps: 'postgres' }, src: { git: { files: {} } } }], [[{ name: 'db', deps: 'postgres' }]]])('reads and writes back %j', value => {
    expect(writeServices(readServices(value), Array.isArray(value))).toEqual(value);
  });

  it('says what a service is, and why a name will not do', () => {
    expect([serviceType({ dbtest: {} })?.id, serviceType({})]).toEqual(['dbtest', undefined]);
    expect([nameProblem('db', []), nameProblem('1db', []) !== undefined, nameProblem('ready', []), nameProblem('db', ['db']), freeName('db', ['db', 'db2'])])
      .toEqual([undefined, true, 'ready is reserved.', 'db is already used.', 'db3']);
  });

  it('asks a ready-made service only for a time limit', () => {
    const entry = { properties: { deps: { type: 'string' }, wait: { type: 'object', properties: { timeout: {}, interval: {} } } } } as const;
    const deps = SERVICE_TYPES.find(type => type.id === 'deps')!;
    expect(Object.keys(serviceFields(entry as never, deps, ['wait', 'cwd']).properties!.wait!.properties!)).toEqual(['timeout']);
  });
});
