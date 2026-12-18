// The organization's connections page: its LLM tokens, which its agent runs call model APIs with,
// above its other connections.
import { ModelKeysPage } from './ModelKeys';
import { ConnectionsPanel } from './settings/ConnectionsPanel';

export function OrgConnections() {
  return (
    <div className="flex flex-col gap-10">
      <ModelKeysPage />
      <ConnectionsPanel />
    </div>
  );
}
