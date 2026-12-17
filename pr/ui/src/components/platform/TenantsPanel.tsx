// The platform dashboard's tenant panel: every organization of the Clerk instance with its
// members, repositories, GitHub App installations and recent sandbox runs.
import { useQuery } from '@tanstack/react-query';
import { fetchJSON, queryKeys } from '../../query';
import { PanelHeading } from './PanelHeading';
import { formatDate, formatDateTime } from './dates';
import { figure } from '../usage/format';

export interface PlatformTenant {
  id?: string;
  clerkOrgId: string;
  slug: string;
  name: string;
  createdAt: string;
  members: number;
  repos: number;
  pushedRepos: number;
  githubInstallations: number;
  sandboxRuns: number;
  lastRunAt?: string;
  // storageBytes is the disk its sticky sandboxes hold now; absent for an organization only Clerk has.
  storageBytes?: number;
  inGavel: boolean;
  clerkMembers?: number;
  // plan names the plan it is on when gavel bills organizations; planStatus is how its
  // subscription stands (active, past_due or canceled), absent on the default plan.
  plan?: string;
  planStatus?: string;
}

export interface PlatformTenants {
  tenants: PlatformTenant[];
  clerkError?: string;
}

// tenantWindowDays is how far back the panel counts sandbox runs.
export const tenantWindowDays = 30;

function members(tenant: PlatformTenant): string {
  return tenant.clerkMembers === undefined ? `${tenant.members}` : `${tenant.members} of ${tenant.clerkMembers}`;
}

function repos(tenant: PlatformTenant): string {
  return tenant.pushedRepos > 0 ? `${tenant.repos} (${tenant.pushedRepos} pushed)` : `${tenant.repos}`;
}

// planStanding says how a subscription that isn't simply active stands: past due when Clerk could
// not charge its renewal, canceled when it runs to its period's end.
function planStanding(status?: string): string {
  if (status === 'past_due') return 'past due';
  return status === 'canceled' ? 'canceled' : '';
}

// presence marks an organization only one of gavel and Clerk knows. Without Clerk's list
// (clerkError), whether Clerk still has an organization is unknown.
function presence(tenant: PlatformTenant, clerkListed: boolean): string {
  if (!tenant.inGavel) return 'Clerk only';
  if (clerkListed && tenant.clerkMembers === undefined) return 'Not in Clerk';
  return '';
}

// useTenants reads every organization, as the tenant panel and an organization's view show them.
export function useTenants() {
  return useQuery({
    queryKey: queryKeys.platform('tenants', tenantWindowDays),
    queryFn: ({ signal }) => fetchJSON<PlatformTenants>({ url: `/api/platform/tenants?days=${tenantWindowDays}`, signal, context: 'load tenants' }),
  });
}

// TenantsPanel lists every organization; onSelect opens one gavel knows.
export function TenantsPanel({ onSelect }: { onSelect?: (org: string) => void } = {}) {
  const tenants = useTenants();
  const clerkListed = !tenants.data?.clerkError;
  // Only a serve that bills organizations names their plans.
  const billed = !!tenants.data?.tenants.some(tenant => tenant.plan);
  const headings = ['Organization', ...(billed ? ['Plan'] : []), 'Members (gavel of Clerk)', 'Repositories', 'GitHub installs', `Runs (${tenantWindowDays}d)`, 'Last run', 'Storage', 'Created', ''];

  return (
    <section className="flex flex-col gap-2">
      <PanelHeading>
        Tenants{tenants.data ? ` · ${tenants.data.tenants.length}` : ''}
      </PanelHeading>
      {tenants.error && <p role="alert" className="text-red-600">{tenants.error.message}</p>}
      {tenants.data?.clerkError && <p role="alert" className="text-amber-600">{tenants.data.clerkError}</p>}
      {!!tenants.data?.tenants.length && (
        <table className="w-full border-collapse text-left text-xs">
          <thead className="text-muted-foreground">
            <tr>
              {headings.map(heading => (
                <th key={heading} className="border-b border-border px-2 py-1.5 font-medium">{heading}</th>
              ))}
            </tr>
          </thead>
          <tbody>
            {tenants.data.tenants.map(tenant => (
              <tr key={tenant.clerkOrgId} className="border-b border-border">
                <td className="px-2 py-1.5">
                  {tenant.id && onSelect ? (
                    <button type="button" className="font-medium underline" onClick={() => onSelect(tenant.id!)}>{tenant.name || tenant.clerkOrgId}</button>
                  ) : (
                    <span className="font-medium">{tenant.name || tenant.clerkOrgId}</span>
                  )}
                  {tenant.slug && <span className="ml-1 text-muted-foreground">{tenant.slug}</span>}
                </td>
                {billed && (
                  <td className="px-2 py-1.5">
                    {tenant.plan ?? '—'}
                    {planStanding(tenant.planStatus) && (
                      <span className={`ml-1 ${tenant.planStatus === 'past_due' ? 'font-medium text-red-600' : 'text-muted-foreground'}`}>{planStanding(tenant.planStatus)}</span>
                    )}
                  </td>
                )}
                <td className="px-2 py-1.5">{members(tenant)}</td>
                <td className="px-2 py-1.5">{repos(tenant)}</td>
                <td className="px-2 py-1.5">{tenant.githubInstallations}</td>
                <td className="px-2 py-1.5">{tenant.sandboxRuns}</td>
                <td className="px-2 py-1.5 text-muted-foreground">{tenant.lastRunAt ? formatDateTime(tenant.lastRunAt) : '—'}</td>
                <td className="px-2 py-1.5">{tenant.storageBytes === undefined ? '—' : `${figure(tenant.storageBytes / 2 ** 30)} GiB`}</td>
                <td className="px-2 py-1.5 text-muted-foreground">{formatDate(tenant.createdAt)}</td>
                <td className="px-2 py-1.5 text-muted-foreground">{presence(tenant, clerkListed)}</td>
              </tr>
            ))}
          </tbody>
        </table>
      )}
    </section>
  );
}
