// The organization settings page: Clerk's organization profile (general, members and, when gavel
// bills organizations, billing) on the page at /settings, with gavel's connections (LLM tokens
// among them), runtime presets, plan, usage and budgets, sandbox size and sticky sandboxes sections.
import { OrganizationProfile } from '@clerk/react';
import { UiBoxes, UiChartBar, UiPlug, UiServer, UiSliders } from '@flanksource/clicky-ui/icons';
import { PlanBudgets } from './billing/PlanBudgets';
import { OrgSandboxSizePanel } from './OrgSandboxSize';
import { OrgSandboxTemplatePanel } from './OrgSandboxTemplate';
import { OwnMeasuredUsage } from './platform/MeasuredUsagePanel';
import { OrgConnections } from './OrgConnections';
import { OrgRuntimePresets } from './OrgRuntimePresets';
import { StickySandboxesPage } from './StickySandboxes';
import { UsageBudgets } from './usage/UsageBudgets';

// settingsPath is where the page is. Clerk routes its sections below it.
export const settingsPath = '/settings';

// billingPath is Clerk's billing section: the organization's plans, payment methods and statements.
export const billingPath = `${settingsPath}/organization-billing`;

// pageAppearance spreads Clerk's profile over the whole page, as the platform page fills it, rather
// than leaving it the fixed-size, shadowed card Clerk draws in its dialog. Clerk splits that card
// 1fr 3fr, which leaves an empty band beside its fixed-width nav once the card is wider, so the
// nav keeps its own width and the section takes the rest. Every section, Clerk's and gavel's, is
// one centred column of the same width, so sections set no width of their own.
const pageAppearance = {
  variables: { fontFamily: 'var(--clicky-font-sans)', fontSize: '0.875rem' },
  elements: {
    headerTitle: { fontSize: '1.125rem', fontWeight: 600, letterSpacing: '-0.025em' },
    navbarButton: { fontSize: '0.875rem', fontWeight: 500 },
    profileSectionTitleText: { fontSize: '0.875rem', fontWeight: 600 },
    rootBox: { width: '100%', height: '100%' },
    cardBox: { width: '100%', maxWidth: 'none', height: '100%', maxHeight: 'none', gridTemplateColumns: 'auto 1fr', boxShadow: 'none', borderRadius: 0, border: 'none' },
    page: { width: '100%', maxWidth: '50rem', marginInline: 'auto' },
  },
};

export function OrganizationSettings() {
  return (
    <div className="org-settings h-full">
      <OrganizationProfile routing="path" path={settingsPath} appearance={pageAppearance}>
        <OrganizationProfile.Page label="Connections" url="connections" labelIcon={<UiPlug />}>
          <OrgConnections />
        </OrganizationProfile.Page>
        <OrganizationProfile.Page label="Runtime presets" url="runtime-presets" labelIcon={<UiSliders />}>
          <OrgRuntimePresets />
        </OrganizationProfile.Page>
        <OrganizationProfile.Page label="Usage and budgets" url="usage" labelIcon={<UiChartBar />}>
          <div className="flex flex-col gap-6">
            <PlanBudgets />
            <UsageBudgets />
            <OwnMeasuredUsage />
          </div>
        </OrganizationProfile.Page>
        <OrganizationProfile.Page label="Sandbox size" url="sandbox-size" labelIcon={<UiServer />}>
          <div className="flex flex-col gap-6">
            <OrgSandboxSizePanel />
            <OrgSandboxTemplatePanel />
          </div>
        </OrganizationProfile.Page>
        <OrganizationProfile.Page label="Sticky sandboxes" url="sticky-sandboxes" labelIcon={<UiBoxes />}>
          <StickySandboxesPage />
        </OrganizationProfile.Page>
      </OrganizationProfile>
    </div>
  );
}
