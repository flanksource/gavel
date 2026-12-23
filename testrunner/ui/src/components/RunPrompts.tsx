import { useMemo } from 'react';
import { PromptForm, PromptIndicator, type PromptFormRenderer } from '@flanksource/clicky-ui/data';
import { connectionLookupFetcher, connectionsBase, promptsBase } from '../prompts';
import { usesPageRuntime } from '../runtimePrompt';
import { ReusableAnswers } from './ReusableAnswers';
import { RuntimePromptForm } from './RuntimePromptForm';

export interface RunPromptsProps {
  /** The run's prompt owner (metadata.prompt_owner); nothing shows without one. */
  owner?: string | undefined;
  scope?: { runId?: string };
}

/**
 * The run's fixture forms as one header indicator: "N pending" opens a panel
 * listing them, and a pending form opens in a dialog, where Submit answers with
 * the values and Cancel answers `{cancelled: true}`. A `format: connection`
 * field resolves against the server's connection catalog, where its picker
 * can also create one inline; an `x-query` field against its step's lookup. Each form's dialog
 * opens on its own when the form becomes pending, so a run paused at a
 * `params:` or `form` step asks without a click. A form with a custom `page`,
 * a `runtime` or schema extensions renders in the page runtime instead. Either
 * can start from the values an earlier run answered it with (ReusableAnswers).
 */
export function RunPrompts({ owner, scope = {} }: RunPromptsProps) {
  const lookupFetcher = useMemo(() => connectionLookupFetcher(scope), [scope.runId]);
  const connectionApiBase = connectionsBase(scope);
  // The dialog shows the title and description, so the forms leave theirs out.
  const renderForm: PromptFormRenderer = ({ prompt: asked, basePath, onResolved }) => (
    <ReusableAnswers key={asked.id} prompt={asked} basePath={basePath}>
      {prompt => usesPageRuntime(prompt) ? (
        <RuntimePromptForm prompt={prompt} basePath={basePath} onResolved={onResolved} showHeader={false} />
      ) : (
        <PromptForm
          prompt={prompt}
          basePath={basePath}
          onResolved={onResolved}
          lookupFetcher={lookupFetcher}
          connectionApiBase={connectionApiBase}
          frame={({ form, actions }) => (
            <div className="space-y-density-3">
              {form}
              <div className="sticky -bottom-4 -mb-4 border-t border-border bg-background pb-4 pt-2">{actions}</div>
            </div>
          )}
        />
      )}
    </ReusableAnswers>
  );
  if (!owner) return null;
  return (
    <PromptIndicator
      basePath={promptsBase(scope)}
      owner={owner}
      lookupFetcher={lookupFetcher}
      connectionApiBase={connectionApiBase}
      renderForm={renderForm}
      autoOpen
    />
  );
}
