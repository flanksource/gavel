import { verifyReportTests } from '@flanksource/clicky-ui/data';
import type { RecentRun } from '@flanksource/gavel/testrunner';
import type { TodoSessionDetailResponse } from '../../types';
import { verificationAttempts } from './verificationReport';

/** The todo's verification attempts as the runs its fixture's steps show their results in, newest first. */
export function attemptRuns(detail: TodoSessionDetailResponse | null): RecentRun[] {
  return verificationAttempts(detail).attempts.flatMap(({ attempt, report }) => {
    if (!report) return [];
    return [{
      id: attempt.promptRunId,
      label: attempt.step === 'verify' ? `#${attempt.ordinal}` : `${attempt.step} #${attempt.ordinal}`,
      startedAt: attempt.startedAt || attempt.queuedAt || attempt.createdAt,
      tests: verifyReportTests(report),
    }];
  });
}
