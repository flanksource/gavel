// The notice on every page while the organization's payment is past due: it can't start anything
// until an admin pays, which the notice's button opens Clerk's billing section to do.
import { Button } from '@flanksource/clicky-ui/components';
import { clerkPush } from '../../clerkNavigation';
import { billingPath } from '../OrganizationSettings';
import { pastDueNotice, planOf, useBilling, type Plan } from './billing';

// usePastDuePlan is the organization's plan while its payment is past due, else undefined. enabled
// is false where gavel serves no organizations, which have no plan.
export function usePastDuePlan(enabled: boolean): Plan | undefined {
  const billing = useBilling(enabled);
  const plan = billing.data ? planOf(billing.data) : undefined;
  return plan?.pastDue ? plan : undefined;
}

export function PastDueBanner({ plan }: { plan: Plan }) {
  return (
    <div role="alert" className="flex basis-full flex-wrap items-center justify-between gap-2 rounded-md border border-red-200 bg-red-50 px-3 py-1.5 text-xs text-red-700 dark:border-red-900 dark:bg-red-950/30 dark:text-red-300">
      <span>{pastDueNotice(plan)}</span>
      <Button type="button" size="sm" variant="outline" onClick={() => clerkPush(billingPath)}>Open Billing</Button>
    </div>
  );
}
