import { useEffect, useId, useMemo, useState, type ReactNode } from 'react';
import { Select } from '@flanksource/clicky-ui/components';
import type { PromptSnapshot } from '@flanksource/clicky-ui/data';
import { answerLabels, fetchFormHistory, withAnswers, type FormAnswers } from '../formHistory';

export interface ReusableAnswersProps {
  prompt: PromptSnapshot;
  /** Base path the prompt API is mounted under. */
  basePath: string;
  /** Renders the form for the prompt, holding the values picked. */
  children: (prompt: PromptSnapshot) => ReactNode;
}

/**
 * Offers the values earlier runs answered this form with above it. Picking a set
 * refills the form, which is still reviewed and submitted as usual; picking the
 * placeholder goes back to the values the form was asked with. A form nobody
 * answered before shows no picker. Key it by the prompt's id: its history and
 * choice are that prompt's.
 */
export function ReusableAnswers({ prompt, basePath, children }: ReusableAnswersProps) {
  const [history, setHistory] = useState<FormAnswers[]>([]);
  const [error, setError] = useState('');
  const [picked, setPicked] = useState('');
  const id = useId();
  useEffect(() => {
    const controller = new AbortController();
    fetchFormHistory({ prompt, basePath, signal: controller.signal })
      .then(found => {
        if (found.length > 0) setHistory(found);
      })
      .catch((cause: unknown) => {
        if (!controller.signal.aborted) setError(cause instanceof Error ? cause.message : String(cause));
      });
    return () => controller.abort();
    // eslint-disable-next-line react-hooks/exhaustive-deps -- the prompt stream hands over a new object per event
  }, [prompt.id, basePath]);

  const labels = useMemo(() => answerLabels(prompt, history), [prompt.id, history]);
  const answers = history.find(({ runId }) => runId === picked);
  return (
    <div className="min-w-0 space-y-density-3">
      {error && <p role="alert" className="text-xs text-destructive">Earlier values could not be read: {error}</p>}
      {history.length > 0 && (
        <div className="space-y-1" data-form-history="">
          <label htmlFor={id} className="text-xs text-muted-foreground">Reuse values from an earlier run</label>
          <Select
            id={id}
            className="w-full truncate"
            value={picked}
            options={[{ value: '', label: 'Start from the form’s own values' }, ...history.map(({ runId }, i) => ({ value: runId, label: labels[i] ?? runId }))]}
            onChange={event => setPicked(event.target.value)}
          />
        </div>
      )}
      {/* A form reads its values once, on mount. */}
      <div key={picked}>{children(answers ? withAnswers(prompt, answers) : prompt)}</div>
    </div>
  );
}
