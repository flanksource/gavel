import { createContext, useContext, useEffect, useMemo, useState, type ReactNode } from 'react';
import { DocumentContext, FixtureEditorContext } from './fixtureContext';

interface StepDraft { text: string; problem: string; step: string }

// The document can return the same fields in a different order.
export const asWritten = (step: unknown) => JSON.stringify(step, (_key, value: unknown) => (
  value !== null && typeof value === 'object' && !Array.isArray(value) ? Object.fromEntries(Object.entries(value).sort(([a], [b]) => (a < b ? -1 : 1))) : value));

type Drafts = Map<number, StepDraft>;
type Values = Record<string, unknown>;
type Change = (value: Values) => void;
const DraftContext = createContext<{ drafts: Drafts; update: (position: number, draft?: StepDraft) => void } | null>(null);

export function useStepPosition(step: unknown) {
  const { steps } = useContext(DocumentContext);
  return Array.isArray(steps) ? steps.indexOf(step) + 1 : 0;
}

export function useStepDraft(step: unknown) {
  const position = useStepPosition(step);
  const owner = useContext(DraftContext);
  return {
    draft: owner?.drafts.get(position),
    onDraft: (draft?: StepDraft) => {
      if (!owner || !position) throw new Error('Missing fixture step position');
      owner.update(position, draft);
    },
  };
}

/** Rows and tabs unmount independently. Only the document can report whether all steps are valid. */
export function FixtureDocument({ value, onChange, children }: { value: Values; onChange: Change; children: (change: Change) => ReactNode }) {
  const { onInvalidStep } = useContext(FixtureEditorContext);
  const [drafts, setDrafts] = useState<Drafts>(() => new Map());
  const steps = Array.isArray(value.steps) ? value.steps : [];
  const change = (next: Values) => {
    // The accordion preserves the objects it moves. Follow them before DocumentForm
    // serializes the array, even when two unnamed steps have identical fields.
    if (drafts.size && next.steps !== value.steps) {
      const rows = Array.isArray(next.steps) ? next.steps : [];
      setDrafts(current => {
        const moved: Drafts = new Map();
        for (const [position, draft] of current) {
          const index = rows.indexOf(steps[position - 1]);
          if (index >= 0) moved.set(index + 1, draft);
        }
        return moved;
      });
    }
    onChange(next);
  };
  const kept = new Map([...drafts].filter(([position, draft]) => draft.step === asWritten(steps[position - 1])));
  if (kept.size !== drafts.size) setDrafts(kept);
  const invalid = kept.size > 0;
  useEffect(() => {
    if (!invalid || !onInvalidStep) return;
    onInvalidStep(true);
    return () => onInvalidStep(false);
  }, [invalid, onInvalidStep]);
  const owner = useMemo(() => ({
    drafts,
    update: (position: number, draft?: StepDraft) => setDrafts(current => {
      const next = new Map(current);
      if (draft) next.set(position, draft);
      else next.delete(position);
      return next;
    }),
  }), [drafts]);
  return (
    <DocumentContext.Provider value={value}>
      <DraftContext.Provider value={owner}>{children(change)}</DraftContext.Provider>
    </DocumentContext.Provider>
  );
}
