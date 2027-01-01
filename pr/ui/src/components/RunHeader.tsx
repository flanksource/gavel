// The top of a run's page: what ran, on which model and commit, and the line of stages and events
// it went through. RunDetails is its Details tab, with the rest of what is recorded about it.
import { type ReactNode, useState } from 'react';
import { CopyButton } from '@flanksource/clicky-ui/components';
import { JsonView, type StaticIconComponent, Timestamp } from '@flanksource/clicky-ui/data';
import { UiCheck, UiChevronDown, UiChevronUp, UiChip, UiClose, UiChatDots, UiEye, UiGitBranch, UiGitCommit, UiGitMerge, UiGitPr, UiListChecks, UiLoader, UiPlay, UiUser, UiWarningTriangle, UiWrench } from '@flanksource/clicky-ui/icons';
import { useNow } from '../useNow';
import { branch, formatSeconds, formatSize, kindLabels, reason, type RunEvent, type SandboxRun } from './RunsView';
import { RunEffort, RunModel } from './todos/TodoRunCells';
import { runStages, type RunStage, type StageEvent, type StageState } from './runStages';

type Icon = StaticIconComponent;

// stepLabels say what an agent run's step does, for the steps of the PR and todo lifecycles and
// the run a comment sent to an agent starts.
const stepLabels: Record<string, [string, Icon]> = {
  comment: ['Replying to a comment', UiChatDots],
  conflicts: ['Resolving conflicts', UiGitMerge],
  failures: ['Fixing failures', UiWrench],
  review: ['Reviewing the PR', UiEye],
  triage: ['Triaging', UiListChecks],
  plan: ['Planning', UiListChecks],
  run: ['Implementing', UiWrench],
  verify: ['Verifying', UiListChecks],
};

function stepLabel(step: string): [string, Icon] {
  return stepLabels[step] ?? [step, UiPlay];
}

function Fact({ icon: FactIcon, title, children }: { icon: Icon; title: string; children: ReactNode }) {
  return (
    <span className="inline-flex min-w-0 items-center gap-1.5" title={title}>
      <FactIcon className="size-3.5 shrink-0 text-muted-foreground" aria-hidden="true" />
      {children}
    </span>
  );
}

function ExternalLink({ href, className, children }: { href?: string; className?: string; children: ReactNode }) {
  return href
    ? <a className={`hover:underline ${className ?? ''}`} href={href} target="_blank" rel="noreferrer">{children}</a>
    : <span className={className}>{children}</span>;
}

