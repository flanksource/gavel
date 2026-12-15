// The sticky sandboxes' storage: the disk they hold now against the storage budget, which refuses new
// sticky sandboxes once reached, what they held over time against it, and where an admin adds or edits
// that budget.
import { useState } from 'react';
import { useQuery } from '@tanstack/react-query';
import { Button } from '@flanksource/clicky-ui/components';
import { UiChartBar, UiDatabase, UiInfo } from '@flanksource/clicky-ui/icons';
import { SettingsDisclosure } from '../settings/SettingsDisclosure';
import { fetchJSON, queryKeys } from '../../query';
import { useBudgets } from '../OrgBudgets';
import type { UsageResponse } from '../UsagePanel';
import { BudgetDialog } from './BudgetDialog';
import { errorText, figure } from './format';
import { BudgetBadge, standing, useBudgetColors } from './BudgetBadge';
import { mainBudget } from './ResourceCards';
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
  const colors = useBudgetColors();
  const state = budget && standing(budget.used, budget.amount);
  const share = budget && held !== undefined ? Math.min(100, Math.round((held / budget.amount) * 100)) : undefined;
  const error = budgets.error ?? usage.error;

  return (
    <section aria-labelledby="sticky-storage" className="divide-y divide-border border-t border-border">
      <div className="flex flex-wrap items-center justify-between gap-3 py-3">
        <div className="flex flex-wrap items-center gap-3">
          <UiDatabase className="size-4 text-muted-foreground" />
          <h3 id="sticky-storage" className="font-medium">Storage</h3>
          {held !== undefined && budgets.data && (
            <div className="flex flex-wrap items-baseline gap-1 text-muted-foreground">
              <span className="tabular-nums">{`${figure(held)} GiB`}</span>
              <span>{budget ? `of ${figure(budget.amount)} GiB used` : 'used'}</span>
              {state && state !== 'normal' && <BudgetBadge state={state} color={colors[state]} />}
            </div>
          )}
        </div>
        {budgets.data?.canEdit && (
          <Button type="button" variant="ghost" className="text-primary" onClick={() => setEditing(true)}>
            {budget ? 'Edit storage budget' : 'Add storage budget'}
          </Button>
        )}
      </div>
      {share !== undefined && state && (
        <div role="progressbar" aria-label="Storage held of its budget" aria-valuemin={0} aria-valuemax={100} aria-valuenow={share} className="h-2 overflow-hidden rounded bg-muted">
          <div className="h-full bg-muted-foreground/50" style={{ width: `${share}%` }} />
        </div>
      )}
      {budgets.data && held !== undefined && (
        <SettingsDisclosure title="Storage history" icon={<UiChartBar />}>
          <div className="text-foreground [&>section]:border-0 [&>section]:p-0 [&_h2]:text-sm [&_p]:text-[13px]">
            <UsageChartSection url="/api/usage/series" resource="storage" budget={budget} />
          </div>
        </SettingsDisclosure>
      )}
      <SettingsDisclosure title="How storage budgets work" icon={<UiInfo />} value={budgets.data && !budget ? 'No limit' : undefined}>
        {budgets.data && !budget && <p>No storage limit is set.</p>}
        <p className="mt-2 max-w-prose">Gavel measures disk usage when sandboxes are idle. At the limit, existing sandboxes keep running, but you can’t create new ones.</p>
      </SettingsDisclosure>
      {error && <p role="alert" className="text-destructive">{errorText(error)}</p>}
      {editing && <BudgetDialog budget={budget} resource="storage" onClose={() => setEditing(false)} />}
    </section>
  );
}
