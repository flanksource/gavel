// Shows who is signed in: Clerk's org switcher (whose "Manage organization" opens the organization
// settings page) and user button (with SSH keys, commit identity, model keys and linked apps pages) in clerk mode, or a menu on
// the local `gavel login` identity in none mode. Both user menus carry the Grabber help.
import { useState } from 'react';
import { OrganizationSwitcher, UserButton } from '@clerk/react';
import { useQuery } from '@tanstack/react-query';
import { Button, DropdownMenu } from '@flanksource/clicky-ui/components';
import { UiKey, UiLinkExternal, UiSearch, UiUser } from '@flanksource/clicky-ui/icons';
import { currentAuthMode } from '../query';
import { LinkedAppsPanel } from './AppLinks';
import { CommitIdentityPanel } from './CommitIdentityPanel';
import { ConnectGitHubButton } from './GitHubConnect';
import { GrabberExtensionHelpModal, GRABBER_HELP_TITLE } from './GrabberExtensionHelp';
import { meQuery } from './oneShotQueries';
import { PersonalModelKeysPanel } from './PersonalModelKeysPanel';
import { settingsPath } from './OrganizationSettings';
import { SSHKeysPanel } from './SSHKeysPanel';

export function UserMenu() {
  const [grabberOpen, setGrabberOpen] = useState(false);
  const openGrabber = () => setGrabberOpen(true);
  return (
    <>
      {currentAuthMode() === 'clerk' ? <ClerkUserMenu onGrabber={openGrabber} /> : <LocalIdentity onGrabber={openGrabber} />}
      {grabberOpen && <GrabberExtensionHelpModal onClose={() => setGrabberOpen(false)} />}
    </>
  );
}

function ClerkUserMenu({ onGrabber }: { onGrabber: () => void }) {
  // Switching organizations reloads the page (Clerk's navigation loads the page for
  // anywhere outside the settings, see clerkNavigation), which clears cached queries
  // and reopens event streams for the new org.
  return (
    <div className="flex items-center gap-2">
      <ConnectGitHubButton />
      <OrganizationSwitcher
        appearance={{ elements: { organizationSwitcherTrigger: { color: 'var(--foreground)' } } }}
        hidePersonal
        afterSelectOrganizationUrl="/"
        organizationProfileMode="navigation"
        organizationProfileUrl={settingsPath}
      />
      <UserButton>
        <UserButton.MenuItems>
          <UserButton.Action label="Grabber" labelIcon={<UiSearch />} onClick={onGrabber} />
        </UserButton.MenuItems>
        <UserButton.UserProfilePage label="SSH keys" url="ssh-keys" labelIcon={<UiKey />}>
          <SSHKeysPanel />
        </UserButton.UserProfilePage>
        <UserButton.UserProfilePage label="Commit identity" url="commit-identity" labelIcon={<UiUser />}>
          <CommitIdentityPanel />
        </UserButton.UserProfilePage>
        <UserButton.UserProfilePage label="Model keys" url="model-keys" labelIcon={<UiKey />}>
          <PersonalModelKeysPanel />
        </UserButton.UserProfilePage>
        <UserButton.UserProfilePage label="Linked apps" url="linked-apps" labelIcon={<UiLinkExternal />}>
          <LinkedAppsPanel />
        </UserButton.UserProfilePage>
      </UserButton>
    </div>
  );
}

function LocalIdentity({ onGrabber }: { onGrabber: () => void }) {
  const me = useQuery(meQuery());
  const name = me.data?.user?.name || 'local';
  return (
    <DropdownMenu
      align="right"
      menuLabel="User menu"
      trigger={
        <Button
          type="button"
          variant="ghost"
          aria-label={`User menu: ${name}`}
          className="inline-flex h-auto items-center gap-1 rounded border border-border px-2 py-1 text-xs font-normal text-muted-foreground hover:bg-muted"
          title={me.data?.user?.email ? `Logged in as ${me.data.user.email}` : 'Not logged in; run gavel login'}
        >
          <UiUser className="shrink-0 text-sm" />
          <span className="truncate">{name}</span>
        </Button>
      }
      items={[{ label: 'Grabber', icon: UiSearch, title: GRABBER_HELP_TITLE, onSelect: onGrabber }]}
    />
  );
}
