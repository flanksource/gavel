import { Suspense, lazy, useContext, useMemo, useState } from 'react';
import { Button, type FieldTypeProps } from '@flanksource/clicky-ui/components';
import { UiPlay } from '@flanksource/clicky-ui/icons';
import type { CelEnvironment } from '@flanksource/clicky-ui/profiles';
import { celSamples } from '../fixtureEditors';
import { DocumentContext, FixtureEditorContext, StepContext } from './fixtureContext';

const CelEditorDialog = lazy(() => import('@flanksource/clicky-ui/profiles').then(module => ({ default: module.CelEditorDialog })));

// These are read before the step runs, so they do not see its outputs.
const BEFORE = ['if', 'foreach'];
// These give a value; every other CEL field is a yes or no.
const VALUES = ['eval', 'foreach'];

/** Opens the CEL playground on an expression, over what the last run gave. Shows nothing where the page cannot evaluate CEL. */
export function CelTest({ value, onChange, title, before = false, predicate = false, disabled }: {
  value: string;
  onChange: (next: string) => void;
  title: string;
  before?: boolean;
  predicate?: boolean;
  disabled?: boolean;
}) {
  const { evaluateCel, results } = useContext(FixtureEditorContext);
  const document = useContext(DocumentContext);
  const { step, kind } = useContext(StepContext);
  const [open, setOpen] = useState(false);
  const rows = useMemo(() => (open ? celSamples({ results, document, step, kind, before }) : []), [open, results, document, step, kind, before]);
  const environment = useMemo((): CelEnvironment | null => (evaluateCel ? {
    id: `gavel-fixture-${title}`,
    label: 'Gavel CEL',
    rowName: '',
    rowNoun: 'sample',
    bindings: row => Object.entries(row ?? {}).map(([name, held]) => ({ name, detail: '', value: held })),
    evaluate: evaluateCel,
    predicate,
  } : null), [evaluateCel, title, predicate]);
  if (!environment) return null;
  return (
    <>
      <Button type="button" size="sm" variant="outline" className="shrink-0" disabled={disabled} aria-label={`Test ${title}`} title="Try it on the last run’s results" onClick={() => setOpen(true)}>
        <UiPlay className="mr-1" />Test
      </Button>
      {open && (
        <Suspense fallback={null}>
          <CelEditorDialog value={value} scope={environment} rows={rows} title={title} onChange={onChange} onClose={() => setOpen(false)} />
        </Suspense>
      )}
    </>
  );
}

/** A CEL field: the expression, growing with its lines, and the playground beside it. */
export function CelField({ field, value, onChange, fieldId, readOnly }: FieldTypeProps) {
  const text = typeof value === 'string' ? value : '';
  const write = (next: string) => onChange(next === '' && !field.required ? undefined : next);
  return (
    <div className="flex min-w-0 items-start gap-2">
      <textarea id={fieldId} value={text} rows={Math.min(12, text.split('\n').length)} spellCheck={false} disabled={readOnly}
        placeholder={field.key === 'cel' ? 'exitCode == 0' : ''}
        className="min-h-9 min-w-0 flex-1 resize-y rounded-md border border-input bg-background px-3 py-1.5 font-mono text-sm disabled:opacity-50"
        onChange={event => write(event.target.value)} />
      <CelTest value={text} onChange={write} title={field.label} before={BEFORE.includes(field.key)} predicate={!VALUES.includes(field.key)} disabled={readOnly} />
    </div>
  );
}
