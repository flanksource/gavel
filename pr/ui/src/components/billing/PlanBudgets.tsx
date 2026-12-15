// The plan panel of the usage and budgets settings page: what the organization's plan includes,
// compute minutes, storage and sticky sandboxes, against what it uses; nothing without billing.
import { figure, errorText } from '../usage/format';
import { formatDate } from '../platform/dates';
import { standing, standingLabels, useBudgetColors } from '../usage/BudgetBadge';
import { pastDueNotice, planOf, useBilling, type PlanBudget } from './billing';

const names: Record<PlanBudget['resource'], string> = { minutes: 'Compute minutes', storage: 'Storage', stickySandboxes: 'Sticky sandboxes' };

// over says over what a budget counts: the minutes' period, or what is held now.
function over(budget: PlanBudget): string {
  if (budget.resource !== 'minutes') return budget.resource === 'storage' ? 'held now' : 'kept now';
  return budget.plan.resets ? `reset ${formatDate(budget.plan.resets)}` : 'never reset';
}

function PlanCard({ budget }: { budget: PlanBudget }) {
  const name = names[budget.resource];
  const colors = useBudgetColors();
  // A plan may include none of something, which nothing can use.
  const level = budget.amount > 0 ? standing(budget.used, budget.amount) : undefined;
  const state = level ? { label: standingLabels[level], color: colors[level] } : { label: 'Not included', color: 'var(--muted-foreground, #4b5563)' };
  const share = budget.amount > 0 ? Math.min(100, (budget.used / budget.amount) * 100) : 0;
  return (
    <div role="group" aria-label={name} className="flex flex-col gap-1 rounded-lg border border-border p-2.5">
      <span className="text-[11px] font-semibold uppercase tracking-wide text-muted-foreground">{name}</span>
      <span className="text-base font-semibold">{`${figure(budget.used)} of ${figure(budget.amount)}${budget.resource === 'storage' ? ' GiB' : ''}`}</span>
      <span className="text-xs text-muted-foreground">{over(budget)}</span>
      <span aria-hidden className="block h-1.5 overflow-hidden rounded bg-muted">
        <span className="block h-1.5" style={{ width: `${share}%`, background: state.color }} />
      </span>
      <span className="text-xs font-semibold" style={{ color: state.color }}>{state.label}</span>
    </div>
  );
}

export function PlanBudgets() {
  const billing = useBilling();
  if (billing.error) return <p role="alert" className="text-sm text-destructive">{errorText(billing.error)}</p>;
  const plan = billing.data && planOf(billing.data);
  if (!billing.data || !plan) return null;
  return (
    <section aria-label="Plan" className="flex flex-col gap-3 text-sm">
      <header className="flex flex-col gap-1">
        <h2 className="text-xl font-semibold">{plan.name} plan</h2>
        <p className="text-muted-foreground">What this organization's plan includes. An organization admin changes the plan and pays for it under Billing.</p>
      </header>
      {plan.pastDue && <p role="alert" className="rounded-lg border border-red-200 bg-red-50 px-3 py-2 text-red-700 dark:border-red-900 dark:bg-red-950/30 dark:text-red-300">{pastDueNotice(plan)}</p>}
      <div className="grid grid-cols-[repeat(auto-fit,minmax(8rem,1fr))] gap-2">
        {billing.data.budgets.map(budget => <PlanCard key={budget.resource} budget={budget} />)}
      </div>
    </section>
  );
}
