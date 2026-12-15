import type { ReactNode } from 'react';
import { UiChevronRight } from '@flanksource/clicky-ui/icons';

export function SettingsDisclosure({ icon, title, value, children, onOpenChange }: {
  icon: ReactNode;
  title: string;
  value?: ReactNode;
  children: ReactNode;
  onOpenChange?: (open: boolean) => void;
}) {
  return (
    <details className="group/row text-sm" onToggle={event => onOpenChange?.(event.currentTarget.open)}>
      <summary className="flex cursor-pointer list-none items-center gap-3 py-4 font-medium hover:text-primary [&::-webkit-details-marker]:hidden">
        <span className="text-muted-foreground [&>svg]:size-4">{icon}</span>
        <span className="[overflow-wrap:anywhere]">{title}</span>
        <span className="ml-auto min-w-0 truncate text-[13px] font-normal tabular-nums text-muted-foreground">{value}</span>
        <UiChevronRight className="size-4 shrink-0 text-muted-foreground group-open/row:rotate-90" />
      </summary>
      <div className="pb-5 pl-7 text-[13px] leading-5 text-muted-foreground">{children}</div>
    </details>
  );
}
