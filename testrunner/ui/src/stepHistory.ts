import { outcomeFor, type Test, type TestOutcome } from '@flanksource/clicky-ui/data';
import { stepKind } from './fixtureFields';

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
  /** Where the runs' files and long details are read from, for a page whose server keeps them. */
  base?: string;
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
export function recentStepOutcomes(runs: readonly RecentRun[], step: unknown, position = 0): StepOutcome[] {
  const { id, name } = record(step);
  const wanted = { id: text(id), name: text(name) || text(id) };
  if (!wanted.name && !position) return [];
  const outcomes: StepOutcome[] = [];
  for (const run of runs) {
    const node = wanted.name ? findStep(run.tests, wanted) : findTest(run.tests, test => {
      const ref = record(record(test.detail).step);
      return ref.position === position && ref.kind === stepKind(record(step)) && !ref.id;
    });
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
export function shownOutcome({ runs, selectedRun }: RecentRuns, step: unknown, position = 0): StepOutcome | undefined {
  return selectedRun === undefined
    ? latestOutcome(recentStepOutcomes(runs, step, position))
    : recentStepOutcomes(runs.filter(run => run.id === selectedRun), step, position)[0];
}

const stepId = (test: Test) => text(record(record(test.detail).step).id);

// A step is its id. Only where the step or every result lacks it does the name decide.
function findStep(tests: readonly Test[], { id, name }: { id: string; name: string }): Test | undefined {
  return (id ? findTest(tests, test => stepId(test) === id) : undefined)
    ?? findTest(tests, test => {
      if (test.name !== name || test.framework === 'section') return false;
      if (test.framework === 'fixture' && test.children && !record(test.detail).step) return false;
      return !(id && stepId(test));
    });
}

function findTest(tests: readonly Test[], matches: (test: Test) => boolean): Test | undefined {
  for (const test of tests) {
    if (record(test.detail).iteration === undefined && matches(test)) return test;
    const nested = findTest(test.children ?? [], matches);
    if (nested) return nested;
  }
  return undefined;
}