// Source is the PR or branch a run works on, when it has one, and its commit. A run on no branch
// is recorded on HEAD, which says nothing the commit doesn't.
function Source({ run }: { run: SandboxRun }) {
  const pr = run.spec?.pr;
  const ref = run.ref === 'HEAD' || run.ref?.startsWith('refs/pull/') ? '' : branch(run.ref);
  if (!pr && !ref && !run.sha) return null;
  return (
    <Fact icon={pr ? UiGitPr : ref ? UiGitBranch : UiGitCommit} title={pr ? 'Pull request' : ref ? 'Branch' : 'Commit'}>
      {pr && <ExternalLink href={pr} className="font-medium text-primary">#{pr.replace(/\/+$/, '').split('/').at(-1)}</ExternalLink>}
      {!pr && ref && (
        <ExternalLink href={run.repoUrl && `${run.repoUrl}/tree/${ref.split('/').map(encodeURIComponent).join('/')}`} className={`truncate ${run.repoUrl ? 'font-medium text-primary' : ''}`}>{ref}</ExternalLink>
      )}
      {run.sha && (
        <ExternalLink href={run.repoUrl && `${run.repoUrl}/commit/${run.sha}`}>
          <code title={run.sha} className="rounded border border-border bg-muted px-1.5 py-0.5 text-[11px]">{run.sha.slice(0, 7)}</code>
        </ExternalLink>
      )}
    </Fact>
  );
}

function RunFacts({ run }: { run: SandboxRun }) {
  const model = run.kind === 'agent' ? run.spec?.models?.[0] : undefined;
  const [step, stepIcon] = run.spec?.step ? stepLabel(run.spec.step) : [];
  const size = formatSize(run);
  return (
    <div className="mt-2 flex flex-wrap items-center gap-x-5 gap-y-1.5 text-xs">
      {model && (
        <span className="inline-flex flex-wrap items-center gap-2">
          <RunModel model={model} provider={run.spec?.provider} />
          {run.spec?.effort && <RunEffort effort={run.spec.effort} />}
          {run.spec?.requested && <span className="text-muted-foreground">in place of {run.spec.requested}</span>}
        </span>
      )}
      {step && stepIcon && <Fact icon={stepIcon} title={`Step: ${run.spec?.step}`}>{step}</Fact>}
      <Source run={run} />
      {run.user && <Fact icon={UiUser} title="Started by">{run.user}</Fact>}
      {size.length > 0 && <Fact icon={UiChip} title="Sandbox size">{size}</Fact>}
    </div>
  );
}

const stageIcons: Partial<Record<StageState, Icon>> = { done: UiCheck, failed: UiClose, warning: UiWarningTriangle, active: UiLoader };

function StageNode({ stage, createdAt, open, onToggle, picked, onPick }: {
  stage: RunStage;
  createdAt: string;
  open: boolean;
  onToggle: () => void;
  picked?: string;
  onPick: (id: string) => void;
}) {
  const StateIcon = stageIcons[stage.state];
  const { event } = stage;
  const count = stage.before.length + stage.after.length;
  const Chevron = open ? UiChevronUp : UiChevronDown;
  return (
    <li className="run-stage" data-stage={stage.id} data-state={stage.state}>
      <span className="run-stage-dot" aria-hidden="true">{StateIcon && <StateIcon className={`size-3 text-white ${stage.state === 'active' ? 'animate-spin' : ''}`} />}</span>
      <div>
        {event
          ? <button type="button" className="run-stage-title" aria-pressed={picked === event.id} title={event.message} onClick={() => onPick(event.id)}>{stage.title}</button>
          : <span className="run-stage-title">{stage.title}</span>}
        <span className="text-muted-foreground">
          {stage.detail ?? (stage.id === 'queued' ? <Timestamp value={createdAt} format="short" /> : null)}
          {count > 0 && (
            <button type="button" className="run-stage-toggle" aria-expanded={open} onClick={onToggle}>
              {count} {count === 1 ? 'event' : 'events'} <Chevron className="size-3" aria-hidden="true" />
            </button>
          )}
        </span>
      </div>
    </li>
  );
}

function EventNode({ item, stage, open, picked, onPick }: { item: StageEvent; stage: RunStage['id']; open: boolean; picked?: string; onPick: (id: string) => void }) {
  const { event } = item;
  const quick = !item.live && (item.seconds === undefined || item.seconds < 1);
  return (
    <li className="run-event" data-stage={stage} data-open={open || undefined} data-live={item.live || undefined} data-slow={item.slow || undefined} data-quick={quick || undefined}>
      <span className="run-event-dot" aria-hidden="true" />
      <button type="button" aria-pressed={picked === event.id} title={event.message} onClick={() => onPick(event.id)}>
        <span className="run-event-kind">{event.kind}</span>
        <span className="run-event-time">
          {item.seconds !== undefined && <span className="tabular-nums">{formatSeconds(item.seconds)}{item.live ? ' so far' : ''}</span>}
          {event.source !== 'gavel' && <small>{event.source}</small>}
        </span>
      </button>
    </li>
  );
}

function PickedEvent({ event }: { event: RunEvent }) {
  return (
    <div className="mt-3 border-t border-border pt-3 text-xs text-muted-foreground">
      <p>
        <span className="font-medium text-foreground">{event.kind}</span> <Timestamp value={event.at} format="short" />: <span className="break-words">{event.message || '—'}</span>
      </p>
      {event.data && Object.keys(event.data).length > 0 && (
        <section aria-label={`${event.kind} details`} className="mt-1.5">
          <JsonView data={event.data} defaultOpenDepth={1} />
        </section>
      )}
    </div>
  );
}

// RunTimeline is a run's stages with the events between them: all on one line where there is
// room, else the stages alone, each opening its events (index.css lays both out).
export function RunTimeline({ run }: { run: SandboxRun }) {
  const now = useNow();
  const [picked, setPicked] = useState<string>();
  const [opened, setOpened] = useState<RunStage['id'][]>([]);
  const stages = runStages(run, now);
  const event = run.events?.find(item => item.id === picked);
  const pick = (id: string) => setPicked(id === picked ? undefined : id);
  const toggle = (id: RunStage['id']) => setOpened(opened.includes(id) ? opened.filter(item => item !== id) : [...opened, id]);
  return (
    <div className="run-timeline">
      <ol aria-label="Run events" className="text-xs">
        {stages.flatMap(stage => {
          const open = opened.includes(stage.id);
          const node = (item: StageEvent) => <EventNode key={item.event.id} item={item} stage={stage.id} open={open} picked={picked} onPick={pick} />;
          return [
            ...stage.before.map(node),
            <StageNode key={stage.id} stage={stage} createdAt={run.createdAt} open={open} onToggle={() => toggle(stage.id)} picked={picked} onPick={pick} />,
            ...stage.after.map(node),
          ];
        })}
      </ol>
      {event && <PickedEvent event={event} />}
    </div>
  );
}

export function RunHeader({ run }: { run: SandboxRun }) {
  const why = reason(run);
  return (
    <header>
      <div className="flex items-start justify-between gap-2">
        <div className="min-w-0 flex-1">
          <h2 className="break-words text-xl font-semibold tracking-tight">{[kindLabels[run.kind] ?? run.kind, run.repo].filter(Boolean).join(' · ')}</h2>
          <RunFacts run={run} />
        </div>
        <CopyButton value={run.id} label="Copy run ID" />
      </div>
      <RunTimeline run={run} />
      {why && <p title={why} className={`mt-3 line-clamp-2 break-words text-xs ${run.status === 'failed' || run.lost ? 'text-red-700' : 'text-muted-foreground'}`}>{why}</p>}
    </header>
  );
}

type Detail = { label: string; value: ReactNode; copy?: string };

function DetailGroup({ title, items }: { title: string; items: Detail[] }) {
  const shown = items.filter(item => item.value);
  if (shown.length === 0) return null;
  return (
    <section aria-label={title}>
      <h3 className="mb-1.5 font-semibold">{title}</h3>
      <dl className="grid grid-cols-[7rem_minmax(0,1fr)] gap-x-3 gap-y-1">
        {shown.map(item => (
          <div key={item.label} className="contents">
            <dt className="leading-5 text-muted-foreground">{item.label}</dt>
            <dd className="flex min-h-5 min-w-0 items-center gap-1">
              <span className={item.copy ? 'truncate' : 'break-words'} title={item.copy}>{item.value}</span>
              {item.copy && <CopyButton value={item.copy} label={`Copy ${item.label.toLowerCase()}`} className="size-5 shrink-0" />}
            </dd>
          </div>
        ))}
      </dl>
    </section>
  );
}

export function RunDetails({ run }: { run: SandboxRun }) {
  const { spec } = run;
  const time = (at?: string) => at ? <Timestamp value={at} format="short" /> : '—';
  return (
    <div className="grid gap-x-10 gap-y-5 text-xs md:grid-cols-2 xl:grid-cols-3">
      <DetailGroup title="Time" items={[
        { label: 'Created', value: time(run.createdAt) },
        { label: 'Started', value: time(run.startedAt) },
        { label: 'Finished', value: time(run.finishedAt) },
        { label: 'Timeout', value: run.timeoutSeconds ? formatSeconds(run.timeoutSeconds) : undefined },
      ]} />
      <DetailGroup title={kindLabels[run.kind] ?? run.kind} items={[
        { label: 'Task', value: spec?.step && stepLabel(spec.step)[0] },
        { label: 'Todo', value: run.todoTitle },
        { label: 'PR', value: spec?.pr && <ExternalLink href={spec.pr} className="text-primary">{spec.pr.replace(/^https:\/\/github\.com\//, '')}</ExternalLink> },
        { label: 'Commit', value: run.sha, copy: run.sha },
        { label: 'Test cell', value: spec?.cell },
        { label: 'Args', value: spec?.args?.join(' ') },
        { label: 'Model', value: run.kind === 'agent' && spec?.models?.[0] && (spec.requested
          ? `${spec.models[0]}, in place of ${spec.requested}, which its key doesn't enable`
          : spec.models[0]) },
        { label: 'Effort', value: spec?.effort },
        { label: 'Fallbacks dropped', value: spec?.droppedFallbacks?.length && `${spec.droppedFallbacks.join(', ')}, which no LLM token enables` },
      ]} />
      <DetailGroup title="Sandbox" items={[
        { label: 'Size', value: formatSize(run) },
        { label: 'Backend', value: run.backend },
        { label: 'Template', value: run.template, copy: run.template },
        { label: 'Job', value: run.backendRef, copy: run.backendRef },
      ]} />
    </div>
  );
}
