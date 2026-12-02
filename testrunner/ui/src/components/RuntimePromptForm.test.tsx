import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { act, cleanup, fireEvent, render, screen, waitFor } from '@testing-library/react';
import type { PromptSnapshot } from '@flanksource/clicky-ui/data';
import type { PageFormProps, PageFrameProps } from '@flanksource/page-runtime/host';
import { answerFromFrameMessage, usesPageRuntime } from '../runtimePrompt';
import { RuntimePromptForm } from './RuntimePromptForm';

// The frame itself (service worker, compiler, sandboxed iframe) is page-runtime's
// own concern; this spec covers what gavel adds: choosing the runtime, loading its
// origin, and turning the page's `emit` messages into answers.
const hostProps: { form: PageFormProps[]; frame: PageFrameProps[] } = { form: [], frame: [] };
vi.mock('@flanksource/page-runtime/host', () => ({
  PageForm: (props: PageFormProps) => {
    hostProps.form.push(props);
    return <div data-testid="page-form" />;
  },
  PageFrame: (props: PageFrameProps) => {
    hostProps.frame.push(props);
    return <div data-testid="page-frame" />;
  },
}));

const answerPrompt = vi.fn();
vi.mock('@flanksource/clicky-ui/data', () => ({
  answerPrompt: (...args: unknown[]) => answerPrompt(...args),
}));

const RUNTIME_ORIGIN = 'http://127.0.0.1:41999';
const DEPENDENCIES = { react: '19.2.0', '@flanksource/clicky-ui': '0.3.81' };
const BASE_PATH = '/api';
const PAGE = 'pages/approve.tsx';
const FILES = { [PAGE]: 'export default function Page() { return null }', 'ext/widget.tsx': 'export const widget = 1' };
const SCHEMA = { type: 'object', 'x-clicky-extensions': [{ ref: 'ext/widget.tsx' }], properties: { env: { type: 'string' } } };

const prompt = (overrides: Partial<PromptSnapshot> = {}): PromptSnapshot => ({
  id: 'p1', title: 'Approve the purge', description: 'Staged activities are deleted', state: 'pending',
  schema: SCHEMA as PromptSnapshot['schema'], ...overrides,
});

let fetchMock: ReturnType<typeof vi.fn>;
beforeEach(() => {
  fetchMock = vi.fn(async (url: string) => {
    const runtime = new URL(url, 'http://host').searchParams.get('runtime');
    return new Response(JSON.stringify({ runtimeOrigin: RUNTIME_ORIGIN, runtime, dependencies: DEPENDENCIES }), { status: 200 });
  });
  vi.stubGlobal('fetch', fetchMock);
  answerPrompt.mockResolvedValue(undefined);
});

afterEach(() => {
  cleanup();
  vi.unstubAllGlobals();
  answerPrompt.mockReset();
  hostProps.form.length = 0;
  hostProps.frame.length = 0;
});

const renderForm = (p: PromptSnapshot, basePath = BASE_PATH) => render(<RuntimePromptForm prompt={p} basePath={basePath} />);

describe('usesPageRuntime', () => {
  const cases: [string, Partial<PromptSnapshot>, boolean][] = [
    ['a plain schema prompt', { schema: { type: 'object', properties: {} } }, false],
    ['a prompt with a page', { page: PAGE, files: FILES }, true],
    ['a prompt with a runtime', { runtime: 'facet' }, true],
    ['a schema declaring x-clicky-extensions', { schema: SCHEMA as PromptSnapshot['schema'] }, true],
  ];
  it.each(cases)('%s -> %s', (_name, overrides, expected) => {
    expect(usesPageRuntime(prompt({ schema: { type: 'object', properties: {} }, ...overrides }))).toBe(expected);
  });
});

describe('answerFromFrameMessage', () => {
  const values = { env: 'staging', count: 3 };
  it('maps emit submit to the values answer', () => {
    expect(answerFromFrameMessage({ type: 'emit', event: 'submit', payload: values })).toEqual({ values });
  });
  it('maps emit cancel to a cancelled answer, ignoring its payload', () => {
    expect(answerFromFrameMessage({ type: 'emit', event: 'cancel', payload: null })).toEqual({ cancelled: true });
  });
  it.each([
    ['another emit event', { type: 'emit', event: 'change', payload: values }],
    ['a status message', { type: 'status', state: 'ready' }],
  ] as const)('ignores %s', (_name, message) => {
    expect(answerFromFrameMessage(message)).toBeUndefined();
  });
  it.each([
    ['null', null],
    ['an array', [1, 2]],
    ['a string', 'staging'],
  ])('rejects a submit payload that is %s, because answers are objects', (_name, payload) => {
    expect(() => answerFromFrameMessage({ type: 'emit', event: 'submit', payload })).toThrow(/submit payload must be an object/);
  });
});

