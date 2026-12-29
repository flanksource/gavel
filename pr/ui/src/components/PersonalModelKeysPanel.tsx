// The signed-in user's own model keys, one per provider: a Claude subscription's token from
// `claude setup-token` or their own Anthropic API key, which only the agent runs they start use,
// instead of the organization's key. Shown as the Model keys page of Clerk's user profile in clerk
// mode.
import { useState } from 'react';
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { Button } from '@flanksource/clicky-ui/components';
import { fetchJSON, mutationJSON, queryKeys } from '../query';
import { InlineConfirm } from './InlineConfirm';
import type { ModelKeyKind } from './ModelKeys';

interface PersonalKey {
  id: string;
  provider: string;
  kind: string;
  updatedAt: string;
  runsThisMonth: number;
  lastUsedAt?: string;
}

interface PersonalKeys {
  kinds: ModelKeyKind[];
  keys: PersonalKey[];
}

// kindHowTo says where the user gets a key of each kind and what it bills.
const kindHowTo: Record<string, string> = {
  'claude-code-oauth-token': 'Uses your Claude Pro or Max plan. Run claude setup-token in a terminal on your computer and paste the token it prints; it is valid for one year.',
  'anthropic-api-key': 'Bills your own Anthropic Console account. Create a key at console.anthropic.com/settings/keys.',
};

const providerNames: Record<string, string> = { anthropic: 'Anthropic', openai: 'OpenAI', openrouter: 'OpenRouter' };

const inputClass = 'w-full rounded border border-border bg-background px-2 py-1 font-mono text-sm';

export function PersonalModelKeysPanel({ linkedApp = false }: { linkedApp?: boolean }) {
  const keys = useQuery({
    queryKey: queryKeys.personalModelKeys(),
    queryFn: ({ signal }) => fetchJSON<PersonalKeys>({ url: '/api/personal-model-keys', signal, context: 'load your model keys' }),
  });
  const providers = [...new Set((keys.data?.kinds ?? []).map(kind => kind.provider))];

  return (
    <div className="flex flex-col gap-6 text-sm">
      <p className="text-muted-foreground">
        {linkedApp
          ? 'Linked apps can only run agents with your personal model key. You pay for their model calls.'
          : "Use your own keys for the agent runs you start, in every organization you belong to. Runs started by others, and automated runs, keep using the organization's keys."}
      </p>
      <p className="text-muted-foreground">
        An organization's LLM token settings don't apply to your keys: the runs on them can call any model, and never
        run on the organization's default instead. You pay for their model calls, which still count towards the
        organization's usage and budgets.
      </p>
      {keys.error && <p className="text-destructive">{keys.error.message}</p>}
      {providers.map(provider => (
        <ProviderKey
          key={provider}
          provider={provider}
          linkedApp={linkedApp}
          kinds={keys.data!.kinds.filter(kind => kind.provider === provider)}
          connected={keys.data!.keys.find(key => key.provider === provider)}
        />
      ))}
    </div>
  );
}

