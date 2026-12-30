import { Suspense, lazy, useContext, useMemo, useState } from 'react';
import type { TryExpressionProps } from '@flanksource/clicky-ui/components';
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
      <button type="button" disabled={disabled} aria-label={`Test ${title}`} title="Try it on the last run’s results" onClick={() => setOpen(true)}
        className="inline-flex h-5 w-5 shrink-0 items-center justify-center rounded text-sm hover:bg-accent focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring disabled:opacity-50">
        <UiPlay />
      </button>
      {open && (
        <Suspense fallback={null}>
          <CelEditorDialog value={value} scope={environment} rows={rows} title={title} onChange={onChange} onClose={() => setOpen(false)} />
        </Suspense>
      )}
    </>
  );
}

/** Tries a field's expression. A value that can be computed is computed before its step runs. */
export const TryCel = ({ field, value, onChange, readOnly, always }: TryExpressionProps) => (
  <CelTest value={value} onChange={onChange} title={field.label} before={!always || BEFORE.includes(field.key)} predicate={always && !VALUES.includes(field.key)} disabled={readOnly} />
);
