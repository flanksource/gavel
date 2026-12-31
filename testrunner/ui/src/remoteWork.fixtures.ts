// Snapshots of runs with work on runners, as testui.Server publishes them; shared by the specs.
import type { RemoteWork, Route, Snapshot } from './types';

export const at = (seconds: number): string => new Date(Date.UTC(2026, 0, 1, 0, 0, seconds)).toISOString();

export const BUSY_MESSAGE = 'Waiting for builder: 2 of 2 slots busy, 3 ahead of you';

export const packages = (count: number, framework = 'go test'): string[] =>
  Array.from({ length: count }, (_, i) => `test|${framework}|./pkg/p${String(i).padStart(2, '0')}`);

export const queuedWork: RemoteWork = {
  id: 'builder-test', runner: 'builder', kind: 'test', state: 'queued', message: BUSY_MESSAGE,
  queue: { ahead: 3, limit: 2 }, since: at(20), job: 'job-7f3a',
};

/** A whole job waiting for a slot: nothing runs anywhere yet. */
export const waitingSnapshot: Snapshot = {
  status: { running: true, remote_work: [queuedWork] },
  metadata: { sequence: 1, started: at(0), builder_jobs: [{ runner: 'builder', job: 'job-7f3a', kind: 'test' }] },
  tests: [],
};

export const builderRoute: Route = {
  id: 1, target: 'builder', kind: 'test', units: packages(18), slots: 4,
  reason: '3m20s sooner than here, warm, 4 free slots', outcome: 'running', started: at(10),
};

export const routedRoutes: Route[] = [
  builderRoute,
  { id: 2, target: 'local', kind: 'test', units: packages(2, 'ginkgo'), slots: 2, reason: '1 warm, 8 free slots', outcome: 'running', started: at(5) },
  { id: 3, target: 'beta', kind: 'test', units: packages(3), slots: 1, reason: '40s sooner than here, 1 free slots', outcome: 'busy', error: 'builder is busy: 2 of 2 slots', started: at(5), finished: at(8) },
  { id: 4, target: 'beta', outcome: 'lost', error: 'connect to beta: \u001b[31mconnection refused\u001b[0m', started: at(30), finished: at(30) },
];

export const routedSnapshot: Snapshot = {
  status: {
    running: true,
    remote_work: [{ id: 'builder-1', runner: 'builder', kind: 'test', state: 'running', message: 'Running on builder', since: at(40), job: 'job-7f3a', route: 1 }],
  },
  metadata: { sequence: 1, started: at(0), routes: routedRoutes },
  tests: [{ name: 'pkg/p00', framework: 'go test', passed: true }],
};

export const doneSnapshot: Snapshot = {
  status: {
    running: false,
    remote_work: [{ id: 'builder-1', runner: 'builder', kind: 'test', state: 'done', message: 'Finished on builder', since: at(100), job: 'job-7f3a', route: 1 }],
  },
  metadata: {
    sequence: 1, started: at(0), ended: at(104),
    routes: [
      { ...builderRoute, outcome: 'done', started: at(0), finished: at(100) },
      { id: 2, target: 'local', kind: 'test', units: packages(2, 'ginkgo'), reason: '1 warm, 8 free slots', outcome: 'done', started: at(0), finished: at(42) },
    ],
  },
  tests: [{ name: 'pkg/p00', framework: 'go test', passed: true }],
};
