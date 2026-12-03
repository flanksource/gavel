import type { ReactNode } from 'react';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { cleanup, fireEvent, render, screen, within } from '@testing-library/react';
import { afterEach, describe, expect, it, vi } from 'vitest';
import type { PromptCatalogEntry } from '@flanksource/clicky-ui/ai';
import { LifecycleList, lifecycleCustomized, lifecycleStepSummaries } from './LifecycleList';
import type { LifecycleView } from './lifecycleQueries';

vi.mock('@flanksource/clicky-ui/components', () => ({
  ListMenuItem: ({ children, onClick, 'aria-label': label }: { children: ReactNode; onClick: () => void; 'aria-label'?: string }) => (
    // oxlint-disable-next-line clicky-ui/prefer-clicky-components -- test mock for ListMenuItem.
    <button type="button" aria-label={label} onClick={onClick}>{children}</button>
  ),
}));

afterEach(() => { cleanup(); vi.unstubAllGlobals(); });

const PLAN_MODEL = 'claude-opus-5-5';
const RUN_MODEL = 'gpt-6.1-sol';
const STEP_MODEL = 'claude-haiku-5-5';

const catalog = [
  { id: 'todos.plan', effective: { model: PLAN_MODEL, effort: 'medium', modelSource: 'operation' } },
  { id: 'todos.run', effective: { model: RUN_MODEL, effort: 'high', modelSource: 'operation' } },
  { id: 'pr.fix', effective: { model: PLAN_MODEL, modelSource: 'operation' } },
] as PromptCatalogEntry[];

const todosView: LifecycleView = {
  path: '/work/acme/.gavel.yaml', revision: 'r1', source: {}, inherited: {},
  effective: {
    steps: [
      { name: 'run', prompt: 'todos.run' },
      { name: 'plan', prompt: 'todos.plan', spec: { model: STEP_MODEL, effort: 'low' } },
      { name: 'triage.new', prompt: 'todos.unknown' },
    ],
    order: ['plan', 'run'],
    disabled: ['run'],
  },
};
const prView: LifecycleView = {
  path: '/work/acme/.gavel.yaml', revision: 'r2', source: { disabled: ['fix'] }, inherited: {},
  effective: { steps: [{ name: 'fix', prompt: 'pr.fix' }] },
};

describe('lifecycleStepSummaries', () => {
  it("lists steps in run order with the step's own model, else its prompt's, and marks disabled steps", () => {
    expect(lifecycleStepSummaries(todosView.effective, catalog)).toEqual([
      { name: 'plan', prompt: 'todos.plan', model: STEP_MODEL, effort: 'low', disabled: false },
      { name: 'run', prompt: 'todos.run', model: RUN_MODEL, effort: 'high', disabled: true },
      { name: 'triage.new', prompt: 'todos.unknown', disabled: false },
    ]);
  });
});

describe('lifecycleCustomized', () => {
  it.each([
    ['an empty source', {}, false],
    ['an empty disabled list', { disabled: [] }, false],
    ['a disabled step', { disabled: ['fix'] }, true],
    ['a reorder', { order: ['run', 'plan'] }, true],
  ])('reads %s as customized=%s', (_case, source, expected) => {
    expect(lifecycleCustomized({ ...prView, source })).toBe(expected);
  });
});

describe('LifecycleList', () => {
  it('shows each lifecycle as a two-row item with step models and opens the one clicked', async () => {
    vi.stubGlobal('fetch', vi.fn(async (url: string) => {
      if (url.startsWith('/api/settings/prompts/catalog')) return Response.json(catalog);
      return Response.json(url.endsWith('kind=pr') ? prView : todosView);
    }));
    const onOpen = vi.fn();
    const client = new QueryClient({ defaultOptions: { queries: { retry: false } } });
    render(<QueryClientProvider client={client}><LifecycleList scopeQuery="project=acme" onOpen={onOpen} /></QueryClientProvider>);

    const todos = await screen.findByRole('button', { name: 'TODO lifecycle' });
    expect(await within(todos).findByText(STEP_MODEL)).toBeTruthy();
    expect(within(todos).getByText('3 steps')).toBeTruthy();
    expect(within(todos).queryByText('Customized')).toBeNull();
    const pr = screen.getByRole('button', { name: 'PR lifecycle' });
    expect(within(pr).getByText('Customized')).toBeTruthy();

    fireEvent.click(pr);
    expect(onOpen).toHaveBeenCalledWith('pr');
  });
});
