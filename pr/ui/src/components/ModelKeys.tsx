// The organization's LLM tokens: each provider's named keys, with its logo, the one its agent runs
// use and the spares, how many runs used each, and how a run uses the key. Only admins change keys.
import { useId, useState } from 'react';
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { Button, Modal, Select } from '@flanksource/clicky-ui/components';
import { UiKey, UiLogoAnthropic, UiLogoDeepseek, UiLogoGemini, UiLogoOpenai } from '@flanksource/clicky-ui/icons';
import { fetchJSON, mutationJSON, queryKeys } from '../query';
import { presetModelKeysQuery, presetsNaming } from './presetModelKeys';
import { timeAgo } from '../utils';
import { formatDate } from './platform/dates';
import { errorText } from './usage/format';
import { KeyModelsDialog, modelsSummary } from './KeyModels';
import { budgetSummary, budgetUsedUp, KeyBudgetDialog, type KeyBudget, type KeyBudgetUse } from './KeyBudget';
import { KeySessionLimitsDialog, sessionLimitsSummary, type SessionLimits } from './KeySessionLimits';

export interface ModelKeyKind {
  name: string;
  provider: string;
  // providerLabel names the provider for people.
  providerLabel: string;
  label: string;
  // keyPrefix is how every key of the kind starts.
  keyPrefix: string;
  // host, header, prefix and env are where the egress gateway puts the key, and the variable the
  // run's client reads its placeholder from.
  host: string;
  header: string;
  prefix?: string;
  env: string;
}

// EnabledModel is a model a key's runs may call, with the efforts they may ask of it; none enables
// every effort it takes.
export interface EnabledModel {
  model: string;
  efforts?: string[];
}

export interface ModelKey {
  id: string;
  name: string;
  provider: string;
  kind: string;
  hint: string;
  inUse: boolean;
  updatedAt: string;
  updatedBy: string | null;
  updatedByName?: string;
  runsThisMonth: number;
  lastUsedAt?: string;
  // models are those the key's runs may call, none enabling every model of its provider; the
  // defaults are what they use instead of a model or effort it doesn't enable.
  models: EnabledModel[];
  defaultModel?: string;
  defaultEffort?: string;
  // budget caps what the calls of its runs spend in a window; budgetUse is how much of it they used.
  budget?: KeyBudget;
  budgetUse?: KeyBudgetUse;
  // sessionLimits cap each run on it.
  sessionLimits?: SessionLimits;
}

interface ModelKeys {
  kinds: ModelKeyKind[];
  keys: ModelKey[];
  canEdit: boolean;
}

interface CheckResult {
  accepted: boolean;
  message: string;
}

// placeholder is what a run's sandbox holds in place of a key (captain's substrate.Placeholder).
const placeholder = 'injected-by-the-substrate-egress-gateway';

// kindHints say where a key of each kind comes from and what it bills.
const kindHints: Record<string, string> = {
  'anthropic-api-key': 'Bills the organization’s Anthropic Console account.',
  'openai-api-key': 'Bills the organization’s OpenAI Platform account.',
  'openrouter-api-key': 'Bills OpenRouter only for steps that select an OpenRouter model.',
  'google-api-key': 'A Google AI Studio key, billing its Google Cloud project. Its models run API-mode steps, and CLI-mode steps on the Gemini CLI.',
  'deepseek-api-key': 'Bills the organization’s DeepSeek Platform account. Its models run API-mode steps only.',
  'typesafe-api-key': 'Bills the organization’s TypeSafe account. Its models run API-mode steps only.',
};

const inputClass = 'w-full rounded border border-border bg-background px-2 py-1 text-sm';

// providerLogos are the providers' logos; a provider without one shows a key.
const providerLogos: Record<string, typeof UiKey> = {
  anthropic: UiLogoAnthropic,
  openai: UiLogoOpenai,
  google: UiLogoGemini,
  deepseek: UiLogoDeepseek,
};

function ProviderLogo({ provider, label }: { provider: string; label: string }) {
  const Logo = providerLogos[provider] ?? UiKey;
  return (
    <span role="img" aria-label={`${label} logo`} className="inline-flex size-5 flex-none items-center justify-center">
      <Logo aria-hidden="true" />
    </span>
  );
}

