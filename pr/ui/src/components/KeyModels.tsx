// The models an LLM token's runs may call: a summary for its card, and the dialog where an admin
// narrows them to its provider's models and the efforts it enables, with a default model and effort.
import { useId, useState } from 'react';
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { Button, Modal, Select } from '@flanksource/clicky-ui/components';
import { fetchJSON, mutationJSON, queryKeys } from '../query';
import { errorText } from './usage/format';
import type { EnabledModel, ModelKey } from './ModelKeys';

// allEfforts are captain's efforts, which a model the catalog lists none for may take.
const allEfforts = ['low', 'medium', 'high', 'xhigh', 'max', 'ultra'];

// CatalogModel is a model /api/models serves: one of captain's catalog has a provider.
interface CatalogModel {
  id: string;
  label?: string;
  provider?: string;
  efforts?: string[];
}

// modelsSummary says what key's runs may call, for its card.
export function modelsSummary(key: ModelKey): string {
  const count = key.models.length;
  const enabled = count === 0 ? 'Every model' : `${count} ${count === 1 ? 'model' : 'models'}`;
  const defaults = [key.defaultModel, key.defaultEffort && `${key.defaultEffort} effort`].filter(Boolean).join(', ');
  return defaults ? `${enabled} · default ${defaults}` : enabled;
}

