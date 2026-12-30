import { useContext, useRef, useState } from 'react';
import { Combobox, ExpressionInput, InputField, SegmentedControl, ValueSourceButton, type FieldTypeProps, type ValueSourceOption } from '@flanksource/clicky-ui/components';
import { paramUrls, stepUrls, urlSource } from '../fixturePullRequest';
import { CelTest } from './FixtureCel';
import { DocumentContext, StepContext } from './fixtureContext';

const ACTIONS: Record<string, { label: string; help: string }> = {
  status: { label: 'Check status', help: 'Reads its checks, reviews and threads. Add a wait under Flow to hold until it is ready.' },
  commit: { label: 'Commit', help: 'Commits the files named here on the current branch. Nothing is pushed.' },
  push: { label: 'Push', help: 'Pushes the commits already made to the pull request’s branch.' },
  resolve: { label: 'Resolve threads', help: 'Marks the review threads named here as resolved.' },
};

/** What the step does with a pull request; the fields below it follow. */
export function ActionField({ field, value, onChange, readOnly }: FieldTypeProps) {
  const picked = String(value ?? 'status');
  return (
    <div className="flex min-w-0 flex-col gap-1">
      <div><SegmentedControl aria-label={field.label} size="sm" value={picked} onChange={onChange}
        options={(field.schema.enum ?? []).map(String).map(id => ({ id, label: ACTIONS[id]?.label ?? id, disabled: readOnly }))} /></div>
      <span className="text-xs text-muted-foreground">{ACTIONS[picked]?.help}</span>
    </div>
  );
}

/** Which pull request: a link, one an earlier step or a parameter names, or an expression. */
export function PullRequestUrlField({ field, value, onChange, fieldId, readOnly }: FieldTypeProps) {
  const document = useContext(DocumentContext);
  const { step } = useContext(StepContext);
  const params = paramUrls(document);
  const steps = stepUrls(document, step);
  const [expression, setExpression] = useState(false);
  const [switched, setSwitched] = useState(false);
  const link = useRef('');
  const source = urlSource(value, params, steps);
  const shown = expression && source !== 'link' ? 'cel' : source;
  const cel = String((value as { $cel?: string } | undefined)?.$cel ?? '');
  const choices = shown === 'param' ? params : steps;
  // A parameter's or a step's choice is known by its expression.
  const pick = (id: string) => {
    if (source === 'link') link.current = String(value ?? '');
    setSwitched(true);
    setExpression(id === 'cel');
    if (id === 'plain') onChange(link.current);
    else onChange({ $cel: id === 'cel' ? cel : id });
  };
  const group = (id: string, label: string, held: typeof params): ValueSourceOption[] =>
    (held.length > 0 ? [{ id, label, options: held.map(choice => ({ id: choice.cel, label: choice.label })) }] : []);
  const prefix = (
    <ValueSourceButton label={field.label} value={shown === 'link' ? 'plain' : shown === 'cel' ? 'cel' : cel} disabled={readOnly} onPick={pick}
      takeFocus={() => { if (switched) setSwitched(false); return switched; }}
      options={[
        { id: 'plain', label: 'Link' },
        ...group('param', 'Parameter', params),
        ...group('step', 'Earlier step', steps),
        { id: 'cel', label: 'CEL' },
      ]} />
  );
  if (shown === 'cel') {
    const write = (next: string) => { setExpression(true); onChange({ $cel: next }); };
    return (
      <ExpressionInput id={fieldId} value={cel} placeholder="params.pr.url" readOnly={readOnly} onChange={write} prefix={prefix}
        suffix={<CelTest value={cel} onChange={write} title={field.label} before disabled={readOnly} />} />
    );
  }
  if (shown === 'link') {
    return <InputField id={fieldId} prefix={prefix} value={String(value ?? '')} placeholder="https://github.com/acme/example/pull/7" spellCheck={false} disabled={readOnly} onChange={(next: string) => onChange(next)} />;
  }
  return (
    <Combobox id={fieldId} ariaLabel={shown === 'param' ? 'Parameter' : 'Earlier step'} prefix={prefix} value={cel} required allowCustomValue={false} disabled={readOnly}
      options={choices.map(choice => ({ value: choice.cel, label: choice.label }))} onChange={next => next && onChange({ $cel: next })} />
  );
}
