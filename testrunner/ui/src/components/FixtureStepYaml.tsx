import { useId, useState } from 'react';
import { MonacoEditor } from '@flanksource/clicky-ui/monaco';
import { parse, stringify } from 'yaml';

type Values = Record<string, unknown>;

/** One step as YAML. An edit is written once the text is a step again; until then the reason it is not is shown. */
export default function FixtureStepYaml({ step, onChange }: { step: Values; onChange: (step: Values) => void }) {
  const id = useId();
  const [text, setText] = useState(() => stringify(step));
  const [written, setWritten] = useState(() => JSON.stringify(step));
  const [problem, setProblem] = useState('');
  const current = JSON.stringify(step);
  // The step changed elsewhere, such as in its breadcrumbs.
  if (current !== written) {
    setWritten(current);
    setText(stringify(step));
    setProblem('');
  }
  const edit = (next: string) => {
    setText(next);
    let parsed: unknown;
    try {
      parsed = parse(next);
    } catch (cause) {
      setProblem(cause instanceof Error ? cause.message : String(cause));
      return;
    }
    if (parsed === null || typeof parsed !== 'object' || Array.isArray(parsed)) {
      setProblem('A step is a set of fields, such as `exec: make test`.');
      return;
    }
    setProblem('');
    setWritten(JSON.stringify(parsed));
    onChange(parsed as Values);
  };
  return (
    <>
      <MonacoEditor path={`step${id}.yaml`} language="yaml" value={text} onChange={edit} height="20rem" />
      {problem && <p role="alert" className="whitespace-pre-wrap text-xs text-destructive">Not saved to the step: {problem}</p>}
    </>
  );
}