// KeyModelsDialog sets what key's runs may call. A provider in captain's catalog offers its models
// there; an OpenRouter key's are its vendors', which the admin names as vendor/model.
export function KeyModelsDialog({ modelKey: key, providerLabel, onClose }: {
  modelKey: ModelKey;
  providerLabel: string;
  onClose: () => void;
}) {
  const queryClient = useQueryClient();
  const id = useId();
  const [restricted, setRestricted] = useState(key.models.length > 0);
  const [models, setModels] = useState<EnabledModel[]>(key.models);
  const [defaultModel, setDefaultModel] = useState(key.defaultModel ?? '');
  const [defaultEffort, setDefaultEffort] = useState(key.defaultEffort ?? '');
  const [draft, setDraft] = useState('');
  const named = key.provider === 'openrouter';
  const catalog = useQuery({
    queryKey: queryKeys.models(),
    queryFn: ({ signal }) => fetchJSON<{ models: CatalogModel[] }>({ url: '/api/models', signal, context: 'load the models a key can enable' }),
    enabled: !named,
  });
  // choices are the models the key can enable: its provider's in the catalog, or those named.
  const choices: CatalogModel[] = named
    ? models.map(enabled => ({ id: enabled.model }))
    : (catalog.data?.models ?? []).filter(model => model.provider === key.provider);
  const label = (model: string) => choices.find(choice => choice.id === model)?.label ?? model;
  const effortsOf = (model: string) => choices.find(choice => choice.id === model)?.efforts ?? allEfforts;

  const toggleModel = (model: string) => {
    if (models.some(enabled => enabled.model === model)) {
      setModels(models.filter(enabled => enabled.model !== model));
      if (defaultModel === model) setDefaultModel('');
    } else {
      setModels([...models, { model }]);
    }
  };
  const toggleEffort = (model: string, effort: string) => setModels(models.map(enabled => {
    if (enabled.model !== model) return enabled;
    const efforts = enabled.efforts ?? [];
    const next = efforts.includes(effort) ? efforts.filter(e => e !== effort) : effortsOf(model).filter(e => e === effort || efforts.includes(e));
    return next.length ? { model, efforts: next } : { model };
  }));
  const addNamed = () => {
    const model = draft.trim();
    if (model && !models.some(enabled => enabled.model === model)) setModels([...models, { model }]);
    setDraft('');
  };

  const defaultModels = restricted ? models.map(enabled => enabled.model) : choices.map(choice => choice.id);
  const defaultEfforts = (defaultModel && models.find(enabled => enabled.model === defaultModel)?.efforts) || (defaultModel ? effortsOf(defaultModel) : allEfforts);
  const ok = !restricted || (models.length > 0 && defaultModel !== '');

  const save = useMutation({
    mutationFn: () => mutationJSON<ModelKey>({
      url: `/api/model-keys/${encodeURIComponent(key.id)}/models`,
      method: 'PUT',
      body: {
        models: restricted ? models : [],
        ...(defaultModel ? { defaultModel } : {}),
        ...(defaultEffort ? { defaultEffort } : {}),
      },
      context: `save the models ${key.name} enables`,
    }),
    onSuccess: async () => {
      await queryClient.invalidateQueries({ queryKey: queryKeys.modelKeys('/api') });
      onClose();
    },
  });

  return (
    <Modal
      open
      onClose={onClose}
      title={`Models for ${key.name}`}
      size="lg"
      footer={
        <div className="flex items-center justify-end gap-2">
          <Button variant="outline" onClick={onClose}>Cancel</Button>
          <Button disabled={!ok} loading={save.isPending} onClick={() => save.mutate()}>Save models</Button>
        </div>
      }
    >
      <div className="flex flex-col gap-4 text-sm">
        <fieldset className="flex flex-col gap-1.5">
          <legend className="font-medium">Runs with this key may call</legend>
          <label className="flex items-center gap-2">
            <input type="radio" name={`${id}-scope`} checked={!restricted} onChange={() => setRestricted(false)} />
            {`Every ${providerLabel} model`}
          </label>
          <label className="flex items-center gap-2">
            <input type="radio" name={`${id}-scope`} checked={restricted} onChange={() => setRestricted(true)} />
            Only these models
          </label>
        </fieldset>
        {restricted && (
          <div className="flex flex-col gap-2">
            {named && (
              <div className="flex items-end gap-2">
                <div className="flex flex-1 flex-col gap-1">
                  <label htmlFor={`${id}-named`} className="font-medium">OpenRouter model</label>
                  <input id={`${id}-named`} className="w-full rounded border border-border bg-background px-2 py-1 text-sm"
                    placeholder="qwen/qwen3-coder" value={draft} onChange={event => setDraft(event.target.value)} />
                </div>
                <Button variant="outline" disabled={!draft.trim()} onClick={addNamed}>Add model</Button>
              </div>
            )}
            {catalog.error && <p role="alert" className="text-destructive">{errorText(catalog.error)}</p>}
            <ul className="flex max-h-72 flex-col divide-y divide-border overflow-y-auto rounded-lg border border-border">
              {choices.map(choice => {
                const enabled = models.find(m => m.model === choice.id);
                return (
                  <li key={choice.id} className="flex flex-col gap-1.5 px-3 py-2">
                    <label className="flex items-center gap-2">
                      <input type="checkbox" checked={!!enabled} onChange={() => toggleModel(choice.id)} />
                      {choice.label ?? choice.id}
                    </label>
                    {enabled && (
                      <div className="flex flex-wrap gap-1 pl-6">
                        {(choice.efforts ?? allEfforts).map(effort => (
                          <Button
                            key={effort}
                            size="sm"
                            variant={enabled.efforts?.includes(effort) ? 'default' : 'outline'}
                            aria-pressed={!!enabled.efforts?.includes(effort)}
                            aria-label={`${effort} effort on ${choice.label ?? choice.id}`}
                            onClick={() => toggleEffort(choice.id, effort)}
                          >
                            {effort}
                          </Button>
                        ))}
                        <span className="self-center text-xs text-muted-foreground">
                          {enabled.efforts?.length ? '' : 'Every effort'}
                        </span>
                      </div>
                    )}
                  </li>
                );
              })}
            </ul>
          </div>
        )}
        <div className="grid gap-3 sm:grid-cols-2">
          <div className="flex flex-col gap-1">
            <label htmlFor={`${id}-model`} className="font-medium">Default model</label>
            <Select id={`${id}-model`} value={defaultModel} onChange={event => setDefaultModel(event.target.value)}>
              <option value="">{restricted ? 'Pick one' : 'None'}</option>
              {defaultModels.map(model => <option key={model} value={model}>{label(model)}</option>)}
            </Select>
          </div>
          <div className="flex flex-col gap-1">
            <label htmlFor={`${id}-effort`} className="font-medium">Default effort</label>
            <Select id={`${id}-effort`} value={defaultEffort} onChange={event => setDefaultEffort(event.target.value)}>
              <option value="">None</option>
              {defaultEfforts.map(effort => <option key={effort} value={effort}>{effort}</option>)}
            </Select>
          </div>
        </div>
        <p className="text-muted-foreground">
          A step asking for a model or effort this key doesn't enable runs on its default instead, and a step naming no model runs on its default.
        </p>
        {save.error && <p role="alert" className="text-destructive">{errorText(save.error)}</p>}
      </div>
    </Modal>
  );
}
