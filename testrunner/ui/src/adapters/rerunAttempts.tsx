import {
  attemptStatus,
  type DetailAttempt,
  type Test as ClickyTest,
  type TestNodeAdapter,
  type TestNodeAdapterRegistry,
} from '@flanksource/clicky-ui/data';
import type { Test, TestAttempt } from '../types';

// A fixture node's attempts are the runs a "Retry from here" replaced: the
// server keeps each replaced state, detail included, and the node itself is
// the latest attempt (running while the retry runs).
function replacedAttempts(node: ClickyTest): TestAttempt[] {
  const gavel = node as Test;
  return gavel.framework === 'fixture' ? gavel.attempts ?? [] : [];
}

function nodeStatus(node: ClickyTest): string {
  if (node.running) return 'running';
  if (node.pending || node.waiting) return 'pending';
  if (node.timed_out) return 'timedout';
  if (node.failed) return 'failed';
  if (node.skipped) return 'skipped';
  return node.passed ? 'passed' : 'pending';
}

/** The node as a replaced attempt left it: its verdict, output and detail over the node's identity. */
function attemptNode(node: ClickyTest, attempt: TestAttempt): ClickyTest {
  const {
    passed: _passed, failed: _failed, skipped: _skipped, warned: _warned, aborted: _aborted,
    pending: _pending, running: _running, waiting: _waiting, timed_out: _timedOut,
    failure_detail: _failureDetail, message: _message, stdout: _stdout, stderr: _stderr, log: _log,
    duration: _duration, attempts: _attempts, detail: _detail, ...identity
  } = node as Test;
  return {
    ...identity,
    ...(attempt.passed ? { passed: true } : {}),
    ...(attempt.failed ? { failed: true } : {}),
    ...(attempt.skipped ? { skipped: true } : {}),
    ...(attempt.timed_out ? { timed_out: true } : {}),
    ...(attempt.message !== undefined ? { message: attempt.message } : {}),
    ...(attempt.stdout !== undefined ? { stdout: attempt.stdout } : {}),
    ...(attempt.stderr !== undefined ? { stderr: attempt.stderr } : {}),
    ...(attempt.log !== undefined ? { log: attempt.log } : {}),
    ...(attempt.duration !== undefined ? { duration: attempt.duration } : {}),
    ...(attempt.detail !== undefined ? { detail: attempt.detail } : {}),
  } as ClickyTest;
}

/** The header chooser's entries: each replaced attempt in the order it ran, then the node as the latest. */
export function rerunAttemptViews(node: ClickyTest): DetailAttempt[] {
  const replaced = replacedAttempts(node);
  return [
    ...replaced.map((attempt, index) => ({
      id: index + 1,
      status: attemptStatus(attempt),
      ...(attempt.duration ? { durationMs: attempt.duration / 1e6 } : {}),
      node: attemptNode(node, attempt),
    })),
    {
      id: replaced.length + 1,
      status: nodeStatus(node),
      ...(node.duration ? { durationMs: node.duration / 1e6 } : {}),
      node,
    },
  ];
}

/**
 * The attempts of a fixture node a retry reran: the detail header's attempt
 * chooser over them, and an attempt count on its tree row after the row
 * decoration `leading` (clicky's verification adapters) gives it.
 */
export function rerunAttemptsAdapter(leading: TestNodeAdapterRegistry): TestNodeAdapter {
  return {
    id: 'gavel-rerun-attempts',
    match: node => replacedAttempts(node).length > 0,
    detailAttempts: ({ node }) => rerunAttemptViews(node),
    renderRowLeading: ({ node, runner }) => {
      const count = replacedAttempts(node).length + 1;
      return (
        <>
          {leading.resolveRowLeading(node, runner)?.renderRowLeading?.({ node, runner })}
          <span
            className="shrink-0 rounded bg-muted px-1 text-[10px] leading-4 tabular-nums text-muted-foreground"
            title={`${count} attempts: retried ${count - 1} ${count === 2 ? 'time' : 'times'}`}
            data-rerun-attempts={count}
          >
            ×{count}
          </span>
        </>
      );
    },
  };
}
