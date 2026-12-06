// The organization settings page: Clerk's organization profile (general and members) on the page
// at /settings, with gavel's model keys, connections, usage and budgets, and sandboxes sections.
import { OrganizationProfile } from '@clerk/react';
import { UiBoxes, UiChartBar, UiKey, UiPlug } from '@flanksource/clicky-ui/icons';
import { ModelKeysPanel } from './ModelKeysPanel';
import { OrgBudgets } from './OrgBudgets';
import { OrgSandboxSizePanel } from './OrgSandboxSize';
import { OrgSandboxTemplatePanel } from './OrgSandboxTemplate';
import { OwnMeasuredUsage } from './platform/MeasuredUsagePanel';
import { ConnectionsPanel } from './settings/ConnectionsPanel';
import { StickySandboxesPanel } from './StickySandboxes';
import { UsagePanel } from './UsagePanel';

// settingsPath is where the page is. Clerk routes its sections below it.
export const settingsPath = '/settings';

// pageAppearance spreads Clerk's profile over the whole page, as the platform page fills it, rather
// than leaving it the fixed-size, shadowed card Clerk draws in its dialog.
const pageAppearance = {
  elements: {
    rootBox: { width: '100%', height: '100%' },
    cardBox: { width: '100%', maxWidth: 'none', height: '100%', maxHeight: 'none', boxShadow: 'none', borderRadius: 0, border: 'none' },
  },
};

export function OrganizationSettings() {
  return (
    <div className="h-full">
      <OrganizationProfile routing="path" path={settingsPath} appearance={pageAppearance}>
        <OrganizationProfile.Page label="Model keys" url="model-keys" labelIcon={<UiKey />}>
          <ModelKeysPanel />
        </OrganizationProfile.Page>
        <OrganizationProfile.Page label="Connections" url="connections" labelIcon={<UiPlug />}>
          <ConnectionsPanel />
        </OrganizationProfile.Page>
        <OrganizationProfile.Page label="Usage and budgets" url="usage" labelIcon={<UiChartBar />}>
          <div className="flex flex-col gap-6">
            <UsagePanel />
            <OwnMeasuredUsage />
            <OrgBudgets />
          </div>
        </OrganizationProfile.Page>
        <OrganizationProfile.Page label="Sandboxes" url="sandboxes" labelIcon={<UiBoxes />}>
          <div className="flex flex-col gap-6">
            <OrgSandboxSizePanel />
            <OrgSandboxTemplatePanel />
            <StickySandboxesPanel />
          </div>
        </OrganizationProfile.Page>
      </OrganizationProfile>
    </div>
  );
}
