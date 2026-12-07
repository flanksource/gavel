// The usage and budgets page, of the member's own organization or one a platform admin opens: a card
// per resource against its budget, a chart of the picked one, the budgets table, which an admin adds
// to and edits in a dialog, and the month's breakdown.
import { useState } from 'react';
import { useQuery } from '@tanstack/react-query';
import { Button } from '@flanksource/clicky-ui/components';
import { fetchJSON, queryKeys } from '../../query';
import { OrgBudgets, useBudgets } from '../OrgBudgets';
import { UsagePanel, type UsageResponse } from '../UsagePanel';
import { BudgetDialog } from './BudgetDialog';
import { errorText, sameBudget, type BudgetStatus } from './format';
import { mainBudget, ResourceCards } from './ResourceCards';
import type { Resource } from './series';
import { UsageChartSection } from './UsageChartSection';

// cardWindow is the window a card without a budget shows the use of: this month.
const cardWindow = 'now/M';

// UsageBudgets reads the organization's routes under api: /api for the member's own, or
// /api/platform/orgs/{id} for a platform admin's.
export function UsageBudgets({ api = '/api' }: { api?: string }) {
  const [resource, setResource] = useState<Resource>('cpu');
  // charted is a per-model budget picked in the table, which the chart draws instead of the card's.
  const [charted, setCharted] = useState<BudgetStatus>();
  // editing is the budget the dialog edits, null while it adds one, undefined while it is closed.
  const [editing, setEditing] = useState<BudgetStatus | null | undefined>(undefined);
  const budgets = useBudgets(api);
  const usage = useQuery({
    queryKey: queryKeys.usage(cardWindow, api),
    queryFn: ({ signal }) => fetchJSON<UsageResponse>({ url: `${api}/usage?window=${encodeURIComponent(cardWindow)}`, signal, context: 'load the organization\'s usage' }),
  });
  const picked = charted && budgets.data?.budgets.find(b => sameBudget(b, charted));
  const drawn = picked?.resource ?? resource;
  const budget = picked ?? (budgets.data ? mainBudget(budgets.data.budgets, resource) : undefined);
  const pickCard = (card: Resource) => {
    setCharted(undefined);
    setResource(card);
  };

  return (
    <div className="flex flex-col gap-6 text-sm">
      <header className="flex flex-wrap items-end justify-between gap-4">
        <div className="flex flex-col gap-1">
          <h2 className="text-xl font-semibold">Usage and budgets</h2>
          <p className="text-muted-foreground">What this organization's runs and model calls use, and the budgets that cap them.</p>
        </div>
        {budgets.data?.canEdit && <Button type="button" onClick={() => setEditing(null)}>Add budget</Button>}
      </header>
      {budgets.data && usage.data && (
        <ResourceCards budgets={budgets.data.budgets} usage={usage.data.usage} selected={drawn} onPick={pickCard} />
      )}
      {usage.error && <p role="alert" className="text-destructive">{errorText(usage.error)}</p>}
      {budgets.data && (
        // A resource, budget window or models of its own start the chart afresh at that budget's window.
        <UsageChartSection
          key={`${drawn}/${budget?.window ?? ''}/${picked?.model ?? ''}`}
          url={`${api}/usage/series`}
          resource={drawn}
          budget={budget}
          model={picked?.model}
        />
      )}
      <OrgBudgets api={api} charted={picked} onChart={setCharted} onEdit={setEditing} />
      <details className="rounded-lg border border-border px-5 py-3">
        <summary className="cursor-pointer font-semibold">Breakdown: runs, storage and tokens by kind</summary>
        <div className="mt-3"><UsagePanel api={api} /></div>
      </details>
      {editing !== undefined && <BudgetDialog budget={editing ?? undefined} onClose={() => setEditing(undefined)} />}
    </div>
  );
}
