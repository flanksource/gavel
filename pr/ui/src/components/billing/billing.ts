// The organization's plan as gavel serve holds it to it: the compute minutes, storage and sticky
// sandboxes the plan includes, what the organization uses of each, and whether its payment is past due.
import { useQuery } from '@tanstack/react-query';
import { fetchJSON, HttpError, queryKeys } from '../../query';

export interface Plan {
  name: string;
  // resets is when the plan's minutes reset; absent on a plan whose minutes never do.
  resets?: string;
  pastDue?: boolean;
}

// PlanBudget is one thing the plan includes: compute minutes over its period, or storage (GiB) and
// sticky sandboxes held at once.
export interface PlanBudget {
  resource: 'minutes' | 'storage' | 'stickySandboxes';
  kind: 'cumulative' | 'concurrent';
  amount: number;
  used: number;
  since?: string;
  plan: Plan;
}

export interface BillingResponse {
  budgets: PlanBudget[];
}

// billingRefresh is how often the plan is read again, so paying a past-due plan clears its notice.
const billingRefresh = 60_000;

// useBilling reads the organization's plan; its data is null when gavel serve bills no organization.
export function useBilling(enabled = true) {
  return useQuery({
    queryKey: queryKeys.billing(),
    enabled,
    refetchInterval: billingRefresh,
    queryFn: async ({ signal }) => {
      try {
        return await fetchJSON<BillingResponse>({ url: '/api/billing', signal, context: "load the organization's plan" });
      } catch (error) {
        if (error instanceof HttpError && error.status === 404) return null;
        throw error;
      }
    },
  });
}

// planOf is the plan budgets hold the organization to.
export function planOf(billing: BillingResponse): Plan | undefined {
  return billing.budgets[0]?.plan;
}

// pastDueNotice says what a past-due payment for plan stops, and who can pay it where.
export function pastDueNotice(plan: Plan): string {
  return `The payment for this organization's ${plan.name} plan is past due, so it can't start runs or sticky sandboxes until an organization admin pays it under Billing.`;
}