const article = (label: string) => (/^[AEIOU]/.test(label) ? 'an' : 'a');

const capitalized = (text: string) => text.charAt(0).toUpperCase() + text.slice(1);

// usage says how many runs started with key this month and when the last one did.
function usage(key: ModelKey): string {
  if (key.runsThisMonth === 0 && !key.lastUsedAt) return 'No run has used it yet';
  const runs = key.runsThisMonth === 0
    ? 'No runs this month'
    : `Used by ${key.runsThisMonth} ${key.runsThisMonth === 1 ? 'run' : 'runs'} this month`;
  return key.lastUsedAt ? `${runs} · last used ${timeAgo(key.lastUsedAt)}` : runs;
}

// useModelKeys loads the organization's model keys from api: /api for the member's own
// organization, or a platform org's prefix.
export function useModelKeys(api: string) {
  return useQuery({
    queryKey: queryKeys.modelKeys(api),
    queryFn: ({ signal }) => fetchJSON<ModelKeys>({ url: `${api}/model-keys`, signal, context: 'load model keys' }),
  });
}

export function ModelKeysPage() {
  const modelKeys = useModelKeys('/api');
  const [adding, setAdding] = useState(false);
  return (
    <div className="flex flex-col gap-6 text-sm">
      <header className="flex flex-wrap items-end justify-between gap-4">
        <div className="flex flex-col gap-1">
          <h2 className="text-xl font-semibold">LLM tokens</h2>
          <p className="text-muted-foreground">Each step uses the active key for its model’s provider. The provider bills the organization.</p>
        </div>
        {modelKeys.data?.canEdit && <Button onClick={() => setAdding(true)}>Add LLM token</Button>}
      </header>
      <ModelKeysPanel />
      {modelKeys.data && <HowARunUsesTheKey data={modelKeys.data} />}
      {adding && modelKeys.data?.canEdit && (
        <KeyDialog kinds={modelKeys.data.kinds} keys={modelKeys.data.keys} onClose={() => setAdding(false)} />
      )}
    </div>
  );
}

// ModelKeysPanel lists the organization's keys from api, which only its admins change.
export function ModelKeysPanel({ api = '/api' }: { api?: string }) {
  const modelKeys = useModelKeys(api);
  const data = modelKeys.data;
  // Only the providers the organization has a key of, in the order gavel lists their kinds.
  const providers = [...new Set((data?.kinds ?? []).map(kind => kind.provider))]
    .filter(provider => data?.keys.some(key => key.provider === provider));

  return (
    <div className="flex flex-col gap-6 text-sm">
      {data && data.keys.length === 0 && (
        <div role="status" className="flex flex-col gap-0.5 rounded-lg border border-amber-300 bg-amber-50 px-4 py-3 text-amber-900">
          <span className="font-semibold">No LLM token: agent runs are refused</span>
          <span>{data.canEdit ? 'Add a key, and agent runs use it.' : 'Ask an organization admin to add one.'}</span>
        </div>
      )}
      {data && !data.canEdit && <p className="text-muted-foreground">Only an organization admin can change LLM tokens.</p>}
      {data && data.keys.some(key => !key.inUse) && (
        <p className="text-muted-foreground">
          New runs use the key marked “Used by runs” for each provider. Existing runs keep their key unless you remove it.
        </p>
      )}
      {data && providers.map(provider => (
        <ProviderKeys
          key={provider}
          provider={provider}
          data={data}
        />
      ))}
      {modelKeys.error && <p role="alert" className="text-destructive">{errorText(modelKeys.error)}</p>}
    </div>
  );
}

