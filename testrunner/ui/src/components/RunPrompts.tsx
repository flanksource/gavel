import { useMemo } from 'react';
import { PromptIndicator, type PromptFormRenderer } from '@flanksource/clicky-ui/data';
import { connectionLookupFetcher, connectionsBase, promptsBase } from '../prompts';
import { usesPageRuntime } from '../runtimePrompt';
import { RuntimePromptForm } from './RuntimePromptForm';

export interface RunPromptsProps {
  /** The run's prompt owner (metadata.prompt_owner); nothing shows without one. */
  owner?: string | undefined;
  scope?: { runId?: string };
}

/** A prompt that names a `page`, a `runtime` or schema extensions answers in the page runtime, not PromptForm. */
const runtimeForm: PromptFormRenderer = ({ prompt, basePath, onResolved }) =>
  usesPageRuntime(prompt) ? <RuntimePromptForm prompt={prompt} basePath={basePath} onResolved={onResolved} showHeader={false} /> : null;

/**
 * The run's fixture forms as one header indicator: "N pending" opens a panel
 * listing them, and a pending form opens in a dialog, where Submit answers with
 * the values and Cancel answers `{cancelled: true}`. A `format: connection`
 * field resolves against the server's connection catalog, where its picker
 * can also create one inline; an `x-query` field against its step's lookup. Each form's dialog
 * opens on its own when the form becomes pending, so a run paused at a
 * `params:` or `form` step asks without a click. A form with a custom `page`,
 * a `runtime` or schema extensions renders in the page runtime instead.
 */
export function RunPrompts({ owner, scope = {} }: RunPromptsProps) {
  const lookupFetcher = useMemo(() => connectionLookupFetcher(scope), [scope.runId]);
  if (!owner) return null;
  return (
    <PromptIndicator
      basePath={promptsBase(scope)}
      owner={owner}
      lookupFetcher={lookupFetcher}
      connectionApiBase={connectionsBase(scope)}
      renderForm={runtimeForm}
      autoOpen
    />
  );
}
