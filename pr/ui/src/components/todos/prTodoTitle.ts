import { useEffect, useRef, useState } from 'react';
import type { PRItem } from '../../types';
import { stripAnsi } from '../../ansi';
import { usePromptRun } from '../promptRun';
import type { PRTodoCandidate } from './PRTodoContent';

const maxSignals = 20;
const maxExcerpt = 400; // characters

/** What the title prompt reads: the signals the dialog preselects, or the review
 *  comments when a PR has nothing else. */
export function prTodoTitleSignals(candidates: PRTodoCandidate[]): string[] {
  const preselected = candidates.filter(candidate => candidate.group !== 'comments');
  return (preselected.length > 0 ? preselected : candidates).slice(0, maxSignals).map(({ text, detail }) => {
    const message = stripAnsi(detail.message || detail.markdown || '').trim().slice(0, maxExcerpt);
    // A log's failure is at its end.
    const excerpt = message || stripAnsi(detail.log || '').trim().slice(-maxExcerpt);
    return excerpt ? `${text}\n${excerpt}` : text;
  });
}

/**
 * Asks the `todos-pr-title` prompt for a title once each time `enabled` turns
 * on, as soon as the PR has signals. Signals that arrive later don't ask again.
 */
export function usePRTodoTitle({ pr, candidates, enabled, onTitle }: {
  pr: PRItem;
  candidates: PRTodoCandidate[];
  enabled: boolean;
  onTitle: (title: string) => void;
}) {
  const [invalid, setInvalid] = useState('');
  const asked = useRef(false);
  const run = usePromptRun({
    prompt: 'todos-pr-title',
    label: 'title suggestion',
    onSuccess: ({ structuredOutput }) => {
      const title = structuredOutput?.title;
      if (typeof title === 'string' && title.trim()) onTitle(title.trim());
      else setInvalid('The title suggestion returned no title.');
    },
  });
  const { start } = run;
  useEffect(() => {
    if (!enabled) asked.current = false;
    if (!enabled || asked.current || candidates.length === 0) return;
    asked.current = true;
    setInvalid('');
    void start({ prTitle: pr.title, signals: prTodoTitleSignals(candidates) });
  }, [enabled, candidates, pr.title, start]);

  return { suggesting: run.active, error: run.state.status === 'failed' ? run.state.error : invalid };
}
