import { useOptionalTheme } from '@flanksource/clicky-ui/hooks';

const warningShare = 0.8;

export function useBudgetColors() {
  return useOptionalTheme()?.resolvedTheme === 'dark'
    ? { normal: '#9ac4ae', warning: '#d3bc94', limit: '#dba5a7' }
    : { normal: '#15803d', warning: '#984609', limit: '#b91c1c' };
}

export function standing(used: number, amount: number) {
  if (used >= amount) return 'limit';
  if (used / amount >= warningShare) return 'warning';
  return 'normal';
}

export const standingLabels = { normal: 'Within budget', warning: 'Near its limit', limit: 'Used up' };

export function BudgetBadge({ state, color }: { state: keyof typeof standingLabels; color: string }) {
  return (
    <span className="inline-flex self-start whitespace-nowrap rounded-full px-2 py-0.5 text-xs font-medium saturate-50 dark:saturate-100" style={{ color, backgroundColor: `${color}1a` }}>
      {standingLabels[state]}
    </span>
  );
}
