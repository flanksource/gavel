import { useState } from 'react';
import { useQuery } from '@tanstack/react-query';
import { SessionApprovalsPanel } from '@flanksource/clicky-ui/ai';
import { Button } from '@flanksource/clicky-ui/components';
import { stripAnsi } from '../ansi';
import { currentAuthMode, fetchJSON, HttpError, mutationJSON } from '../query';
import type { GavelResultsSummary, PRInfo, PRItem, Project, TodoSessionApproval } from '../types';
import { approvalAnswer, type ApprovalAnswer } from './sessions/approvalAnswers';

interface Action { step: { name: string }; event: { id: string; type: string; body: string; author: string }; reason: string }
interface Run {
  id: string;
  sessionId: string;
  specProfile: string;
  state: string;
  error?: string;
  resultText?: string;
  canControl?: boolean;
  sandboxRunId?: string;
  approvals?: TodoSessionApproval[];
}
interface Context { headSha: string; definition: string; actions: Action[]; runs: Run[]; ciIncomplete?: boolean; sandboxUnavailable?: boolean }
interface HostedPreview {
  model: string;
  mode: string;
  branch: string;
  base: string;
  readOnly: boolean;
  blocked: boolean;
  warning?: string;
  specHash: string;
  spec: { system?: string; appendSystem?: string; user: string };
}
type Prepared = HostedPreview | { spec: unknown; specHash: string; model?: never };
type Request = { operation: 'preview'; action: Action }
  | { operation: 'start' }
  | { operation: 'cancel'; runId: string }
  | ({ operation: 'approval'; runId: string; approvalId: string } & ApprovalAnswer);

const progress = { preview: 'Preparing preview…', start: 'Starting run…', cancel: 'Cancelling run…', approval: 'Sending decision…' };
const runLabels: Record<string, string> = { review: 'PR review', failures: 'CI fix', comment: 'Comment follow-up' };

function isActive(run: Run) {
  return ['pending', 'running', 'waiting'].includes(run.state);
}

function actionLabel({ step, event }: Action) {
  switch (event.type) {
    case 'test.failure': return 'Fix failing tests';
    case 'lint.failure': return 'Fix lint violations';
    case 'pr.comment': return 'Address comment';
    default: return step.name === 'review' ? 'Review current changes' : step.name;
  }
}

function FailureDetails({ event }: { event: Action['event'] }) {
  if (event.type !== 'test.failure' && event.type !== 'lint.failure') return null;
  try {
    const summary: GavelResultsSummary = JSON.parse(event.body);
    const tests = event.type === 'test.failure';
    const count = tests ? summary.testsFailed : summary.lintViolations;
    const examples = tests ? summary.failures : summary.lint?.flatMap(linter =>
      (linter.violations ?? []).map(violation => ({ ...violation, name: linter.linter })));
    return <div className="mt-1 space-y-1 break-words text-xs text-muted-foreground">
      <p>{summary.stickyId && `${summary.stickyId} · `}{count} {tests ? 'failed' : count === 1 ? 'violation' : 'violations'}</p>
      {examples?.slice(0, 2).map(({ file, line, name, message }) => <p key={JSON.stringify([name, file, line, message])} className="line-clamp-2">
        <span className="font-medium text-foreground">{name}</span>{file && ` · ${file}${line ? `:${line}` : ''}`}{message && ` — ${stripAnsi(message)}`}
      </p>)}
    </div>;
  } catch {
    return <p className="text-xs text-muted-foreground">Failure details unavailable.</p>;
  }
}

function HostedPrompt({ preview, onStart, disabled }: { preview: HostedPreview; onStart: () => void; disabled: boolean }) {
  const { model, mode, branch, base, readOnly, spec } = preview;
  return <section aria-label="PR lifecycle preview" className="mt-3 space-y-2 break-words border-t border-border pt-3 text-sm">
    <p>{readOnly ? <>Review <code>{branch}</code> against <code>{base}</code> without changing either branch.</>
      : <>The agent may push changes to <code>{branch}</code> without rewriting its history.</>}</p>
    <div className="flex flex-wrap items-center gap-2 text-xs text-muted-foreground">
      <span>Model: <code>{model}</code></span>
      {mode && <span>Mode: {mode}</span>}
    </div>
    {preview.warning && <p role="status" className="text-muted-foreground">{preview.warning}</p>}
    <details>
      <summary className="cursor-pointer text-xs text-muted-foreground">View resolved prompt</summary>
      <pre className="max-h-80 overflow-auto whitespace-pre-wrap rounded bg-muted p-3 text-xs">{[spec.system, spec.appendSystem, spec.user].filter(Boolean).join('\n\n')}</pre>
    </details>
    <Button size="sm" disabled={disabled || preview.blocked || !preview.specHash} onClick={onStart}>
      {readOnly ? 'Start review' : 'Start fix'}
    </Button>
  </section>;
}

