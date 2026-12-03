import { queryOptions } from '@tanstack/react-query';

export const LIFECYCLE_KINDS = ['todos', 'pr'] as const;
export type LifecycleKind = (typeof LIFECYCLE_KINDS)[number];
export const LIFECYCLE_TITLES: Record<LifecycleKind, string> = { todos: 'TODO lifecycle', pr: 'PR lifecycle' };

export interface LifecycleStep { name: string; prompt: string; spec?: Record<string, unknown> | null; [key: string]: unknown }
export interface LifecycleDefinition { name?: string; subject?: Record<string, string>; steps?: LifecycleStep[]; order?: string[]; disabled?: string[]; file?: string }
/** GET /api/settings/lifecycles: a scope's lifecycle, as written and as resolved. */
export interface LifecycleView {
  path: string;
  revision: string;
  source: LifecycleDefinition;
  fileSource?: LifecycleDefinition;
  inherited: LifecycleDefinition;
  effective: LifecycleDefinition;
}

export function isLifecycleKind(value: string): value is LifecycleKind {
  return (LIFECYCLE_KINDS as readonly string[]).includes(value);
}

export const lifecycleUrl = (scopeQuery: string, kind: LifecycleKind) => `/api/settings/lifecycles?${scopeQuery}&kind=${kind}`;

export async function lifecycleRequest(url: string, method = 'GET', body?: unknown): Promise<LifecycleView> {
  const response = await fetch(url, { method, headers: { 'Content-Type': 'application/json' }, ...(body ? { body: JSON.stringify(body) } : {}) });
  if (!response.ok) throw new Error(await response.text());
  return response.json() as Promise<LifecycleView>;
}

export function lifecycleViewQuery(scopeQuery: string, kind: LifecycleKind) {
  return queryOptions({
    queryKey: ['lifecycles', scopeQuery, kind] as const,
    queryFn: () => lifecycleRequest(lifecycleUrl(scopeQuery, kind)),
  });
}
