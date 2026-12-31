// One runner of the Runners page: its health, slots and load, my jobs on it, and the rest on demand.
import { CopyButton, Panel, Section, type PanelTone } from '@flanksource/clicky-ui/components';
import { Badge, KeyValueList, ProgressBar, type BadgeTone } from '@flanksource/clicky-ui/data';
import { UiLinkExternal, UiServer } from '@flanksource/clicky-ui/icons';
import { TraceLink, UseFacts } from '@flanksource/gavel/testrunner';
import type { ReactNode } from 'react';
import { Spinner } from '../../icons/Spinner';
import { Elapsed } from '../Elapsed';
import type { Runner, RunnerHealth, RunnerJob, RunnerJobState } from './report';
import { attachCommand, formatGiB, healthWord, jobStateLabel, loadFacts, slotsUsedByOthers, sortJobs } from './summary';

const healthTones: Record<RunnerHealth, BadgeTone> = { checking: 'neutral', ok: 'success', warning: 'warning', error: 'danger' };
const panelTones: Record<RunnerHealth, PanelTone> = { checking: 'default', ok: 'default', warning: 'warning', error: 'danger' };
const jobTones: Record<RunnerJobState, BadgeTone> = { running: 'info', preparing: 'neutral', queued: 'warning' };

// A disclosure without a box of its own inside the runner's panel.
const quiet = { className: 'border-0 bg-transparent', headerClassName: 'border-0 px-0 py-0 text-muted-foreground', bodyClassName: 'px-0 pb-0' };

export function RunnerCard({ runner }: { runner: Runner }) {
  return (
    <section aria-label={runner.name} className="min-w-0">
      <Panel
        title={runner.name}
        icon={UiServer}
        tone={panelTones[runner.health]}
        bodyClassName="flex flex-col gap-2"
        actions={(
          <>
            {runner.health === 'checking' && <Spinner className="text-muted-foreground" />}
            <Badge tone={healthTones[runner.health]} size="md">{healthWord(runner)}</Badge>
          </>
        )}
        {...(runner.dashboardUrl ? { footer: <DashboardLink url={runner.dashboardUrl} /> } : {})}
      >
        {runner.health === 'checking' ? <p className="text-xs text-muted-foreground">Checking this runner…</p> : <RunnerBody runner={runner} />}
      </Panel>
    </section>
  );
}

function RunnerBody({ runner }: { runner: Runner }) {
  const jobs = sortJobs(runner.jobs ?? []);
  return (
    <>
      <Capacity runner={runner} />
      <Problem runner={runner} />
      {jobs.length > 0 && (
        <ul className="divide-y divide-border rounded-md border border-border">
          {jobs.map(job => <JobRow key={job.id} job={job} runner={runner.name} />)}
        </ul>
      )}
      <Section title="Details" {...quiet}><Details runner={runner} /></Section>
    </>
  );
}

function DashboardLink({ url }: { url: string }) {
  return (
    <a href={url} target="_blank" rel="noreferrer" title="Logs, stop a job or leave the queue" className="inline-flex items-center gap-1 text-xs text-primary hover:underline">
      <UiLinkExternal />
      Builder dashboard: logs, stop, leave queue
    </a>
  );
}

function Capacity({ runner }: { runner: Runner }) {
  const { slots, slotsError } = runner;
  const others = slotsUsedByOthers(runner);
  const load = loadFacts(runner.resources);
  if (!slots && !slotsError && !load.length) return null;
  return (
    <div className="flex flex-wrap items-center gap-x-4 gap-y-1 text-xs text-muted-foreground">
      {slots && (
        <span className="flex items-center gap-2">
          <ProgressBar className="w-20" total={slots.limit} label={`Job slots of ${runner.name}`} segments={[{ count: slots.used, color: 'bg-blue-500', label: 'in use' }]} />
          <span className="font-medium text-foreground">{slots.used} of {slots.limit} in use</span>
        </span>
      )}
      {others > 0 && <span>{others} used by others</span>}
      {slots && slots.queued > 0 && <span>{slots.queued} waiting</span>}
      {load.map(fact => <span key={fact}>{fact}</span>)}
      {slotsError && <span className="text-destructive">Job slots unknown: {slotsError}</span>}
    </div>
  );
}

function Problem({ runner }: { runner: Runner }) {
  // What could be better about a healthy runner is a detail.
  const hint = runner.health === 'ok' ? undefined : runner.hint;
  if (!hint && !runner.error) return null;
  return (
    <div className="flex flex-col gap-1">
      {hint && <p className="text-xs text-foreground">{hint}</p>}
      {runner.error && (
        <Section title="Full error" {...quiet}>
          <pre className="whitespace-pre-wrap break-words rounded bg-muted p-2 text-xs text-foreground">{runner.error}</pre>
        </Section>
      )}
    </div>
  );
}

function JobRow({ job, runner }: { job: RunnerJob; runner: string }) {
  const command = attachCommand(job, runner);
  return (
    <li className="flex flex-col gap-1 px-2 py-1.5">
      <div className="flex flex-wrap items-center gap-x-2 gap-y-1">
        <span className="min-w-0 break-words text-sm font-medium text-foreground">{job.description}</span>
        {job.repo && <span className="min-w-0 truncate text-xs text-muted-foreground">{job.repo}</span>}
        <span className="ml-auto flex items-center gap-2 text-xs text-muted-foreground">
          <Badge tone={jobTones[job.state]} size="md">{jobStateLabel(job)}</Badge>
          <Elapsed startedAt={job.state === 'queued' ? job.created : (job.started ?? job.created)} running />
        </span>
      </div>
      {(job.usage || job.ai?.length || job.traceUrl) && (
        <div className="flex flex-wrap items-center gap-x-3 gap-y-1">
          <UseFacts usage={job.usage} ai={job.ai} />
          {job.traceUrl && <TraceLink url={job.traceUrl} what={job.description} />}
        </div>
      )}
      <div className="flex items-center gap-1">
        <code className="min-w-0 break-all text-[11px] text-muted-foreground">{command}</code>
        <CopyButton value={command} label={`Copy attach command for ${job.description}`} />
      </div>
    </li>
  );
}

function Details({ runner }: { runner: Runner }) {
  const { resources } = runner;
  const memory = resources?.memoryBytes ?? resources?.hostMemoryBytes;
  const items: [string, ReactNode][] = [
    ['Status', runner.summary === healthWord(runner) ? undefined : runner.summary],
    ['Advice', runner.health === 'ok' ? runner.hint : undefined],
    ['Dashboard', runner.dashboardHint],
    ['Kind', runner.kind],
    ['Version', runner.version],
    ['Commit', runner.commit],
    ['Built', runner.built],
    ['Protocol', runner.protocol],
    ['Platform', runner.platform],
    ['URL', runner.url],
    ['API', runner.api],
    ['Proxy', runner.proxy ? 'yes' : undefined],
    ['CPUs', resources?.cpus ?? resources?.hostCpus],
    ['Memory', memory ? `${formatGiB(memory)} GiB` : undefined],
  ];
  return (
    <KeyValueList
      hideEmpty
      items={items.map(([label, value]) => ({ key: label, label, value }))}
      rowClassName="grid-cols-[5rem_minmax(0,1fr)] py-1"
      valueClassName="break-all text-xs"
    />
  );
}
