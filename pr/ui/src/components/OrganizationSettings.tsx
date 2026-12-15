// The organization settings page: Clerk's organization profile (general, members and, when gavel
// bills organizations, billing) on the page at /settings, with gavel's model keys, connections, plan,
// usage and budgets, sandbox size and sticky sandboxes sections.
import { OrganizationProfile, useClerk, useUser } from '@clerk/react';
import { Button } from '@flanksource/clicky-ui/components';
import { UiAdd, UiBoxes, UiChartBar, UiGitPr, UiKey, UiOrganization, UiPlug, UiServer, UiUser } from '@flanksource/clicky-ui/icons';
import { PlanBudgets } from './billing/PlanBudgets';
import { ConnectGitHubButton } from './GitHubConnect';
import { ModelKeysPage } from './ModelKeys';
import { OrgSandboxSizePanel } from './OrgSandboxSize';
import { OrgSandboxTemplatePanel } from './OrgSandboxTemplate';
import { OwnMeasuredUsage } from './platform/MeasuredUsagePanel';
import { ConnectionsPanel } from './settings/ConnectionsPanel';
import { SettingsHeader } from './settings/SettingsHeader';
import { SettingsDisclosure } from './settings/SettingsDisclosure';
import type { Project } from '../types';
import { StickySandboxesPage } from './StickySandboxes';
import { UsageBudgets } from './usage/UsageBudgets';

// settingsPath is where the page is. Clerk routes its sections below it.
export const settingsPath = '/settings';

// billingPath is Clerk's billing section: the organization's plans, payment methods and statements.
export const billingPath = `${settingsPath}/organization-billing`;

export const profileColors = {
  colorBackground: 'var(--card)',
  colorForeground: 'var(--foreground)',
  colorMutedForeground: 'var(--muted-foreground)',
  colorNeutral: 'var(--foreground)',
  colorInput: 'var(--background)',
  colorInputForeground: 'var(--foreground)',
  colorPrimary: 'var(--primary)',
  colorPrimaryForeground: 'var(--primary-foreground)',
  colorDanger: 'var(--destructive)',
};

// pageAppearance spreads Clerk's profile over the whole page, as the platform page fills it, rather
// than leaving it the fixed-size, shadowed card Clerk draws in its dialog. Clerk splits that card
// 1fr 3fr, which leaves an empty band beside its fixed-width nav once the card is wider, so the
// nav keeps its own width and the section takes the rest.
const pageAppearance = {
  elements: {
    rootBox: { width: '100%', height: '100%' },
    cardBox: { width: '100%', maxWidth: 'none', height: '100%', maxHeight: 'none', gridTemplateColumns: 'auto 1fr', boxShadow: 'none', borderRadius: 0, border: 'none' },
  },
};

const panels = [
  { path: 'model-keys', label: 'Model keys', icon: UiKey, content: <ModelKeysPage /> },
  { path: 'connections', label: 'Connections', icon: UiPlug, content: (
    <div className="settings-connections relative space-y-6">
      <SettingsHeader title="Connections">Manage the services this organization connects to.</SettingsHeader>
      <ConnectionsPanel />
    </div>
  ) },
  { path: 'usage', label: 'Usage and budgets', icon: UiChartBar, content: <div className="flex flex-col gap-6"><PlanBudgets /><UsageBudgets /><OwnMeasuredUsage /></div> },
  { path: 'sandbox-size', label: 'Sandbox size', icon: UiServer, content: <div className="flex flex-col gap-6"><OrgSandboxSizePanel /><OrgSandboxTemplatePanel /></div> },
  { path: 'sticky-sandboxes', label: 'Sticky sandboxes', icon: UiBoxes, content: <StickySandboxesPage /> },
];