function ProviderKeys({ provider, data }: { provider: string; data: ModelKeys }) {
  const kinds = data.kinds.filter(kind => kind.provider === provider);
  const name = kinds[0]?.providerLabel ?? provider;
  const keys = data.keys.filter(key => key.provider === provider);
  const [editing, setEditing] = useState<ModelKey>();
  const [removing, setRemoving] = useState<ModelKey>();
  const [configuring, setConfiguring] = useState<ModelKey>();
  const [budgeting, setBudgeting] = useState<ModelKey>();
  const [limiting, setLimiting] = useState<ModelKey>();

  return (
    <section className="flex flex-col gap-3" aria-labelledby={`model-keys-${provider}`}>
      <div className="flex flex-col gap-0.5">
        <div className="flex items-center gap-2">
          <ProviderLogo provider={provider} label={name} />
          <h3 id={`model-keys-${provider}`} className="text-base font-semibold">{name}</h3>
        </div>
        {provider === 'openrouter' && (
          <p className="break-words text-muted-foreground">
            Pick an OpenRouter model in the model menu when you run a TODO or send a comment. It lists the models that support tool calls.
          </p>
        )}
      </div>
      <div className="flex flex-col divide-y divide-border rounded-lg border border-border">
        {keys.map(key => (
          <KeyCard
            key={key.id}
            modelKey={key}
            kind={kinds.find(kind => kind.name === key.kind)}
            canEdit={data.canEdit}
            onEdit={() => setEditing(key)}
            onModels={() => setConfiguring(key)}
            onBudget={() => setBudgeting(key)}
            onLimits={() => setLimiting(key)}
            onRemove={() => setRemoving(key)}
          />
        ))}
      </div>
      {editing && <KeyDialog kinds={data.kinds} keys={data.keys} editing={editing} onClose={() => setEditing(undefined)} />}
      {removing && <RemoveDialog modelKey={removing} kinds={kinds} keys={keys} onClose={() => setRemoving(undefined)} />}
      {configuring && <KeyModelsDialog modelKey={configuring} providerLabel={name} onClose={() => setConfiguring(undefined)} />}
      {budgeting && <KeyBudgetDialog modelKey={budgeting} onClose={() => setBudgeting(undefined)} />}
      {limiting && <KeySessionLimitsDialog modelKey={limiting} onClose={() => setLimiting(undefined)} />}
    </section>
  );
}

function KeyCard({ modelKey: key, kind, canEdit, onEdit, onModels, onBudget, onLimits, onRemove }: {
  modelKey: ModelKey;
  kind?: ModelKeyKind;
  canEdit: boolean;
  onEdit: () => void;
  onModels: () => void;
  onBudget: () => void;
  onLimits: () => void;
  onRemove: () => void;
}) {
  const queryClient = useQueryClient();
  const use = useMutation({
    mutationFn: () => mutationJSON<void>({ url: `/api/model-keys/${encodeURIComponent(key.id)}/use`, method: 'POST', context: `use ${key.name} for runs` }),
    onSuccess: () => queryClient.invalidateQueries({ queryKey: queryKeys.modelKeys('/api') }),
  });
  const set = `${kind?.label ?? key.kind} · set ${formatDate(key.updatedAt)}${key.updatedByName ? ` by ${key.updatedByName}` : ''}`;

  return (
    <article aria-labelledby={`model-key-${key.id}`} className="flex flex-wrap items-start justify-between gap-4 px-5 py-4">
      <div className="flex min-w-0 flex-[1_1_420px] items-start gap-4">
        <div aria-hidden="true" className="flex size-10 flex-none items-center justify-center rounded-lg border border-border bg-muted">
          <UiKey />
        </div>
        <div className="flex min-w-0 flex-col gap-1.5">
          <div className="flex flex-wrap items-center gap-2">
            <h4 id={`model-key-${key.id}`} className="text-[15px] font-semibold">{key.name}</h4>
            {key.inUse && <span className="rounded-full bg-green-50 px-2 py-0.5 text-xs font-semibold text-green-700">Used by runs</span>}
          </div>
          <code className="font-mono text-[13px]">{`${kind?.keyPrefix ? `${kind.keyPrefix} ` : ''}•••• ${key.hint}`}</code>
          <span className="text-muted-foreground">{set}</span>
          <span className="text-muted-foreground">{usage(key)}</span>
          <span className="text-muted-foreground">{modelsSummary(key)}</span>
          <span className="text-muted-foreground">{budgetSummary(key)}</span>
          <span className="text-muted-foreground">{sessionLimitsSummary(key)}</span>
          {budgetUsedUp(key) && <span className="font-semibold text-destructive">Used up: agent runs on it are refused, and those running stop</span>}
          {use.error && <p role="alert" className="text-destructive">{errorText(use.error)}</p>}
        </div>
      </div>
      {canEdit && (
        <div className="flex flex-none flex-wrap gap-2">
          {!key.inUse && (
            <Button variant="outline" aria-label={`Use ${key.name} for runs`} loading={use.isPending} onClick={() => use.mutate()}>
              Use for runs
            </Button>
          )}
          <Button variant="outline" aria-label={`Models for ${key.name}`} onClick={onModels}>Models</Button>
          <Button variant="outline" aria-label={`Budget for ${key.name}`} onClick={onBudget}>Budget</Button>
          <Button variant="outline" aria-label={`Limits for ${key.name}`} onClick={onLimits}>Limits</Button>
          <Button variant="outline" aria-label={`Edit ${key.name}`} onClick={onEdit}>Edit</Button>
          <Button variant="ghost" className="text-destructive" aria-label={`Remove ${key.name}`} onClick={onRemove}>Remove</Button>
        </div>
      )}
    </article>
  );
}

