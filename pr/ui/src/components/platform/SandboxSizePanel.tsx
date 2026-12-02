// The platform dashboard's sandbox size of one organization: the CPU and memory each of its
// substrate environments gets, which a platform admin sets for it or returns to serve's default.
import { queryKeys } from '../../query';
import { SandboxSizeEditor, type PlatformSandboxSize } from '../SandboxSize';
import { PanelHeading } from './PanelHeading';

export type { PlatformSandboxSize, PlatformSize } from '../SandboxSize';

export function SandboxSizePanel({ org }: { org: string }) {
  return (
    <SandboxSizeEditor<PlatformSandboxSize>
      className="flex flex-col gap-3 text-sm"
      header={(
        <>
          <PanelHeading>Sandbox size</PanelHeading>
          <p className="text-muted-foreground">
            The CPU and memory substrate gives each of this organization's sandbox environments, and holds it to.
            Runs started from now on get the new size; runs already going keep theirs.
          </p>
        </>
      )}
      url={`/api/platform/orgs/${encodeURIComponent(org)}/sandbox-size`}
      queryKey={queryKeys.platform(`orgs/${org}/sandbox-size`)}
      canEdit={() => true}
    />
  );
}
