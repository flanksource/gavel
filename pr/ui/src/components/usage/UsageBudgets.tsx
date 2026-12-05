// The usage and budgets page, of the member's own organization or one a platform admin opens: a card
// per resource against its budget, a chart of the picked one, the budgets table and the month's breakdown.
import { useState } from 'react';
import { useQuery } from '@tanstack/react-query';
import { fetchJSON, queryKeys } from '../../query';
import { OrgBudgets, useBudgets } from '../OrgBudgets';
import { UsagePanel, type UsageResponse } from '../UsagePanel';
import { errorText } from './format';
import { mainBudget, ResourceCards } from './ResourceCards';
import type { Resource } from './series';
import { UsageChartSection } from './UsageChartSection';

// cardWindow is the window a card without a budget shows the use of: this month.
const cardWindow = 'now/M';

// UsageBudgets reads the organization's routes under api: /api for the member's own, or
// /api/platform/orgs/{id} for a platform admin's.
export function UsageBudgets({ api = '/api' }: { api?: string }) {
  const [resource, setResource] = useState<Resource>('cpu');
  const budgets = useBudgets(api);
  const usage = useQuery({
    queryKey: queryKeys.usage(cardWindow, api),
    queryFn: ({ signal }) => fetchJSON<UsageResponse>({ url: `${api}/usage?window=${encodeURIComponent(cardWindow)}`, signal, context: 'load the organization\'s usage' }),
  });
  const budget = budgets.data ? mainBudget(budgets.data.budgets, resource) : undefined;

  return (
    <div className="flex flex-col gap-6 text-sm">
      {budgets.data && usage.data && (
        <ResourceCards budgets={budgets.data.budgets} usage={usage.data.usage} selected={resource} onPick={setResource} />
      )}
      {usage.error && <p role="alert" className="text-destructive">{errorText(usage.error)}</p>}
      {budgets.data && (
        // A resource or budget window of its own starts the chart afresh at that budget's window.
        <UsageChartSection key={`${resource}/${budget?.window ?? ''}`} url={`${api}/usage/series`} resource={resource} budget={budget} />
      )}
      <OrgBudgets api={api} />
      <details className="rounded-lg border border-border px-5 py-3">
        <summary className="cursor-pointer font-semibold">Breakdown: runs, storage and tokens by kind</summary>
        <div className="mt-3"><UsagePanel api={api} /></div>
      </details>
    </div>
  );
}
