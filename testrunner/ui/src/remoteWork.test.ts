import { describe, expect, it } from 'vitest';
import { announcement, formatElapsed, placeInLine, runnerLines, waitingWork } from './remoteWork';
import { at, BUSY_MESSAGE, doneSnapshot, queuedWork, routedRoutes, routedSnapshot, waitingSnapshot } from './remoteWork.fixtures';
import type { Route, Snapshot } from './types';

const withRoutes = (routes: Route[], over: Partial<Snapshot['status']> = {}): Snapshot => ({
  status: { running: true, ...over }, metadata: { sequence: 1, routes }, tests: [],
});

describe('runnerLines', () => {
  it('has no lines for a run without remote work or routes', () => {
    expect(runnerLines({ status: { running: true }, tests: [] })).toEqual([]);
  });

  it('shows a queued job with its sentence, its place and when it started to wait', () => {
    expect(runnerLines(waitingSnapshot)).toMatchObject([
      { runner: 'builder', name: 'builder', state: 'queued', message: BUSY_MESSAGE, since: at(20), queue: { ahead: 3, limit: 2 }, routes: [], work: [queuedWork] },
    ]);
  });

  it('has one line per runner, naming local, with busy and lost routes placed again', () => {
    expect(runnerLines(routedSnapshot).map(({ name, state, message, since }) => ({ name, state, message, since }))).toEqual([
      { name: 'builder', state: 'running', message: 'Running on builder', since: at(40) },
      { name: 'This machine', state: 'running', message: 'Running on this machine', since: at(5) },
      { name: 'beta', state: 'replaced', message: 'Busy or lost: its work was placed again', since: undefined },
    ]);
  });

  it('describes each route by kind and package count, listing the packages', () => {
    const [builder] = runnerLines(routedSnapshot);
    expect(builder.routes).toHaveLength(1);
    expect(builder.routes[0]).toMatchObject({ state: 'running', what: 'Test · 18 packages', route: routedRoutes[0] });
    expect(builder.routes[0].units.slice(0, 2)).toEqual(['./pkg/p00 (go test)', './pkg/p01 (go test)']);
    expect(builder.work).toEqual([]);
  });

  it('counts a lint route by its linters, and marks a lost route without units as not used', () => {
    const [builder, beta] = runnerLines(withRoutes([
      { id: 1, target: 'builder', kind: 'lint', units: ['lint|golangci-lint|.', 'lint|eslint|ui', 'lint|eslint|web'], outcome: 'running', started: at(0) },
      { id: 2, target: 'beta', outcome: 'lost', error: 'gone', started: at(1), finished: at(1) },
    ]));
    expect(builder.routes[0].what).toBe('Lint · 2 linters');
    expect(beta).toMatchObject({ state: 'unused', message: 'Lost before taking work', routes: [{ state: 'unused', what: 'No work' }] });
  });

  it('shows a running route as queued while its work waits for a slot', () => {
    const snapshot = withRoutes([routedRoutes[0]], { remote_work: [{ ...queuedWork, route: 1 }] });
    expect(runnerLines(snapshot)).toMatchObject([
      { state: 'queued', message: BUSY_MESSAGE, routes: [{ state: 'queued', work: { id: 'builder-test' } }], work: [] },
    ]);
  });

  it('sums a finished run up by what each runner ran and how long it took', () => {
    expect(runnerLines(doneSnapshot).map(({ name, state, message, duration, since }) => ({ name, state, message, duration, since }))).toEqual([
      { name: 'builder', state: 'done', message: '18 packages', duration: 100_000, since: undefined },
      { name: 'This machine', state: 'done', message: '2 packages', duration: 42_000, since: undefined },
    ]);
  });

  it('keeps the sentence of a finished whole job, timed from the start of the run', () => {
    const snapshot: Snapshot = {
      status: { running: false, remote_work: [{ ...queuedWork, state: 'done', message: 'Finished on builder', since: at(100), queue: undefined }] },
      metadata: { sequence: 1, started: at(0) }, tests: [],
    };
    expect(runnerLines(snapshot)).toMatchObject([{ state: 'done', message: 'Finished on builder', duration: 100_000 }]);
  });

  it('reports a failed route as a failure, with the sentence of its work', () => {
    const snapshot = withRoutes(
      [{ ...routedRoutes[0], outcome: 'failed', error: 'exit status 2', finished: at(70) }],
      { running: false, remote_work: [{ ...queuedWork, state: 'failed', message: 'builder lost the job', route: 1, queue: undefined }] },
    );
    expect(runnerLines(snapshot)).toMatchObject([{ state: 'failed', message: 'builder lost the job', duration: 60_000 }]);
  });

  // A routed runner also has one work without a route, for connecting and sending the changes.
  const connected = { ...queuedWork, id: 'builder', state: 'done' as const, message: 'Finished on builder', queue: undefined, job: undefined };

  it('judges a routed runner by its routes, not by its finished connection', () => {
    const busy = withRoutes([{ ...routedRoutes[0], outcome: 'busy', finished: at(12) }], { remote_work: [connected] });
    expect(runnerLines(busy)).toMatchObject([{ state: 'replaced', message: 'Busy or lost: its work was placed again', work: [] }]);
    expect(runnerLines(busy)[0].duration).toBeUndefined();

    const running = withRoutes([routedRoutes[0]], { remote_work: [connected] });
    expect(runnerLines(running)).toMatchObject([{ state: 'running', message: 'Running on builder', work: [] }]);
  });

  it('shows a routed runner that still connects', () => {
    const connecting = { ...connected, state: 'preparing' as const, message: 'Sending your changes to builder' };
    const snapshot = withRoutes([routedRoutes[1]], { remote_work: [connecting] });
    expect(runnerLines(snapshot)).toMatchObject([
      { runner: 'builder', state: 'preparing', message: connecting.message, work: [connecting] },
      { runner: 'local', state: 'running' },
    ]);
  });

  it('rejects a route without a target', () => {
    expect(() => runnerLines(withRoutes([{ id: 9, outcome: 'running' }]))).toThrow('route 9 has no target');
  });
});

