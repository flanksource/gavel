import { outcomeFor, type Test, type TestOutcome } from '@flanksource/clicky-ui/data';

/** One run of the fixture a form edits. */
export interface RecentRun {
  id: string;
  /** Names the run to the reader, such as `#3`. */
  label: string;
  startedAt?: string;
  tests: readonly Test[];
}

/** The fixture's runs, newest first, and what clicking one does. */
export interface RecentRuns {
  runs: readonly RecentRun[];
  /** The run whose results the steps show; without one, each shows its newest. */
  selectedRun?: string | undefined;
  onSelectRun?: (id: string) => void;
}

/** A hook a page gives FixtureForm so its steps show how they did in recent runs. */
export type UseRecentRuns = () => RecentRuns;

/** What one run made of a step. */
export interface StepOutcome {
  run: RecentRun;
  node: Test;
  outcome: TestOutcome;
}

const HISTORY_LIMIT = 8;

const record = (value: unknown): Record<string, unknown> => (value !== null && typeof value === 'object' && !Array.isArray(value) ? value as Record<string, unknown> : {});
const text = (value: unknown): string => (typeof value === 'string' ? value : '');

/** How a step did in each of the newest runs that have it, in the order of runs. */
export function recentStepOutcomes(runs: readonly RecentRun[], step: unknown): StepOutcome[] {
  const { id, name } = record(step);
  const wanted = { id: text(id), name: text(name) || text(id) };
  if (!wanted.name) return [];
  const outcomes: StepOutcome[] = [];
  for (const run of runs) {
    const node = findStep(run.tests, wanted);
    const outcome = node && outcomeFor(node);
    if (outcome) outcomes.push({ run, node, outcome });
    if (outcomes.length === HISTORY_LIMIT) break;
  }
  return outcomes;
}

/** The newest result there is: a step still queued in a run keeps its earlier one. */
export function latestOutcome(outcomes: readonly StepOutcome[]): StepOutcome | undefined {
  return outcomes.find(({ outcome }) => outcome !== 'pending');
}

/** What the selected run made of a step, else the step's newest result. */
export function shownOutcome({ runs, selectedRun }: RecentRuns, step: unknown): StepOutcome | undefined {
  return selectedRun === undefined
    ? latestOutcome(recentStepOutcomes(runs, step))
    : recentStepOutcomes(runs.filter(run => run.id === selectedRun), step)[0];
}

// A step is its id. Only where the step or the result has none does the name decide.
function findStep(tests: readonly Test[], wanted: { id: string; name: string }): Test | undefined {
  for (const test of tests) {
    const detail = record(test.detail);
    const id = text(record(detail.step).id);
    const named = test.name === wanted.name && test.framework !== 'section';
    if (detail.iteration === undefined && (wanted.id && id ? id === wanted.id : named)) return test;
    const nested = findStep(test.children ?? [], wanted);
    if (nested) return nested;
  }
  return undefined;
}
