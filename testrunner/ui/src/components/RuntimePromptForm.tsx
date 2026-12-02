import { useEffect, useMemo, useState } from 'react';
import { Button } from '@flanksource/clicky-ui/components';
import { answerPrompt, type PromptSnapshot } from '@flanksource/clicky-ui/data';
import { useDensityValue, useOptionalTheme } from '@flanksource/clicky-ui/hooks';
import { PageForm, PageFrame } from '@flanksource/page-runtime/host';
import type { FrameMessage, JsonValue } from '@flanksource/page-runtime/schema';
import { answerFromFrameMessage, isJsonObject, type PromptAnswer } from '../runtimePrompt';

/** The runtime a prompt runs in when it names none: page-runtime's stock clicky-ui runtime. */
const DEFAULT_RUNTIME = 'clicky-ui';

/** GET {prompt API}/page-runtime?runtime=<selector>: where the frame loads from and what its pages may import. */
interface RuntimeContext {
  runtimeOrigin: string;
  runtime: string;
  dependencies: Record<string, string>;
}

type Answer = PromptAnswer;

/**
 * The same reference for as long as the value's JSON is unchanged. PageFrame
 * re-sends `data` and `theme` whenever their identity changes, and the frame
 * answers each with status/size messages that re-render the host, so a fresh
 * object per render loops forever and keeps remounting the page.
 */
function useStableJson<T>(value: T): T {
  const key = JSON.stringify(value);
  // eslint-disable-next-line react-hooks/exhaustive-deps -- keyed on the value's JSON by design
  return useMemo(() => value, [key]);
}

function frameErrorText(error: Extract<FrameMessage, { type: 'error' }>['error']): string {
  const { phase, file, line, message } = error;
  return `${phase} ${file}${line === undefined ? '' : `:${line}`}: ${message}`;
}

async function fetchRuntime(basePath: string, runtime: string): Promise<RuntimeContext> {
  const res = await fetch(`${basePath}/page-runtime?runtime=${encodeURIComponent(runtime)}`, { headers: { Accept: 'application/json' } });
  if (!res.ok) throw new Error(`page runtime "${runtime}": ${res.status} ${(await res.text()).trim()}`);
  return (await res.json()) as RuntimeContext;
}

function useRuntime(basePath: string, runtime: string): { context: RuntimeContext | null; error: string | null; setError: (error: string) => void } {
  const [context, setContext] = useState<RuntimeContext | null>(null);
  const [error, setError] = useState<string | null>(null);
  useEffect(() => {
    let cancelled = false;
    setContext(null);
    setError(null);
    fetchRuntime(basePath, runtime).then(
      next => !cancelled && setContext(next),
      (cause: unknown) => !cancelled && setError(cause instanceof Error ? cause.message : String(cause)),
    );
    return () => {
      cancelled = true;
    };
  }, [basePath, runtime]);
  return { context, error, setError };
}

export interface RuntimePromptFormProps {
  /** The pending prompt to answer; it names a `page`, a `runtime` or a schema with `x-clicky-extensions`. */
  prompt: PromptSnapshot;
  /** Base path the prompt API is mounted under (the page runtime is served at `{basePath}/page-runtime`). */
  basePath: string;
  onResolved?: (() => void) | undefined;
  /** False inside a dialog that already shows the prompt's title and description. */
  showHeader?: boolean | undefined;
}

/**
 * A pending prompt answered through the page runtime instead of clicky-ui's
 * PromptForm. Without a `page` the schema form runs in the runtime frame (so its
 * `x-clicky-extensions` compile there) beside gavel's own Submit/Cancel. With a
 * `page` that page replaces the form and answers itself through
 * `host.emit('submit', values)` / `host.emit('cancel')`. Answers go to the same
 * prompt API as PromptForm's, where they are validated against the schema.
 */
