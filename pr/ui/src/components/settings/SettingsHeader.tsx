import type { ReactNode } from 'react';

export function SettingsHeader({ title, children }: { title: string; children: ReactNode }) {
  return (
    <header className="flex flex-col gap-1.5 border-b border-border pb-3 md:pb-5!">
      <h2 className="text-xl! font-semibold tracking-tight">{title}</h2>
      <p className="max-w-[76ch] text-sm leading-relaxed text-muted-foreground">{children}</p>
    </header>
  );
}
