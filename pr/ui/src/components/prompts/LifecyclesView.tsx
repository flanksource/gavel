import { useEffect, useMemo, useState } from 'react';
import { useQuery } from '@tanstack/react-query';
import { Button, JsonSchemaForm, type JsonSchemaObject, type PostExtension, type PreExtension } from '@flanksource/clicky-ui/components';
import { RuntimeBar, runtimeSpecFields, type AISpecRuntimeValue, type PromptCatalogEntry, type SpecRuntimeFamily } from '@flanksource/clicky-ui/ai';
import type { ChatModel } from '@flanksource/clicky-ui/chat';
import { UiArrowLeft } from '@flanksource/clicky-ui/icons';
import { settingsSchemaQuery } from '../settings/queries';
import { promptCatalogOptions, promptCatalogQuery } from './promptCatalog';
import { LIFECYCLE_TITLES, lifecycleRequest, lifecycleUrl, lifecycleViewQuery, type LifecycleDefinition, type LifecycleKind, type LifecycleView } from './lifecycleQueries';

/**
 * Turns a lifecycle step's prompt id into a picker over the prompt catalog. A
 * custom value stays allowed so a `file:<project prompt path>` reference still
 * commits. Only the string-typed `prompt` is a step's prompt id; the schema's
 * other `prompt` property is an inline prompt object.
 */
export function stepPromptPicker(entries: readonly PromptCatalogEntry[]): PreExtension {
  const options = promptCatalogOptions(entries);
  return field => (field.key === 'prompt' && field.schema.type === 'string'
    ? { ...field, kind: 'enum', options, allowCustomValue: true }
    : field);
}

/**
 * Replaces a lifecycle step's Captain `spec` section with one RuntimeBar: mode,
 * model and effort on the bar, permissions, worktree, commits, budget and
 * timeout under its options. Spec keys the bar does not edit pass through.
 */
export function stepRuntimeBar({ models, families }: { models: ChatModel[]; families: SpecRuntimeFamily[] }): PostExtension {
  return (field, nodes) => {
    if (field.key !== 'spec' || field.schema.type !== 'object' || !field.schema.properties?.mode) return nodes;
    const value = (field.value ?? {}) as AISpecRuntimeValue;
    const change = (next: AISpecRuntimeValue) => field.onChange(next);
    return {
      label: nodes.label,
      value: (
        <RuntimeBar<AISpecRuntimeValue>
          ariaLabel="Step runtime"
          value={value}
          onChange={change}
          models={models}
          families={families}
          showTimeout
          showCost
          actions={{ fields: runtimeSpecFields({ value, onChange: change, families, models }) }}
        />
      ),
    };
  };
}

type Definition = LifecycleDefinition;
type View = LifecycleView;
interface Props {
  scopeQuery: string;
  kind: LifecycleKind;
  /** Returns to the lifecycle list. */
  onBack: () => void;
  /** Model and runtime-family catalogs the step RuntimeBar offers. */
  models: ChatModel[];
  families: SpecRuntimeFamily[];
}

