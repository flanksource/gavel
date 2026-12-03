import { useQueries, useQuery } from '@tanstack/react-query';
import { ListMenuItem } from '@flanksource/clicky-ui/components';
import type { PromptCatalogEntry } from '@flanksource/clicky-ui/ai';
import { promptCatalogQuery } from './promptCatalog';
import { LIFECYCLE_KINDS, LIFECYCLE_TITLES, lifecycleViewQuery, type LifecycleDefinition, type LifecycleKind, type LifecycleView } from './lifecycleQueries';

export interface LifecycleStepSummary {
  name: string;
  prompt: string;
  model?: string;
  effort?: string;
  disabled: boolean;
}

const specString = (spec: unknown, key: 'model' | 'effort') => {
  const value = (spec as Record<string, unknown> | null | undefined)?.[key];
  return typeof value === 'string' && value ? value : undefined;
};

/**
 * One line per step of an effective lifecycle, in run order: the model and
 * effort the step sets on its own spec, else what its prompt resolves to in the
 * catalog. A step whose prompt the catalog does not know shows neither.
 */
export function lifecycleStepSummaries(definition: LifecycleDefinition, catalog: readonly PromptCatalogEntry[]): LifecycleStepSummary[] {
  const steps = definition.steps ?? [];
  const order = definition.order ?? steps.map(step => step.name);
  const rank = (name: string) => (order.includes(name) ? order.indexOf(name) : order.length);
  const disabled = new Set(definition.disabled ?? []);
  return [...steps].sort((a, b) => rank(a.name) - rank(b.name)).map(step => {
    const runtime = catalog.find(entry => entry.id === step.prompt)?.effective;
    const model = specString(step.spec, 'model') ?? runtime?.model;
    const effort = specString(step.spec, 'effort') ?? runtime?.effort;
    return { name: step.name, prompt: step.prompt, ...(model ? { model } : {}), ...(effort ? { effort } : {}), disabled: disabled.has(step.name) };
  });
}

/** Whether this scope's file changes the lifecycle it inherits. */
export function lifecycleCustomized(view: LifecycleView): boolean {
  const source = view.fileSource ?? view.source;
  return Object.values(source).some(value => value !== undefined && (!Array.isArray(value) || value.length > 0));
}

// LifecycleList lists the lifecycles of a scope, each as a two-row item naming
// its steps with the models they run; choosing one opens its editor.
export function LifecycleList({ scopeQuery, onOpen }: { scopeQuery: string; onOpen: (kind: LifecycleKind) => void }) {
  const views = useQueries({ queries: LIFECYCLE_KINDS.map(kind => lifecycleViewQuery(scopeQuery, kind)) });
  const catalog = useQuery(promptCatalogQuery(scopeQuery));
  const catalogError = catalog.error?.message;
  return (
    <div className="min-h-0 flex-1 overflow-y-auto p-4">
      <p className="mb-3 text-sm text-muted-foreground">Each lifecycle runs its steps in order. Open one to reorder, override or disable steps.</p>
      {catalogError && <p role="alert" className="mb-3 text-sm text-destructive">Could not load step models: {catalogError}</p>}
      <div role="list" aria-label="Lifecycles" className="overflow-hidden rounded-md border border-border">
        {LIFECYCLE_KINDS.map((kind, index) => {
          const query = views[index];
          const title = LIFECYCLE_TITLES[kind];
          return (
            <div role="listitem" key={kind} className="border-b border-border last:border-b-0">
              <ListMenuItem className="px-3 py-2" onClick={() => onOpen(kind)} aria-label={title}>
                <div className="flex items-center gap-2">
                  <span className="min-w-0 flex-1 truncate text-sm font-medium text-foreground">{title}</span>
                  {query.data && lifecycleCustomized(query.data) && <span className="rounded bg-muted px-1.5 py-0.5 text-xs text-muted-foreground">Customized</span>}
                  {query.data && <span className="shrink-0 text-xs text-muted-foreground">{query.data.effective.steps?.length ?? 0} steps</span>}
                </div>
                <div className="mt-1 flex min-w-0 items-center gap-3 overflow-hidden text-xs text-muted-foreground">
                  {query.isPending && <span>Loading…</span>}
                  {query.error && <span role="alert" className="truncate text-destructive">{query.error.message}</span>}
                  {query.data && lifecycleStepSummaries(query.data.effective, catalog.data ?? []).map(step => (
                    <span key={step.name} className={`inline-flex shrink-0 items-center gap-1 ${step.disabled ? 'line-through opacity-60' : ''}`} title={`${step.name}: ${step.prompt}${step.disabled ? ' (disabled)' : ''}`}>
                      <span className="text-foreground">{step.name}</span>
                      {step.model && <span className="font-mono">{step.model}</span>}
                      {step.effort && <span>· {step.effort}</span>}
                    </span>
                  ))}
                  {query.data && <span className="ml-auto shrink-0 truncate" title={query.data.path}>{query.data.path}</span>}
                </div>
              </ListMenuItem>
            </div>
          );
        })}
      </div>
    </div>
  );
}