export const settingsSections = [
  { path: '', label: 'General', icon: UiOrganization, description: 'Manage your organization’s name, logo and membership.', content: null },
  { path: 'organization-members', label: 'Members', icon: UiUser, description: 'Manage access, roles and pending invitations.', content: null },
  { path: 'github', label: 'GitHub integration', icon: UiGitPr, content: (
    <SettingsHeader title="GitHub integration" action={<ConnectGitHubButton />}>
      Link a GitHub account or organization to sync pull requests.
    </SettingsHeader>
  ) },
  ...panels,
];

function CreateOrganization() {
  const { user } = useUser();
  const clerk = useClerk();
  if (!user?.createOrganizationEnabled) return null;
  return (
    <Button variant="ghost" size="sm" className="mt-auto justify-start text-muted-foreground" onClick={() => clerk.openCreateOrganization({ afterCreateOrganizationUrl: '/' })}>
      <UiAdd /> Create organization
    </Button>
  );
}

// Keep Clerk's membership and profile forms, including their nested routes, inside Gavel's layout.
export function OrganizationSettings({ section = '', projects = [], onSelect }: { section?: string; projects?: Project[]; onSelect?: (path: string) => void }) {
  const active = settingsSections.find(item => item.path === section.split('/')[0]) ?? settingsSections[0];
  const repos = active.path === 'github' ? projects.filter(project => project.owner?.startsWith('github.com/')) : [];
  if (onSelect) return (
    <div className="flex h-full min-h-0">
      <nav aria-label="Organization settings" className="hidden w-64 shrink-0 flex-col gap-1 overflow-y-auto border-r border-border bg-muted/40 p-3 md:flex">
        <h1 className="mb-3 px-2 pt-2 text-lg font-semibold tracking-tight">Organization</h1>
        {settingsSections.map(({ path, label, icon: Icon }) => (
          <Button key={path} variant="ghost" aria-current={active.path === path ? 'page' : undefined}
            className="h-10 justify-start gap-3 text-sm font-medium text-muted-foreground aria-[current=page]:bg-primary/10 aria-[current=page]:text-primary"
            onClick={() => onSelect(path)}>
            <Icon /> {label}
          </Button>
        ))}
        <CreateOrganization />
      </nav>
      <div key={active.path} className="min-w-0 flex-1 overflow-auto bg-card md:[scrollbar-gutter:stable]">
        <div className="org-settings mx-auto flex w-full max-w-[54rem] flex-col gap-4 p-4 text-sm md:gap-6 md:p-8">
          {active.content ?? (
            <>
              <SettingsHeader title={active.label}>{active.description}</SettingsHeader>
              <OrganizationProfile routing="path" path={settingsPath} appearance={{
                variables: profileColors,
                elements: {
                  navbar: { display: 'none' },
                  rootBox: { width: '100%' },
                  cardBox: { ...pageAppearance.elements.cardBox, display: 'block', height: 'auto' },
                  scrollBox: { background: 'var(--card)' },
                  profilePageContent: { padding: 0 },
                  profileSectionTitleText: { fontSize: '14px', fontWeight: 500 },
                },
              }} />
            </>
          )}
          {active.path === 'github' && projects.length > 0 && (
            <SettingsDisclosure title="GitHub repositories" icon={<UiGitPr />} value={repos.length || 'None'}>
              {repos.length === 0 && <p>Repositories pushed directly to Gavel don’t use the GitHub integration.</p>}
              <ul className="divide-y divide-border rounded-xl bg-muted/50 px-4 text-foreground">
                {repos.map(repo => <li key={repo.dir} className="py-2 [overflow-wrap:anywhere]">{repo.name}</li>)}
              </ul>
            </SettingsDisclosure>
          )}
        </div>
      </div>
    </div>
  );
  return (
    <div className="h-full">
      <OrganizationProfile routing="path" path={settingsPath} appearance={pageAppearance}>
        {panels.map(({ path, label, icon: Icon, content }) => (
          <OrganizationProfile.Page key={path} label={label} url={path} labelIcon={<Icon />}>{content}</OrganizationProfile.Page>
        ))}
      </OrganizationProfile>
    </div>
  );
}