// KeyDialog adds a key of one of kinds or, given editing, renames it or replaces its value with one
// of a kind of its provider.
function KeyDialog({ kinds, keys, editing, onClose }: {
  kinds: ModelKeyKind[];
  keys: ModelKey[];
  editing?: ModelKey;
  onClose: () => void;
}) {
  const queryClient = useQueryClient();
  const id = useId();
  const [name, setName] = useState(editing?.name ?? '');
  const [kindName, setKindName] = useState(editing?.kind ?? kinds[0]?.name ?? '');
  const [value, setValue] = useState('');
  const [shown, setShown] = useState(false);
  const [useForRuns, setUseForRuns] = useState(false);
  const choices = editing ? kinds.filter(k => k.provider === editing.provider) : kinds;
  const kind = choices.find(k => k.name === kindName) ?? choices[0];
  const key = value.trim();
  // A shorter prefix, such as OpenAI's sk-, also starts every key of a kind with a longer one. A
  // prefix more than one provider's keys start with, as sk- starts OpenAI's and DeepSeek's, names none.
  const telling = (k: ModelKeyKind) => !kinds.some(other => other.keyPrefix === k.keyPrefix && other.provider !== k.provider);
  const otherKind = kinds.find(k => k.keyPrefix.length > kind.keyPrefix.length && key.startsWith(k.keyPrefix) && telling(k));
  const wrong = key !== '' && (!key.startsWith(kind.keyPrefix) || otherKind !== undefined);
  const keyOk = key.length > kind.keyPrefix.length + 4 && !wrong;
  const ok = name.trim() !== '' && (editing ? !wrong && (key === '' || keyOk) : keyOk);
  const inUse = keys.find(k => k.provider === kind.provider && k.inUse);
  const provider = kind.providerLabel;

  // Validation is read-only. Scope it to the dialog without putting the token in a query key.
  const checkKey = ['model-key-check', id];
  const check = useQuery({
    queryKey: checkKey,
    enabled: false,
    retry: false,
    gcTime: 0,
    queryFn: ({ signal }) => mutationJSON<CheckResult>({ url: '/api/model-keys/check', method: 'POST', body: { kind: kind.name, key }, signal, context: 'check the key' }),
  });
  const save = useMutation({
    mutationFn: () => {
      if (editing) {
        const body = key === '' ? { name } : { name, kind: kind.name, key };
        return mutationJSON<ModelKey>({ url: `/api/model-keys/${encodeURIComponent(editing.id)}`, method: 'PATCH', body, context: `save ${name}` });
      }
      return mutationJSON<ModelKey>({ url: '/api/model-keys', method: 'POST', body: { name, kind: kind.name, key, inUse: useForRuns }, context: `add ${name}` });
    },
    onSuccess: async () => {
      await queryClient.invalidateQueries({ queryKey: queryKeys.modelKeys('/api') });
      onClose();
    },
  });

  const keyHint = otherKind
    ? `It is ${article(otherKind.label)} ${otherKind.label}, not ${article(kind.label)} ${kind.label}.`
    : wrong
      ? `${capitalized(article(kind.label))} ${kind.label} starts with ${kind.keyPrefix}.`
      : editing ? `Empty keeps the key ending in ${editing.hint}.` : 'Paste it whole; gavel trims spaces around it.';
  const editingKind = editing && kinds.find(k => k.name === editing.kind);
  // changeKey takes a pasted key and picks the kind it starts like, the one with the longest prefix
  // when several match, such as OpenRouter's sk-or-v1- over OpenAI's sk-; editing, only a kind of the
  // key's provider. It never picks a kind whose prefix starts the chosen kind's, such as OpenAI's sk-
  // for a mistyped Anthropic key.
  const changeKey = (next: string) => {
    setValue(next);
    const match = choices
      .filter(k => next.trim().startsWith(k.keyPrefix) && telling(k))
      .reduce<ModelKeyKind | undefined>((longest, k) => (longest && longest.keyPrefix.length >= k.keyPrefix.length ? longest : k), undefined);
    if (match && !kind.keyPrefix.startsWith(match.keyPrefix)) setKindName(match.name);
    void queryClient.resetQueries({ queryKey: checkKey, exact: true });
  };

  return (
    <Modal
      open
      onClose={onClose}
      title={editing ? `Edit ${editing.name}` : 'Add an LLM token'}
      size="lg"
      footer={
        <div className="flex items-center justify-end gap-2">
          <Button variant="outline" onClick={onClose}>Cancel</Button>
          <Button disabled={!ok} loading={save.isPending} onClick={() => save.mutate()}>Save key</Button>
        </div>
      }
    >
      <div className="flex flex-col gap-4 text-sm">
        <div className="flex flex-col gap-1">
          <label htmlFor={`${id}-name`} className="font-medium">Name</label>
          <input id={`${id}-name`} className={inputClass} value={name} onChange={event => setName(event.target.value)} placeholder="Team key" />
          <span className="text-xs text-muted-foreground">Tells this key apart from the organization's others. No two keys share a name.</span>
        </div>
        {editing && (
          <p className="text-muted-foreground">
            {`Holds ${article(editingKind?.label ?? editing.kind)} ${editingKind?.label ?? editing.kind} ending in ${editing.hint}. Leave the key empty to keep it, or paste one to replace it; gavel then forgets the old one.`}
          </p>
        )}
        <fieldset className="flex flex-col gap-2">
          <legend className="mb-1 font-medium">Kind of key</legend>
          <div className="grid grid-cols-1 gap-2 sm:grid-cols-2">
            {choices.map(k => (
              <Button
                key={k.name}
                variant="outline"
                aria-pressed={k.name === kind.name}
                onClick={() => {
                  setKindName(k.name);
                  void queryClient.resetQueries({ queryKey: checkKey, exact: true });
                }}
                className={`h-auto flex-col items-start justify-start gap-1 whitespace-normal rounded-lg px-3 py-2 text-left font-normal sm:last:odd:col-span-2 ${k.name === kind.name ? 'border-2 border-primary' : ''}`}
              >
                <span className="font-semibold">{k.label}</span>
                {kindHints[k.name] && <span className="text-xs text-muted-foreground">{kindHints[k.name]}</span>}
                {k.keyPrefix && <code className="font-mono text-xs">{`Starts ${k.keyPrefix}`}</code>}
              </Button>
            ))}
          </div>
        </fieldset>
        <div className="flex flex-col gap-1">
          <label htmlFor={`${id}-key`} className="font-medium">Key</label>
          <div className="flex gap-2">
            <input
              id={`${id}-key`}
              className={`${inputClass} font-mono ${wrong ? 'border-destructive' : ''}`}
              type={shown ? 'text' : 'password'}
              autoComplete="off"
              value={value}
              onChange={event => changeKey(event.target.value)}
              placeholder="Paste the key"
            />
            <Button variant="outline" aria-label={shown ? 'Hide the key' : 'Show the key'} onClick={() => setShown(!shown)}>
              {shown ? 'Hide' : 'Show'}
            </Button>
          </div>
          <span className={`text-xs ${wrong ? 'text-destructive' : 'text-muted-foreground'}`}>{keyHint}</span>
        </div>
        {!editing && (inUse ? (
          <div className="flex items-start gap-2">
            <input
              id={`${id}-use`}
              type="checkbox"
              className="mt-1"
              aria-describedby={`${id}-use-hint`}
              checked={useForRuns}
              onChange={event => setUseForRuns(event.target.checked)}
            />
            <div className="flex flex-col gap-0.5">
              <label htmlFor={`${id}-use`} className="font-medium">Use for runs</label>
              <span id={`${id}-use-hint`} className="text-xs text-muted-foreground">
                {`Runs then use this key instead of ${inUse.name}, which stays as a spare. Runs already going keep theirs.`}
              </span>
            </div>
          </div>
        ) : (
          <p className="text-muted-foreground">{`The organization's first ${provider} key, so runs use it.`}</p>
        ))}
        <div className="flex flex-wrap items-center justify-between gap-3 rounded-lg border border-border bg-muted/40 px-3.5 py-3">
          <div className="flex flex-col gap-0.5">
            <span className="font-medium">{`Check it with ${provider}`}</span>
            {check.isSuccess && !check.isFetching ? (
              <span className={check.data.accepted ? 'text-green-700' : 'text-destructive'}>{check.data.message}</span>
            ) : check.error ? (
              <span role="alert" className="text-destructive">{errorText(check.error)}</span>
            ) : (
              <span className="text-xs text-muted-foreground">{`Gavel asks ${provider} whether it accepts the key, before you save it.`}</span>
            )}
          </div>
          <Button variant="outline" disabled={!keyOk} loading={check.isFetching} onClick={() => void check.refetch()}>Check key</Button>
        </div>
        <p className="text-xs text-muted-foreground">Gavel keeps the key encrypted and shows only its last four characters.</p>
        {save.error && <p role="alert" className="text-destructive">{errorText(save.error)}</p>}
      </div>
    </Modal>
  );
}

