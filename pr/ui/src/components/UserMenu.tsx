// Shows who is signed in: Clerk's org switcher (with model keys, and usage and budgets pages) and user button
// (with SSH keys and commit identity pages) in clerk mode, or a badge with the local `gavel login` identity in none mode.
import { OrganizationSwitcher, UserButton } from '@clerk/react';
import { useQuery } from '@tanstack/react-query';
import { UiChartBar, UiKey, UiUser } from '@flanksource/clicky-ui/icons';
import { currentAuthMode } from '../query';
import { CommitIdentityPanel } from './CommitIdentityPanel';
import { ConnectGitHubButton } from './GitHubConnect';
import { ModelKeysPanel } from './ModelKeysPanel';
import { OrgBudgets } from './OrgBudgets';
import { OwnMeasuredUsage } from './platform/MeasuredUsagePanel';
import { meQuery } from './oneShotQueries';
import { SSHKeysPanel } from './SSHKeysPanel';
import { UsagePanel } from './UsagePanel';
import { StickySandboxesPanel } from './StickySandboxes';

export function UserMenu() {
  if (currentAuthMode() === 'clerk') {
    // Switching organizations reloads the page (Clerk navigates to "/" without a
    // router), which clears cached queries and reopens event streams for the new org.
    return (
      <div className="flex items-center gap-2">
        <ConnectGitHubButton />
        <OrganizationSwitcher hidePersonal afterSelectOrganizationUrl="/">
          <OrganizationSwitcher.OrganizationProfilePage label="Model keys" url="model-keys" labelIcon={<UiKey />}>
            <ModelKeysPanel />
          </OrganizationSwitcher.OrganizationProfilePage>
          <OrganizationSwitcher.OrganizationProfilePage label="Usage and budgets" url="usage" labelIcon={<UiChartBar />}>
            <div className="flex flex-col gap-6">
              <UsagePanel />
              <OwnMeasuredUsage />
              <OrgBudgets />
              <StickySandboxesPanel />
            </div>
          </OrganizationSwitcher.OrganizationProfilePage>
        </OrganizationSwitcher>
        <UserButton>
          <UserButton.UserProfilePage label="SSH keys" url="ssh-keys" labelIcon={<UiKey />}>
            <SSHKeysPanel />
          </UserButton.UserProfilePage>
          <UserButton.UserProfilePage label="Commit identity" url="commit-identity" labelIcon={<UiUser />}>
            <CommitIdentityPanel />
          </UserButton.UserProfilePage>
        </UserButton>
      </div>
    );
  }
  return <LocalIdentity />;
}

function LocalIdentity() {
  const me = useQuery(meQuery());
  const name = me.data?.user?.name || 'local';
  return (
    <span
      className="inline-flex items-center gap-1 rounded border border-border px-2 py-1 text-xs text-muted-foreground"
      title={me.data?.user?.email ? `Logged in as ${me.data.user.email}` : 'Not logged in; run gavel login'}
    >
      <UiUser className="shrink-0 text-sm" />
      <span className="truncate">{name}</span>
    </span>
  );
}
