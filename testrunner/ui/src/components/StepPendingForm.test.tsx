import { afterEach, describe, expect, it, vi } from 'vitest';
import { cleanup, render, screen } from '@testing-library/react';
import type { PromptFormProps, PromptSnapshot } from '@flanksource/clicky-ui/data';
import { StepPendingForm } from './StepPendingForm';

// PromptForm's own behaviour (fields, Submit/Cancel, errors) is covered by
// clicky-ui's PromptForm spec; vitest here resolves the published clicky-ui, so
// this spec checks only how StepPendingForm finds the step's prompt and wires it.
const OWNER = 'run-2';
const STEP = 'approval';

const promptsOptions: unknown[] = [];
let pending: PromptSnapshot[] = [];
const formProps: PromptFormProps[] = [];
vi.mock('@flanksource/clicky-ui/data', () => ({
  usePrompts: (options: unknown) => {
    promptsOptions.push(options);
    return { prompts: pending, pending, status: 'connected' };
  },
  PromptForm: (props: PromptFormProps) => {
    formProps.push(props);
    return <div data-testid="prompt-form">{props.prompt.title}</div>;
  },
}));

// RuntimePromptForm loads page-runtime's frame; its own spec covers it, so here it
// only records that the step handed it a prompt.
vi.mock('./RuntimePromptForm', () => ({
  RuntimePromptForm: ({ prompt, basePath }: { prompt: PromptSnapshot; basePath: string }) => (
    <div data-testid="runtime-prompt-form" data-base-path={basePath}>{prompt.title}</div>
  ),
}));

const prompt = (id: string, title: string, overrides: Partial<PromptSnapshot> = {}): PromptSnapshot => ({
  id, title, state: 'pending', owner: OWNER, labels: { node: STEP }, schema: { type: 'object', properties: {} }, ...overrides,
});

afterEach(() => {
  cleanup();
  promptsOptions.length = 0;
  formProps.length = 0;
  pending = [];
});

describe('StepPendingForm', () => {
  it("subscribes to the run's pending prompts labelled with the step's node name", () => {
    render(<StepPendingForm node={{ name: STEP }} owner={OWNER} scope={{ runId: 'r9' }} />);
    expect(promptsOptions.at(-1)).toEqual({
      basePath: '/r9/api', owner: OWNER, labels: { node: STEP }, state: 'pending', enabled: true,
    });
  });

  it('renders an answerable form for each pending prompt of the step, on the run\'s prompt API', () => {
    pending = [prompt('p1', 'Purge staged activities?'), prompt('p2', 'Confirm reload')];
    render(<StepPendingForm node={{ name: STEP }} owner={OWNER} />);

    expect(screen.getAllByTestId('prompt-form').map((form) => form.textContent)).toEqual(['Purge staged activities?', 'Confirm reload']);
    expect(formProps.map((props) => ({ id: props.prompt.id, basePath: props.basePath, connectionApiBase: props.connectionApiBase, idPrefix: props.idPrefix })))
      .toEqual([
        { id: 'p1', basePath: '/api', connectionApiBase: '/api/v1', idPrefix: 'step-prompt-p1' },
        { id: 'p2', basePath: '/api', connectionApiBase: '/api/v1', idPrefix: 'step-prompt-p2' },
      ]);
    expect(formProps.every((props) => typeof props.lookupFetcher === 'function')).toBe(true);
  });

  it('renders a prompt with a page, a runtime or x-clicky-extensions in the runtime form, and the others in PromptForm', () => {
    const extensions = { type: 'object', properties: {}, 'x-clicky-extensions': [{ ref: 'ext/widget.tsx' }] } as PromptSnapshot['schema'];
    pending = [
      prompt('plain', 'Plain'),
      prompt('page', 'With a page', { page: 'pages/approve.tsx', files: { 'pages/approve.tsx': '' } }),
      prompt('runtime', 'With a runtime', { runtime: 'facet' }),
      prompt('ext', 'With extensions', { schema: extensions }),
    ];
    render(<StepPendingForm node={{ name: STEP }} owner={OWNER} scope={{ runId: 'r9' }} />);

    expect(screen.getAllByTestId('prompt-form').map((form) => form.textContent)).toEqual(['Plain']);
    const runtimeForms = screen.getAllByTestId('runtime-prompt-form');
    expect(runtimeForms.map((form) => form.textContent)).toEqual(['With a page', 'With a runtime', 'With extensions']);
    expect(runtimeForms.map((form) => form.getAttribute('data-base-path'))).toEqual(['/r9/api', '/r9/api', '/r9/api']);
  });

  it('says so when the step has no pending form', () => {
    render(<StepPendingForm node={{ name: STEP }} owner={OWNER} />);
    expect(screen.queryByText('No pending form for this step')).not.toBeNull();
    expect(screen.queryByTestId('prompt-form')).toBeNull();
  });

  it('does not subscribe for a run with no prompt owner, and says why no form shows', () => {
    render(<StepPendingForm node={{ name: STEP }} owner={undefined} />);
    expect(promptsOptions.at(-1)).toMatchObject({ enabled: false });
    expect(screen.queryByText('No pending form for this step: the run publishes no prompts')).not.toBeNull();
  });
});
