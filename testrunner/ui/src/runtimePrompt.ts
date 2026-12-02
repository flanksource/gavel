import type { PromptSnapshot } from '@flanksource/clicky-ui/data';
import type { FrameMessage, JsonValue } from '@flanksource/page-runtime/schema';

/** What resolves a prompt: the form's values, or a cancellation (the prompt API's answer body). */
export type PromptAnswer = { values: Record<string, unknown> } | { cancelled: true };

/**
 * Whether a prompt needs the page runtime: it names a page or a runtime, or
 * its schema declares `x-clicky-extensions` (runtime-compiled widgets and
 * layouts the plain JsonSchemaForm cannot run).
 */
export function usesPageRuntime(prompt: PromptSnapshot): boolean {
  return prompt.page !== undefined || prompt.runtime !== undefined || prompt.schema['x-clicky-extensions'] !== undefined;
}

export const isJsonObject = (value: JsonValue): value is { [key: string]: JsonValue } =>
  value !== null && typeof value === 'object' && !Array.isArray(value);

/**
 * The answer a page's message resolves its prompt with: `emit('submit', values)`
 * answers with the values, `emit('cancel')` cancels. Any other message is not an
 * answer (undefined). A submit payload that is not an object is the page's bug,
 * and throws rather than being coerced.
 */
export function answerFromFrameMessage(message: FrameMessage): PromptAnswer | undefined {
  if (message.type !== 'emit') return undefined;
  if (message.event === 'cancel') return { cancelled: true };
  if (message.event !== 'submit') return undefined;
  if (!isJsonObject(message.payload)) throw new Error(`submit payload must be an object of form values, got ${JSON.stringify(message.payload)}`);
  return { values: message.payload };
}