export function PRLifecycleActions({ pr, info, projects }: { pr: PRItem; info?: PRInfo; projects: Project[] }) {
  const [open, setOpen] = useState(false);
  const [preview, setPreview] = useState<{ action: Action; context: Context; updatedAt: number; result: Prepared }>();
  const [error, setError] = useState('');
  const [busy, setBusy] = useState<Request['operation']>();
  const hosted = currentAuthMode() === 'clerk';
  const project = projects.find(item => item.repos.includes(pr.repo));
  const params = new URLSearchParams({ repo: pr.repo, number: String(pr.number) });
  if (!hosted && project) params.set('project', project.name);
  const url = `/api/pr/lifecycle?${params}`;
  const queryKey = ['pr-lifecycle', url, pr.updatedAt, info?.headRefOid, info?.baseRefOid, info?.mergeable];
  const query = useQuery({
    queryKey,
    queryFn: ({ signal }) => fetchJSON<Context>({ url, signal, context: 'Load lifecycle actions' }),
    enabled: open && (hosted || !!project),
    staleTime: hosted ? Infinity : 0,
  });
  const data = query.isError ? undefined : query.data;
  // A full snapshot already contains history. Only poll the cheap endpoint until a run finishes.
  const history = useQuery({
    queryKey: ['pr-lifecycle-history', url, query.dataUpdatedAt],
    queryFn: async ({ signal, client }) => {
      const result = await fetchJSON<{ runs: Run[] }>({ url: `${url}&history=1`, signal, context: 'Load lifecycle history' });
      if (hosted && data && !result.runs?.some(isActive)) {
        const previous = new Map(data.runs?.map(run => [run.id, run.state]));
        if (result.runs?.some(run => previous.get(run.id) !== run.state)) {
          await client.invalidateQueries({ queryKey, exact: true }, { cancelRefetch: false });
        }
      }
      return result;
    },
    enabled: hosted && open && !!data,
    initialData: hosted && data ? { runs: data.runs } : undefined,
    staleTime: Infinity,
    refetchInterval: q => q.state.data?.runs?.some(isActive) ? 3000 : false,
  });
  const runs = history.data?.runs ?? data?.runs ?? [];
  const active = runs.some(isActive);
  const refresh = query.refetch;

  const actions = data?.actions ?? [];
  const prepared = preview && preview.context === data && preview.updatedAt === query.dataUpdatedAt && !query.isFetching ? preview.result : undefined;
  const disabled = !!busy || query.isFetching || active || !!history.error || history.isFetching;
  async function act(request: Request) {
    if (busy) return;
    const { operation } = request;
    // Hosted serve answers cancel and approval before it loads the lifecycle context, so a run
    // stays controllable while that context fails to load.
    if (!data && !(hosted && (operation === 'cancel' || operation === 'approval'))) return;
    const selection = data && { headSha: data.headSha, definition: data.definition };
    if (operation === 'start' && (!prepared?.specHash || disabled)) return;
    setBusy(operation); setError('');
    setPreview(undefined);
    try {
      const post = { url, method: 'POST', context: `Lifecycle ${operation}` } as const;
      if (operation === 'preview' || operation === 'start') {
        const action = operation === 'preview' ? request.action : preview?.action;
        if (!action || !data) return;
        const result = await mutationJSON<Prepared>({ ...post, body: {
          operation, ...selection, step: action.step.name, eventId: action.event.id,
          specHash: operation === 'start' ? prepared?.specHash : undefined,
        } });
        if (operation === 'preview') {
          setPreview({ action, context: data, updatedAt: query.dataUpdatedAt, result });
          return;
        }
      } else {
        await mutationJSON({ ...post, body: operation === 'cancel' ? { ...request, ...selection } : request });
      }
      if (hosted) await history.refetch();
      else await refresh();
    } catch (cause) {
      if (cause instanceof HttpError && cause.status === 409) await refresh();
      if (operation === 'approval') throw cause; // SessionApprovalsPanel shows the error on the request.
      setError(cause instanceof Error ? cause.message : String(cause));
    } finally { setBusy(undefined); }
  }
  return <details className="my-4 rounded border border-border p-3" onToggle={event => {
    if (event.target !== event.currentTarget) return;
    setOpen(event.currentTarget.open);
    if (hosted && event.currentTarget.open && data) void history.refetch();
  }}>
    <summary className="cursor-pointer text-sm font-medium">Lifecycle actions</summary>
    {open && <div className="mt-3 space-y-3">
      {!hosted && !project && <p className="text-sm text-muted-foreground">Register this repository with a local project to run lifecycle actions.</p>}
      <p className="text-xs text-muted-foreground">{hosted ? 'Preview an action before starting an agent. Previews don’t change this PR.' : 'Actions start manually.'} CI fixes require Gavel results for the latest commit.</p>
      {data?.sandboxUnavailable && <p className="text-xs text-muted-foreground">This organization has no sandbox configured for agent runs.</p>}
      {data?.ciIncomplete && <p role="status" className="text-xs text-muted-foreground">Some CI results could not be verified. Check GitHub Actions read access and refresh.</p>}
      {(error || query.error || history.error) && <p role="alert" className="break-words text-sm text-destructive">{error || query.error?.message || history.error?.message}</p>}
      {(query.isFetching || busy) && <p role="status" className="text-sm">{busy ? progress[busy] : 'Loading lifecycle context…'}</p>}
      {(hosted || project) && <Button size="sm" variant="outline" disabled={!!busy || query.isFetching} onClick={() => { setPreview(undefined); setError(''); void refresh(); }}>Refresh lifecycle context</Button>}
      {hosted && active && <p role="status" className="text-sm">A run is active. See lifecycle history below.</p>}
      {actions.map(action => <div key={`${action.step.name}:${action.event.id}`} className="rounded border border-border p-2">
        <div className="flex flex-wrap items-center justify-between gap-2">
          <span className="text-sm">{hosted ? actionLabel(action) : `${action.step.name} · ${action.event.type}`}{action.event.author ? ` · ${action.event.author}` : ''}</span>
          <Button size="sm" variant="outline" disabled={disabled} aria-label={hosted ? `Preview: ${actionLabel(action)}` : undefined} onClick={() => void act({ operation: 'preview', action })}>
            {hosted ? 'Preview' : `Preview ${action.step.name}`}
          </Button>
        </div>
        {hosted && <FailureDetails event={action.event} />}
        {!hosted && action.reason && <p className="mt-1 break-words font-mono text-xs text-muted-foreground">{action.reason}</p>}
        {action.event.body && (!hosted || action.event.type === 'pr.comment') && <p className="mt-2 max-h-32 overflow-y-auto whitespace-pre-wrap break-words text-xs">{action.event.body}</p>}
        {hosted && preview?.action === action && prepared?.model !== undefined && <HostedPrompt
          preview={prepared}
          disabled={disabled || !!data?.sandboxUnavailable}
          onStart={() => void act({ operation: 'start' })}
        />}
      </div>)}
      {data && !actions.length && <p className="text-sm">No lifecycle steps match this PR.</p>}
      {!hosted && prepared && preview && <section aria-label="PR lifecycle preview" className="space-y-2">
        <h3 className="text-sm font-medium">Resolved prompt · {preview.action.step.name}</h3>
        <pre className="max-h-80 overflow-auto rounded bg-muted p-3 text-xs">{JSON.stringify(prepared.spec, null, 2)}</pre>
        <Button disabled={disabled} onClick={() => void act({ operation: 'start' })}>Start {preview.action.step.name}</Button>
      </section>}
      {!!runs.length && <section aria-label="Lifecycle history" className="space-y-2">
        <h3 className="text-sm font-medium">Lifecycle history</h3>
        {runs.map(run => <div key={run.id} className="rounded border border-border p-2 text-sm">
          <div className="flex flex-wrap items-center gap-2">
            {hosted ? <span>{runLabels[run.specProfile] ?? run.specProfile} · {run.state}</span>
              : <a className="underline" href={`/sessions/${run.sessionId}?project=${encodeURIComponent(project?.name ?? '')}`}>{run.specProfile} · {run.state}</a>}
            {hosted && run.sandboxRunId && <a className="underline" href={`/runs/${encodeURIComponent(run.sandboxRunId)}`}>View run</a>}
            {isActive(run) && (!hosted || run.canControl) && <Button size="sm" variant="outline" disabled={!!busy} onClick={() => void act({ operation: 'cancel', runId: run.id })}>Cancel {hosted ? 'run' : run.specProfile}</Button>}
          </div>
          {hosted && isActive(run) && run.canControl && !!run.approvals?.length && <fieldset disabled={!!busy} className="mt-2 min-w-0">
            <SessionApprovalsPanel
              approvals={undefined}
              requests={run.approvals.map(item => ({ id: item.approvalId, toolCallId: item.toolUseId, kind: 'tool_approval', state: 'pending', tool: item.tool, input: item.input, request: item.request }))}
              onResolve={(approvalId, action, message, fields) => act({
                operation: 'approval', runId: run.id, approvalId,
                ...approvalAnswer({ ...fields, allow: action === 'approve', message }, run.approvals?.find(item => item.approvalId === approvalId)),
              })}
            />
          </fieldset>}
          {run.error && run.state !== 'cancelled' && <p className="mt-1 break-words text-destructive">{run.error}</p>}
          {run.resultText && run.resultText !== run.error && <p className="mt-1 max-h-40 overflow-y-auto whitespace-pre-wrap break-words">{run.resultText}</p>}
        </div>)}
      </section>}
    </div>}
  </details>;
}