export function RuntimePromptForm({ prompt, basePath, onResolved, showHeader = true }: RuntimePromptFormProps) {
  const { context, error, setError } = useRuntime(basePath, prompt.runtime ?? DEFAULT_RUNTIME);
  const [busy, setBusy] = useState(false);

  const resolve = async (answer: Answer) => {
    setBusy(true);
    setError('');
    try {
      await answerPrompt(basePath, prompt.id, answer);
      onResolved?.();
    } catch (cause) {
      setError(cause instanceof Error ? cause.message : String(cause));
    } finally {
      setBusy(false);
    }
  };

  return (
    <div className="min-w-0 space-y-density-2" data-prompt-form={prompt.id} data-runtime-prompt="">
      {showHeader ? (
        <div>
          <div className="text-sm font-medium">{prompt.title}</div>
          {prompt.description ? <div className="text-xs text-muted-foreground">{prompt.description}</div> : null}
        </div>
      ) : null}
      {error ? <p role="alert" className="text-sm text-destructive">{error}</p> : null}
      {context === null
        ? error ? null : <p role="status" className="text-xs text-muted-foreground">Loading form runtime…</p>
        : prompt.page === undefined
          ? <SchemaRuntimeForm prompt={prompt} context={context} busy={busy} onAnswer={resolve} onError={setError} />
          : <PageRuntimeFrame prompt={prompt} page={prompt.page} context={context} onAnswer={resolve} onError={setError} />}
    </div>
  );
}

interface RuntimeFormParts {
  prompt: PromptSnapshot;
  context: RuntimeContext;
  onError: (message: string) => void;
}

function SchemaRuntimeForm({ prompt, context, busy, onAnswer, onError }: RuntimeFormParts & { busy: boolean; onAnswer: (answer: Answer) => void }) {
  const theme = useOptionalTheme()?.resolvedTheme ?? 'light';
  const density = useDensityValue();
  const [value, setValue] = useState<{ [key: string]: JsonValue }>(() => ({ ...(prompt.value as { [key: string]: JsonValue } | undefined) }));
  const frameTheme = useStableJson({ theme, density });
  const schema = useStableJson(prompt.schema as JsonValue);
  const manifest = useStableJson({ dependencies: context.dependencies });
  const files = useStableJson(prompt.files);
  return (
    <>
      <PageForm
        runtimeOrigin={context.runtimeOrigin}
        theme={frameTheme}
        schema={schema}
        value={value}
        onChange={next => (isJsonObject(next) ? setValue(next) : onError(`form value must be an object, got ${JSON.stringify(next)}`))}
        extensions={[]}
        manifest={manifest}
        {...(files ? { files } : {})}
        onError={(error: Error) => onError(error.message)}
        onMessage={message => message.type === 'error' && onError(frameErrorText(message.error))}
        className="w-full border-0"
      />
      <div className="flex items-center justify-end gap-2">
        <Button variant="ghost" disabled={busy} onClick={() => onAnswer({ cancelled: true })}>
          Cancel
        </Button>
        <Button disabled={busy} onClick={() => onAnswer({ values: value })}>
          Submit
        </Button>
      </div>
    </>
  );
}

function PageRuntimeFrame({ prompt, page, context, onAnswer, onError }: RuntimeFormParts & { page: string; onAnswer: (answer: Answer) => void }) {
  const theme = useOptionalTheme()?.resolvedTheme ?? 'light';
  const density = useDensityValue();
  const [height, setHeight] = useState<number>();
  const files = prompt.files;
  const frameTheme = useStableJson({ theme, density });
  const open = useStableJson({ page, manifest: { dependencies: context.dependencies }, files: files ?? {} });
  const data = useStableJson<JsonValue>({
    title: prompt.title,
    ...(prompt.description ? { description: prompt.description } : {}),
    schema: prompt.schema as JsonValue,
    ...(prompt.value ? { default: prompt.value as JsonValue } : {}),
  });
  if (!files || files[page] === undefined) {
    return <p role="alert" className="text-sm text-destructive">page {page} is not among the prompt's files</p>;
  }
  return (
    <PageFrame
      runtimeOrigin={context.runtimeOrigin}
      open={open}
      theme={frameTheme}
      data={data}
      onError={error => onError(error.message)}
      onMessage={message => {
        if (message.type === 'error') return onError(frameErrorText(message.error));
        if (message.type === 'size') return setHeight(message.height);
        try {
          const answer = answerFromFrameMessage(message);
          if (answer) onAnswer(answer);
        } catch (cause) {
          onError(cause instanceof Error ? cause.message : String(cause));
        }
      }}
      className="w-full border-0"
      {...(height === undefined ? {} : { style: { height } })}
    />
  );
}
