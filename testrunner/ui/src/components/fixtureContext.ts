import type { TestOutcome } from '@flanksource/clicky-ui/data';
import { createContext, useEffect, useState } from 'react';
import type { JsonSchemaObject } from '@flanksource/clicky-ui/components';
import type { StepResult } from '../fixtureEditors';
import type { OptionsRequest, PickerOption } from '../fixturePickers';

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
  loadOptions?: (request: OptionsRequest) => Promise<PickerOption[]>;
  /** Told whether the text on screen is not a step, and so is not in the document. */
  onInvalidStep?: (invalid: boolean) => void;
}
export const FixtureEditorContext = createContext<FixtureEditorHost>({ results: [] });

/** The document being edited, and the step its fields belong to. */
export const DocumentContext = createContext<Values>({});
export const StepContext = createContext<{ step: Values; kind: string }>({ step: {}, kind: '' });

/** One of a form's tabs, with how many of its fields are set. */
export interface HostedTab {
  id: string;
  label: string;
  count?: number;
  /** What the tab's result came to, drawn as its icon. */
  outcome?: TestOutcome;
  /** The tab to show until one is picked, where that is not the first. */
  initial?: boolean;
}

/** The tab shown: the one picked, else the one to start on. */
export const shownTab = <T extends { id: string; initial?: boolean }>(tabs: readonly T[], picked: string): T | undefined =>
  tabs.find(tab => tab.id === picked) ?? tabs.find(tab => tab.initial) ?? tabs[0];

/** A page that shows the outermost form's tabs in a bar of its own, beside others, and a step's breadcrumbs above it. */
export interface TabHost {
  /** The tabs the form has now, or null when there is no form to show. */
  report: (tabs: HostedTab[] | null) => void;
  picked: string;
  pick: (id: string) => void;
  crumbs: HTMLElement | null;
}
export const TabHostContext = createContext<TabHost | null>(null);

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
