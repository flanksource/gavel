// The organization's budgets as a table: each with how much of it is used, in its window or held
// now, when it resets and how near its limit it is, which every member sees and only an admin edits or removes.
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { Button } from '@flanksource/clicky-ui/components';
import { UiChartBar, UiEdit, UiQuestion, UiTrash } from '@flanksource/clicky-ui/icons';
import { fetchJSON, mutationJSON, queryKeys } from '../query';
import { SettingsDisclosure } from './settings/SettingsDisclosure';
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
  const remove = useMutation({
    mutationFn: (budget: BudgetStatus) => mutationJSON<unknown>({
      url: budgetURL(budget.resource, budget.kind, budget.model), method: 'DELETE', context: `remove the ${budgetName(budget)} budget`,
    }),
    onSuccess: () => queryClient.invalidateQueries({ queryKey: queryKeys.budgets() }),
  });
  const data = budgets.data;
  const error = budgets.error ?? remove.error;

  return (
    <section className="border-t border-border pt-4 text-sm">
      <h3 className="mb-1 font-medium">Budgets</h3>
      {data && data.budgets.length === 0 && <p className="text-[13px] text-muted-foreground">No budgets: this organization's runs and model calls are not capped.</p>}
      {data && data.budgets.length > 0 && (
        <div className="overflow-x-auto">
          <table aria-label="Budgets" className="w-full min-w-[720px] text-left tabular-nums">
            <thead className="text-[13px] text-muted-foreground">
              <tr>
                <th className="py-2 font-medium">Budget</th>
                <th className="px-2 py-2 font-medium">Used</th>
                <th className="w-24 px-2 py-2 font-medium">Progress</th>
                <th className="px-2 py-2 font-medium">Resets</th>
                <th className="px-2 py-2 font-medium">Status</th>
                <th><span className="sr-only">Actions</span></th>
              </tr>
            </thead>
            <tbody>
              {data.budgets.map(budget => {
                const state = standing(budget);
                return (
                  <tr key={`${budget.resource}/${budget.kind}/${budget.model ?? ''}`} className="border-t border-border">
                    <td className="py-3 [overflow-wrap:anywhere]"><div className="font-medium">{budgetName(budget)}</div><div className="text-[13px] text-muted-foreground">{scope(budget)}</div></td>
                    <td className="px-2">{amounts(budget)}</td>
                    <td className="px-2">
                      <div aria-hidden className="h-1.5 overflow-hidden rounded bg-muted">
                        <div className="h-1.5" style={{ width: `${Math.min(100, (budget.used / budget.amount) * 100)}%`, background: state.color }} />
                      </div>
                    </td>
                    <td className="px-2 text-[13px] text-muted-foreground">{resets(budget)}</td>
                    <td className="whitespace-nowrap px-2">
                      {/* The status color at an eighth of its strength tints the pill in either theme. */}
                      <span className="rounded-full px-2 py-0.5 text-[13px] font-medium" style={{ color: state.color, background: `${state.color}20` }}>{state.label}</span>
                    </td>
                    <td className="whitespace-nowrap text-right">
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
                          disabled={remove.isPending}
                          onClick={() => remove.mutate(budget)}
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
      {data && !data.canEdit && <p className="text-[13px] text-muted-foreground">Only an organization admin can change budgets.</p>}
      {error && <p role="alert" className="text-destructive">{errorText(error)}</p>}
      <div className="mt-4 border-t border-border">
        <SettingsDisclosure icon={<UiQuestion />} title="How limits affect runs">
          <ul className="space-y-2">
            <li>A used-up budget refuses new runs and stops the ones running. CPU and memory limits apply to all runs; token and model cost budgets hold back agent runs only.</li>
            <li>A run over a concurrent limit waits its turn for room or times out.</li>
            <li>A storage budget, the disk the sticky sandboxes hold, refuses only new sticky sandboxes.</li>
          </ul>
        </SettingsDisclosure>
      </div>
    </section>
  );
}
