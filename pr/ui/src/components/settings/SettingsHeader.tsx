import type { ReactNode } from 'react';

// SettingsHeader heads a settings section: its name, a line on what it holds and, at its end, the
// section's main action.
export function SettingsHeader({ title, action, children }: { title: string; action?: ReactNode; children: ReactNode }) {
  return (
    <header className="flex flex-wrap items-end justify-between gap-4 border-b border-border pb-3 md:pb-5!">
      <div className="flex min-w-0 flex-[1_1_20rem] flex-col gap-1.5">
        <h2 className="text-xl! font-semibold tracking-tight">{title}</h2>
        <p className="max-w-[76ch] text-sm leading-relaxed text-muted-foreground">{children}</p>
      </div>
      {action}
    </header>
  );
}
