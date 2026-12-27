import { createContext, useEffect, useState } from 'react';
import type { JsonSchemaObject } from '@flanksource/clicky-ui/components';
import type { StepResult } from '../fixtureEditors';

type Values = Record<string, unknown>;

export interface CelResponse {
  results: { index: number; value?: unknown; type?: string; error?: string }[];
  error?: string;
}

/** A library prompt an ai step can name (Go testui.FixtureEditPrompt). */
export interface LibraryPrompt {
  name: string;
  title?: string;
  description?: string;
  source?: string;
  input_schema?: JsonSchemaObject;
  output_schema?: JsonSchemaObject;
}

/** Captain's models and runtimes, as its runtime bar reads them. */
export interface RuntimeCatalog {
  models: unknown[];
  families: unknown[];
}

/** What the fixture editor's page offers its form: CEL on gavel's own engine, the last run's results to try it on, and what an ai step can run. */
export interface FixtureEditorHost {
  evaluateCel?: (cel: string, rows: unknown[]) => Promise<CelResponse>;
  results: readonly StepResult[];
  loadPrompts?: () => Promise<LibraryPrompt[]>;
  loadRuntimes?: () => Promise<RuntimeCatalog>;
}
export const FixtureEditorContext = createContext<FixtureEditorHost>({ results: [] });

/** The document being edited, and the step its fields belong to. */
export const DocumentContext = createContext<Values>({});
export const StepContext = createContext<{ step: Values; kind: string }>({ step: {}, kind: '' });

/** What load gives, once it is wanted. */
export function useLoaded<T>(load: (() => Promise<T>) | undefined): { data?: T; error?: string } {
  const [state, setState] = useState<{ data?: T; error?: string }>({});
  useEffect(() => {
    if (!load) return;
    let live = true;
    load().then(data => { if (live) setState({ data }); }, (cause: unknown) => { if (live) setState({ error: cause instanceof Error ? cause.message : String(cause) }); });
    return () => { live = false; };
  }, [load]);
  return state;
}
