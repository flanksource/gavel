// The organization's runtime presets page: the presets its members pick for runs, which its admins
// edit and its members read, and for each the LLM token it names for each provider.
import { useEffect, useId, useMemo, useState } from 'react';
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { Select } from '@flanksource/clicky-ui/components';
import { familiesFromRuntimeCatalog } from '@flanksource/clicky-ui/ai';
import { mutationJSON, queryKeys } from '../query';
import { settingsRunContextQuery } from './settings/queries';
import { RuntimePresetsView } from './prompts/RuntimePresetsView';
import { runtimePresetLibraryQuery } from './prompts/runtimePresetCatalog';
import { useModelKeys } from './ModelKeys';
import { presetModelKeysQuery } from './presetModelKeys';
import { errorText } from './usage/format';

export function OrgRuntimePresets() {
  const runContext = useQuery(settingsRunContextQuery());
  const families = useMemo(
    () => (runContext.data?.runtimes ? familiesFromRuntimeCatalog(runContext.data.runtimes) : []),
    [runContext.data?.runtimes],
  );
  const [selected, setSelected] = usePresetParam();
  return (
    <RuntimePresetsView
      scopeQuery=""
      families={families}
      tools={runContext.data?.tools ?? noTools}
      runtimeError={runContext.error?.message}
      selectedId={selected}
      onSelect={setSelected}
      renderTokens={preset => <PresetTokens preset={preset} />}
    />
  );
}

const noTools: [] = [];

// usePresetParam keeps the open preset in the page's ?preset=, so the browser's back button returns
// to the list and a preset can be linked to. Clerk routes the page by its path alone.
function usePresetParam(): [string | undefined, (id: string | undefined) => void] {
  const read = () => new URLSearchParams(window.location.search).get('preset') ?? undefined;
  const [selected, setSelected] = useState(read);
  useEffect(() => {
    const changed = () => setSelected(read());
    window.addEventListener('popstate', changed);
    return () => window.removeEventListener('popstate', changed);
  }, []);
  return [selected, id => {
    const url = new URL(window.location.href);
    if (id) url.searchParams.set('preset', id);
    else url.searchParams.delete('preset');
    window.history.pushState({}, '', url);
    setSelected(id);
  }];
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
    <section aria-label={`LLM tokens of ${name}`} className="flex flex-col gap-4 text-sm">
      <p className="text-muted-foreground">{`Runs under ${name} use these tokens, in place of a member's own and the one the organization's runs use.`}</p>
      {data && !data.canEdit && <p className="text-muted-foreground">Only an organization admin changes them.</p>}
      {kinds.length === 0 && data && <p>The organization has no LLM tokens yet.</p>}
      {kinds.map(kind => {
        const keys = data?.keys.filter(key => key.provider === kind.provider) ?? [];
        const inUse = keys.find(key => key.inUse);
        return (
          <div key={kind.provider} className="flex flex-col gap-1">
            <label htmlFor={`${id}-${kind.provider}`} className="font-medium">{kind.providerLabel}</label>
            <div className="w-full max-w-sm">
              <Select
                id={`${id}-${kind.provider}`}
                value={current[kind.provider] ?? ''}
                disabled={!data?.canEdit || save.isPending}
                onChange={event => choose(kind.provider, event.target.value)}
              >
                <option value="">{`Used by runs (${inUse?.name ?? 'none'})`}</option>
                {keys.map(key => <option key={key.id} value={key.id}>{key.name}</option>)}
              </Select>
            </div>
          </div>
        );
      })}
      {save.error && <p role="alert" className="text-destructive">{errorText(save.error)}</p>}
    </section>
  );
}
