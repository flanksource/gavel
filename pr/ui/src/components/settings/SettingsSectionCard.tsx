import type { ComponentType, ReactNode } from 'react';
import { Section } from '@flanksource/clicky-ui/components';

interface Props {
  icon?: ComponentType<{ className?: string }>;
  title: string;
  number: string;
  hint?: ReactNode;
  children: ReactNode;
}

export function SettingsSectionCard({ icon: Glyph, title, number, hint, children }: Props) {
  return (
    <Section
      defaultOpen
      className="mb-density-4 min-w-0 bg-card"
      headerClassName="bg-muted/30"
      bodyClassName="min-w-0 @container/settings space-y-density-3 [overflow-wrap:anywhere]
        [&_[data-jsf-inline-grid]]:gap-y-3 [&_.grid-cols-subgrid]:col-span-full [&_.grid-cols-subgrid>p.text-muted-foreground]:col-span-full
        @max-md/settings:[&_[data-jsf-inline-grid]]:!grid-cols-1 @max-md/settings:[&_.grid-cols-subgrid>*]:col-span-full"
      title={
        <span className="flex items-center gap-density-2">
          {Glyph && <Glyph className="size-4 shrink-0 text-muted-foreground" />}
          {title}
        </span>
      }
      summary={number}
    >
      {hint && <p className="text-xs text-muted-foreground">{hint}</p>}
      {children}
    </Section>
  );
}
