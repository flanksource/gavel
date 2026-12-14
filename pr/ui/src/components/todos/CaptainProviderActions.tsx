import type { RuntimeCatalogFamily } from '@flanksource/clicky-ui/ai';
import { Button } from '@flanksource/clicky-ui/components';
import { UiRefresh } from '@flanksource/clicky-ui/icons';
import { useIsFetching, useQueryClient } from '@tanstack/react-query';
import { localProviderSetup, ProviderSetupLink } from '../settings/ProviderSetupLink';
import { settingsRunContextQuery } from '../settings/queries';

export function CaptainProviderActions({ runtime }: { runtime: RuntimeCatalogFamily }) {
  const client = useQueryClient();
  const { queryKey } = settingsRunContextQuery();
  const refreshing = useIsFetching({ queryKey }) > 0;
  if (!localProviderSetup()) return null;

  return (
    <div className="flex flex-wrap items-center gap-density-2 text-xs">
      <ProviderSetupLink provider={runtime.provider} />
      <Button type="button" size="sm" variant="ghost" disabled={refreshing}
        onClick={() => client.invalidateQueries({ queryKey })}>
        <UiRefresh className={refreshing ? 'animate-spin' : undefined} /> Refresh providers
      </Button>
    </div>
  );
}
