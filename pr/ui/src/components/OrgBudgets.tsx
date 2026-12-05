// The organization's budgets as a table: each with how much of it is used, in its window or held
// now, when it resets and how near its limit it is, which every member sees and only an admin sets or removes.
import { useState } from 'react';
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { Button } from '@flanksource/clicky-ui/components';
import { UiTrash } from '@flanksource/clicky-ui/icons';
import { fetchJSON, mutationJSON, queryKeys } from '../query';
import { amounts, budgetName, budgetWindows as windows, errorText, resourceNames, unit, type BudgetStatus, type Kind } from './usage/format';
import { standing } from './usage/ResourceCards';
import { windowEnd, type Resource } from './usage/series';
import { utcDate } from './usage/UsageChart';

export type { BudgetStatus } from './usage/format';

interface Budgets {
  budgets: BudgetStatus[];
  canEdit: boolean;
}

// Models are those a budget can name, captain's catalog and those the organization called, and,
// for a pattern, which of them it matches.
interface Models {
  models: { id: string; label?: string; provider?: string; aliases?: string[]; used?: boolean }[];
  matches: string[] | null;
}

const inputClass = 'rounded border border-border bg-background px-2 py-1 text-sm';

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

// budgetURL is where a budget is set or removed: its model, which may hold a slash, as a parameter.
function budgetURL(resource: Resource, kind: Kind, model?: string): string {
  return `/api/budgets/${resource}/${kind}${model ? `?model=${encodeURIComponent(model)}` : ''}`;
}

// useModels loads the models a budget can name and, for pattern, which of them it matches.
function useModels(pattern: string) {
  return useQuery({
    queryKey: queryKeys.models(pattern),
    queryFn: ({ signal }) => fetchJSON<Models>({
      url: pattern ? `/api/models?pattern=${encodeURIComponent(pattern)}` : '/api/models', signal, context: 'load the models a budget can name',
    }),
  });
}

// useBudgets loads the organization's budgets with how much of each is used.
export function useBudgets() {
  return useQuery({
    queryKey: queryKeys.budgets(),
    queryFn: ({ signal }) => fetchJSON<Budgets>({ url: '/api/budgets', signal, context: 'load the organization\'s budgets' }),
  });
}

export function OrgBudgets() {
  const queryClient = useQueryClient();
  const budgets = useBudgets();
  const remove = useMutation({
    mutationFn: (budget: BudgetStatus) => mutationJSON<unknown>({
      url: budgetURL(budget.resource, budget.kind, budget.model), method: 'DELETE', context: `remove the ${budgetName(budget)} budget`,
    }),
    onSuccess: () => queryClient.invalidateQueries({ queryKey: queryKeys.budgets() }),
  });
  const data = budgets.data;
  const error = budgets.error ?? remove.error;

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
                    <td className="px-3 py-3"><span className="rounded-full px-2 py-0.5 text-xs font-semibold" style={{ color: state.color }}>{state.label}</span></td>
                    <td className="px-3 py-3 text-right">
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
      {data && !data.canEdit && <p className="text-muted-foreground">Only an organization admin can change budgets; ask one to set them.</p>}
      {data?.canEdit && <BudgetForm />}
      {error && <p role="alert" className="text-destructive">{errorText(error)}</p>}
    </section>
  );
}

function BudgetForm() {
  const queryClient = useQueryClient();
  const [resource, setResource] = useState<Resource>('cpu');
  const [chosenKind, setKind] = useState<Kind>('cumulative');
  const [amount, setAmount] = useState('');
  const [budgetWindow, setBudgetWindow] = useState(windows[0].value);
  const [model, setModel] = useState('');
  // CPU and memory are held at once or spent over a window, storage only held, tokens and cost only spent.
  const eitherKind = resource === 'cpu' || resource === 'memory';
  const kind: Kind = eitherKind ? chosenKind : resource === 'storage' ? 'concurrent' : 'cumulative';
  // Only model calls spend tokens and cost, so only those budgets can count some models' calls.
  const perModel = resource === 'tokens' || resource === 'usd';
  const set = useMutation({
    mutationFn: () => mutationJSON<BudgetStatus>({
      url: budgetURL(resource, kind, perModel ? model.trim() : undefined), method: 'PUT', context: 'set the budget',
      body: kind === 'cumulative' ? { amount: Number(amount), window: budgetWindow } : { amount: Number(amount) },
    }),
    onSuccess: () => {
      setAmount('');
      return queryClient.invalidateQueries({ queryKey: queryKeys.budgets() });
    },
  });

  return (
    <form
      className="flex flex-wrap items-end gap-3"
      onSubmit={event => {
        event.preventDefault();
        set.mutate();
      }}
    >
      <label className="flex flex-col gap-1">
        <span>Resource</span>
        <select className={inputClass} aria-label="Resource" value={resource} onChange={event => setResource(event.target.value as Resource)}>
          {(Object.keys(resourceNames) as Resource[]).map(r => <option key={r} value={r}>{resourceNames[r]}</option>)}
        </select>
      </label>
      {eitherKind && (
        <label className="flex flex-col gap-1">
          <span>Kind</span>
          <select className={inputClass} aria-label="Kind" value={kind} onChange={event => setKind(event.target.value as Kind)}>
            <option value="cumulative">Over a window</option>
            <option value="concurrent">At once</option>
          </select>
        </label>
      )}
      <label className="flex flex-col gap-1">
        <span>{`Amount (${unit(resource, kind)})`}</span>
        <input
          className={`${inputClass} w-32`}
          type="number"
          min="0"
          step="any"
          aria-label={`Amount (${unit(resource, kind)})`}
          value={amount}
          onChange={event => setAmount(event.target.value)}
        />
      </label>
      {perModel && <ModelPattern pattern={model} onChange={setModel} />}
      {kind === 'cumulative' && (
        <label className="flex flex-col gap-1">
          <span>Window</span>
          <select className={inputClass} aria-label="Budget window" value={budgetWindow} onChange={event => setBudgetWindow(event.target.value)}>
            {windows.map(w => <option key={w.value} value={w.value}>{w.label}</option>)}
          </select>
        </label>
      )}
      <Button type="submit" disabled={set.isPending || amount === ''}>Set budget</Button>
      {set.error && <p role="alert" className="w-full text-destructive">{errorText(set.error)}</p>}
    </form>
  );
}

// ModelPattern is the models a token or model cost budget counts the calls of: a pattern such as
// claude-opus-*, picked from the models a budget can name, with the ones it matches; empty is every model.
function ModelPattern({ pattern, onChange }: { pattern: string; onChange: (pattern: string) => void }) {
  const models = useModels('');
  const preview = useModels(pattern.trim());
  const matches = pattern.trim() ? preview.data?.matches : undefined;
  return (
    <label className="flex flex-col gap-1">
      <span>Models</span>
      <input
        className={`${inputClass} w-56`}
        aria-label="Models"
        list="budget-models"
        placeholder="every model, or claude-opus-*"
        value={pattern}
        onChange={event => onChange(event.target.value)}
      />
      <datalist id="budget-models">
        {models.data?.models.map(model => <option key={model.id} value={model.id}>{model.label ?? model.id}</option>)}
      </datalist>
      <span className="max-w-xs text-xs text-muted-foreground">
        {!pattern.trim() && 'Counts every model\'s calls.'}
        {matches && matches.length > 0 && `Counts the calls of ${matches.join(', ')}.`}
        {matches && matches.length === 0 && 'Matches no model known yet; it counts the calls of one that matches once one is made.'}
      </span>
    </label>
  );
}
