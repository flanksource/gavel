import { createContext, useContext, useMemo, useState, type ReactNode } from 'react';
import { Button, type TabItem } from '@flanksource/clicky-ui/components';
import {
  OutcomeIcon, TEST_OUTCOMES, TestDetailPanel, TestRunnerProvider, emptyTestFilters, formatRelativeTime, formatTestDuration, verificationAdapters,
  type TestOutcome, type TestRunnerContext,
} from '@flanksource/clicky-ui/data';
import { useDeferredDetail } from '../hooks/use-deferred-detail';
import { stepFileUrl } from '../stepFiles';
import type { Test } from '../types';
import { recentStepOutcomes, shownOutcome, type RecentRuns, type StepOutcome, type UseRecentRuns } from '../stepHistory';
import type { HostedTab } from './fixtureContext';
import { useStepPosition } from './stepDrafts';

const NO_RUNS: RecentRuns = { runs: [] };
const useNoRuns: UseRecentRuns = () => NO_RUNS;
const RecentRunsContext = createContext<RecentRuns>(NO_RUNS);

/** Gives the steps below it the recent runs useRecentRuns returns. The hook must be the same one on every render. */
export function RecentRunsProvider({ useRecentRuns = useNoRuns, children }: { useRecentRuns?: UseRecentRuns | undefined; children: ReactNode }) {
  return <RecentRunsContext.Provider value={useRecentRuns()}>{children}</RecentRunsContext.Provider>;
}

const SQUARES: Record<TestOutcome, string> = {
  passed: 'bg-emerald-500',
  failed: 'bg-red-500',
  errored: 'bg-red-500',
  timedout: 'bg-amber-500',
  warned: 'bg-amber-500',
  running: 'bg-blue-400',
  skipped: 'bg-slate-300 dark:bg-slate-600',
  aborted: 'bg-slate-300 dark:bg-slate-600',
  pending: 'bg-slate-200 dark:bg-slate-700',
};

const age = (startedAt?: string) => (startedAt ? formatRelativeTime(new Date(startedAt)) : '');
const describe = ({ run, outcome }: StepOutcome) => [run.label, TEST_OUTCOMES[outcome].label, age(run.startedAt)].filter(Boolean).join(' · ');

/** A step row's outcome in the run shown and how long it took, then a square for each recent run, the newest last. */
export function StepHistory({ step }: { step: unknown }) {
  const recent = useContext(RecentRunsContext);
  const { runs, onSelectRun, selectedRun } = recent;
  const position = useStepPosition(step);
  const outcomes = useMemo(() => recentStepOutcomes(runs, step, position), [runs, step, position]);
  const latest = useMemo(() => shownOutcome(recent, step, position), [recent, step, position]);
  if (outcomes.length === 0) return null;
  return (
    <span className="flex shrink-0 items-center gap-2 text-xs text-muted-foreground tabular-nums">
      {latest && (
        <span className="inline-flex items-center gap-1" title={describe(latest)}>
          <OutcomeIcon outcome={latest.outcome} />
          <span className="max-sm:hidden">{formatTestDuration(latest.node.duration ?? 0)}</span>
        </span>
      )}
      <span role="group" aria-label="Recent runs" className="flex items-center gap-0.5 max-sm:hidden">
        {[...outcomes].reverse().map(result => {
          const label = describe(result);
          const square = <span className={`block h-2.5 w-2.5 rounded-sm ${SQUARES[result.outcome]} ${result.run.id === selectedRun ? 'ring-2 ring-ring ring-offset-1 ring-offset-background' : ''}`} />;
          return onSelectRun ? (
            <Button key={result.run.id} type="button" variant="ghost" className="h-auto rounded-sm p-0.5" aria-label={label} aria-pressed={result.run.id === selectedRun} title={label} onClick={() => onSelectRun(result.run.id)}>
              {square}
            </Button>
          ) : <span key={result.run.id} role="img" aria-label={label} title={label}>{square}</span>;
        })}
      </span>
    </span>
  );
}

const WENT_WELL = new Set<TestOutcome>(['passed', 'skipped']);
const ignore = () => {};

/** What the run shown made of the step, and whether the step opens on it: only when it did not go well. */
export function useStepResult(step: unknown): { latest: StepOutcome; opens: boolean } | undefined {
  const recent = useContext(RecentRunsContext);
  const position = useStepPosition(step);
  const latest = useMemo(() => shownOutcome(recent, step, position), [recent, step, position]);
  // Settled once, so a run that ends while a step is being edited does not turn the tab.
  const [opens] = useState(() => !!latest && !WENT_WELL.has(latest.outcome));
  return latest && { latest, opens };
}

export function StepResult({ latest }: { latest: StepOutcome }) {
  const { run, outcome } = latest;
  const { base } = useContext(RecentRunsContext);
  const detail = useDeferredDetail(base ?? '', base === undefined ? null : latest.node as Test);
  const node = (detail.node ?? latest.node) as StepOutcome['node'];
  const adapters = useMemo(() => verificationAdapters(base === undefined ? {} : { fileUrl: stepFileUrl(base) }), [base]);
  const runner = useMemo((): TestRunnerContext => ({
    tests: [node], selected: node, done: !node.running, filters: emptyTestFilters(), expandAll: null, busy: {}, adapters,
    onSelect: ignore, onFiltersChange: ignore, onExpandAllChange: ignore,
  }), [node, adapters]);
  return (
    <>
      <p className="flex items-center gap-2 text-xs text-muted-foreground tabular-nums">
        <OutcomeIcon outcome={outcome} />
        <span className="font-medium text-foreground">{TEST_OUTCOMES[outcome].label}</span>
        <span className="min-w-0 truncate">{[run.label, age(run.startedAt), formatTestDuration(node.duration ?? 0)].filter(Boolean).join(' · ')}</span>
      </p>
      {detail.error && <p role="alert" className="text-xs text-destructive">The rest of this result could not be read: {detail.error}</p>}
      <div className="h-96 min-w-0 overflow-hidden rounded-md border border-border">
        <TestRunnerProvider value={runner}><TestDetailPanel header="actions" /></TestRunnerProvider>
      </div>
    </>
  );
}

/** A form's tab as the tab strip draws it. */
export function tabItem({ outcome, initial: _initial, label, ...tab }: HostedTab): TabItem {
  return { ...tab, label: outcome ? <span className="inline-flex items-center gap-1"><OutcomeIcon outcome={outcome} />{label}</span> : label };
}
