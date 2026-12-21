// The organization's connections page: its LLM tokens, which its agent runs call model APIs with,
// above its git connections, listed by type under a header like the tokens'.
import { Button } from '@flanksource/clicky-ui/components';
import { ModelKeysPage } from './ModelKeys';
import { ConnectionsPanel } from './settings/ConnectionsPanel';

export function OrgConnections() {
  return (
    <div className="flex flex-col gap-10">
      <ModelKeysPage />
      <ConnectionsPanel layout="list" renderHeader={create => <GitConnectionsHeader create={create} />} />
    </div>
  );
}

// GitConnectionsHeader names the section; create, when the caller can change the connections,
// opens clicky-ui's Add Connection dialog.
function GitConnectionsHeader({ create }: { create: (() => void) | undefined }) {
  return (
    <header className="flex flex-wrap items-end justify-between gap-4 text-sm">
      <div className="flex flex-col gap-1">
        <h2 className="text-xl font-semibold">Git connections</h2>
        <p className="text-muted-foreground">Gavel reaches the organization’s repositories through these git hosts.</p>
      </div>
      {create && <Button onClick={create}>Add Git Connection</Button>}
    </header>
  );
}
