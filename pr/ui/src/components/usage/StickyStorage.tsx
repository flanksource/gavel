// The sticky sandboxes' storage: the disk they hold now against the storage budget, which refuses new
// sticky sandboxes once reached, and what they held over time against it.
import { useQuery } from '@tanstack/react-query';
import { fetchJSON, queryKeys } from '../../query';
import { useBudgets } from '../OrgBudgets';
import type { UsageResponse } from '../UsagePanel';
import { errorText, figure } from './format';
import { mainBudget, standing } from './ResourceCards';
import { UsageChartSection } from './UsageChartSection';

const gib = 2 ** 30;

export function StickyStorage() {
  const budgets = useBudgets();
  const usage = useQuery({
    queryKey: queryKeys.usage('now/M'),
    queryFn: ({ signal }) => fetchJSON<UsageResponse>({ url: '/api/usage?window=now%2FM', signal, context: 'load the organization\'s usage' }),
  });
  const budget = budgets.data ? mainBudget(budgets.data.budgets, 'storage') : undefined;
  const held = usage.data ? usage.data.usage.storageBytes / gib : undefined;
  const state = budget && standing(budget);
  const error = budgets.error ?? usage.error;

  return (
    <section aria-labelledby="sticky-storage" className="flex flex-col gap-3">
      <h3 id="sticky-storage" className="font-medium">Storage</h3>
      {held !== undefined && budgets.data && (
        <div className="flex flex-wrap items-center gap-3 text-sm">
          <span>{budget ? `Held now: ${figure(held)} of ${figure(budget.amount)} GiB` : `Held now: ${figure(held)} GiB`}</span>
          {state && <span className="text-xs font-semibold" style={{ color: state.color }}>{state.label}</span>}
          {!budget && <span className="text-xs text-muted-foreground">No storage budget: new sticky sandboxes are not refused for their disk.</span>}
        </div>
      )}
      {budgets.data && <UsageChartSection url="/api/usage/series" resource="storage" budget={budget} />}
      {error && <p role="alert" className="text-destructive">{errorText(error)}</p>}
    </section>
  );
}
