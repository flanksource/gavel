// Connects the signed-in user's own Claude subscription: a token from `claude setup-token` that
// only the agent runs they start use, instead of the organization's key. Shown as a page in
// Clerk's user profile in clerk mode.
import { useState } from 'react';
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { Button } from '@flanksource/clicky-ui/components';
import { fetchJSON, mutationJSON, queryKeys } from '../query';

const kind = 'claude-code-oauth-token';

interface PersonalKey {
  id: string;
  kind: string;
  updatedAt: string;
  runsThisMonth: number;
  lastUsedAt?: string;
}

const inputClass = 'w-full rounded border border-border bg-background px-2 py-1 font-mono text-sm';

export function ClaudeSubscriptionPanel() {
  const queryClient = useQueryClient();
  const keys = useQuery({
    queryKey: queryKeys.personalModelKeys(),
    queryFn: ({ signal }) =>
      fetchJSON<{ keys: PersonalKey[] }>({ url: '/api/personal-model-keys', signal, context: 'load your Claude subscription' }),
  });
  const [token, setToken] = useState('');
  const refresh = () => queryClient.invalidateQueries({ queryKey: queryKeys.personalModelKeys() });
  const connect = useMutation({
    mutationFn: () =>
      mutationJSON<PersonalKey>({ url: '/api/personal-model-keys', method: 'PUT', body: { kind, key: token }, context: 'connect your Claude subscription' }),
    onSuccess: () => {
      setToken('');
      return refresh();
    },
  });
  const disconnect = useMutation({
    mutationFn: (id: string) =>
      mutationJSON<void>({ url: `/api/personal-model-keys/${encodeURIComponent(id)}`, method: 'DELETE', context: 'disconnect your Claude subscription' }),
    onSuccess: refresh,
  });
  const connected = keys.data?.keys.find(key => key.kind === kind);
  const error = keys.error ?? connect.error ?? disconnect.error;

  return (
    <div className="flex flex-col gap-4 text-sm">
      <p className="text-muted-foreground">
        Use your own Claude subscription for the agent runs you start, in every organization you belong to. Runs
        started by others, and automated runs, keep using the organization's key.
      </p>
      {connected ? (
        <div className="flex items-center justify-between gap-2 rounded border border-border px-3 py-2">
          <div className="min-w-0">
            <div className="font-medium">Connected</div>
            <div className="text-xs text-muted-foreground">Connected on {new Date(connected.updatedAt).toLocaleDateString()}</div>
            <div className="text-xs text-muted-foreground">
              {connected.runsThisMonth} {connected.runsThisMonth === 1 ? 'run' : 'runs'} this month
              {connected.lastUsedAt ? `, last ${new Date(connected.lastUsedAt).toLocaleString()}` : ''}
            </div>
          </div>
          <Button
            variant="outline"
            type="button"
            aria-label="Disconnect Claude subscription"
            disabled={disconnect.isPending}
            onClick={() => disconnect.mutate(connected.id)}
          >
            Disconnect
          </Button>
        </div>
      ) : (
        keys.isSuccess && <p className="rounded border border-border px-3 py-2 text-muted-foreground">Not connected.</p>
      )}
      <form
        className="flex flex-col gap-2"
        onSubmit={event => {
          event.preventDefault();
          connect.mutate();
        }}
      >
        <p>
          Run <code className="rounded bg-muted px-1">claude setup-token</code> in a terminal on your computer, then
          paste the token it prints. The token is valid for one year.
        </p>
        <label className="flex flex-col gap-1">
          <span>{connected ? 'Replace token' : 'Token'}</span>
          <input
            className={inputClass}
            type="password"
            autoComplete="off"
            value={token}
            onChange={event => setToken(event.target.value)}
            placeholder="sk-ant-oat…"
          />
        </label>
        <Button type="submit" aria-label="Connect Claude subscription" disabled={connect.isPending || !token.trim()}>
          {connected ? 'Replace' : 'Connect'}
        </Button>
      </form>
      {error && <p className="text-destructive">{error instanceof Error ? error.message : String(error)}</p>}
    </div>
  );
}
