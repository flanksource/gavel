import type { ReactNode } from 'react';

export function SettingsHeader({ title, children, action }: { title: string; children: ReactNode; action?: ReactNode }) {
  return (
    <header className="flex flex-wrap items-start justify-between gap-4 border-b border-border pb-5">
      <div className="flex min-w-0 flex-[1_1_24rem] flex-col gap-1.5">
        <h2 className="text-xl font-semibold tracking-tight">{title}</h2>
        <p className="max-w-[76ch] text-sm leading-relaxed text-muted-foreground">{children}</p>
      </div>
      {action}
    </header>
  );
}
