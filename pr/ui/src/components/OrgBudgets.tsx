// The organization's budgets as a table: each with how much of it is used, in its window or held
// now, when it resets and how near its limit it is, which every member sees and only an admin edits or removes.
import { useState } from 'react';
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { Button, ConfirmDialog } from '@flanksource/clicky-ui/components';
import { Badge } from '@flanksource/clicky-ui/data';
import { UiChartBar, UiEdit, UiTrash } from '@flanksource/clicky-ui/icons';
import { fetchJSON, mutationJSON, queryKeys } from '../query';
import { budgetURL } from './usage/BudgetDialog';
import { amounts, budgetName, errorText, sameBudget, type BudgetStatus } from './usage/format';
import { standing } from './usage/ResourceCards';
import { windowEnd } from './usage/series';
import { utcDate } from './usage/UsageChart';

export type { BudgetStatus } from './usage/format';

interface Budgets {
  budgets: BudgetStatus[];
  canEdit: boolean;
}

// scope is what a budget counts: every run's CPU or memory, the sticky sandboxes' disk, or the
// calls of every model or of those its pattern matches.
function scope(budget: BudgetStatus): string {
  if (budget.resource === 'storage') return 'Sticky sandboxes';
  if (budget.resource === 'cpu' || budget.resource === 'memory') return 'Every run';
  return budget.model ? `Models matching ${budget.model}` : 'Every model';
}

// resets is when a budget starts counting afresh: a calendar window's end, never for a rolling
// window, and a budget at once is held, not spent.
function resets(budget: BudgetStatus): string {
  if (budget.kind === 'concurrent') return 'Held, not spent';
  const end = budget.window ? windowEnd(budget.window, new Date()) : undefined;
  return end ? utcDate(end.getTime()) : 'Rolling';
}

// useBudgets loads the organization's budgets with how much of each is used, from api: /api for
// the member's own organization, or a platform org's prefix.
export function useBudgets(api = '/api') {
  return useQuery({
    queryKey: queryKeys.budgets(api),
    queryFn: ({ signal }) => fetchJSON<Budgets>({ url: `${api}/budgets`, signal, context: 'load the organization\'s budgets' }),
  });
}

interface Props {
  // api is where the budgets are read: /api for the member's own organization, or a platform org's prefix.
  api?: string;
  // charted is the per-model budget the usage chart draws, if one is.
  charted?: BudgetStatus;
  // onChart draws a per-model budget on the usage chart; without it the table offers none.
  onChart?: (budget: BudgetStatus) => void;
  // onEdit opens a budget to an admin to edit; without it the table offers no editing.
  onEdit?: (budget: BudgetStatus) => void;
}

export function OrgBudgets({ api = '/api', charted, onChart, onEdit }: Props) {
  const queryClient = useQueryClient();
  const budgets = useBudgets(api);
  // removing is the budget an admin is asked to confirm removing.
  const [removing, setRemoving] = useState<BudgetStatus>();
  const remove = useMutation({
    mutationFn: (budget: BudgetStatus) => mutationJSON<unknown>({
      url: budgetURL(budget.resource, budget.kind, budget.model), method: 'DELETE', context: `remove the ${budgetName(budget)} budget`,
    }),
    onSuccess: () => {
      setRemoving(undefined);
      return queryClient.invalidateQueries({ queryKey: queryKeys.budgets() });
    },
  });
  const data = budgets.data;
  const error = budgets.error;

  return (
    <section className="flex flex-col gap-2">
      <h3 className="font-medium">Budgets</h3>
      <p className="text-xs text-muted-foreground">
        A used-up budget refuses new runs and stops the ones running, saying why. CPU and memory budgets hold back every
        run; token and model cost budgets hold back agent runs only, as only they call models. A run that would take the
        organization over a budget at once waits its turn for room, and fails if none comes in time. A storage budget, the
        disk the sticky sandboxes hold, refuses only new sticky sandboxes: the ones there go on serving runs.
      </p>
      {data && data.budgets.length === 0 && <p>No budgets: this organization's runs and model calls are not capped.</p>}
      {data && data.budgets.length > 0 && (
        <div className="overflow-x-auto rounded-lg border border-border">
          <table aria-label="Budgets" className="w-full min-w-[720px] border-collapse text-left text-sm">
            <thead className="bg-muted/50 text-muted-foreground">
              <tr>
                <th className="px-3 py-2 font-semibold">Budget</th>
                <th className="px-3 py-2 font-semibold">Used</th>
                <th className="w-40 px-3 py-2 font-semibold">Progress</th>
                <th className="px-3 py-2 font-semibold">Resets</th>
                <th className="px-3 py-2 font-semibold">Status</th>
                <th className="px-3 py-2"><span className="sr-only">Actions</span></th>
              </tr>
            </thead>
            <tbody>
              {data.budgets.map(budget => {
                const state = standing(budget);
                return (
                  <tr key={`${budget.resource}/${budget.kind}/${budget.model ?? ''}`} className="border-t border-border">
                    <td className="px-3 py-3"><div className="font-semibold">{budgetName(budget)}</div><div className="text-xs text-muted-foreground">{scope(budget)}</div></td>
                    <td className="whitespace-nowrap px-3 py-3">{amounts(budget)}</td>
                    <td className="px-3 py-3">
                      <div aria-hidden className="h-1.5 overflow-hidden rounded bg-muted">
                        <div className="h-1.5" style={{ width: `${Math.min(100, (budget.used / budget.amount) * 100)}%`, background: state.color }} />
                      </div>
                    </td>
                    <td className="px-3 py-3 text-muted-foreground">{resets(budget)}</td>
                    <td className="px-3 py-3">
                      <Badge tone={state.tone}>{state.label}</Badge>
                    </td>
                    <td className="px-3 py-3 text-right">
                      {onChart && budget.model && (
                        <Button
                          variant="ghost"
                          size="icon"
                          type="button"
                          aria-label={`Chart the ${budgetName(budget)} budget`}
                          aria-pressed={sameBudget(budget, charted)}
                          onClick={() => onChart(budget)}
                        >
                          <UiChartBar />
                        </Button>
                      )}
                      {data.canEdit && onEdit && (
                        <Button variant="ghost" size="icon" type="button" aria-label={`Edit the ${budgetName(budget)} budget`} onClick={() => onEdit(budget)}>
                          <UiEdit />
                        </Button>
                      )}
                      {data.canEdit && (
                        <Button
                          variant="ghost"
                          size="icon"
                          type="button"
                          aria-label={`Remove the ${budgetName(budget)} budget`}
                          onClick={() => {
                            remove.reset();
                            setRemoving(budget);
                          }}
                        >
                          <UiTrash />
                        </Button>
                      )}
                    </td>
                  </tr>
                );
              })}
            </tbody>
          </table>
        </div>
      )}
      {data && !data.canEdit && <p className="text-muted-foreground">Only an organization admin can change budgets; ask one to set them.</p>}
      {error && <p role="alert" className="text-destructive">{errorText(error)}</p>}
      {removing && (
        <ConfirmDialog
          open
          title={`Remove the ${budgetName(removing)} budget?`}
          message="Runs and model calls are no longer held to this limit."
          confirmLabel="Remove budget"
          variant="destructive"
          pending={remove.isPending}
          error={remove.error ? errorText(remove.error) : undefined}
          onConfirm={() => remove.mutate(removing)}
          onCancel={() => setRemoving(undefined)}
        />
      )}
    </section>
  );
}
