import type { JsonSchemaObject } from '@flanksource/clicky-ui/components';

type Values = Record<string, unknown>;

/** One value a field can take (Go testui.FixtureEditOption). */
export interface PickerOption {
  value: string;
  label: string;
  description?: string;
  tree?: string[];
  schema?: JsonSchemaObject;
}

export interface OptionsRequest { field: string; step: Values; env: Record<string, string> }

const listOf = (value: unknown): Values[] => (Array.isArray(value) ? value.filter((item): item is Values => item !== null && typeof item === 'object') : []);
const named = (values: unknown[], description?: string): PickerOption[] => [...new Set(values.filter((value): value is string => typeof value === 'string' && value !== ''))].map(value => ({ value, label: value, ...(description ? { description } : {}) }));

// What names the folder a test or lint step runs in.
const DIRECTORY = ['cwd', 'work-dir'];

/** Which list a field is picked from, by kind of step and field. One with options reads them from the document itself. */
export const PICKERS: Record<string, { source: string; hint: string; needs: string[]; options?: (document: Values) => PickerOption[] }> = {
  'hook.kind': { source: 'hook-kinds', hint: 'Choose a hook', needs: [] },
  'hook.name': { source: 'hook-names', hint: 'Same as kind', needs: [], options: document => named(listOf(document.hooks).map(hook => hook.name ?? hook.kind), 'Declared by this file') },
  'hook.kinds': { source: 'step-kinds', hint: 'Every kind', needs: [] },
  'hook.steps': { source: 'steps', hint: 'Every step', needs: [], options: document => listOf(document.steps).flatMap(step => named([step.id], typeof step.name === 'string' ? step.name : undefined)) },
  since: { source: 'refs', hint: 'main, HEAD or a commit', needs: DIRECTORY },
  'test.tags': { source: 'build-tags', hint: 'Add a build tag', needs: ['paths', 'framework', ...DIRECTORY] },
  'test.paths': { source: 'packages', hint: 'Every package', needs: ['framework', ...DIRECTORY] },
  'test.focus': { source: 'tests', hint: 'Add a test…', needs: ['paths', 'framework', ...DIRECTORY] },
  'lint.files': { source: 'root-files', hint: 'Every file', needs: DIRECTORY },
  'playwright.file': { source: 'files', hint: 'e2e/login.spec.ts', needs: ['kind'] },
  'facet.template': { source: 'files', hint: 'reports/Report.tsx', needs: ['kind'] },
  'telltale.agent': { source: 'agents', hint: 'Choose an agent', needs: ['server', 'token'] },
  'telltale.operation': { source: 'operations', hint: 'Choose an operation', needs: ['server', 'token', 'agent'] },
  'telltale.capture': { source: 'captures', hint: 'Choose a trace', needs: [] },
};

/** The parts of the step, and the variable, that a list depends on. */
export function needsOf({ source, step, kind, document }: { source: string; step: Values; kind: string; document: Values }): Omit<OptionsRequest, 'field'> {
  const needs = Object.values(PICKERS).find(picker => picker.source === source)?.needs ?? [];
  const held: Values = { ...step, kind };
  const url = (document.env as Values | undefined)?.TELLTALE_URL;
  return {
    step: Object.fromEntries(needs.filter(key => held[key] !== undefined).map(key => [key, held[key]])),
    env: needs.includes('server') && typeof url === 'string' ? { TELLTALE_URL: url } : {},
  };
}
