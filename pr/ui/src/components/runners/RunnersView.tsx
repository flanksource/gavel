// The Runners page: what of mine waits and why, what runs where, and whether my runners are well.
import { CopyButton, DetailEmptyState } from '@flanksource/clicky-ui/components';
import { Callout } from '@flanksource/clicky-ui/data';
import { UiServer } from '@flanksource/clicky-ui/icons';
import { Spinner } from '../../icons/Spinner';
import { RelativeTime } from '../RelativeTime';
import type { Runner, RunnersReport } from './report';
import { RunnerCard } from './RunnerCard';
import { headline, sortRunners, waitingSentence } from './summary';
import { useRunnersStream, type StreamLoss } from './useRunnersStream';

const addCommand = 'gavel remote add <name> <user@host>';

export function RunnersView() {
  const { report, loss, invalid } = useRunnersStream();
  return (
    <div className="h-full overflow-y-auto bg-muted p-3 sm:p-6">
      <div className="mx-auto flex max-w-4xl flex-col gap-3">
        {report ? <Headline runners={report.runners} /> : <h2 className="text-lg font-semibold text-foreground">Runners</h2>}
        {loss && <Lost loss={loss} report={report} />}
        {invalid && <div role="alert"><Callout variant="caution" label="Invalid update">{invalid}</Callout></div>}
        {report?.error && <div role="alert"><Callout variant="caution" label="Runners not listed">{report.error}</Callout></div>}
        {report ? <Runners report={report} /> : !loss && !invalid && (
          <p className="text-sm text-muted-foreground"><Spinner className="mr-1" />Loading runners…</p>
        )}
      </div>
    </div>
  );
}

function Headline({ runners }: { runners: Runner[] }) {
  const waiting = sortRunners(runners).flatMap(runner => (runner.jobs ?? [])
    .filter(job => job.state === 'queued')
    .map(job => ({ job, runner: runner.name })));
  const unusable = runners.filter(runner => runner.health === 'error').length;
  return (
    <div className="flex flex-col gap-1">
      <h2 className="text-lg font-semibold text-foreground">{headline(runners)}</h2>
      {waiting.map(({ job, runner }) => (
        <p key={`${runner}/${job.id}`} className="text-sm text-foreground">
          <span>{waitingSentence(job, runner)}</span>
          <span className="text-muted-foreground"> · {job.description}</span>
        </p>
      ))}
      {unusable > 0 && <p className="text-xs text-destructive">{unusable} {unusable === 1 ? 'runner' : 'runners'} can't take work</p>}
    </div>
  );
}

function Lost({ loss, report }: { loss: StreamLoss; report: RunnersReport | undefined }) {
  return (
    <div role="alert">
      <Callout variant="warning" label="Connection lost">
        {report && <span>Showing the runners as checked <RelativeTime iso={report.checkedAt} />. </span>}
        {loss.reason && <span>{loss.reason}. </span>}
        <span>{loss.final ? 'Reload the page to try again.' : 'Reconnecting…'}</span>
      </Callout>
    </div>
  );
}

function Runners({ report }: { report: RunnersReport }) {
  if (!report.runners.length) {
    if (report.error) return null;
    return (
      <DetailEmptyState
        icon={UiServer}
        label="No runners configured"
        description={(
          <span className="inline-flex flex-wrap items-center justify-center gap-1">
            Add one with <code>{addCommand}</code>
            <CopyButton value={addCommand} label="Copy the add command" />
          </span>
        )}
      />
    );
  }
  return <>{sortRunners(report.runners).map(runner => <RunnerCard key={runner.name} runner={runner} />)}</>;
}