// LifecyclesView edits one lifecycle of a scope: step order, overrides and
// disabled steps, previewed before saving.
export function LifecyclesView({ scopeQuery, kind, onBack, models, families }: Props) {
  const url = lifecycleUrl(scopeQuery, kind);
  const query = useQuery(lifecycleViewQuery(scopeQuery, kind));
  const schema = useQuery(settingsSchemaQuery());
  const catalog = useQuery(promptCatalogQuery(scopeQuery));
  const pre = useMemo(() => [stepPromptPicker(catalog.data ?? [])], [catalog.data]);
  const post = useMemo(() => [stepRuntimeBar({ models, families })], [models, families]);
  const [source, setSource] = useState<Definition>({});
  const [preview, setPreview] = useState<View>();
  const [error, setError] = useState('');
  const [busy, setBusy] = useState(false);
  const [saved, setSaved] = useState(false);
  useEffect(() => {
    setSource(query.data?.fileSource ?? query.data?.source ?? {});
    setPreview(undefined); setError(''); setSaved(false);
  }, [query.data, url]);
  const view = query.data;
  const lifecycleSchema = schema.data?.properties?.[kind]?.properties?.lifecycle as JsonSchemaObject | undefined;
  const change = (next: Definition) => { setSource(next); setPreview(undefined); setSaved(false); };
  const payload = { revision: view?.revision, source: view?.fileSource ? view.source : source, ...(view?.fileSource ? { fileSource: source } : {}) };
  async function submit(save: boolean) {
    setBusy(true); setError('');
    try {
      const result = await lifecycleRequest(url, save ? 'PUT' : 'POST', payload);
      if (save) { await query.refetch(); setSaved(true); } else { setPreview(result); }
    } catch (cause) { setError(cause instanceof Error ? cause.message : String(cause)); }
    finally { setBusy(false); }
  }
  const inherited = view?.inherited.steps ?? [];
  const steps = [
    ...inherited.map(step => source.steps?.find(item => item.name === step.name) ?? step),
    ...(source.steps ?? []).filter(step => !inherited.some(item => item.name === step.name)),
  ];
  const order = source.order ?? view?.inherited.order ?? steps.map(step => step.name);
  steps.sort((a, b) => {
    const rank = (name: string) => order.includes(name) ? order.indexOf(name) : order.length;
    return rank(a.name) - rank(b.name);
  });
  function move(index: number, delta: number) {
    const next = steps.map(step => step.name);
    [next[index], next[index + delta]] = [next[index + delta], next[index]];
    change({ ...source, order: next });
  }
  return <div className="min-h-0 flex-1 overflow-y-auto p-4">
    <div className="flex items-center gap-2">
      <Button size="sm" variant="ghost" onClick={onBack} aria-label="Back to lifecycles"><UiArrowLeft /></Button>
      <h2 className="text-base font-semibold">{LIFECYCLE_TITLES[kind]}</h2>
    </div>
    <p className="my-3 text-sm text-muted-foreground">Steps run in priority order. PR actions start manually from PR details. Preview validates conditions and shows the resolved workflow before saving.</p>
    {(error || query.error || schema.error || catalog.error) && <p role="alert" className="my-3 text-sm text-destructive">{error || query.error?.message || schema.error?.message || catalog.error?.message}</p>}
    {view && lifecycleSchema && <>
      <p className="my-3 break-all text-xs text-muted-foreground">{view.path}{view.source.file ? ` → ${view.source.file}` : ''}</p>
      <div className="mb-4 space-y-2">{steps.map((step, index) => {
        const overridden = (source.steps ?? []).some(item => item.name === step.name);
        const disabled = (source.disabled ?? view.inherited.disabled ?? []).includes(step.name);
        return <div key={step.name} className="flex flex-wrap items-center gap-2 rounded border border-border p-2">
          <span className="min-w-32 flex-1 text-sm">{step.name} <span className="text-muted-foreground">{overridden ? 'Override' : 'Inherited'}</span></span>
          <Button size="sm" variant="ghost" disabled={index === 0} onClick={() => move(index, -1)} aria-label={`Move ${step.name} up`}>Up</Button>
          <Button size="sm" variant="ghost" disabled={index === steps.length - 1} onClick={() => move(index, 1)} aria-label={`Move ${step.name} down`}>Down</Button>
          <Button size="sm" variant="ghost" disabled={kind === 'todos' && step.name === 'verify'} onClick={() => change({ ...source, disabled: disabled ? (source.disabled ?? view.inherited.disabled ?? []).filter(name => name !== step.name) : [...(source.disabled ?? view.inherited.disabled ?? []), step.name] })}>{disabled ? 'Enable' : 'Disable'} {step.name}</Button>
          <Button size="sm" variant="outline" onClick={() => change({ ...source, steps: overridden ? source.steps?.filter(item => item.name !== step.name) : [...(source.steps ?? []), step] })}>{overridden ? 'Reset' : 'Edit'} {step.name}</Button>
        </div>;
      })}</div>
      <JsonSchemaForm schema={{ ...lifecycleSchema, $defs: schema.data?.$defs }} value={source as Record<string, unknown>} onChange={next => change(next as Definition)} pre={pre} post={post} showPreferencesMenu={false} persistPreferences={false} />
      <div className="my-4 flex flex-wrap gap-2">
        <Button variant="outline" onClick={() => change({})}>Reset scope overrides</Button>
        <Button variant="outline" onClick={() => change(view.fileSource ?? view.source)}>Discard changes</Button>
        <Button variant="outline" loading={busy} onClick={() => void submit(false)}>Preview lifecycle</Button>
        <Button disabled={!preview || busy} onClick={() => void submit(true)}>Save lifecycle</Button>
      </div>
      {saved && <p role="status" className="text-sm">Lifecycle saved.</p>}
      {preview && <section aria-label="Resolved lifecycle"><h3 className="font-medium">Resolved lifecycle</h3><pre className="mt-2 overflow-x-auto rounded bg-muted p-3 text-xs">{JSON.stringify(preview.effective, null, 2)}</pre></section>}
    </>}
    {(query.isLoading || schema.isLoading) && <p role="status">Loading lifecycle…</p>}
  </div>;
}
