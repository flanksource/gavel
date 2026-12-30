import { useContext, useEffect, useId, useState } from 'react';
import { MonacoEditor } from '@flanksource/clicky-ui/monaco';
import { parse, stringify } from 'yaml';
import { FixtureEditorContext } from './fixtureContext';

type Values = Record<string, unknown>;

/** Text that is not a step yet, kept while another of the step's tabs is open. */
export interface StepDraft { text: string; problem: string; step: string }

// A document keeps its own order of fields, so what was written can come back in another.
const asWritten = (step: unknown) => JSON.stringify(step, (_key, value: unknown) => (
  value !== null && typeof value === 'object' && !Array.isArray(value) ? Object.fromEntries(Object.entries(value).sort(([a], [b]) => (a < b ? -1 : 1))) : value));

/** One step as YAML. An edit is written once the text is a step again; until then the reason it is not is shown. */
export default function FixtureStepYaml({ step, onChange, draft, onDraft }: {
  step: Values; onChange: (step: Values) => void; draft?: StepDraft | undefined; onDraft: (draft: StepDraft | undefined) => void;
}) {
  const id = useId();
  const { onInvalidStep } = useContext(FixtureEditorContext);
  const current = asWritten(step);
  const kept = draft?.step === current ? draft : undefined;
  const [text, setText] = useState(() => kept?.text ?? stringify(step));
  const [written, setWritten] = useState(current);
  const [problem, setProblem] = useState(kept?.problem ?? '');
  const invalid = problem !== '';
  useEffect(() => {
    if (!invalid || !onInvalidStep) return;
    onInvalidStep(true);
    return () => onInvalidStep(false);
  }, [invalid, onInvalidStep]);
  // The step changed elsewhere, such as in its breadcrumbs.
  if (current !== written) {
    setWritten(current);
    setText(stringify(step));
    setProblem('');
  }
  const refuse = (next: string, reason: string) => {
    setProblem(reason);
    onDraft({ text: next, problem: reason, step: current });
  };
  const edit = (next: string) => {
    setText(next);
    let parsed: unknown;
    try {
      parsed = parse(next);
    } catch (cause) {
      refuse(next, cause instanceof Error ? cause.message : String(cause));
      return;
    }
    if (parsed === null || typeof parsed !== 'object' || Array.isArray(parsed)) {
      refuse(next, 'A step is a set of fields, such as `exec: make test`.');
      return;
    }
    setProblem('');
    onDraft(undefined);
    setWritten(asWritten(parsed));
    onChange(parsed as Values);
  };
  return (
    <>
      <MonacoEditor path={`step${id}.yaml`} language="yaml" value={text} onChange={edit} height="20rem" />
      {problem && <p role="alert" className="whitespace-pre-wrap text-xs text-destructive">Not saved to the step: {problem}</p>}
    </>
  );
}
