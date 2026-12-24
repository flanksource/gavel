// "@flanksource/gavel/testrunner/hooks" — the reusable data hooks.
export { useTestRun } from './hooks/use-test-run';
export type { ActionResult, EventSourceLike, UseTestRunOptions, UseTestRunResult } from './hooks/use-test-run';
export { replaceNode, useDeferredDetail } from './hooks/use-deferred-detail';
export type { DeferredDetailState } from './hooks/use-deferred-detail';
export {
  PROCESS_TRACE_ENDED,
  SAMPLE_WINDOW,
  useProcessTrace,
} from './hooks/use-process-trace';
export type { ProcessTraceState, UseProcessTraceOptions } from './hooks/use-process-trace';
