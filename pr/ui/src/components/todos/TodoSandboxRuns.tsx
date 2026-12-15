// The todo detail's Sandbox tab: the todo's sandbox runs, newest first, each with its step, how it
// ended and the chain of what happened to its environment, from its creation to its deletion.
import { Timestamp } from '@flanksource/clicky-ui/data';
import { kindLabels, RunEventChain, runStatus, useSandboxRuns } from '../RunsView';

export function TodoSandboxRuns({ todoId }: { todoId: string }) {
  const runs = useSandboxRuns(todoId);
  if (runs.error) return <p role="alert" className="text-sm text-red-600">{runs.error.message}</p>;
  if (!runs.data) return <p className="text-sm text-muted-foreground">Loading sandbox runs…</p>;
  if (runs.data.length === 0) return <p className="text-sm text-muted-foreground">This todo has no sandbox runs yet.</p>;
  return (
    <ol aria-label="Sandbox runs" className="divide-y divide-border">
      {runs.data.map(run => {
        const name = [kindLabels[run.kind] ?? run.kind, run.spec?.step].filter(Boolean).join(' ');
        return (
          <li key={run.id} aria-label={name} className="flex flex-col gap-3 py-4 first:pt-0">
            <div className="flex flex-wrap items-baseline gap-x-3 gap-y-1 text-[13px]">
              <span className="text-sm font-medium text-foreground">{name}</span>
              <span>{runStatus(run)}</span>
              <span className="text-muted-foreground"><Timestamp value={run.createdAt} format="short" /></span>
              <span title={run.id} className="ml-auto max-w-[16ch] truncate font-mono text-muted-foreground">{run.id}</span>
            </div>
            {run.statusMessage && <p className="text-xs text-muted-foreground">{run.statusMessage}</p>}
            <RunEventChain run={run} />
          </li>
        );
      })}
    </ol>
  );
}