describe('waitingWork', () => {
  it('is the queued work while nothing runs', () => {
    expect(waitingWork(waitingSnapshot)).toEqual(queuedWork);
  });

  it.each<[string, Snapshot]>([
    ['the run is over', { ...waitingSnapshot, status: { ...waitingSnapshot.status, running: false } }],
    ['there is no remote work', { status: { running: true }, tests: [] }],
    ['some remote work runs', routedSnapshot],
    ['this machine runs a route', withRoutes([routedRoutes[1]], { remote_work: [queuedWork] })],
    ['a local test runs', { ...waitingSnapshot, tests: [{ name: 'pkg', framework: 'go test', running: true }] }],
    ['a local linter runs', { ...waitingSnapshot, lint: [{ linter: 'eslint', success: false, duration: 0, violations: [], status: 'running' }] }],
  ])('is nothing when %s', (_name, snapshot) => {
    expect(waitingWork(snapshot)).toBeUndefined();
  });

  it('ignores the virtual rows of local tasks and the routes that wait', () => {
    const snapshot: Snapshot = {
      ...waitingSnapshot,
      status: { running: true, remote_work: [{ ...queuedWork, route: 1 }] },
      metadata: { sequence: 1, routes: [routedRoutes[0]] },
      tests: [{ name: 'Running tests across packages', framework: 'task', running: true }],
    };
    expect(waitingWork(snapshot)?.id).toBe('builder-test');
  });
});

describe('words', () => {
  it.each([[850, '0s'], [42_000, '42s'], [100_000, '1m 40s'], [120_000, '2m'], [3_900_000, '1h 5m']])('formats %i ms as %s', (ms, want) => {
    expect(formatElapsed(ms)).toBe(want);
  });

  it('says the place in line until the slot is granted', () => {
    expect(placeInLine({ ahead: 0, limit: 2 })).toBe('next in line');
    expect(placeInLine({ ahead: 3, limit: 2 })).toBe('3 ahead');
    expect(placeInLine({ ahead: 0, limit: 2, over: true })).toBeUndefined();
    expect(placeInLine(undefined)).toBeUndefined();
  });

  it('announces the state and place of each runner, without times', () => {
    expect(announcement(runnerLines(waitingSnapshot))).toBe('builder: queued, 3 ahead');
    expect(announcement(runnerLines(routedSnapshot))).toBe('builder: running; This machine: running; beta: placed again');
  });
});
