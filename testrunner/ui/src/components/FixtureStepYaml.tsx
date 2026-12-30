import { useId, useState } from 'react';
import { MonacoEditor } from '@flanksource/clicky-ui/monaco';
import { parse, stringify } from 'yaml';
import { asWritten, useStepDraft } from './stepDrafts';

type Values = Record<string, unknown>;

/** One step as YAML. An edit is written once the text is a step again; until then the reason it is not is shown. */
export default function FixtureStepYaml({ step, onChange }: {
  step: Values; onChange: (step: Values) => void;
}) {
  const id = useId();
  const { draft, onDraft } = useStepDraft(step);
  const current = asWritten(step);
  const kept = draft?.step === current ? draft : undefined;
  const [text, setText] = useState(() => kept?.text ?? stringify(step));
  const [written, setWritten] = useState(current);
  const [problem, setProblem] = useState(kept?.problem ?? '');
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
