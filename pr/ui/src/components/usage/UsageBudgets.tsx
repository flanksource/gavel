// The usage and budgets page, of the member's own organization or one a platform admin opens: a card
// per resource against its budget, a chart of the picked one, the budgets table, which an admin adds
// to and edits in a dialog, and the month's breakdown.
import { useState } from 'react';
import { useQuery } from '@tanstack/react-query';
import { Button } from '@flanksource/clicky-ui/components';
import { UiAdd, UiListDashes } from '@flanksource/clicky-ui/icons';
import { fetchJSON, queryKeys } from '../../query';
import { OrgBudgets, useBudgets } from '../OrgBudgets';
import { SettingsDisclosure } from '../settings/SettingsDisclosure';
import { SettingsHeader } from '../settings/SettingsHeader';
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
    <div className="text-sm">
      <SettingsHeader title="Usage and budgets" action={budgets.data?.canEdit && <Button type="button" variant="outline" onClick={() => setEditing(null)}><UiAdd aria-hidden className="size-4" />Add budget</Button>}>
        Track resource usage and set limits for runs and model calls.
      </SettingsHeader>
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
      <div className="border-t border-border">
        <SettingsDisclosure icon={<UiListDashes />} title="Usage breakdown" value="Runs, storage and tokens">
          <UsagePanel api={api} />
        </SettingsDisclosure>
      </div>
      {editing !== undefined && <BudgetDialog budget={editing ?? undefined} onClose={() => setEditing(undefined)} />}
    </div>
  );
}
