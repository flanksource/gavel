import { UiLogoAnthropic } from '@flanksource/clicky-ui/icons';
import { effortIcon } from '@flanksource/clicky-ui/ai';
import { modelProvider, providerIcon, providerIconColor } from '@flanksource/clicky-ui/chat';
import { Badge } from '@flanksource/clicky-ui/data';
import { cn } from '@flanksource/clicky-ui/utils';
import { todoRunEffortPresentation } from './TodoRunEffortBadge';
import { ctxBarColor } from './TodoSessionTimer';

const OWNER_NAMES: Record<string, string> = {
  anthropic: 'Anthropic', openai: 'OpenAI', google: 'Google', mistral: 'Mistral', meta: 'Meta', deepseek: 'DeepSeek', ollama: 'Ollama',
};
// How OpenRouter and the model names spell an owner, where it differs.
const OWNER_ALIASES: Record<string, string> = { gemini: 'google', googleai: 'google', mistralai: 'mistral', 'meta-llama': 'meta' };

/**
 * Who made a run's model, whoever served it: Opus through OpenRouter is
 * Anthropic's. The provider answers only when the model's name does not, and
 * never when it is OpenRouter, which makes none.
 */
export function modelOwner(model: string | undefined, provider: string | undefined) {
  const id = (model ?? '').trim().toLowerCase().replace(/^openrouter\//, '');
  const vendor = id.includes('/') ? id.split('/')[0] : undefined;
  const served = provider?.toLowerCase();
  const owner = modelProvider(id) ?? modelProvider(id.split('/').at(-1) ?? '') ?? vendor ?? (served === 'openrouter' ? undefined : served);
  return owner && (OWNER_ALIASES[owner] ?? owner);
}

export function RunModel({ model, provider, mode }: { model?: string; provider?: string; mode?: string }) {
  const owner = modelOwner(model, provider);
  const ownerName = owner && (OWNER_NAMES[owner] ?? owner);
  const Logo = owner === 'anthropic' ? UiLogoAnthropic : providerIcon(owner);
  const viaOpenRouter = provider?.toLowerCase() === 'openrouter' || !!model?.toLowerCase().startsWith('openrouter/');
  return (
    <span className="inline-flex items-center gap-2" title={[ownerName, model, mode].filter(Boolean).join(' · ')}>
      <span className="inline-flex size-4 shrink-0 items-center justify-center">
        {Logo && <Logo className={cn('size-4', providerIconColor(owner))} role="img" aria-hidden={undefined} aria-label={ownerName} />}
      </span>
      <span className="min-w-0">
        <span className="block max-w-44 truncate font-medium">{model?.split('/').at(-1) || provider}</span>
        {viaOpenRouter && <span className="block text-[10px] text-muted-foreground">via OpenRouter</span>}
      </span>
    </span>
  );
}

const EFFORT_BARS: Record<string, number> = { minimal: 1, low: 1, medium: 2, high: 3, xhigh: 4, max: 4, ultra: 4 };

/** A run's effort as signal bars and its name; an effort off the scale is only named. */
export function RunEffort({ effort }: { effort: string }) {
  const known = effortIcon(effort);
  const filled = EFFORT_BARS[effort.trim().toLowerCase()];
  return (
    <Badge size="xs" className={todoRunEffortPresentation(effort).className}>
      {filled && (
        <span aria-hidden="true" className="mr-1.5 inline-flex items-end gap-0.5 align-middle">
          {['h-1', 'h-1.5', 'h-2.5', 'h-3.5'].map((height, index) => (
            <span key={height} className={cn('w-[3px] rounded-[1px]', height, index < filled ? 'bg-current' : 'bg-border')} />
          ))}
        </span>
      )}
      {known?.label ?? effort}
    </Badge>
  );
}

const DIAL_RADIUS = 14;
const DIAL_LENGTH = 2 * Math.PI * DIAL_RADIUS;

/** How full a run's context is, as a dial with the percentage in it; an empty dial when the run did not report it. */
export function ContextDial({ tokens, window }: { tokens: number; window: number }) {
  const known = window > 0 && tokens > 0;
  const percent = known ? Math.min(100, tokens / window * 100) : 0;
  const label = known ? `${Math.round(percent)}% of context used: ${tokens.toLocaleString()} of ${window.toLocaleString()} tokens` : 'Context use not reported';
  return (
    <span className="relative inline-flex size-8 shrink-0 items-center justify-center" role="img" aria-label={label} title={label}>
      <svg viewBox="0 0 32 32" className="absolute inset-0 -rotate-90" aria-hidden="true">
        <circle cx="16" cy="16" r={DIAL_RADIUS} fill="none" strokeWidth="3" className="stroke-border" />
        {known && (
          <circle
            cx="16" cy="16" r={DIAL_RADIUS} fill="none" strokeWidth="3" strokeLinecap="round"
            strokeDasharray={`${percent / 100 * DIAL_LENGTH} ${DIAL_LENGTH}`}
            className={DIAL_TONES[ctxBarColor(percent)]}
          />
        )}
      </svg>
      <span className="text-[10px] tabular-nums">{known ? Math.round(percent) : '–'}</span>
    </span>
  );
}

// The dial's line in the context bar's colours.
const DIAL_TONES: Record<string, string> = {
  'bg-red-500': 'stroke-red-500', 'bg-amber-500': 'stroke-amber-500', 'bg-emerald-500': 'stroke-emerald-500',
};
