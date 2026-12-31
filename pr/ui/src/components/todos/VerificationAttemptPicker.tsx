import { useState } from 'react';
import { Button, Combobox, Modal } from '@flanksource/clicky-ui/components';
import { UiError, UiPass, UiStop, UiWarningTriangle } from '@flanksource/clicky-ui/icons';
import { Spinner } from '../../icons/Spinner';
import { ageShort } from '../../utils';
import { formatDuration } from './TodoSessionTimer';
import { VerificationAttemptSession } from './VerificationAttemptSession';
import type { AttemptOutcome, VerificationAttemptEntry } from './verificationReport';

/**
 * Picks the verification attempt whose results the page shows, newest first,
 * and opens the agent session behind it when one was recorded.
 */
export function VerificationAttemptPicker({ attempts, shown, loading, onSelect }: {
  attempts: readonly VerificationAttemptEntry[];
  shown: VerificationAttemptEntry | null;
  loading: boolean;
  onSelect: (promptRunId: string) => void;
}) {
  const [sessionOpen, setSessionOpen] = useState(false);
  if (!loading && attempts.length === 0) return <span className="text-xs text-muted-foreground">Not run yet</span>;
  const sessionId = shown?.attempt.executionSessionId || shown?.attempt.providerSessionId;
  return (
    <>
      <Combobox
        ariaLabel="Attempt"
        size="sm"
        className="w-52 max-w-full"
        menuWidth={360}
        required
        allowCustomValue={false}
        loading={loading}
        value={shown?.attempt.promptRunId ?? ''}
        onChange={id => { if (id) onSelect(id); }}
        options={attempts.map(attemptOption)}
      />
      {sessionId && (
        <Button variant="outline" size="sm" className="h-7 px-2 text-xs" title="Open the agent session of this attempt" onClick={() => setSessionOpen(true)}>
          Session
        </Button>
      )}
      {shown && sessionId && sessionOpen && (
        <Modal open onClose={() => setSessionOpen(false)} title={`Session of attempt #${shown.attempt.ordinal}`} size="2xl">
          <VerificationAttemptSession attempt={shown.attempt} />
        </Modal>
      )}
    </>
  );
}

function attemptOption({ attempt, report, outcome }: VerificationAttemptEntry) {
  const started = attempt.startedAt || attempt.queuedAt || attempt.createdAt;
  const failing = (report?.summary.failed ?? 0) + (report?.summary.timedout ?? 0);
  return {
    value: attempt.promptRunId,
    // Ordinals count per step, so a run's own check is told apart by the step.
    label: [attempt.step === 'verify' ? `#${attempt.ordinal}` : `${attempt.step} #${attempt.ordinal}`, failing > 0 ? `${failing} failing` : outcome.replace('_', ' '), started && ageShort(started)].filter(Boolean).join(' · '),
    description: [attempt.durationMs ? formatDuration(attempt.durationMs) : '', attempt.provider, attempt.model].filter(Boolean).join(' · '),
    icon: <OutcomeIcon outcome={outcome} />,
  };
}

function OutcomeIcon({ outcome }: { outcome: AttemptOutcome }) {
  switch (outcome) {
    case 'running':
      return <Spinner className="size-3.5 shrink-0" />;
    case 'passed':
      return <UiPass className="shrink-0 text-sm text-emerald-600" />;
    case 'cancelled':
      return <UiStop className="shrink-0 text-sm text-muted-foreground" />;
    case 'failed':
      return <UiError className="shrink-0 text-sm text-red-600" />;
    default:
      // errored, warned, skipped, timed_out, queued.
      return <UiWarningTriangle className="shrink-0 text-sm text-amber-600" />;
  }
}
