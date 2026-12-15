// A card per resource the organization uses: its use against the budget that caps it, or this
// month's use when none does, and how near its limit it is; picking one picks what the chart draws.
import { Button } from '@flanksource/clicky-ui/components';
import { UiChip, UiCoins, UiCurrencyDollar, UiDatabase, UiMemoryStick } from '@flanksource/clicky-ui/icons';
import type { Usage } from '../UsagePanel';
import { standing, useBudgetColors } from './BudgetBadge';
import { amounts, budgetName, count, figure, formatAmount, resourceNames, type BudgetStatus, type Kind } from './format';
import type { Resource } from './series';

const resources: Resource[] = ['cpu', 'memory', 'storage', 'tokens', 'usd'];
const icons = { cpu: UiChip, memory: UiMemoryStick, storage: UiDatabase, tokens: UiCoins, usd: UiCurrencyDollar };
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

const units = {
  cumulative: { cpu: 'core-h', memory: 'GiB·h', storage: 'GiB', tokens: '', usd: '' },
  concurrent: { cpu: 'cores', memory: 'GiB', storage: 'GiB', tokens: '', usd: '' },
};

const dollars = new Intl.NumberFormat('en-US', { style: 'currency', currency: 'USD', minimumFractionDigits: 0 });

function cardValue(resource: Resource, value: number) {
  if (resource === 'usd') return dollars.format(value);
  if (resource === 'tokens') return count.format(value);
  return figure(value);
}

interface Props {
  budgets: BudgetStatus[];
  usage: Usage;
  selected: Resource;
  onPick: (resource: Resource) => void;
}

export function ResourceCards({ budgets, usage, selected, onPick }: Props) {
  const colors = useBudgetColors();
  return (
    <section aria-label="Resources" className="grid grid-cols-[repeat(auto-fit,minmax(8rem,1fr))] border-b border-border">
      {resources.map(resource => {
        const budget = mainBudget(budgets, resource);
        const kind: Kind = budget?.kind ?? (resource === 'storage' ? 'concurrent' : 'cumulative');
        const used = budget ? budget.used : monthUse(usage, resource);
        const Icon = icons[resource];
        const state = budget && standing(used, budget.amount);
        const suffix = units[kind][resource];
        const share = budget ? Math.min(100, (budget.used / budget.amount) * 100) : 0;
        const remaining = state === 'limit' ? 'Limit reached' : share > 99 ? '<1% left' : `${Math.round(100 - share)}% left`;
        const caption = budget ? remaining : resource === 'storage' ? 'Held now' : 'This month';
        const alert = state && state !== 'normal' ? colors[state] : undefined;
        const detail = budget ? `${budgetName(budget)}: ${amounts(budget)}, ${remaining}`
          : `${resourceNames[resource]}: ${formatAmount(resource, kind, used)}, ${caption}, no budget`;
        return (
          <Button
            key={resource}
            variant="ghost"
            type="button"
            title={detail}
            aria-label={detail}
            aria-pressed={selected === resource}
            onClick={() => onPick(resource)}
            className="h-auto min-w-0 flex-col items-stretch justify-start gap-1.5 whitespace-normal rounded-none border-b-2 border-transparent px-3 pb-4 pt-3.5 text-left font-normal tabular-nums aria-pressed:border-primary aria-pressed:bg-primary/[0.04]"
          >
            <span className="flex items-center gap-2 text-[13px] font-medium">
              <Icon aria-hidden className="size-4 text-muted-foreground" />{resourceNames[resource]}
            </span>
            <span className="grow text-xl font-semibold tracking-tight [overflow-wrap:anywhere]">
              {cardValue(resource, used)}
              <span className="text-[13px] font-normal tracking-normal text-muted-foreground">
                {budget && ` / ${cardValue(resource, budget.amount)}`}{suffix && ` ${suffix}`}
              </span>
            </span>
            <span aria-hidden className={`mt-1 block h-1 overflow-hidden rounded bg-muted ${budget ? '' : 'invisible'}`}>
              <span className={`block h-full rounded ${alert ? 'opacity-65' : selected === resource ? 'bg-primary/70' : 'bg-muted-foreground/50'}`}
                style={{ width: `${share}%`, backgroundColor: alert }} />
            </span>
            <span className="text-xs text-muted-foreground" style={{ color: alert }}>{caption}</span>
          </Button>
        );
      })}
    </section>
  );
}
