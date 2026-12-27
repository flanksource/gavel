import { useContext, useState } from 'react';
import { SegmentedControl, type FieldTypeProps } from '@flanksource/clicky-ui/components';
import { paramUrls, stepUrls, urlSource, type UrlSource } from '../fixturePullRequest';
import { CelTest } from './FixtureCel';
import { INPUT } from './FixtureEnv';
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

const EMPTY: Record<UrlSource, string> = { link: '', step: 'No earlier step reads a pull request', param: 'The fixture has no text parameters', cel: '' };

/** Which pull request: a link, one an earlier step or a parameter names, or an expression. */
export function PullRequestUrlField({ field, value, onChange, fieldId, readOnly }: FieldTypeProps) {
  const document = useContext(DocumentContext);
  const { step } = useContext(StepContext);
  const params = paramUrls(document);
  const steps = stepUrls(document, step);
  const [expression, setExpression] = useState(false);
  const source = urlSource(value, params, steps);
  const shown = expression && source !== 'link' ? 'cel' : source;
  const cel = String((value as { $cel?: string } | undefined)?.$cel ?? '');
  const choices = shown === 'param' ? params : steps;
  const pick = (next: UrlSource) => {
    setExpression(next === 'cel');
    if (next === shown) return;
    if (next === 'link') onChange('');
    else onChange({ $cel: next === 'cel' ? cel : (next === 'param' ? params : steps)[0]!.cel });
  };
  const options = ([['link', 'Link'], ['param', 'Parameter'], ['step', 'Earlier step'], ['cel', 'CEL']] as const).map(([id, label]) => {
    const none = (id === 'param' && params.length === 0) || (id === 'step' && steps.length === 0);
    return { id, label, disabled: readOnly || none, ...(none ? { title: EMPTY[id] } : {}) };
  });
  return (
    <div className="flex min-w-0 flex-wrap items-center gap-2">
      <SegmentedControl aria-label={`${field.label} source`} size="sm" value={shown} onChange={pick} options={options} />
      {shown === 'link' && <input id={fieldId} className={`${INPUT} min-w-64 flex-1`} value={String(value ?? '')} placeholder="https://github.com/acme/example/pull/7" spellCheck={false} disabled={readOnly} onChange={event => onChange(event.target.value)} />}
      {(shown === 'param' || shown === 'step') && (
        <select id={fieldId} aria-label={shown === 'param' ? 'Parameter' : 'Earlier step'} className={`${INPUT} min-w-48`} value={cel} disabled={readOnly} onChange={event => onChange({ $cel: event.target.value })}>
          {choices.map(choice => <option key={choice.cel} value={choice.cel}>{choice.label}</option>)}
        </select>
      )}
      {shown === 'cel' && (
        <>
          <input id={fieldId} aria-label={`${field.label} expression`} className={`${INPUT} min-w-64 flex-1`} value={cel} placeholder="params.pr.url" spellCheck={false} disabled={readOnly} onChange={event => { setExpression(true); onChange({ $cel: event.target.value }); }} />
          <CelTest value={cel} onChange={next => onChange({ $cel: next })} title={field.label} before disabled={readOnly} />
        </>
      )}
    </div>
  );
}
