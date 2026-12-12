// The dialog an admin adds or edits a budget in: what it caps and how, its amount, window and models,
// a preview of it against what the organization uses, and what happens once it is reached.
import { useState } from 'react';
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { Button, Modal, Select } from '@flanksource/clicky-ui/components';
import { fetchJSON, mutationJSON, queryKeys } from '../../query';
import type { UsageResponse } from '../UsagePanel';
import { budgetName, budgetWindows, errorText, formatAmount, resourceNames, unit, type BudgetStatus, type Kind } from './format';
import { chartPoints, previousWindow, type Resource, type UsageSeriesResponse } from './series';

// Models are those a budget can name, captain's catalog and those the organization called, and,
// for a pattern, which of them it matches.
interface Models {
  models: { id: string; label?: string; provider?: string; aliases?: string[]; used?: boolean }[];
  matches: string[] | null;
}

const resources: Resource[] = ['cpu', 'memory', 'storage', 'tokens', 'usd'];
const gib = 2 ** 30;
const inputClass = 'rounded border border-border bg-background px-2 py-1.5 text-sm';

// budgetURL is where a budget is set or removed: its model, which may hold a slash, as a parameter.
export function budgetURL(resource: Resource, kind: Kind, model?: string): string {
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

// consequence is what a budget of resource and kind does once reached.
function consequence(resource: Resource, kind: Kind): string {
  if (resource === 'storage') return 'Once reached, it refuses new sticky sandboxes; the ones there go on serving runs.';
  if (kind === 'concurrent') return 'A run that would take the organization over it waits its turn for room, and fails if none comes in time.';
  if (resource === 'tokens' || resource === 'usd') return 'Once used up, it refuses new agent runs and stops the running ones, saying why; jobs call no models and go on.';
  return 'Once used up, it refuses new runs and stops the running ones, saying why, until its window moves on.';
}

// verdict says where the organization's use stands against amount, and what saving does if past it.
function verdict(resource: Resource, kind: Kind, used: number, amount: number): { text: string; color: string } {
  if (used >= amount) {
    if (resource === 'storage') return { text: 'Already over: saving it refuses new sticky sandboxes now.', color: '#b91c1c' };
    if (kind === 'concurrent') return { text: 'Already over: new runs wait for room until running ones finish.', color: '#b91c1c' };
    return { text: 'Already used up: saving it refuses new runs and stops running ones now.', color: '#b91c1c' };
  }
  if (used >= amount * 0.8) return { text: 'Near it already.', color: '#b45309' };
  return { text: 'Within it so far.', color: '#15803d' };
}

interface Props {
  // budget is the budget edited; absent adds one.
  budget?: BudgetStatus;
  // resource is what a budget added caps at first; CPU when absent.
  resource?: Resource;
  onClose: () => void;
}

export function BudgetDialog({ budget, resource: initial = 'cpu', onClose }: Props) {
  const queryClient = useQueryClient();
  const [resource, setResource] = useState<Resource>(budget?.resource ?? initial);
  const [chosenKind, setKind] = useState<Kind>(budget?.kind ?? 'cumulative');
  const [amount, setAmount] = useState(budget ? String(budget.amount) : '');
  const [budgetWindow, setBudgetWindow] = useState(budget?.window ?? budgetWindows[0].value);
  const [model, setModel] = useState(budget?.model ?? '');
  // CPU and memory are held at once or spent over a window, storage only held, tokens and cost only spent.
  const eitherKind = resource === 'cpu' || resource === 'memory';
  const kind: Kind = eitherKind ? chosenKind : resource === 'storage' ? 'concurrent' : 'cumulative';
  // Only model calls spend tokens and cost, so only those budgets can count some models' calls.
  const perModel = resource === 'tokens' || resource === 'usd';
  const pattern = perModel ? model.trim() : '';

  const save = useMutation({
    mutationFn: () => mutationJSON<BudgetStatus>({
      url: budgetURL(resource, kind, pattern || undefined), method: 'PUT', context: 'set the budget',
      body: kind === 'cumulative' ? { amount: Number(amount), window: budgetWindow } : { amount: Number(amount) },
    }),
    onSuccess: async () => {
      await queryClient.invalidateQueries({ queryKey: queryKeys.budgets() });
      onClose();
    },
  });

  const title = budget ? `Edit the ${budgetName(budget)} budget` : 'Add a budget';
  return (
    <Modal
      open
      onClose={onClose}
      title={title}
      size="md"
      footer={
        <div className="flex items-center justify-end gap-2">
          <Button variant="outline" onClick={onClose}>Cancel</Button>
          <Button onClick={() => save.mutate()} loading={save.isPending} disabled={amount === ''}>Save budget</Button>
        </div>
      }
    >
      <div className="flex flex-col gap-5 text-sm">
        {!budget && (
          <fieldset className="flex flex-col gap-2">
            <legend className="mb-2 font-semibold">What it caps</legend>
            <div className="flex flex-wrap gap-2">
              {resources.map(r => (
                <Button key={r} type="button" variant={r === resource ? 'default' : 'outline'} aria-pressed={r === resource} onClick={() => setResource(r)}>
                  {resourceNames[r]}
                </Button>
              ))}
            </div>
          </fieldset>
        )}
        {!budget && eitherKind && (
          <fieldset className="flex flex-col gap-2">
            <legend className="mb-2 font-semibold">How it caps</legend>
            <div className="grid grid-cols-2 gap-2">
              {([['cumulative', 'Total over a window', `${unit(resource, 'cumulative')} spent in a window`], ['concurrent', 'At once', `${unit(resource, 'concurrent')} across running runs`]] as const).map(([value, label, hint]) => (
                <Button
                  key={value}
                  variant="outline"
                  type="button"
                  aria-pressed={kind === value}
                  onClick={() => setKind(value)}
                  className={`h-auto flex-col items-start justify-start gap-0.5 whitespace-normal rounded-lg p-3 text-left font-normal ${kind === value ? 'border-2 border-primary' : 'border-border'}`}
                >
                  <span className="block font-semibold">{label}</span>
                  <span className="text-xs text-muted-foreground">{hint}</span>
                </Button>
              ))}
            </div>
          </fieldset>
        )}
        <div className="flex flex-wrap gap-4">
          <label className="flex flex-1 basis-44 flex-col gap-1.5">
            <span className="font-semibold">{`Amount (${unit(resource, kind)})`}</span>
            <input className={inputClass} type="number" min="0" step="any" aria-label={`Amount (${unit(resource, kind)})`} value={amount} onChange={event => setAmount(event.target.value)} />
          </label>
          {kind === 'cumulative' && (
            <label className="flex flex-1 basis-44 flex-col gap-1.5">
              <span className="font-semibold">Window</span>
              <Select aria-label="Budget window" value={budgetWindow} onChange={event => setBudgetWindow(event.target.value)}>
                {budgetWindows.map(w => <option key={w.value} value={w.value}>{w.label}</option>)}
              </Select>
            </label>
          )}
        </div>
        {perModel && !budget && <ModelPattern pattern={model} onChange={setModel} />}
        {perModel && budget && <p>{budget.model ? `Counts the calls of the models matching ${budget.model}.` : 'Counts every model\'s calls.'}</p>}
        <Preview resource={resource} kind={kind} amount={Number(amount)} window={budgetWindow} pattern={pattern} />
        <p className="text-muted-foreground">{consequence(resource, kind)}</p>
        {save.error && <p role="alert" className="text-destructive">{errorText(save.error)}</p>}
      </div>
    </Modal>
  );
}

// share says how much of amount used, what the organization used as what says, comes to.
function share(resource: Resource, kind: Kind, used: number, amount: number, what: string): string {
  return `${formatAmount(resource, kind, used)} ${what}: ${Math.round((used / amount) * 100)}% of this budget.`;
}

// Preview sets a budget's amount against what the organization uses: in its window, and in the
// window before, for one over a window, held now for one at once.
function Preview({ resource, kind, amount, window, pattern }: { resource: Resource; kind: Kind; amount: number; window: string; pattern: string }) {
  const query = `window=${encodeURIComponent(window)}${pattern ? `&model=${encodeURIComponent(pattern)}` : ''}`;
  const series = useQuery({
    queryKey: queryKeys.usageSeries('/api/usage/series', query),
    queryFn: ({ signal }) => fetchJSON<UsageSeriesResponse>({ url: `/api/usage/series?${query}`, signal, context: 'load what the organization used in the window' }),
    enabled: kind === 'cumulative',
  });
  const before = kind === 'cumulative' ? previousWindow(window, new Date()) : undefined;
  const beforeQuery = before ? `from=${encodeURIComponent(before.from)}&to=${encodeURIComponent(before.to)}${pattern ? `&model=${encodeURIComponent(pattern)}` : ''}` : '';
  const lastWindow = useQuery({
    queryKey: queryKeys.usageSeries('/api/usage/series', beforeQuery),
    queryFn: ({ signal }) => fetchJSON<UsageSeriesResponse>({ url: `/api/usage/series?${beforeQuery}`, signal, context: 'load what the organization used in the window before' }),
    enabled: beforeQuery !== '',
  });
  const now = useQuery({
    queryKey: queryKeys.usage('now/M'),
    queryFn: ({ signal }) => fetchJSON<UsageResponse>({ url: '/api/usage?window=now%2FM', signal, context: 'load the organization\'s usage' }),
    enabled: kind === 'concurrent',
  });

  let used: number | undefined;
  let what = '';
  if (kind === 'cumulative' && series.data) {
    used = chartPoints(series.data.series, resource).at(-1)?.value ?? 0;
    what = `used ${budgetWindows.find(w => w.value === window)?.period ?? `since ${window}`}`;
  } else if (kind === 'concurrent' && now.data) {
    const usage = now.data.usage;
    used = resource === 'storage' ? usage.storageBytes / gib : resource === 'cpu' ? usage.compute.running.cpuMillicores / 1000 : usage.compute.running.memoryBytes / gib;
    what = resource === 'storage' ? 'held by the sticky sandboxes now' : 'held by running runs now';
  }
  const error = series.error ?? now.error;
  if (used === undefined || !(amount > 0)) {
    return error ? <p role="alert" className="text-destructive">{errorText(error)}</p> : null;
  }
  const state = verdict(resource, kind, used, amount);
  return (
    <section aria-label="Against what this organization uses" className="flex flex-col gap-2 rounded-lg border border-border bg-muted/40 p-4">
      <span className="font-semibold">Against what this organization uses</span>
      <div aria-hidden className="h-2.5 overflow-hidden rounded bg-muted">
        <div className="h-2.5" style={{ width: `${Math.min(100, (used / amount) * 100)}%`, background: state.color }} />
      </div>
      <span>{share(resource, kind, used, amount, what)}</span>
      {before && lastWindow.data && <span>{share(resource, kind, chartPoints(lastWindow.data.series, resource).at(-1)?.value ?? 0, amount, `used ${before.period}`)}</span>}
      <span style={{ color: state.color }}>{state.text}</span>
    </section>
  );
}

// ModelPattern is the models a token or model cost budget counts the calls of: a pattern such as
// claude-opus-*, picked from the models a budget can name, with the ones it matches; empty is every model.
function ModelPattern({ pattern, onChange }: { pattern: string; onChange: (pattern: string) => void }) {
  const models = useModels('');
  const preview = useModels(pattern.trim());
  const matches = pattern.trim() ? preview.data?.matches : undefined;
  return (
    <label className="flex flex-col gap-1.5">
      <span className="font-semibold">Models</span>
      <input
        className={`${inputClass} font-mono`}
        aria-label="Models"
        list="budget-models"
        placeholder="every model, or claude-opus-*"
        value={pattern}
        onChange={event => onChange(event.target.value)}
      />
      <datalist id="budget-models">
        {models.data?.models.map(model => <option key={model.id} value={model.id}>{model.label ?? model.id}</option>)}
      </datalist>
      <span className="text-xs text-muted-foreground">
        {!pattern.trim() && 'Counts every model\'s calls.'}
        {matches && matches.length > 0 && `Counts the calls of ${matches.join(', ')}.`}
        {matches && matches.length === 0 && 'Matches no model known yet; it counts the calls of one that matches once one is made.'}
      </span>
    </label>
  );
}