describe('RuntimePromptForm without a page', () => {
  it('loads the stock clicky-ui runtime and renders the schema in PageForm with the prompt files', async () => {
    renderForm(prompt({ files: FILES, value: { env: 'prod' } }));
    await screen.findByTestId('page-form');
    expect(fetchMock.mock.calls.map(([url]) => url)).toEqual(['/api/page-runtime?runtime=clicky-ui']);
    const props = hostProps.form.at(-1)!;
    expect(props).toMatchObject({
      runtimeOrigin: RUNTIME_ORIGIN, schema: SCHEMA, value: { env: 'prod' }, files: FILES, manifest: { dependencies: DEPENDENCIES },
    });
    expect(hostProps.frame).toEqual([]);
  });

  it("requests the prompt's runtime selector, url-encoded, under the prompt API's base", async () => {
    renderForm(prompt({ runtime: 'facet@1.2.0' }), '/r9/api');
    await screen.findByTestId('page-form');
    expect(fetchMock.mock.calls.map(([url]) => url)).toEqual(['/r9/api/page-runtime?runtime=facet%401.2.0']);
  });

  it('submits the edited form value, and cancels with {cancelled: true}', async () => {
    renderForm(prompt());
    await screen.findByTestId('page-form');
    act(() => hostProps.form.at(-1)!.onChange({ env: 'staging' }));
    fireEvent.click(screen.getByRole('button', { name: 'Submit' }));
    await waitFor(() => expect(answerPrompt).toHaveBeenCalledWith(BASE_PATH, 'p1', { values: { env: 'staging' } }));

    fireEvent.click(screen.getByRole('button', { name: 'Cancel' }));
    await waitFor(() => expect(answerPrompt).toHaveBeenLastCalledWith(BASE_PATH, 'p1', { cancelled: true }));
  });

  it('shows the answer error instead of dropping it', async () => {
    answerPrompt.mockRejectedValue(new Error('env is required'));
    renderForm(prompt());
    await screen.findByTestId('page-form');
    fireEvent.click(screen.getByRole('button', { name: 'Submit' }));
    expect((await screen.findByRole('alert')).textContent).toContain('env is required');
  });

  it('shows a frame runtime error with its phase, file and line', async () => {
    renderForm(prompt());
    await screen.findByTestId('page-form');
    act(() => hostProps.form.at(-1)!.onMessage!({ type: 'error', error: { phase: 'compile', file: 'ext/widget.tsx', line: 4, message: 'unexpected token' } }));
    expect((await screen.findByRole('alert')).textContent).toContain('compile ext/widget.tsx:4: unexpected token');
  });

  it('reports a runtime endpoint failure rather than rendering without one', async () => {
    fetchMock.mockResolvedValue(new Response('unknown runtime "nope"', { status: 400 }));
    renderForm(prompt({ runtime: 'nope' }));
    expect((await screen.findByRole('alert')).textContent).toMatch(/page runtime "nope".*400.*unknown runtime "nope"/);
    expect(hostProps.form).toEqual([]);
  });
});

