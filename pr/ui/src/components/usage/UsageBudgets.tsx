// The usage and budgets settings page: a card per resource against its budget, a chart of the picked
// one over a window, the budgets table, and the month's breakdown and measured use below.
import { useState } from 'react';
import { useQuery } from '@tanstack/react-query';
import { fetchJSON, queryKeys } from '../../query';
import { OrgBudgets, useBudgets } from '../OrgBudgets';
import { OwnMeasuredUsage } from '../platform/MeasuredUsagePanel';
import { UsagePanel, type UsageResponse } from '../UsagePanel';
import { errorText } from './format';
import { mainBudget, ResourceCards } from './ResourceCards';
import type { Resource } from './series';
import { UsageChartSection } from './UsageChartSection';

// cardWindow is the window a card without a budget shows the use of: this month.
const cardWindow = 'now/M';

export function UsageBudgets() {
  const [resource, setResource] = useState<Resource>('cpu');
  const budgets = useBudgets();
  const usage = useQuery({
    queryKey: queryKeys.usage(cardWindow),
    queryFn: ({ signal }) => fetchJSON<UsageResponse>({ url: `/api/usage?window=${encodeURIComponent(cardWindow)}`, signal, context: 'load the organization\'s usage' }),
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
        <UsageChartSection key={`${resource}/${budget?.window ?? ''}`} url="/api/usage/series" resource={resource} budget={budget} />
      )}
      <OrgBudgets />
      <details className="rounded-lg border border-border px-5 py-3">
        <summary className="cursor-pointer font-semibold">Breakdown: runs, storage and tokens by kind</summary>
        <div className="mt-3"><UsagePanel /></div>
      </details>
      <OwnMeasuredUsage />
    </div>
  );
}