// RemoveDialog removes key, naming the key runs, and the runtime presets that name it, use instead
// when they use it and its provider has others.
function RemoveDialog({ modelKey: key, kinds, keys, onClose }: {
  modelKey: ModelKey;
  kinds: ModelKeyKind[];
  keys: ModelKey[];
  onClose: () => void;
}) {
  const queryClient = useQueryClient();
  const id = useId();
  const others = keys.filter(k => k.id !== key.id);
  const [takeOver, setTakeOver] = useState(others[0]?.id ?? '');
  const label = (k: ModelKey) => kinds.find(kind => kind.name === k.kind)?.label ?? k.kind;
  const inUse = keys.find(k => k.inUse);
  const presets = presetsNaming(useQuery(presetModelKeysQuery()).data, key.id);
  const replaced = key.inUse || presets > 0;
  const remove = useMutation({
    mutationFn: () => {
      const query = replaced && takeOver ? `?takeOver=${encodeURIComponent(takeOver)}` : '';
      return mutationJSON<void>({ url: `/api/model-keys/${encodeURIComponent(key.id)}${query}`, method: 'DELETE', context: `remove ${key.name}` });
    },
    onSuccess: async () => {
      await Promise.all([
        queryClient.invalidateQueries({ queryKey: queryKeys.modelKeys('/api') }),
        queryClient.invalidateQueries({ queryKey: queryKeys.presetModelKeys() }),
      ]);
      onClose();
    },
  });
  const provider = kinds.find(kind => kind.provider === key.provider)?.providerLabel ?? key.provider;

  return (
    <Modal
      open
      onClose={onClose}
      title={`Remove ${key.name}?`}
      size="sm"
      footer={
        <div className="flex items-center justify-end gap-2">
          <Button variant="outline" onClick={onClose}>Cancel</Button>
          <Button variant="destructive" loading={remove.isPending} onClick={() => remove.mutate()}>Remove key</Button>
        </div>
      }
    >
      <div className="flex flex-col gap-3 text-sm">
        {replaced && others.length > 0 && (
          <>
            <p>{replacementText(key.inUse, presets)}</p>
            <div className="flex flex-col gap-1">
              <label htmlFor={`${id}-take-over`} className="font-medium">{key.inUse ? 'Runs then use' : presets === 1 ? 'The preset then uses' : 'The presets then use'}</label>
              <Select id={`${id}-take-over`} className={inputClass} value={takeOver} onChange={event => setTakeOver(event.target.value)}>
                {others.map(k => <option key={k.id} value={k.id}>{`${k.name} (${label(k)} ending ${k.hint})`}</option>)}
              </Select>
            </div>
          </>
        )}
        {key.inUse && others.length === 0 && (
          <p>{`It is this organization's only ${provider} key, so runs that use ${provider} are refused until an admin adds one.`}</p>
        )}
        {!replaced && (
          <p>{`It is a spare: no new run uses it. Runs that started with it are given ${inUse?.name ?? 'the key runs use'} instead.`}</p>
        )}
        <p>{`Gavel deletes its copy of the ${label(key)} ending in ${key.hint}. It stays valid at ${provider} until you revoke it there.`}</p>
        {remove.error && <p role="alert" className="text-destructive">{errorText(remove.error)}</p>}
      </div>
    </Modal>
  );
}

