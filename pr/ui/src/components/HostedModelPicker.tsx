import { useQuery } from '@tanstack/react-query';
import type { ChatModel } from '@flanksource/clicky-ui/chat';
import { Combobox } from '@flanksource/clicky-ui/components';
import { fetchJSON } from './oneShotQueries';

// AuthGate scopes this cache to the signed-in organization and user. Unlike
// the local runtime catalog, an empty list is valid when no key is available.
export function HostedModelPicker({ label, value, onChange, disabled, inline, placeholder, className }: {
  label: string;
  className?: string;
  value?: string;
  onChange: (model: string | undefined) => void;
  disabled?: boolean;
  inline?: boolean;
  placeholder?: string;
}) {
  const models = useQuery({
    queryKey: ['chat', 'models', 'hosted'],
    queryFn: ({ signal }) => fetchJSON<ChatModel[]>('/api/chat/models', signal, 'Failed to load models'),
    select: rows => rows.flatMap(({ label, provider, runtime }) => runtime?.model
      ? [{ value: runtime.model, label: label.replace(/^([^:]+): \1 /i, '$1 '), description: provider, title: runtime.model }]
      : []),
  });
  const options = models.data ?? [];
  const defaultLabel = options.find(o => o.value === placeholder)?.label || placeholder || 'Default model';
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
