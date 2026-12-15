// A card per resource the organization uses: its use against the budget that caps it, or this
// month's use when none does, and how near its limit it is; picking one picks what the chart draws.
import { Button } from '@flanksource/clicky-ui/components';
import type { Usage } from '../UsagePanel';
import { budgetWindows, formatAmount, resourceNames, type BudgetStatus, type Kind } from './format';
import type { Resource } from './series';

const resources: Resource[] = ['cpu', 'memory', 'storage', 'tokens', 'usd'];
const gib = 2 ** 30;

// mainBudget is the budget a resource's card and chart follow: storage's, which is held at once;
// else its budget over a window, before one at once. A budget for some models only is never it.
export function mainBudget(budgets: BudgetStatus[], resource: Resource): BudgetStatus | undefined {
  const own = budgets.filter(b => b.resource === resource && !b.model);
  return own.find(b => b.kind === 'cumulative') ?? own.find(b => b.kind === 'concurrent');
}

// monthUse is what usage, this month's, says resource came to, in its budget's unit.
function monthUse(usage: Usage, resource: Resource): number {
  switch (resource) {
    case 'cpu': return usage.compute.coreSeconds / 3600;
    case 'memory': return usage.compute.gibSeconds / 3600;
    case 'storage': return usage.storageBytes / gib;
    case 'tokens': return usage.tokens.counted;
    case 'usd': return usage.costUSD;
  }
}

// standing is how near its limit a budget is, with the color that says so.
export function standing(budget: Pick<BudgetStatus, 'used' | 'amount'>): { label: string; color: string } {
  const share = budget.used / budget.amount;
  if (share >= 1) return { label: 'Used up', color: '#b91c1c' };
  if (share >= 0.8) return { label: 'Near its limit', color: '#b45309' };
  return { label: 'Within budget', color: '#15803d' };
}

// period says over what a budget counts: its window, or at once.
export function period(budget: BudgetStatus): string {
  if (budget.kind === 'concurrent') return 'at once';
  return budgetWindows.find(w => w.value === budget.window)?.period ?? `since ${budget.window}`;
}

interface Props {
  budgets: BudgetStatus[];
  usage: Usage;
  selected: Resource;
  onPick: (resource: Resource) => void;
}

export function ResourceCards({ budgets, usage, selected, onPick }: Props) {
  return (
    <section aria-label="Resources" className="grid grid-cols-[repeat(auto-fit,minmax(8rem,1fr))] border-b border-border">
      {resources.map(resource => {
        const budget = mainBudget(budgets, resource);
        const kind: Kind = budget?.kind ?? (resource === 'storage' ? 'concurrent' : 'cumulative');
        const used = budget ? budget.used : monthUse(usage, resource);
        const state = budget && standing(budget);
        const of = budget ? `of ${formatAmount(resource, kind, budget.amount)} ${period(budget)}` : resource === 'storage' ? 'held now' : 'this month';
        const share = budget ? Math.min(100, (budget.used / budget.amount) * 100) : 0;
        return (
          <Button
            key={resource}
            variant="ghost"
            type="button"
            aria-pressed={selected === resource}
            onClick={() => onPick(resource)}
            className="h-auto flex-col items-stretch justify-start gap-1 whitespace-normal rounded-none border-b-2 border-transparent px-3 py-4 text-left font-normal tabular-nums aria-pressed:border-primary aria-pressed:bg-primary/5"
          >
            <span className={`font-medium ${selected === resource ? 'text-primary' : 'text-muted-foreground'}`}>{resourceNames[resource]}</span>
            <span className="text-base font-semibold">{formatAmount(resource, kind, used)}</span>
            <span className="text-[13px] text-muted-foreground">{of}</span>
            {state ? (
              <>
                <span aria-hidden className="mt-auto block h-1 overflow-hidden rounded bg-muted">
                  <span className="block h-full" style={{ width: `${share}%`, background: state.color }} />
                </span>
                <span className="text-[13px]" style={{ color: state.color }}>{state.label}</span>
              </>
            ) : <span className="sr-only">No budget</span>}
          </Button>
        );
      })}
    </section>
  );
}
