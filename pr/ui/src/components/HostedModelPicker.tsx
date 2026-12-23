// The model menu of a hosted run: the models the organization's keys run, and whether a run must
// name one because no key runs its default model's provider.
import { useCallback } from 'react';
import { useQuery } from '@tanstack/react-query';
import type { ChatModel } from '@flanksource/clicky-ui/chat';
import { Combobox } from '@flanksource/clicky-ui/components';
import { fetchJSON } from './oneShotQueries';

// AuthGate scopes this cache to the signed-in organization and user. Unlike
// the local runtime catalog, an empty list is valid when no key is available.
function useHostedModels(enabled = true) {
  return useQuery({
    queryKey: ['chat', 'models', 'hosted'],
    queryFn: ({ signal }) => fetchJSON<ChatModel[]>('/api/chat/models', signal, 'Failed to load models'),
    select: rows => rows.flatMap(({ label, provider, runtime }) => runtime?.model
      ? [{ value: runtime.model, label: label.replace(/^([^:]+): \1 /i, '$1 '), description: provider, title: runtime.model }]
      : []),
    enabled,
  });
}

// A hosted run's model is OpenRouter's when named openrouter/vendor/model, and otherwise runs on
// the Claude agent, as the server checks a model choice.
const providerLabels: Record<string, string> = { anthropic: 'Anthropic', openrouter: 'OpenRouter' };
const providerOf = (model: string) => model.startsWith('openrouter/') ? 'openrouter' : 'anthropic';

/**
 * useHostedModelCheck returns why a hosted run whose default model is defaultModel, with picked
 * chosen in the menu, can't start until a model is picked: no key of the organization's, or the
 * caller's, runs the default's provider. Undefined once one is picked, while the menu loads, and
 * outside hosted mode, where it reads nothing.
 */
export function useHostedModelCheck(hosted: boolean): (defaultModel?: string, picked?: string) => string | undefined {
  const models = useHostedModels(hosted).data;
  return useCallback((defaultModel?: string, picked?: string) => {
    if (!hosted || !models || picked || !defaultModel) return undefined;
    const provider = providerOf(defaultModel);
    if (models.some(model => model.description === provider)) return undefined;
    return `Pick a model: this organization has no ${providerLabels[provider]} key for the default model, ${defaultModel}.`;
  }, [hosted, models]);
}

export function HostedModelPicker({ label, value, onChange, disabled, inline, placeholder, className }: {
  label: string;
  className?: string;
  value?: string;
  onChange: (model: string | undefined) => void;
  disabled?: boolean;
  inline?: boolean;
  placeholder?: string;
}) {
  const models = useHostedModels();
  const toPick = useHostedModelCheck(true)(placeholder, value);
  const options = models.data ?? [];
  const defaultLabel = toPick ? 'Pick a model' : options.find(o => o.value === placeholder)?.label || placeholder || 'Default model';
  const empty = models.isError ? 'Models unavailable' : models.isPending ? 'Loading models…' : 'No model keys';
  return <Combobox
    ariaLabel={label}
    size="sm"
    className={className ?? 'w-48 max-w-full'}
    menuWidth={340}
    menuPlacement={inline ? 'inline' : 'floating'}
    options={options}
    value={value ?? ''}
    placeholder={options.length ? defaultLabel : empty}
    disabled={disabled || (!options.length && !value)}
    allowCustomValue={false}
    onChange={model => onChange(model || undefined)}
  />;
}
