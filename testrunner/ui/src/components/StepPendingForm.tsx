import { useMemo } from 'react';
import { PromptForm, usePrompts, type Test } from '@flanksource/clicky-ui/data';
import { connectionLookupFetcher, connectionsBase, promptsBase } from '../prompts';
import { usesPageRuntime } from '../runtimePrompt';
import { RuntimePromptForm } from './RuntimePromptForm';

export interface StepPendingFormProps {
  /** The fixture step waiting on its form; gavel labels the step's prompt `node` with this name. */
  node: Pick<Test, 'name' | 'task_id'>;
  /** The run's prompt owner (metadata.prompt_owner). */
  owner: string | undefined;
  scope?: { runId?: string };
}

/**
 * The form a waiting fixture step (a `params:` or `form` step) asks, answerable
 * in the step's detail panel. It is the same pending prompt the header's
 * PromptIndicator lists, so answering here resolves it there too. A prompt with
 * a `page`, a `runtime` or `x-clicky-extensions` runs in the page runtime
 * (RuntimePromptForm); any other renders clicky-ui's PromptForm.
 */
export function StepPendingForm({ node, owner, scope = {} }: StepPendingFormProps) {
  const lookupFetcher = useMemo(() => connectionLookupFetcher(scope), [scope.runId]);
  const basePath = promptsBase(scope);
  const labels: Record<string, string> = node.task_id ? { task_id: node.task_id } : { node: node.name };
  const { pending } = usePrompts({ basePath, owner, labels, state: 'pending', enabled: !!owner });
  if (!owner) return <p className="text-xs text-muted-foreground">No pending form for this step: the run publishes no prompts</p>;
  if (pending.length === 0) return <p className="text-xs text-muted-foreground">No pending form for this step</p>;
  return (
    <div className="space-y-density-3">
      {pending.map(prompt => usesPageRuntime(prompt) ? (
        <RuntimePromptForm key={prompt.id} prompt={prompt} basePath={basePath} />
      ) : (
        <PromptForm
          key={prompt.id}
          prompt={prompt}
          basePath={basePath}
          lookupFetcher={lookupFetcher}
          connectionApiBase={connectionsBase(scope)}
          idPrefix={`step-prompt-${prompt.id}`}
        />
      ))}
    </div>
  );
}
