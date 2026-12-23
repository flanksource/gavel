import type { PromptSnapshot } from '@flanksource/clicky-ui/data';

/** One distinct set of values an earlier run answered a form with (testui.FormAnswers). */
export interface FormAnswers {
  runId: string;
  started: string;
  values: Record<string, unknown>;
}

type Property = { title?: string; format?: string; writeOnly?: boolean };
type Branch = { properties?: Record<string, Property>; then?: Branch; else?: Branch; allOf?: Branch[] };

/** Every property the prompt's schema declares, those of its `allOf` if/then/else branches included. */
function declaredProperties(schema: PromptSnapshot['schema']): Record<string, Property> {
  const collect = (branch: Branch | undefined): Record<string, Property> => branch === undefined ? {} : Object.assign(
    {}, ...(branch.allOf ?? []).map(collect), collect(branch.then), collect(branch.else), branch.properties);
  return collect(schema as Branch);
}

/**
 * Fetches the values earlier runs answered a fixture form with, newest first.
 * A prompt without `file` and `step` labels is not a fixture form and has none.
 */
export async function fetchFormHistory({ prompt, basePath, signal }: { prompt: PromptSnapshot; basePath: string; signal?: AbortSignal }): Promise<FormAnswers[]> {
  const { file, step } = prompt.labels ?? {};
  if (!file || !step) return [];
  const res = await fetch(`${basePath}/form-history?${new URLSearchParams({ file, step })}`, signal ? { signal } : {});
  if (!res.ok) throw new Error(`${res.status} ${(await res.text()).trim()}`);
  return (await res.json()) as FormAnswers[];
}

/**
 * The prompt starting from an earlier run's values: they replace the prompt's
 * own, except for properties the form has since dropped. A property the earlier
 * run left out keeps the prompt's value.
 */
export function withAnswers(prompt: PromptSnapshot, answers: FormAnswers): PromptSnapshot {
  const declared = declaredProperties(prompt.schema);
  const kept = Object.entries(answers.values).filter(([key]) => key in declared);
  return { ...prompt, value: { ...prompt.value, ...Object.fromEntries(kept) } };
}

const LABEL_VALUES = 4;

function valueText(value: unknown): string {
  if (Array.isArray(value)) return value.map(valueText).join('+');
  return typeof value === 'object' && value !== null ? JSON.stringify(value) : String(value);
}

/**
 * Names each set by its run's start and the values that tell it apart from the
 * others; a lone set by its first values. Secrets are never spelled out.
 */
export function answerLabels(prompt: PromptSnapshot, history: FormAnswers[]): string[] {
  const properties = declaredProperties(prompt.schema);
  const filled = (value: unknown) => value !== undefined && value !== null && value !== '' && !(Array.isArray(value) && value.length === 0);
  const visible = Object.keys(properties).filter(key => properties[key]?.format !== 'password' && !properties[key]?.writeOnly);
  const differing = visible.filter(key => new Set(history.map(({ values }) => JSON.stringify(values[key]))).size > 1);
  const keys = differing.length > 0 ? differing : visible;
  return history.map(({ started, values }) => {
    const at = new Date(started).toLocaleString(undefined, { month: 'short', day: 'numeric', hour: '2-digit', minute: '2-digit' });
    const shown = keys.filter(key => filled(values[key])).slice(0, LABEL_VALUES).map(key => `${properties[key]?.title ?? key}: ${valueText(values[key])}`);
    return [at, ...shown].join(' · ');
  });
}
