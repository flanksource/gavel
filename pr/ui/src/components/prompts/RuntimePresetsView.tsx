// The runtime preset library: the presets as rows, and the picked one on a page of its own, where
// whoever may change it edits it. Edits are drafts until saved. The prompts page shows a local
// dashboard's library with it, and the settings page a hosted organization's.
import { useEffect, useMemo, useState, type ReactNode } from 'react';
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { duplicateName, nextNewName, referencedBy, type RuntimePreset, type SpecRuntimeFamily, type ToolMeta } from '@flanksource/clicky-ui/ai';
import { Button } from '@flanksource/clicky-ui/components';
import { UiAdd, UiChevronRight } from '@flanksource/clicky-ui/icons';
import { SettingsHeader } from '../settings/SettingsHeader';
import { RuntimePresetDetail } from './RuntimePresetDetail';
import {
  createRuntimePreset,
  deleteRuntimePreset,
  runtimePresetLibraryQuery,
  updateRuntimePreset,
  type RuntimePresetRecord,
  type RuntimeRecordSource,
  type StoredRuntimePreset,
} from './runtimePresetCatalog';

interface Props {
  scopeQuery: string;
  families: SpecRuntimeFamily[];
  tools: ToolMeta[];
  runtimeError?: string;
  selectedId?: string;
  onSelect: (id: string | undefined) => void;
  // renderTokens shows the LLM tokens runs under a preset use, where presets name them.
  renderTokens?: (preset: string) => ReactNode;
}

type Drafts = Record<string, StoredRuntimePreset>;