// replacementText asks for the key that takes the place of one runs use (inUse) or presets name.
function replacementText(inUse: boolean, presets: number): string {
  const naming = presets === 1 ? 'a runtime preset names' : `${presets} runtime presets name`;
  if (inUse && presets === 0) return 'Runs use this key. Pick the key they use instead, which runs that started with this one are given too.';
  if (inUse) return `Runs use this key, and ${naming} it. Pick the key they use instead, which runs that started with this one are given too.`;
  if (presets === 1) return 'A runtime preset names this key. Pick the key it uses instead.';
  return `${presets} runtime presets name this key. Pick the key they use instead.`;
}

// HowARunUsesTheKey draws the path a run's model call takes, with the key runs use: the sandbox
// holds a placeholder, the egress gateway puts the key in, and the provider's host receives it.
function HowARunUsesTheKey({ data }: { data: ModelKeys }) {
  const active = data.kinds.filter(kind => data.keys.some(key => key.inUse && key.kind === kind.name));
  const kinds = active.length ? active : data.kinds.slice(0, 1);
  if (!kinds.length) return null;
  const arrow = <div aria-hidden="true" className="flex flex-none items-center text-muted-foreground">→</div>;
  const step = (title: string, detail: string, code: string) => (
    <div className="flex flex-[1_1_200px] flex-col gap-1 rounded-lg border border-border bg-background px-3.5 py-3">
      <span className="font-semibold">{title}</span>
      <span className="text-xs text-muted-foreground">{detail}</span>
      <code className="font-mono text-xs">{code}</code>
    </div>
  );

  return (
    <section aria-labelledby="model-keys-how" className="flex flex-col gap-3.5 rounded-lg border border-border bg-muted/40 p-5 text-sm">
      <div className="flex flex-col gap-0.5">
        <h3 id="model-keys-how" className="text-base font-semibold">How a run uses the key</h3>
        <span className="text-muted-foreground">
          The key never enters a run's sandbox. Substrate's egress gateway adds it to the run's requests to the provider, and to no other host.
        </span>
      </div>
      {kinds.map(kind => (
        <div key={kind.name} className="flex flex-wrap items-stretch gap-2">
          {step('The run\'s sandbox', 'Holds only a placeholder', `${kind.env}=${placeholder}`)}
          {arrow}
          {step('Substrate\'s egress gateway', 'Fetches the key from gavel for this run', `${kind.header}: ${kind.prefix ?? ''}${kind.keyPrefix}…`)}
          {arrow}
          {step(kind.host, 'Bills the organization\'s account', 'over TLS, port 443')}
        </div>
      ))}
    </section>
  );
}
