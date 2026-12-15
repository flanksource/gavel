import type { ReactNode } from 'react';

export function SettingsHeader({ title, children, action }: { title: string; children?: ReactNode; action?: ReactNode }) {
  return (
    <header className="flex flex-wrap items-start justify-between gap-3 border-b border-border pb-3 md:gap-4 md:pb-5">
      <div className={`flex min-w-0 flex-col gap-1.5 ${children ? 'flex-[1_1_24rem]' : 'self-center'}`}>
        <h2 className="text-xl font-semibold tracking-tight">{title}</h2>
        {children && <p className="max-w-[76ch] text-sm leading-relaxed text-muted-foreground">{children}</p>}
      </div>
      {action}
    </header>
  );
}
