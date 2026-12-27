import type { JsonSchemaObject } from '@flanksource/clicky-ui/components';

type Values = Record<string, unknown>;
const asValues = (value: unknown): Values => (value !== null && typeof value === 'object' && !Array.isArray(value) ? value as Values : {});

interface Rule { properties?: Record<string, { const?: unknown }>; if?: { required?: string[]; properties?: Record<string, { const?: unknown }> }; then?: Values; else?: Values }

/** The fields a step's schema rules out for the value it has, such as a commit's files on a push. */
export function ruledOut(schema: JsonSchemaObject, value: Values): string[] {
  return ((schema.allOf ?? []) as Rule[]).flatMap(rule => {
    // One that can only be off is nothing to choose.
    if (!rule.if) return Object.entries(rule.properties ?? {}).filter(([, only]) => only.const === false).map(([key]) => key);
    const holds = (rule.if.required ?? []).every(key => value[key] !== undefined)
      && Object.entries(rule.if.properties ?? {}).every(([key, wanted]) => value[key] === undefined || value[key] === wanted.const);
    return Object.entries(asValues((holds ? rule.then : rule.else)?.properties)).filter(([, allowed]) => allowed === false).map(([key]) => key);
  });
}

export type UrlSource = 'link' | 'step' | 'param' | 'cel';
export interface UrlChoice { label: string; cel: string }

/** The run's parameters a pull request's URL can come from: text ones, and the text inside those that hold several values. */
export function paramUrls(document: Values): UrlChoice[] {
  const read = (schema: unknown, path: string, depth: number): UrlChoice[] => Object.entries(asValues(asValues(schema).properties)).flatMap(([name, property]) => {
    const at = `${path}.${name}`;
    if (depth > 0 && asValues(property).properties) return read(property, at, depth - 1);
    return asValues(property).type === 'string' ? [{ label: at.replace('params.', ''), cel: at }] : [];
  });
  return read(document.params, 'params', 1);
}

/** The pull request steps before this one, whose result names their pull request. */
export function stepUrls(document: Values, step: Values): UrlChoice[] {
  const steps = (Array.isArray(document.steps) ? document.steps : []).map(asValues);
  const at = steps.findIndex(other => other === step || (step.id !== undefined && other.id === step.id));
  return steps.slice(0, at < 0 ? steps.length : at).filter(other => other.kind === 'pull_request' && other.action !== 'commit' && typeof other.id === 'string')
    .map(other => ({ label: String(other.name ?? other.id), cel: `${String(other.id)}.pr.url` }));
}

/** Where a url comes from. */
export function urlSource(value: unknown, params: readonly UrlChoice[], steps: readonly UrlChoice[]): UrlSource {
  const cel = asValues(value).$cel;
  if (cel === undefined) return 'link';
  if (params.some(choice => choice.cel === cel)) return 'param';
  return steps.some(choice => choice.cel === cel) ? 'step' : 'cel';
}
