// The organization switcher changes scope. Personal settings live under the avatar.
import { useState } from 'react';
import { OrganizationSwitcher, UserButton, useClerk, useOrganization, useUser } from '@clerk/react';
import { useQuery } from '@tanstack/react-query';
import { Button, DropdownMenu, Modal, SegmentedControl } from '@flanksource/clicky-ui/components';
import { useTheme } from '@flanksource/clicky-ui/hooks';
import { UiChevronDown, UiDesktop, UiKey, UiSearch, UiUser } from '@flanksource/clicky-ui/icons';
import { currentAuthMode } from '../query';
import { CommitIdentityPanel } from './CommitIdentityPanel';
import { ConnectGitHubButton } from './GitHubConnect';
import { GrabberExtensionHelpModal, GRABBER_HELP_TITLE } from './GrabberExtensionHelp';
import { meQuery } from './oneShotQueries';
import { profileColors, settingsPath } from './OrganizationSettings';
import { SSHKeysPanel } from './SSHKeysPanel';

export function UserMenu({ inbox = false }: { inbox?: boolean }) {
  const [grabberOpen, setGrabberOpen] = useState(false);
  const openGrabber = () => setGrabberOpen(true);
  return (
    <>
      {currentAuthMode() === 'clerk' ? <ClerkUserMenu inbox={inbox} onGrabber={openGrabber} /> : <LocalIdentity onGrabber={openGrabber} />}
      {grabberOpen && <GrabberExtensionHelpModal onClose={() => setGrabberOpen(false)} />}
    </>
  );
}

export function WorkspaceSwitcher() {
  const { organization } = useOrganization();
  const { user } = useUser();
  const { setActive } = useClerk();
  const [error, setError] = useState(false);
  if (!organization || !user) return null;
  const others = user.organizationMemberships.filter(m => m.organization.id !== organization.id);
  const current = <>
    <img className="size-5 rounded" src={organization.imageUrl} alt="" />
    <span className="max-w-44 truncate text-sm font-medium">{organization.name}</span>
  </>;
  if (!others.length) return <span className="flex items-center gap-2 px-2">{current}</span>;
  return (
    <>
      {error && <span role="alert" className="text-xs text-destructive">Could not switch organization</span>}
      <DropdownMenu align="left" menuLabel="Organizations"
        trigger={<Button variant="ghost" size="sm" aria-label={`Switch organization: ${organization.name}`}>{current}<UiChevronDown /></Button>}
        items={others.map(({ organization: org }) => ({
          label: org.name,
          onSelect: async () => {
            setError(false);
            try {
              // Reload to clear queries and event streams scoped to the previous organization.
              await setActive({ organization: org.id, redirectUrl: '/' });
            } catch { setError(true); }
          },
        }))} />
    </>
  );
}

function Appearance({ onClose }: { onClose: () => void }) {
  const { theme, setTheme } = useTheme();
  return (
    <Modal open title="Appearance" size="sm" onClose={onClose}>
      <SegmentedControl aria-label="Theme" value={theme} onChange={setTheme}
        options={[{ id: 'system', label: 'System' }, { id: 'light', label: 'Light' }, { id: 'dark', label: 'Dark' }]} />
    </Modal>
  );
}

function ClerkUserMenu({ inbox, onGrabber }: { inbox: boolean; onGrabber: () => void }) {
  const [appearanceOpen, setAppearanceOpen] = useState(false);
  return (
    <div className="flex items-center gap-2">
      {!inbox && <>
        <ConnectGitHubButton />
        <OrganizationSwitcher appearance={{ elements: { organizationSwitcherTrigger: { color: 'var(--foreground)' } } }}
          hidePersonal afterSelectOrganizationUrl="/" organizationProfileMode="navigation" organizationProfileUrl={settingsPath} />
      </>}
      {appearanceOpen && <Appearance onClose={() => setAppearanceOpen(false)} />}
      <UserButton appearance={inbox ? { variables: profileColors } : undefined}>
        <UserButton.MenuItems>
          {inbox && <UserButton.Action label="Appearance" labelIcon={<UiDesktop />} onClick={() => setAppearanceOpen(true)} />}
          <UserButton.Action label="Grabber" labelIcon={<UiSearch />} onClick={onGrabber} />
        </UserButton.MenuItems>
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
