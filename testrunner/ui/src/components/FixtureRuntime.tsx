import { SpecRuntimeBar, compactAISpecRuntime, familiesFromRuntimeCatalog, type AISpecRuntimeValue, type RuntimeCatalogFamily, type SpecRuntimeBarProps } from '@flanksource/clicky-ui/ai';
import { useMemo } from 'react';
import { readRuntime, writeRuntime } from '../fixtureEditors';
import type { RuntimeCatalog } from './fixtureContext';

type Values = Record<string, unknown>;

/** Captain's runtime bar over a step's `model` and `spec`. Loaded on its own, since it brings the agent UI with it. */
export default function FixtureRuntime({ catalog, step, hasModel, onChange }: { catalog: RuntimeCatalog; step: Values; hasModel: boolean; onChange: (step: Values) => void }) {
  const families = useMemo(() => familiesFromRuntimeCatalog(catalog.families as RuntimeCatalogFamily[]), [catalog.families]);
  const value = readRuntime(step) as AISpecRuntimeValue;
  const replaces = hasModel && step.spec !== undefined;
  return (
    <section aria-label="Runtime" className="flex min-w-0 flex-col gap-1">
      <SpecRuntimeBar ariaLabel="Agent runtime" sections={['model', 'permissions']} models={catalog.models as NonNullable<SpecRuntimeBarProps['models']>} families={families} value={value}
        onChange={next => onChange(writeRuntime(step, compactAISpecRuntime(next) as Values, hasModel))} />
      {replaces && !value.model && <p role="alert" className="text-xs text-destructive">Pick a model too: these settings replace the project’s, and leave it without one.</p>}
      {step.model === undefined && step.spec === undefined && <p className="text-xs text-muted-foreground">Uses the project’s settings.</p>}
    </section>
  );
}