describe('RuntimePromptForm with a page', () => {
  const pagePrompt = () => prompt({ page: PAGE, files: FILES, runtime: 'facet', value: { env: 'prod' } });

  it('opens the page in PageFrame with the manifest, files and the prompt as data', async () => {
    renderForm(pagePrompt());
    await screen.findByTestId('page-frame');
    const props = hostProps.frame.at(-1)!;
    expect(props).toMatchObject({
      runtimeOrigin: RUNTIME_ORIGIN,
      open: { page: PAGE, manifest: { dependencies: DEPENDENCIES }, files: FILES },
      data: { title: 'Approve the purge', description: 'Staged activities are deleted', schema: SCHEMA, default: { env: 'prod' } },
    });
    expect(hostProps.form).toEqual([]);
    expect(fetchMock.mock.calls.map(([url]) => url)).toEqual(['/api/page-runtime?runtime=facet']);
  });

  it("answers the page's emitted submit with its values", async () => {
    renderForm(pagePrompt());
    await screen.findByTestId('page-frame');
    act(() => hostProps.frame.at(-1)!.onMessage!({ type: 'emit', event: 'submit', payload: { env: 'staging' } }));
    await waitFor(() => expect(answerPrompt).toHaveBeenCalledWith(BASE_PATH, 'p1', { values: { env: 'staging' } }));
  });

  it("cancels the prompt on the page's emitted cancel", async () => {
    renderForm(pagePrompt());
    await screen.findByTestId('page-frame');
    act(() => hostProps.frame.at(-1)!.onMessage!({ type: 'emit', event: 'cancel', payload: null }));
    await waitFor(() => expect(answerPrompt).toHaveBeenCalledWith(BASE_PATH, 'p1', { cancelled: true }));
  });

  it('shows a non-object submit payload as an error and answers nothing', async () => {
    renderForm(pagePrompt());
    await screen.findByTestId('page-frame');
    act(() => hostProps.frame.at(-1)!.onMessage!({ type: 'emit', event: 'submit', payload: 'staging' }));
    expect((await screen.findByRole('alert')).textContent).toContain('submit payload must be an object');
    expect(answerPrompt).not.toHaveBeenCalled();
  });

  it('shows a frame error and offers no Submit/Cancel buttons of its own', async () => {
    renderForm(pagePrompt());
    await screen.findByTestId('page-frame');
    act(() => hostProps.frame.at(-1)!.onError(new Error('bridge closed')));
    expect((await screen.findByRole('alert')).textContent).toContain('bridge closed');
    expect(screen.queryByRole('button', { name: 'Submit' })).toBeNull();
  });

  it('fails fast when the page is not among the prompt files', async () => {
    renderForm(prompt({ page: PAGE, files: { 'other.tsx': '' } }));
    expect((await screen.findByRole('alert')).textContent).toContain(`page ${PAGE} is not among the prompt's files`);
    expect(hostProps.frame).toEqual([]);
  });
});

// PageFrame re-sends data/theme whenever their identity changes, and the frame
// answers each with messages that re-render the host: a fresh object per
// render loops forever and remounts the page, losing its state and its submit.
describe('RuntimePromptForm frame props across re-renders', () => {
  const VALUE = { count: 2 };

  it('keeps the page frame open/data/theme references for an equal prompt', async () => {
    const view = render(<RuntimePromptForm prompt={prompt({ page: PAGE, files: { ...FILES }, value: { ...VALUE } })} basePath={BASE_PATH} />);
    await screen.findByTestId('page-frame');
    view.rerender(<RuntimePromptForm prompt={prompt({ page: PAGE, files: { ...FILES }, value: { ...VALUE } })} basePath={BASE_PATH} />);
    const [first, last] = [hostProps.frame[0]!, hostProps.frame.at(-1)!];
    expect(hostProps.frame.length).toBeGreaterThan(1);
    expect([last.open, last.data, last.theme]).toEqual([first.open, first.data, first.theme]);
    expect(last.open).toBe(first.open);
    expect(last.data).toBe(first.data);
    expect(last.theme).toBe(first.theme);
  });

  it('keeps the schema form schema/manifest/files/theme references for an equal prompt', async () => {
    const view = render(<RuntimePromptForm prompt={prompt({ files: { ...FILES } })} basePath={BASE_PATH} />);
    await screen.findByTestId('page-form');
    view.rerender(<RuntimePromptForm prompt={prompt({ files: { ...FILES } })} basePath={BASE_PATH} />);
    const [first, last] = [hostProps.form[0]!, hostProps.form.at(-1)!];
    expect(hostProps.form.length).toBeGreaterThan(1);
    expect(last.schema).toBe(first.schema);
    expect(last.manifest).toBe(first.manifest);
    expect(last.files).toBe(first.files);
    expect(last.theme).toBe(first.theme);
  });

  it('hands the frame new data when the prompt content changes', async () => {
    const view = render(<RuntimePromptForm prompt={prompt({ page: PAGE, files: FILES, value: VALUE })} basePath={BASE_PATH} />);
    await screen.findByTestId('page-frame');
    view.rerender(<RuntimePromptForm prompt={prompt({ page: PAGE, files: FILES, value: { count: VALUE.count + 1 } })} basePath={BASE_PATH} />);
    expect(hostProps.frame.at(-1)!.data).toEqual(expect.objectContaining({ default: { count: VALUE.count + 1 } }));
  });
});
