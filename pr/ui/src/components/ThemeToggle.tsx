import { useTheme } from '@flanksource/clicky-ui/hooks';
import { Button } from '@flanksource/clicky-ui/components';
import { UiDesktop, UiMoon, UiSun } from '@flanksource/clicky-ui/icons';

const NEXT: Record<string, 'light' | 'dark' | 'system'> = {
  light: 'dark',
  dark: 'system',
  system: 'light',
};

const ICON = {
  light: UiSun,
  dark: UiMoon,
  system: UiDesktop,
};

export function SidebarTheme() {
  const { theme, setTheme } = useTheme();
  return (
    <div role="group" aria-label="Theme" className="flex shrink-0 rounded-xl bg-muted p-0.5">
      {(['light', 'dark', 'system'] as const).map(mode => {
        const Icon = ICON[mode];
        const label = `Use ${mode} theme`;
        return (
          <button type="button" key={mode} title={label} aria-label={label} aria-pressed={theme === mode}
            onClick={() => setTheme(mode)}
            className="flex size-8 items-center justify-center rounded-lg text-muted-foreground hover:text-foreground aria-pressed:bg-card aria-pressed:text-foreground aria-pressed:shadow-sm">
            <Icon className="size-4" />
          </button>
        );
      })}
    </div>
  );
}

export function ThemeToggle({ rail = false }: { rail?: boolean }) {
  const { theme, resolvedTheme, setTheme } = useTheme();
  const Icon = ICON[rail ? resolvedTheme : theme];
  const mode = theme === 'system' ? 'auto' : theme;
  const next = NEXT[theme];
  return (
    <Button
      variant="ghost"
      size="icon"
      type="button"
      onClick={() => setTheme(next)}
      title={`Theme: ${mode}. Switch to ${next === 'system' ? 'auto' : next}`}
      aria-label={`Switch theme (currently ${mode})`}
      className={`text-muted-foreground hover:bg-accent hover:text-foreground ${rail ? 'size-10 flex-col gap-0.5 rounded-[10px]' : 'size-8'}`}
    >
      <Icon className="text-base" />
      {rail && theme === 'system' && <span className="text-[9px] font-medium leading-none tracking-widest">AUTO</span>}
    </Button>
  );
}
