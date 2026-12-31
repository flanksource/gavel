import { UiLinkExternal } from '@flanksource/clicky-ui/icons';
import { aiFacts, resourceFacts } from '../usage';
import type { AIUsage, JobUsage } from '../types';

/** What a job or a run uses, in a line that wraps. Renders nothing while nothing is known. */
export function UseFacts({ usage, ai, className = '' }: { usage?: JobUsage | undefined; ai?: AIUsage[] | undefined; className?: string }) {
  const facts = [...resourceFacts(usage), ...aiFacts(ai)];
  if (!facts.length) return null;
  return (
    <span className={`inline-flex min-w-0 flex-wrap items-center gap-x-2 gap-y-0.5 text-xs tabular-nums text-muted-foreground ${className}`}>
      {facts.map(fact => <span key={fact.text} title={fact.title} className="min-w-0 break-words">{fact.text}</span>)}
    </span>
  );
}

/** The page of a job on its builder's dashboard, which has the recording of what it does. */
export function TraceLink({ url, what }: { url: string; what: string }) {
  return (
    <a
      href={url}
      target="_blank"
      rel="noopener noreferrer"
      aria-label={`Trace of ${what}, on the builder's dashboard`}
      title="Its processes, CPU and memory over time, on the builder's dashboard"
      className="inline-flex shrink-0 items-center gap-1 text-xs text-primary hover:underline"
    >
      <UiLinkExternal />
      Trace
    </a>
  );
}
