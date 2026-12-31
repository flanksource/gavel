// A card per resource the organization uses: its use against the budget that caps it, or this
// month's use when none does, and how near its limit it is; picking one picks what the chart draws.
import { Button } from '@flanksource/clicky-ui/components';
import type { BadgeTone } from '@flanksource/clicky-ui/data';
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
export function standing(budget: Pick<BudgetStatus, 'used' | 'amount'>): { label: string; color: string; tone: BadgeTone } {
  const share = budget.used / budget.amount;
  if (share >= 1) return { label: 'Used up', color: '#b91c1c', tone: 'danger' };
  if (share >= 0.8) return { label: 'Near its limit', color: '#b45309', tone: 'warning' };
  return { label: 'Within budget', color: '#15803d', tone: 'success' };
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
    // As many cards to a row as the page has room for, all five on a wide one.
    <section aria-label="Resources" className="grid grid-cols-[repeat(auto-fit,minmax(8rem,1fr))] gap-2">
      {resources.map(resource => {
        const budget = mainBudget(budgets, resource);
        const kind: Kind = budget?.kind ?? (resource === 'storage' ? 'concurrent' : 'cumulative');
        const used = budget ? budget.used : monthUse(usage, resource);
        const state = budget ? standing(budget) : { label: 'No budget', color: 'var(--muted-foreground, #4b5563)' };
        const of = budget ? `of ${formatAmount(resource, kind, budget.amount)} ${period(budget)}` : resource === 'storage' ? 'held now' : 'this month';
        const share = budget ? Math.min(100, (budget.used / budget.amount) * 100) : 0;
        return (
          <Button
            key={resource}
            variant="outline"
            type="button"
            aria-pressed={selected === resource}
            onClick={() => onPick(resource)}
            className={`h-auto flex-col items-stretch justify-start gap-1 whitespace-normal rounded-lg p-2.5 text-left font-normal ${selected === resource ? 'border-2 border-primary' : 'border-border'}`}
          >
            <span className="text-sm font-medium text-muted-foreground">{resourceNames[resource]}</span>
            <span className="text-sm font-semibold tabular-nums">{formatAmount(resource, kind, used)}</span>
            <span className="text-xs text-muted-foreground">{of}</span>
            <span aria-hidden className="block h-1.5 overflow-hidden rounded bg-muted">
              <span className="block h-1.5" style={{ width: `${share}%`, background: state.color }} />
            </span>
            <span className="text-xs" style={{ color: state.color }}>{state.label}</span>
          </Button>
        );
      })}
    </section>
  );
}
