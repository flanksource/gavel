// The organization's runtime presets page: the presets its members pick for runs, which its admins
// edit and its members read as a list, and under the selected preset the LLM token it names for
// each provider.
import { useId, useMemo, useState } from 'react';
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { Button, Select } from '@flanksource/clicky-ui/components';
import { familiesFromRuntimeCatalog } from '@flanksource/clicky-ui/ai';
import { mutationJSON, queryKeys } from '../query';
import { settingsRunContextQuery } from './settings/queries';
import { RuntimePresetsView } from './prompts/RuntimePresetsView';
import { runtimePresetLibraryQuery, type StoredRuntimePreset } from './prompts/runtimePresetCatalog';
import { useModelKeys } from './ModelKeys';
import { presetModelKeysQuery } from './presetModelKeys';
import { errorText } from './usage/format';

export function OrgRuntimePresets() {
  const runContext = useQuery(settingsRunContextQuery());
  const families = useMemo(
    () => (runContext.data?.runtimes ? familiesFromRuntimeCatalog(runContext.data.runtimes) : []),
    [runContext.data?.runtimes],
  );
  const library = useQuery(runtimePresetLibraryQuery(''));
  const [selected, setSelected] = useState<string>();
  return (
    <div className="flex flex-col gap-6">
      {library.data && !library.data.canEdit ? (
        <PresetList presets={library.data.presets} selectedId={selected} onSelect={setSelected} />
      ) : (
        <RuntimePresetsView
          scopeQuery=""
          families={families}
          tools={runContext.data?.tools ?? []}
          runtimeError={runContext.error?.message}
          selectedId={selected}
          onSelect={setSelected}
        />
      )}
      {selected && <PresetTokens preset={selected} />}
    </div>
  );
}

// PresetList shows a member the organization's presets, which only an admin changes, selecting the
// one whose LLM tokens show.
function PresetList({ presets, selectedId, onSelect }: {
  presets: StoredRuntimePreset[];
  selectedId: string | undefined;
  onSelect: (id: string) => void;
}) {
  return (
    <section className="flex flex-col gap-3 text-sm">
      <p className="text-muted-foreground">Only an organization admin changes these presets. Pick them for a run from the Presets menu beside its Run button.</p>
      <ul aria-label="Runtime presets" className="divide-y divide-border rounded-md border border-border">
        {presets.map(preset => (
          <li key={preset.id} className={selectedId === preset.id ? 'bg-primary/5 px-3 py-2' : 'px-3 py-2'}>
            <Button variant="ghost" size="sm" aria-pressed={selectedId === preset.id} onClick={() => onSelect(preset.id)}>{preset.name}</Button>
            {preset.description && <p className="text-muted-foreground">{preset.description}</p>}
            <p className="text-xs text-muted-foreground">{[preset.spec.model, `${preset.scope} scope`].filter(Boolean).join(' · ')}</p>
          </li>
        ))}
      </ul>
    </section>
  );
}

// PresetTokens chooses, for each provider the organization has tokens of, the token runs under
// preset use: the one its runs use unless the preset names another.
function PresetTokens({ preset }: { preset: string }) {
  const id = useId();
  const queryClient = useQueryClient();
  const library = useQuery(runtimePresetLibraryQuery(''));
  const modelKeys = useModelKeys('/api');
  const named = useQuery(presetModelKeysQuery());
  const save = useMutation({
    mutationFn: (keys: Record<string, string>) =>
      mutationJSON<Record<string, string>>({ url: `/api/preset-model-keys/${encodeURIComponent(preset)}`, method: 'PUT', body: keys, context: 'save the preset\'s tokens' }),
    onSuccess: () => queryClient.invalidateQueries({ queryKey: queryKeys.presetModelKeys() }),
  });
  const name = library.data?.presets.find(item => item.id === preset)?.name ?? preset;
  const current = named.data?.[preset] ?? {};
  const data = modelKeys.data;
  const kinds = (data?.kinds ?? []).filter((kind, i, all) =>
    all.findIndex(other => other.provider === kind.provider) === i && data?.keys.some(key => key.provider === kind.provider));

  const choose = (provider: string, key: string) => {
    const { [provider]: _replaced, ...rest } = current;
    save.mutate(key ? { ...rest, [provider]: key } : rest);
  };

  return (
    <section aria-label={`LLM tokens of ${name}`} className="flex flex-col gap-3 rounded-md border border-border p-4 text-sm">
      <h3 className="text-base font-semibold">LLM tokens</h3>
      <p className="text-muted-foreground">{`Runs under ${name} use these tokens, in place of a member's own and the one the organization's runs use.`}</p>
      {data && !data.canEdit && <p className="text-muted-foreground">Only an organization admin changes them.</p>}
      {kinds.length === 0 && data && <p>The organization has no LLM tokens yet.</p>}
      {kinds.map(kind => {
        const keys = data?.keys.filter(key => key.provider === kind.provider) ?? [];
        const inUse = keys.find(key => key.inUse);
        return (
          <div key={kind.provider} className="flex flex-col gap-1">
            <label htmlFor={`${id}-${kind.provider}`} className="font-medium">{kind.providerLabel}</label>
            <Select
              id={`${id}-${kind.provider}`}
              className="w-full max-w-sm rounded border border-border bg-background px-2 py-1 text-sm"
              value={current[kind.provider] ?? ''}
              disabled={!data?.canEdit || save.isPending}
              onChange={event => choose(kind.provider, event.target.value)}
            >
              <option value="">{`Used by runs (${inUse?.name ?? 'none'})`}</option>
              {keys.map(key => <option key={key.id} value={key.id}>{key.name}</option>)}
            </Select>
          </div>
        );
      })}
      {save.error && <p role="alert" className="text-destructive">{errorText(save.error)}</p>}
    </section>
  );
}
