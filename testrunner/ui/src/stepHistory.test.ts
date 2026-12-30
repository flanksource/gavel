import { describe, expect, it } from 'vitest';
import type { Test } from '@flanksource/clicky-ui/data';
import { latestOutcome, recentStepOutcomes, type RecentRun } from './stepHistory';

const node = (id: string | undefined, over: Partial<Test> = {}): Test => ({ name: id ?? 'unnamed', ...(id ? { detail: { step: { id, kind: 'exec' } } } : {}), ...over });
const run = (id: string, ...tests: Test[]): RecentRun => ({ id, label: `#${id}`, tests });
const seen = (runs: RecentRun[], step: unknown) => recentStepOutcomes(runs, step).map(({ run: { id }, outcome }) => [id, outcome]);

describe('recentStepOutcomes', () => {
  it('finds a step by id under any section, in the order the runs came', () => {
    const section = (...children: Test[]): Test => ({ name: 'Definition of done', framework: 'section', children });
    const runs = [run('3', section(node('build', { failed: true }))), run('2', node('other', { passed: true })), run('1', node('build', { name: 'its old name', passed: true }))];
    expect(seen(runs, { id: 'build', name: 'Build it' })).toEqual([['3', 'failed'], ['1', 'passed']]);
  });

  it('falls back to the name only where an id is missing on one side', () => {
    const named = (id: string | undefined): Test => node(id, { name: 'Build it', passed: true });
    expect(seen([run('1', named(undefined))], { id: 'build', name: 'Build it' })).toEqual([['1', 'passed']]);
    expect(seen([run('1', named('build'))], { name: 'Build it' })).toEqual([['1', 'passed']]);
    expect(seen([run('1', named('another'))], { id: 'build', name: 'Build it' })).toEqual([]);
    expect(seen([run('1', { name: 'Build it', framework: 'section', children: [] })], { name: 'Build it' })).toEqual([]);
  });

  it('takes the step with the id over an earlier one that only shares its name', () => {
    const tests = [node(undefined, { name: 'Check', passed: true }), node('check-2', { name: 'Check', failed: true })];
    expect(seen([run('1', ...tests)], { id: 'check-2', name: 'Check' })).toEqual([['1', 'failed']]);
  });

  it('finds the step inside a fixture container with the same name', () => {
    const name = 'check.fixture.yaml';
    const child = { name, framework: 'fixture', passed: true, detail: { step: { kind: 'exec' } } };
    const container = { name, framework: 'fixture', failed: true, children: [child] };
    expect(seen([run('1', container)], { name })).toEqual([['1', 'passed']]);
  });

  it('counts a foreach step once, by its own outcome', () => {
    const item = (iteration: number, over: Partial<Test>): Test => ({ name: `item ${iteration}`, detail: { step: { id: 'each' }, iteration }, ...over });
    expect(seen([run('1', node('each', { children: [item(0, { passed: true }), item(1, { failed: true })] }))], { id: 'each' })).toEqual([['1', 'failed']]);
  });

  it('keeps the eight newest', () => {
    const runs = Array.from({ length: 10 }, (_, i) => run(String(10 - i), node('build', { passed: true })));
    expect(seen(runs, { id: 'build' }).map(([id]) => id)).toEqual(['10', '9', '8', '7', '6', '5', '4', '3']);
  });

  it('has nothing for what is not a step', () => {
    const runs = [run('1', node(undefined, { name: '', passed: true }))];
    expect([seen(runs, null), seen(runs, {}), seen([], { id: 'build' })]).toEqual([[], [], []]);
  });
});

describe('latestOutcome', () => {
  const latest = (...runs: RecentRun[]) => latestOutcome(recentStepOutcomes(runs, { id: 'build' }))?.run.id;

  it('keeps the previous result while the step is queued, and takes over once it runs', () => {
    const before = run('1', node('build', { failed: true }));
    expect(latest(run('2', node('build', { pending: true })), before)).toBe('1');
    expect(latest(run('2', node('build', { running: true })), before)).toBe('2');
    expect(latest(run('2', node('build', { pending: true })))).toBeUndefined();
  });
});
