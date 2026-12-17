// An LLM token's budget: a summary for its card of how much of it the token's runs used, and the
// dialog where an admin sets what the token's runs may spend in a window, or takes the budget away.
import { useState } from 'react';
import { useMutation, useQueryClient } from '@tanstack/react-query';
import { Button, Modal, Select } from '@flanksource/clicky-ui/components';
import { mutationJSON, queryKeys } from '../query';
import { budgetWindows, count, errorText, unit, usd } from './usage/format';
import type { ModelKey } from './ModelKeys';

// KeyBudget caps what the calls of a token's runs spend in a window: their tokens or their cost.
export interface KeyBudget {
  resource: 'usd' | 'tokens';
  amount: number;
  window: string;
}

// KeyBudgetUse is how much of a token's budget its runs used, from since on.
export interface KeyBudgetUse {
  used: number;
  since: string;
}

const inputClass = 'rounded border border-border bg-background px-2 py-1.5 text-sm';

// budgetSummary says how much of key's budget its runs used in its window, for its card.
export function budgetSummary(key: ModelKey): string {
  if (!key.budget) return 'No budget';
  const { resource, amount, window } = key.budget;
  const used = key.budgetUse?.used ?? 0;
  const period = budgetWindows.find(w => w.value === window)?.period ?? `since ${window}`;
  const of = resource === 'usd'
    ? `${usd.format(used)} of a ${usd.format(amount)} budget`
    : `${count.format(Math.round(used))} of a ${count.format(amount)} tokens budget`;
  return `${of} ${period}`;
}

// budgetUsedUp reports whether key's runs used all of its budget.
export function budgetUsedUp(key: ModelKey): boolean {
  return key.budget !== undefined && key.budgetUse !== undefined && key.budgetUse.used >= key.budget.amount;
}

// KeyBudgetDialog sets key's budget, or takes it away.
export function KeyBudgetDialog({ modelKey: key, onClose }: { modelKey: ModelKey; onClose: () => void }) {
  const queryClient = useQueryClient();
  const [resource, setResource] = useState<KeyBudget['resource']>(key.budget?.resource ?? 'usd');
  const [amount, setAmount] = useState(key.budget ? String(key.budget.amount) : '');
  const [budgetWindow, setBudgetWindow] = useState(key.budget?.window ?? budgetWindows[0].value);
  const url = `/api/model-keys/${encodeURIComponent(key.id)}/budget`;
  const done = async () => {
    await queryClient.invalidateQueries({ queryKey: queryKeys.modelKeys('/api') });
    onClose();
  };
  const save = useMutation({
    mutationFn: () => mutationJSON<ModelKey>({
      url, method: 'PUT', context: `set the budget of ${key.name}`, body: { resource, amount: Number(amount), window: budgetWindow },
    }),
    onSuccess: done,
  });
  const remove = useMutation({
    mutationFn: () => mutationJSON<ModelKey>({ url, method: 'DELETE', context: `remove the budget of ${key.name}` }),
    onSuccess: done,
  });
  const error = save.error ?? remove.error;

  return (
    <Modal
      open
      onClose={onClose}
      title={`Budget for ${key.name}`}
      size="md"
      footer={
        <div className="flex items-center justify-between gap-2">
          <div>
            {key.budget && (
              <Button variant="ghost" className="text-destructive" loading={remove.isPending} onClick={() => remove.mutate()}>Remove budget</Button>
            )}
          </div>
          <div className="flex items-center gap-2">
            <Button variant="outline" onClick={onClose}>Cancel</Button>
            <Button onClick={() => save.mutate()} loading={save.isPending} disabled={amount === ''}>Save budget</Button>
          </div>
        </div>
      }
    >
      <div className="flex flex-col gap-5 text-sm">
        <fieldset className="flex flex-col gap-2">
          <legend className="mb-2 font-semibold">What it caps</legend>
          <div className="flex flex-wrap gap-2">
            {([['usd', 'Model cost'], ['tokens', 'Tokens']] as const).map(([value, label]) => (
              <Button key={value} type="button" variant={value === resource ? 'default' : 'outline'} aria-pressed={value === resource} onClick={() => setResource(value)}>
                {label}
              </Button>
            ))}
          </div>
        </fieldset>
        <div className="flex flex-wrap gap-4">
          <label className="flex flex-1 basis-44 flex-col gap-1.5">
            <span className="font-semibold">{`Amount (${unit(resource, 'cumulative')})`}</span>
            <input className={inputClass} type="number" min="0" step="any" aria-label={`Amount (${unit(resource, 'cumulative')})`} value={amount} onChange={event => setAmount(event.target.value)} />
          </label>
          <label className="flex flex-1 basis-44 flex-col gap-1.5">
            <span className="font-semibold">Window</span>
            <Select aria-label="Budget window" value={budgetWindow} onChange={event => setBudgetWindow(event.target.value)}>
              {budgetWindows.map(w => <option key={w.value} value={w.value}>{w.label}</option>)}
            </Select>
          </label>
        </div>
        <p className="text-muted-foreground">
          Counts the calls of the runs that started with it. Once used up, agent runs on it are refused and those running stop, saying why.
        </p>
        {error && <p role="alert" className="text-destructive">{errorText(error)}</p>}
      </div>
    </Modal>
  );
}
