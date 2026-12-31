// The wire shape of /api/runners and /api/runners/stream (Go RunnersReport).
import type { AIUsage, JobUsage } from '@flanksource/gavel/testrunner';

const healths = ['checking', 'ok', 'warning', 'error'] as const;
const jobStates = ['queued', 'preparing', 'running'] as const;

export type RunnerHealth = (typeof healths)[number];
export type RunnerJobState = (typeof jobStates)[number];

export interface RunnerJob {
  id: string;
  state: RunnerJobState;
  description: string;
  repo?: string;
  created: string;
  started?: string;
  queue?: { ahead: number; limit: number };
  // What it uses now and its calls to models used so far, absent where nobody tells.
  usage?: JobUsage;
  ai?: AIUsage[];
  // Its page on the builder's dashboard, which has its trace.
  traceUrl?: string;
}

export interface RunnerResources {
  cpus?: number;
  memoryBytes?: number;
  load1?: number;
  hostCpus?: number;
  hostMemoryBytes?: number;
  hostMemoryAvailableBytes?: number;
}

export interface Runner {
  name: string;
  kind: string;
  url?: string;
  platform?: string;
  health: RunnerHealth;
  summary: string;
  hint?: string;
  error?: string;
  version?: string;
  commit?: string;
  built?: string;
  protocol?: number;
  proxy?: boolean;
  api?: string;
  dashboardUrl?: string;
  // How to get dashboardUrl and the jobs' traceUrl, where they are missing.
  dashboardHint?: string;
  slots?: { used: number; limit: number; queued: number };
  slotsError?: string;
  // The caller's own jobs.
  jobs?: RunnerJob[];
  resources?: RunnerResources;
}

export interface RunnersReport {
  checkedAt: string;
  runners: Runner[];
  error?: string;
}

export function parseRunnersReport(payload: unknown): RunnersReport {
  const report = payload as RunnersReport;
  if (!report || typeof report.checkedAt !== 'string' || Number.isNaN(Date.parse(report.checkedAt))) {
    throw new Error('runners report: checkedAt is not a time');
  }
  if (!Array.isArray(report.runners)) throw new Error('runners report: runners is not a list');
  report.runners.forEach(checkRunner);
  return report;
}

function checkRunner(runner: Runner) {
  if (!healths.includes(runner.health)) {
    throw new Error(`runners report: runner "${runner.name}" has unknown health "${runner.health}"`);
  }
  for (const job of runner.jobs ?? []) {
    if (!jobStates.includes(job.state)) {
      throw new Error(`runners report: job "${job.id}" has unknown state "${job.state}"`);
    }
  }
}