// ProviderKey shows the user's key of provider, if any, and connects one of kinds in its place.
function ProviderKey({ provider, kinds, connected, linkedApp }: { provider: string; kinds: ModelKeyKind[]; connected?: PersonalKey; linkedApp: boolean }) {
  const queryClient = useQueryClient();
  const name = providerNames[provider] ?? provider;
  const [kindName, setKindName] = useState(connected?.kind ?? kinds[0]!.name);
  const [token, setToken] = useState('');
  const kind = kinds.find(k => k.name === kindName) ?? kinds[0]!;
  const connectedKind = kinds.find(k => k.name === connected?.kind);
  const refresh = () => queryClient.invalidateQueries({ queryKey: queryKeys.personalModelKeys() });
  const connect = useMutation({
    mutationFn: () => mutationJSON<PersonalKey>({
      url: '/api/personal-model-keys', method: 'PUT', body: { kind: kind.name, key: token }, context: `connect your ${kind.label}`,
    }),
    onSuccess: () => {
      setToken('');
      return refresh();
    },
  });
  const [confirming, setConfirming] = useState(false);
  const disconnect = useMutation({
    mutationFn: (id: string) => mutationJSON<void>({
      url: `/api/personal-model-keys/${encodeURIComponent(id)}`, method: 'DELETE', context: `disconnect your ${name} key`,
    }),
    onSuccess: () => {
      setConfirming(false);
      return refresh();
    },
  });
  const error = connect.error ?? disconnect.error;
  // A pasted key picks its own kind.
  const changeToken = (next: string) => {
    setToken(next);
    const match = kinds.find(k => next.trim().startsWith(k.keyPrefix));
    if (match) setKindName(match.name);
  };

  return (
    <section aria-label={`${name} key`} className="flex flex-col gap-3">
      <h3 className="font-semibold">{name}</h3>
      {connected ? (
        <div className="flex items-center justify-between gap-2 rounded border border-border px-3 py-2">
          <div className="min-w-0">
            <div className="font-medium">{connectedKind?.label ?? connected.kind}</div>
            <div className="text-xs text-muted-foreground">Connected on {new Date(connected.updatedAt).toLocaleDateString()}</div>
            <div className="text-xs text-muted-foreground">
              {connected.runsThisMonth} {connected.runsThisMonth === 1 ? 'run' : 'runs'} this month
              {connected.lastUsedAt ? `, last ${new Date(connected.lastUsedAt).toLocaleString()}` : ''}
            </div>
          </div>
          {confirming ? (
            <InlineConfirm
              question="Disconnect this key?"
              confirmLabel="Disconnect"
              pending={disconnect.isPending}
              onConfirm={() => disconnect.mutate(connected.id)}
              onCancel={() => setConfirming(false)}
            />
          ) : (
            <Button
              variant="outline"
              type="button"
              aria-label={`Disconnect ${connectedKind?.label ?? name}`}
              onClick={() => {
                disconnect.reset();
                setConfirming(true);
              }}
            >
              Disconnect
            </Button>
          )}
        </div>
      ) : (
        <p className="rounded border border-border px-3 py-2 text-muted-foreground">
          Not connected. {linkedApp ? `Linked apps require a personal ${name} key.` : `Your runs use the organization's ${name} key.`}
        </p>
      )}
      <form
        className="flex flex-col gap-2"
        onSubmit={event => {
          event.preventDefault();
          connect.mutate();
        }}
      >
        {kinds.length > 1 && (
          <fieldset className="grid grid-cols-1 gap-2 sm:grid-cols-2">
            <legend className="mb-1 font-medium">{connected ? 'Replace with' : 'Kind of key'}</legend>
            {kinds.map(k => (
              <Button
                key={k.name}
                type="button"
                variant="outline"
                aria-pressed={k.name === kind.name}
                onClick={() => setKindName(k.name)}
                className={`h-auto flex-col items-start gap-1 whitespace-normal rounded-lg px-3 py-2 text-left font-normal ${k.name === kind.name ? 'border-2 border-primary' : ''}`}
              >
                <span className="font-semibold">{k.label}</span>
                <code className="font-mono text-xs">{`Starts ${k.keyPrefix}`}</code>
              </Button>
            ))}
          </fieldset>
        )}
        {kindHowTo[kind.name] && <p className="text-muted-foreground">{kindHowTo[kind.name]}</p>}
        <label className="flex flex-col gap-1">
          <span>{kind.label}</span>
          <input
            className={inputClass}
            type="password"
            autoComplete="off"
            value={token}
            onChange={event => changeToken(event.target.value)}
            placeholder={`${kind.keyPrefix}…`}
          />
        </label>
        {connected && <p className="text-xs text-muted-foreground">You have one {name} key at a time: connecting this one replaces your {connectedKind?.label ?? 'current key'}.</p>}
        <Button type="submit" aria-label={`Connect ${kind.label}`} disabled={connect.isPending || !token.trim()}>
          {connected ? 'Replace' : 'Connect'}
        </Button>
      </form>
      {error && <p className="text-destructive">{error.message}</p>}
    </section>
  );
}
