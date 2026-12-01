// The organization settings page: Clerk's organization profile (general and members) on the page
// at /settings, with gavel's model keys, and usage and budgets sections.
import { OrganizationProfile } from '@clerk/react';
import { UiChartBar, UiKey } from '@flanksource/clicky-ui/icons';
import { ModelKeysPanel } from './ModelKeysPanel';
import { OrgBudgets } from './OrgBudgets';
import { OwnMeasuredUsage } from './platform/MeasuredUsagePanel';
import { StickySandboxesPanel } from './StickySandboxes';
import { UsagePanel } from './UsagePanel';

// settingsPath is where the page is. Clerk routes its sections below it.
export const settingsPath = '/settings';

export function OrganizationSettings() {
  return (
    <div className="flex h-full justify-center overflow-y-auto p-4">
      <OrganizationProfile routing="path" path={settingsPath}>
        <OrganizationProfile.Page label="Model keys" url="model-keys" labelIcon={<UiKey />}>
          <ModelKeysPanel />
        </OrganizationProfile.Page>
        <OrganizationProfile.Page label="Usage and budgets" url="usage" labelIcon={<UiChartBar />}>
          <div className="flex flex-col gap-6">
            <UsagePanel />
            <OwnMeasuredUsage />
            <OrgBudgets />
            <StickySandboxesPanel />
          </div>
        </OrganizationProfile.Page>
      </OrganizationProfile>
    </div>
  );
}