export function RuntimePresetsView({ scopeQuery, families, tools, runtimeError, selectedId, onSelect, renderTokens }: Props) {
  const queryClient = useQueryClient();
  const library = useQuery(runtimePresetLibraryQuery(scopeQuery));
  const [drafts, setDrafts] = useState<Drafts>({});
  const [error, setError] = useState<string>();
  const queryKey = runtimePresetLibraryQuery(scopeQuery).queryKey;
  const presets = useMemo(
    () => (library.data?.presets ?? []).map(preset => drafts[preset.id] ?? preset),
    [drafts, library.data?.presets],
  );
  const refresh = () => queryClient.invalidateQueries({ queryKey });
  const create = useMutation({
    mutationFn: (preset: Omit<RuntimePresetRecord, 'id'>) => createRuntimePreset(scopeQuery, createTarget(library.data?.sources ?? []), { id: '', ...preset }),
    onSuccess: async created => {
      await refresh();
      onSelect(created.id);
    },
  });
  const save = useMutation({
    mutationFn: async () => {
      for (const preset of Object.values(drafts)) {
        await updateRuntimePreset(scopeQuery, preset);
        // What was saved shows as saved even if a later preset is refused.
        queryClient.setQueryData(queryKey, data => data && { ...data, presets: data.presets.map(item => (item.id === preset.id ? preset : item)) });
        setDrafts(current => without(current, preset.id));
      }
    },
    onSettled: refresh,
  });
  const remove = useMutation({
    mutationFn: (preset: RuntimePreset) => deleteRuntimePreset(scopeQuery, preset),
    onSuccess: async (_, preset) => {
      // Another preset may have been opened while this one was being deleted.
      if (selectedId === preset.id) onSelect(undefined);
      setDrafts(current => without(current, preset.id));
      await refresh();
    },
  });

  useEffect(() => {
    setDrafts({});
    setError(undefined);
  }, [scopeQuery]);

  const run = (action: () => Promise<unknown>) => {
    setError(undefined);
    action().catch(cause => setError(messageOf(cause)));
  };

  if (library.isLoading) return <p className="text-sm text-muted-foreground">Loading runtime presets…</p>;
  if (library.error) return <p role="alert" className="text-sm text-destructive">{messageOf(library.error)}</p>;
  if (!library.data) return <p role="alert" className="text-sm text-destructive">The runtime preset library returned no result.</p>;

  const { canEdit, profiles } = library.data;
  const names = presets.map(preset => preset.name);
  const selected = presets.find(preset => preset.id === selectedId);
  const unsaved = Object.values(drafts);
  const unnamed = unsaved.find(draft => !nameFree(draft, presets));

  return (
    <div className="flex flex-col gap-6 text-sm">
      {runtimeError && <p role="alert" className="rounded-md border border-destructive/40 bg-destructive/5 p-3 text-destructive">{runtimeError}</p>}
      {selected ? (
        <RuntimePresetDetail
          key={selected.id}
          scopeQuery={scopeQuery}
          preset={selected}
          presets={presets}
          nameFree={nameFree(selected, presets)}
          families={families}
          tools={tools}
          canEdit={canEdit}
          usedBy={referencedBy(selected, profiles)}
          duplicating={create.isPending}
          deleting={remove.isPending}
          onBack={() => onSelect(undefined)}
          onChange={preset => setDrafts(current => ({ ...current, [preset.id]: preset }))}
          onDuplicate={() => run(() => create.mutateAsync({ ...structuredClone(selected), name: duplicateName(selected.name, names) }))}
          onDelete={() => run(() => remove.mutateAsync(selected))}
          tokens={renderTokens?.(selected.id)}
        />
      ) : (
        <>
          <SettingsHeader
            title="Runtime presets"
            action={canEdit && (
              <Button loading={create.isPending} onClick={() => run(() => create.mutateAsync({ name: nextNewName('New preset', names), scope: 'surface', spec: {} }))}>
                <UiAdd /> New preset
              </Button>
            )}
          >
            Reusable run settings: a model, permissions, a prompt, a budget. Pick them for a run from the Presets menu beside its Run button.
            {!canEdit && ' Only an organization admin changes these presets.'}
          </SettingsHeader>
          {selectedId && <p role="alert">That preset doesn't exist any more.</p>}
          {!presets.some(preset => preset.source.kind !== 'builtin') && (
            <section aria-label="Custom" className="flex flex-col gap-1">
              <h3>Custom</h3>
              <p className="text-muted-foreground">{canEdit ? 'None yet. Create one, or open a built-in preset and duplicate it.' : 'None yet.'}</p>
            </section>
          )}
          {groups(presets).map(([name, items]) => (
            <PresetGroup key={name} name={name} presets={items} drafts={drafts} onSelect={onSelect} />
          ))}
        </>
      )}
      {(unsaved.length > 0 || error) && (
        <div role="group" aria-label="Unsaved changes" className="sticky bottom-0 z-10 flex flex-wrap items-center gap-2 rounded-lg border border-border bg-card px-4 py-2.5 shadow-lg">
          <div className="mr-auto min-w-0">
            {unsaved.length > 0 && <p className="font-medium">{`Unsaved changes to ${unsaved.length === 1 ? unsaved[0].name || 'a preset' : `${unsaved.length} presets`}`}</p>}
            {error && <p role="alert" className="text-destructive">{error}</p>}
          </div>
          {unsaved.length > 0 ? (
            <>
              <Button variant="ghost" disabled={save.isPending} onClick={() => { setDrafts({}); setError(undefined); }}>Discard</Button>
              <Button loading={save.isPending} disabled={unnamed !== undefined} onClick={() => run(() => save.mutateAsync())}>Save changes</Button>
            </>
          ) : <Button variant="ghost" onClick={() => setError(undefined)}>Dismiss</Button>}
        </div>
      )}
    </div>
  );
}

function PresetGroup({ name, presets, drafts, onSelect }: {
  name: string;
  presets: StoredRuntimePreset[];
  drafts: Drafts;
  onSelect: (id: string) => void;
}) {
  return (
    <section aria-label={name} className="flex flex-col gap-2">
      <h3>{name}</h3>
      <ul aria-label={`${name} presets`} className="divide-y divide-border overflow-hidden rounded-lg border border-border">
        {presets.map(preset => (
          <li key={preset.id}>
            <Button variant="ghost" aria-label={preset.name} className="h-auto w-full justify-start gap-4 whitespace-normal rounded-none px-4 py-3 text-left focus-visible:ring-inset" onClick={() => onSelect(preset.id)}>
              <span className="flex min-w-0 flex-1 flex-col gap-0.5">
                <span className="flex items-center gap-2 font-medium">
                  <span className="truncate">{preset.name}</span>
                  {drafts[preset.id] && <span className="shrink-0 text-xs text-amber-700 dark:text-amber-400">Unsaved</span>}
                </span>
                <span className="line-clamp-2 font-normal text-muted-foreground">{preset.description || 'No description'}</span>
              </span>
              {preset.spec.model && <span className="hidden max-w-48 shrink-0 truncate text-xs text-muted-foreground sm:block">{[preset.spec.model, preset.spec.effort].filter(Boolean).join(' · ')}</span>}
              <UiChevronRight className="size-4 shrink-0 text-muted-foreground" />
            </Button>
          </li>
        ))}
      </ul>
    </section>
  );
}

// groups puts presets under where they come from: the database's own first, then each file
// source's, and captain's built-ins, which nobody changes, last.
function groups(presets: StoredRuntimePreset[]): Array<[string, StoredRuntimePreset[]]> {
  const rank = { db: 0, file: 1, builtin: 2 };
  const found = new Map<string, StoredRuntimePreset[]>();
  for (const preset of [...presets].sort((a, b) => rank[a.source.kind] - rank[b.source.kind])) {
    const name = preset.source.kind === 'db' ? 'Custom' : preset.source.kind === 'builtin' ? 'Built-in' : preset.source.label;
    found.set(name, [...(found.get(name) ?? []), preset]);
  }
  return [...found];
}

// createTarget is the source a new preset is saved in: the database when there is one.
function createTarget(sources: RuntimeRecordSource[]): string {
  const eligible = sources.filter(source => source.writable && source.records.includes('preset'));
  const target = eligible.find(source => source.kind === 'db') ?? eligible.at(-1);
  if (!target) throw new Error('No writable runtime preset source is available');
  return target.id;
}

// nameFree is whether preset has a name no other preset has.
function nameFree(preset: StoredRuntimePreset, presets: StoredRuntimePreset[]): boolean {
  const name = preset.name.trim().toLowerCase();
  return name !== '' && !presets.some(other => other.id !== preset.id && other.name.trim().toLowerCase() === name);
}

function without(drafts: Drafts, id: string): Drafts {
  const next = { ...drafts };
  delete next[id];
  return next;
}

function messageOf(value: unknown): string {
  return value instanceof Error ? value.message : String(value);
}
