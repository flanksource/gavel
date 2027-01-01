import type { ComponentType, ReactNode } from 'react';
import type { IconProps } from '@flanksource/clicky-ui/icons';

// SplitPane reads its initial percentage only on mount. Keep the same divider
// when navigating between hosted pages, including a direct link to a detail.
export const dashboardSplit = 32;

export function EmptyPane({ icon: Icon, action, children }: { icon: ComponentType<IconProps>; action?: ReactNode; children: ReactNode }) {
  return (
    <div className="flex h-full flex-col items-center justify-center gap-2 p-6 text-center text-sm text-muted-foreground">
      <Icon aria-hidden className="text-3xl" />
      <p>{children}</p>
      {action}
    </div>
  );
}
