// What the Runners page says about a report: the queue sentences the terminal prints,
// the order of the runners, and the facts of each.
import type { Runner, RunnerJob, RunnerResources } from './report';

export function queuePlace(ahead: number, self = ''): string {
  return ahead === 0 ? "you're next" : `${ahead} ahead${self}`;
}

export function jobStateLabel(job: RunnerJob): string {
  if (job.state !== 'queued') return job.state;
  return job.queue ? `waiting, ${queuePlace(job.queue.ahead)}` : 'waiting';
}

export function waitingSentence(job: RunnerJob, runner: string): string {
  if (!job.queue) return `Waiting for a free slot on ${runner}`;
  const { ahead, limit } = job.queue;
  return `Waiting for ${runner}: ${limit} of ${limit} slots busy, ${queuePlace(ahead, ' of you')}`;
}

export function attachCommand(job: RunnerJob, runner: string): string {
  return `gavel remote attach ${job.id} --runner ${runner}`;
}

const headlineStates = [['running', 'running'], ['preparing', 'preparing'], ['queued', 'waiting']] as const;

export function headline(runners: Runner[]): string {
  const jobs = runners.flatMap(runner => runner.jobs ?? []);
  const counts = headlineStates.flatMap(([state, word]) => {
    const count = jobs.filter(job => job.state === state).length;
    return count ? [`${count} ${word}`] : [];
  });
  if (counts.length) return counts.join(', ');
  return runners.some(runner => runner.health === 'checking')
    ? 'Checking your runners'
    : 'Nothing of yours is running or waiting';
}

function rank(runner: Runner): number {
  if (runner.health === 'error') return 3;
  if (runner.jobs?.some(job => job.state === 'queued')) return 0;
  return runner.jobs?.length ? 1 : 2;
}

export function sortRunners(runners: Runner[]): Runner[] {
  return [...runners].sort((a, b) => rank(a) - rank(b));
}

const jobOrder = { running: 0, preparing: 1, queued: 2 } as const;

export function sortJobs(jobs: RunnerJob[]): RunnerJob[] {
  return [...jobs].sort((a, b) => jobOrder[a.state] - jobOrder[b.state] || (a.queue?.ahead ?? 0) - (b.queue?.ahead ?? 0));
}

// A queued job holds no slot; a preparing or running one of mine holds one.
export function slotsUsedByOthers(runner: Runner): number {
  if (!runner.slots) return 0;
  const mine = (runner.jobs ?? []).filter(job => job.state !== 'queued').length;
  return Math.max(0, runner.slots.used - mine);
}

export function healthWord(runner: Runner): string {
  if (runner.health === 'checking') return 'Checking';
  // A healthy runner's summary may add a note ("Online, gavel version differs"): that is a detail.
  return runner.health === 'ok' && runner.summary.startsWith('Online,') ? 'Online' : runner.summary;
}

const GIB = 1024 ** 3;

export function formatGiB(bytes: number): string {
  return String(Math.round(bytes / GIB));
}

export function loadFacts(resources: RunnerResources | undefined): string[] {
  if (!resources) return [];
  const { load1, cpus, hostCpus, hostMemoryBytes, hostMemoryAvailableBytes } = resources;
  const facts: string[] = [];
  const cores = hostCpus ?? cpus;
  if (load1 !== undefined) facts.push(`CPU load ${load1.toFixed(1)}${cores ? ` on ${cores} cores` : ''}`);
  if (hostMemoryBytes && hostMemoryAvailableBytes !== undefined) {
    facts.push(`Memory ${formatGiB(hostMemoryBytes - hostMemoryAvailableBytes)} of ${formatGiB(hostMemoryBytes)} GiB in use`);
  }
  return facts;
}
