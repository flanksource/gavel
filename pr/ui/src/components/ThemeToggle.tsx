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

export function SidebarTheme({ rail = false }: { rail?: boolean }) {
  const { theme, setTheme } = useTheme();
  return (
    <div role="group" aria-label="Theme" className={`flex shrink-0 rounded-xl bg-muted ${rail ? 'flex-col p-1' : 'p-0.5'}`}>
      {(['light', 'dark', 'system'] as const).map(mode => {
        const Icon = ICON[mode];
        const label = `Use ${mode} theme`;
        return (
          <button type="button" key={mode} title={label} aria-label={label} aria-pressed={theme === mode}
            onClick={() => setTheme(mode)}
            className="flex size-8 items-center justify-center rounded-lg text-muted-foreground hover:text-foreground aria-pressed:bg-card aria-pressed:text-foreground aria-pressed:shadow-sm">
            <Icon className={rail ? 'size-5' : 'size-4'} />
          </button>
        );
      })}
    </div>
  );
}

export function ThemeToggle() {
  const { theme, setTheme } = useTheme();
  const Icon = ICON[theme];
  return (
    <Button
      variant="ghost"
      size="icon"
      type="button"
      onClick={() => setTheme(NEXT[theme] ?? 'light')}
      title={`Theme: ${theme} — click for ${NEXT[theme]}`}
      aria-label={`Switch theme (currently ${theme})`}
      className="h-8 w-8 text-muted-foreground hover:bg-accent hover:text-foreground"
    >
      <Icon className="text-base" />
    </Button>
  );
}
