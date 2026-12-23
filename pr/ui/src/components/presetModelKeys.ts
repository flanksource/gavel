// The LLM tokens each of a hosted organization's runtime presets names, by provider, as
// /api/preset-model-keys serves them: a run under a preset uses its token for that provider.
import { queryOptions } from '@tanstack/react-query';
import { fetchJSON, queryKeys } from '../query';

// PresetModelKeys maps a preset's id to the id of the token it names for each provider.
export type PresetModelKeys = Record<string, Record<string, string>>;

export function presetModelKeysQuery() {
  return queryOptions({
    queryKey: queryKeys.presetModelKeys(),
    queryFn: ({ signal }) => fetchJSON<PresetModelKeys>({ url: '/api/preset-model-keys', signal, context: 'load the tokens runtime presets name' }),
  });
}

// presetsNaming counts the presets that name the token id.
export function presetsNaming(named: PresetModelKeys | undefined, id: string): number {
  return Object.values(named ?? {}).filter(keys => Object.values(keys).includes(id)).length;
}
