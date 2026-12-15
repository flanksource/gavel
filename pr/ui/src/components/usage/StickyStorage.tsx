// The sticky sandboxes' storage: the disk they hold now against the storage budget, which refuses new
// sticky sandboxes once reached, what they held over time against it, and where an admin adds or edits
// that budget.
import { useState } from 'react';
import { useQuery } from '@tanstack/react-query';
import { Button } from '@flanksource/clicky-ui/components';
import { fetchJSON, queryKeys } from '../../query';
import { useBudgets } from '../OrgBudgets';
import type { UsageResponse } from '../UsagePanel';
import { BudgetDialog } from './BudgetDialog';
import { errorText, figure } from './format';
import { mainBudget, standing } from './ResourceCards';
import { UsageChartSection } from './UsageChartSection';

const gib = 2 ** 30;

export function StickyStorage() {
  const [editing, setEditing] = useState(false);
  const budgets = useBudgets();
  const usage = useQuery({
    queryKey: queryKeys.usage('now/M'),
    queryFn: ({ signal }) => fetchJSON<UsageResponse>({ url: '/api/usage?window=now%2FM', signal, context: 'load the organization\'s usage' }),
  });
  const budget = budgets.data ? mainBudget(budgets.data.budgets, 'storage') : undefined;
  const held = usage.data ? usage.data.usage.storageBytes / gib : undefined;
  const state = budget && standing(budget);
  const share = budget && held !== undefined ? Math.min(100, Math.round((held / budget.amount) * 100)) : undefined;
  const error = budgets.error ?? usage.error;

  return (
    <section aria-labelledby="sticky-storage" className="flex flex-col gap-3 rounded-lg border border-border p-5">
      <div className="flex flex-wrap items-start justify-between gap-3">
        <div className="flex flex-col gap-1">
          <h3 id="sticky-storage" className="text-base font-semibold">Storage</h3>
          {held !== undefined && budgets.data && (
            <div className="flex flex-wrap items-baseline gap-x-3 gap-y-1">
              <span className="text-xl font-semibold">{`${figure(held)} GiB`}</span>
              <span className="text-muted-foreground">{budget ? `held now, of a ${figure(budget.amount)} GiB budget` : 'held now'}</span>
              {state && <span className="text-xs font-semibold" style={{ color: state.color }}>{state.label}</span>}
            </div>
          )}
        </div>
        {budgets.data?.canEdit && (
          <Button type="button" variant="outline" onClick={() => setEditing(true)}>
            {budget ? 'Edit storage budget' : 'Add storage budget'}
          </Button>
        )}
      </div>
      {share !== undefined && state && (
        <div role="progressbar" aria-label="Storage held of its budget" aria-valuemin={0} aria-valuemax={100} aria-valuenow={share} className="h-2 overflow-hidden rounded bg-muted">
          <div className="h-full" style={{ width: `${share}%`, background: state.color }} />
        </div>
      )}
      {budgets.data && !budget && <p className="text-xs text-muted-foreground">No storage budget: new sticky sandboxes are not refused for their disk.</p>}
      {budgets.data && <UsageChartSection url="/api/usage/series" resource="storage" budget={budget} />}
      <p className="text-xs text-muted-foreground">
        What each sandbox wrote to disk since its environment was created, measured while no run uses it. Once the budget is used
        up, new sticky sandboxes are refused; the ones there go on serving runs.
      </p>
      {error && <p role="alert" className="text-destructive">{errorText(error)}</p>}
      {editing && <BudgetDialog budget={budget} resource="storage" onClose={() => setEditing(false)} />}
    </section>
  );
}
