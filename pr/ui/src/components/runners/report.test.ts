import { describe, expect, it } from 'vitest';
import { parseRunnersReport, type Runner, type RunnerJob } from './report';
import {
  attachCommand,
  headline,
  healthWord,
  jobStateLabel,
  loadFacts,
  slotsUsedByOthers,
  sortRunners,
  waitingSentence,
} from './summary';

const job = (over: Partial<RunnerJob>): RunnerJob => ({
  id: 'j1', state: 'running', description: 'gavel test', created: '2026-12-31T10:00:00Z', ...over,
});
const runner = (over: Partial<Runner>): Runner => ({ name: 'builder', kind: 'proxy', health: 'ok', summary: 'Online', ...over });

describe('parseRunnersReport', () => {
  it('returns a report of the served shape', () => {
    const report = { checkedAt: '2026-12-31T10:00:00Z', runners: [runner({ jobs: [job({})] })] };
    expect(parseRunnersReport(report)).toEqual(report);
  });

  it.each([
    ['no runners list', { checkedAt: '2026-12-31T10:00:00Z', runners: null }, 'runners is not a list'],
    ['no check time', { runners: [] }, 'checkedAt is not a time'],
    ['an unknown health', { checkedAt: '2026-12-31T10:00:00Z', runners: [{ ...runner({}), health: 'meh' }] }, 'runner "builder" has unknown health "meh"'],
    ['an unknown job state', { checkedAt: '2026-12-31T10:00:00Z', runners: [runner({ jobs: [job({ state: 'paused' as RunnerJob['state'] })] })] }, 'job "j1" has unknown state "paused"'],
  ])('rejects %s', (_, payload, message) => {
    expect(() => parseRunnersReport(payload)).toThrow(message);
  });
});

describe('job wording', () => {
  it.each([
    [job({ state: 'queued', queue: { ahead: 0, limit: 2 } }), "waiting, you're next", "Waiting for builder: 2 of 2 slots busy, you're next"],
    [job({ state: 'queued', queue: { ahead: 3, limit: 2 } }), 'waiting, 3 ahead', 'Waiting for builder: 2 of 2 slots busy, 3 ahead of you'],
    [job({ state: 'queued' }), 'waiting', 'Waiting for a free slot on builder'],
  ])('says where a queued job stands', (queued, badge, sentence) => {
    expect(jobStateLabel(queued)).toBe(badge);
    expect(waitingSentence(queued, 'builder')).toBe(sentence);
  });

  it('names the other states as they are', () => {
    expect([jobStateLabel(job({ state: 'preparing' })), jobStateLabel(job({}))]).toEqual(['preparing', 'running']);
  });

  it('follows a job again with the attach command', () => {
    expect(attachCommand(job({ id: '7f3a2c' }), 'builder')).toBe('gavel remote attach 7f3a2c --runner builder');
  });
});

describe('headline', () => {
  it('counts my jobs across runners, running first', () => {
    const runners = [
      runner({ jobs: [job({}), job({ id: 'j2', state: 'queued' })] }),
      runner({ name: 'beta', jobs: [job({ id: 'j3' }), job({ id: 'j4', state: 'preparing' })] }),
    ];
    expect(headline(runners)).toBe('2 running, 1 preparing, 1 waiting');
  });

  it('does not say nothing is running while a runner is still being checked', () => {
    expect(headline([runner({ health: 'checking' })])).toBe('Checking your runners');
    expect(headline([runner({})])).toBe('Nothing of yours is running or waiting');
  });
});

describe('runner facts', () => {
  it('puts runners with a waiting job first, then busy ones, and unreachable ones last', () => {
    const runners = [
      runner({ name: 'down', health: 'error' }),
      runner({ name: 'idle' }),
      runner({ name: 'new', health: 'checking' }),
      runner({ name: 'busy', jobs: [job({})] }),
      runner({ name: 'queued', jobs: [job({ state: 'queued' })] }),
    ];
    expect(sortRunners(runners).map(r => r.name)).toEqual(['queued', 'busy', 'idle', 'new', 'down']);
  });

  it('counts the slots my preparing and running jobs do not account for', () => {
    const slots = { used: 2, limit: 2, queued: 1 };
    expect(slotsUsedByOthers(runner({ slots, jobs: [job({}), job({ id: 'j2', state: 'queued' })] }))).toBe(1);
    expect(slotsUsedByOthers(runner({ slots, jobs: [job({}), job({ id: 'j2', state: 'preparing' })] }))).toBe(0);
    expect(slotsUsedByOthers(runner({}))).toBe(0);
  });

  it('calls a healthy runner online whatever note its summary adds', () => {
    expect(healthWord(runner({ summary: 'Online, gavel version differs' }))).toBe('Online');
    expect(healthWord(runner({ health: 'error', summary: 'Unreachable' }))).toBe('Unreachable');
    expect(healthWord(runner({ health: 'checking', summary: '' }))).toBe('Checking');
  });

  it('reports the load of the machine, from what the runner tells', () => {
    const gib = 1024 ** 3;
    expect(loadFacts({ load1: 6.25, hostCpus: 16, cpus: 8, hostMemoryBytes: 64 * gib, hostMemoryAvailableBytes: 24 * gib }))
      .toEqual(['CPU load 6.3 on 16 cores', 'Memory 40 of 64 GiB in use']);
    expect(loadFacts({ cpus: 8, memoryBytes: 16 * gib })).toEqual([]);
    expect(loadFacts(undefined)).toEqual([]);
  });
});
