import { afterEach, beforeAll, beforeEach, describe, expect, it, vi } from 'vitest';
import { act, cleanup, fireEvent, render, screen, waitFor, within } from '@testing-library/react';
import { App } from './App';
import type { FixtureEditDocument } from './fixture-edit';
import type { Test } from './types';

vi.mock('monaco-editor/esm/vs/editor/editor.worker?worker&inline', () => ({ default: class {} }));
vi.mock('monaco-editor/esm/vs/language/json/json.worker?worker&inline', () => ({ default: class {} }));
vi.mock('./monacoStyles', () => ({ installMonacoStyles: () => {} }));
vi.mock('@flanksource/clicky-ui/monaco', async () => {
  const { structuredForm } = await import('./EditTab.test-form');
  return { MonacoProvider: ({ children }: { children: React.ReactNode }) => children, DocumentRichEditor: () => null, DocumentForm: structuredForm,
    MonacoEditor: ({ value, onChange }: { value: string; onChange: (text: string) => void }) => <textarea aria-label="Step YAML" value={value} onChange={event => onChange(event.target.value)} /> };
});
vi.mock('./components/FixtureSource', () => ({
  FixtureSource: ({ value, onChange, reveal, diagnostics }: {
    value: string; onChange: (value: string) => void; reveal: { line: number } | null; diagnostics: { line?: number }[];
  }) => (
    <textarea aria-label="Source text" value={value} onChange={e => onChange(e.target.value)}
      data-line={reveal?.line ?? ''} data-marks={diagnostics.map(d => d.line).join(',')} />
  ),
}));

class FakeEventSource {
  static CLOSED = 2;
  readyState = 1;
  onerror = null;
  addEventListener() {}
  removeEventListener() {}
  close() {}
}

// JSON fixtures, so the form's stand-in can read and write them without a YAML parser.
const text = (name: string) => JSON.stringify({ kind: 'Fixture', steps: [{ id: 'one', name: `${name} one`, exec: 'echo 1' }, { id: 'two', name: `${name} two`, exec: 'echo 2' }] });
const A = 'a.fixture.json';
const B = 'b.fixture.json';
const fixture = (rel: string, over: Partial<FixtureEditDocument> = {}): FixtureEditDocument => ({
  path: `/w/${rel}`, rel, root: '/w', format: 'json', size: 1, mod_time: 't1', content: text(rel[0]!),
  steps: [
    { id: 'one', name: `${rel[0]} one`, type: 'test', kind: 'exec', line: 3, depth: 0 },
    { id: 'two', name: `${rel[0]} two`, type: 'test', kind: 'exec', line: 6, depth: 0 },
  ],
  ...over,
});
const field = (title: string) => ({ type: 'string', title });
const schema = {
  document: { type: 'object', properties: { steps: { type: 'array', items: { oneOf: [{ type: 'object', title: 'exec', properties: { kind: { const: 'exec' }, id: field('ID'), name: field('Name'), exec: field('Exec') } }] } } } },
};

type Handler = (body: Record<string, unknown>) => Response | Promise<Response>;
const json = (value: unknown, status = 200) => new Response(JSON.stringify(value), { status });

function serve(routes: Record<string, Handler> = {}, tests: Test[] = []) {
  const files = new Map([A, B].map(rel => [`/w/${rel}`, fixture(rel)]));
  const calls: { key: string; body: Record<string, unknown> }[] = [];
  const defaults: Record<string, Handler> = {
    'GET /api/tests': () => json({
      status: { running: false }, tests,
      metadata: { sequence: 1, kind: 'initial', started: '2026-01-01T00:00:00Z', ended: '2026-01-01T00:00:01Z' },
    }),
    'GET /api/fixtures': () => json({ roots: [{ path: '/w', dir: true }], files: [...files.values()] }),
    'GET /api/fixtures/schema': () => json(schema),
    'GET /api/fixtures/file': body => json(files.get(body.path as string)),
    // The unsaved text's steps are ten lines further down than the saved file's.
    'POST /api/fixtures/check': body => json({ steps: files.get(body.path as string)!.steps!.map(s => ({ ...s, line: s.line! + 10 })) }),
    'PUT /api/fixtures/file': body => {
      const saved = { ...files.get(body.path as string)!, content: body.content as string, mod_time: 't2' };
      files.set(saved.path, saved);
      return json(saved);
    },
    'POST /api/rerun': () => json({ status: 'accepted' }, 202),
  };
  vi.stubGlobal('fetch', vi.fn(async (url: string, init?: RequestInit) => {
    const [path, query = ''] = url.split('?');
    const key = `${init?.method ?? 'GET'} ${path}`;
    const body = init?.body ? JSON.parse(init.body as string) as Record<string, unknown> : Object.fromEntries(new URLSearchParams(query));
    calls.push({ key, body });
    return (routes[key] ?? defaults[key])?.(body) ?? new Response('not found', { status: 404 });
  }));
  return calls;
}

const view = async (name: string | RegExp) => fireEvent.click(await screen.findByRole('tab', { name }));
const source = async () => {
  if (!screen.queryByLabelText('Source text')) await view(/^Source/);
  return screen.findByLabelText<HTMLTextAreaElement>('Source text');
};
const type = async (value: string) => fireEvent.change(await source(), { target: { value } });
const button = (name: string | RegExp) => screen.getByRole<HTMLButtonElement>('button', { name });
const press = (name: string | RegExp) => fireEvent.click(button(name));
const tab = (name: RegExp) => fireEvent.click(screen.getByRole('tab', { name }));
const treeRow = (name: string) => fireEvent.click(within(screen.getByRole('navigation', { name: 'Fixture files' })).getByText(name));

async function open(url = `/edit/${A}?dir=%2Fw`) {
  window.history.replaceState({}, '', url);
  render(<App />);
  // Preloading EditTab warms the module, but React.lazy still suspends on its first render.
  await act(() => vi.dynamicImportSettled());
}

describe('fixture editor', () => {
  const confirm = vi.fn(() => false);

  const start = () => {
    vi.stubGlobal('EventSource', FakeEventSource);
    confirm.mockReset().mockReturnValue(false);
    window.confirm = confirm;
  };
  const stop = () => {
    cleanup();
    vi.unstubAllGlobals();
  };

  // App loads and first draws the editor on first use, which on a busy machine outlasts a test's wait for it.
  beforeAll(async () => {
    start();
    serve();
    open();
    await screen.findByRole('tab', { name: /^Source/ }, { timeout: 50_000 });
    stop();
  }, 60_000);

  beforeEach(start);
  afterEach(stop);

  it('asks before every way out drops unsaved edits, and keeps them when refused', async () => {
    serve();
    await open();
    await type('mine');
    press('Reload');
    tab(/Tests/);
    treeRow(B);
    window.history.pushState({}, '', '/tests');
    fireEvent.popState(window);
    const leave = new Event('beforeunload', { cancelable: true });
    window.dispatchEvent(leave);
    expect([confirm.mock.calls.length, (await source()).value, window.location.pathname, leave.defaultPrevented]).toEqual([4, 'mine', `/edit/${A}`, true]);
  });

  it('asks nothing when nothing is unsaved', async () => {
    serve();
    await open();
    await source();
    const leave = new Event('beforeunload', { cancelable: true });
    window.dispatchEvent(leave);
    press('Reload');
    treeRow(B);
    await waitFor(async () => expect((await source()).value).toBe(text('b')));
    tab(/Tests/);
    expect([confirm.mock.calls.length, leave.defaultPrevented, window.location.pathname]).toEqual([0, false, '/tests']);
  });

  it('never shows a late file under the one opened after it', async () => {
    let finish = (_: Response) => {};
    const slow = new Promise<Response>(resolve => { finish = resolve; });
    serve({ 'GET /api/fixtures/file': body => (body.path === `/w/${A}` ? slow : json(fixture(B))) });
    await open();
    await screen.findByText(`Loading ${A}…`);
    treeRow(B);
    await source();
    finish(json(fixture(A)));
    await new Promise(resolve => setTimeout(resolve, 20));
    expect((await source()).value).toBe(text('b'));
  });

  it('keeps the draft of a refused save, and saves it over the disk version on request', async () => {
    const disk = fixture(A, { content: 'theirs', mod_time: 't9' });
    let reads = 0;
    const calls = serve({
      'GET /api/fixtures/file': () => json(reads++ === 0 ? fixture(A) : disk),
      'PUT /api/fixtures/file': body => (body.base_mod_time === 't9'
        ? json({ ...disk, content: body.content, mod_time: 't10' }) : new Response('changed', { status: 409 })),
    });
    await open();
    await type('mine');
    press('Save');
    const conflict = await screen.findByRole('alert', { name: 'Save conflict' });
    expect([(await source()).value, conflict.textContent]).toEqual(['mine', expect.stringContaining('theirs')]);
    press('Keep mine');
    await waitFor(() => expect(screen.queryByRole('alert')).toBeNull());
    expect([calls.filter(c => c.key.startsWith('PUT')).at(-1)?.body, button('Save').disabled])
      .toEqual([{ path: `/w/${A}`, content: 'mine', base_mod_time: 't9' }, true]);
  });

  it('saves from anywhere on the tab, and only when something changed', async () => {
    const calls = serve();
    const saves = () => calls.filter(c => c.key.startsWith('PUT')).length;
    await open();
    await source();
    fireEvent.keyDown(document.body, { key: 's', metaKey: true });
    expect(saves()).toBe(0);
    await type('mine');
    fireEvent.keyDown(document.body, { key: 's', metaKey: true });
    await waitFor(() => expect([saves(), button('Save').disabled]).toEqual([1, true]));
  });

  it('returns to the same file, step and mode after a run', async () => {
    const calls = serve();
    await open(`/edit/${A}?dir=%2Fw&step=two`);
    await screen.findByText('Step 2 of 2');
    press('Run');
    // The address changes before the page does, and until then Edit is still the open tab.
    await waitFor(() => expect(screen.getByRole('tab', { name: /Tests/ }).getAttribute('aria-selected')).toBe('true'));
    expect(window.location.pathname).toBe('/tests');
    expect(calls.find(c => c.key === 'POST /api/rerun')?.body).toEqual({ fixture: `/w/${A}` });
    tab(/Edit/);
    await screen.findByText('Step 2 of 2');
    expect(screen.queryByLabelText('Source text')).toBeNull();
    expect(window.location.search).toContain('step=two');
  });

  it('reports no run before the first one', async () => {
    serve();
    await open();
    await source();
    expect(screen.queryByText(/run complete/i)).toBeNull();
  });

  it("goes to a step's line in the unsaved text", async () => {
    serve();
    await open();
    await type('moved');
    treeRow('a two');
    await waitFor(async () => expect((await source()).dataset.line).toBe('16'));
  });

  it('counts problems on the Source tab, marks them there, and keeps its place among the tabs while the text does not parse', async () => {
    serve({ 'POST /api/fixtures/check': () => json({ diagnostics: [{ line: 3, message: 'unknown kind' }] }) });
    await open();
    await type('broken');
    await waitFor(async () => expect((await source()).dataset.marks).toBe('3'));
    expect(screen.getByRole('tab', { name: /^Source/ }).textContent).toBe('Source1');
    const opened = () => {
      const steps = screen.getByRole('tab', { name: 'Steps' });
      fireEvent.click(steps);
      return steps.getAttribute('aria-selected');
    };
    expect(opened()).toBe('false');
    await type(text('a'));
    await waitFor(() => expect(opened()).toBe('true'));
  });

  it('discards invalid step YAML only after a confirmed reload succeeds even with unchanged disk content', async () => {
    const read = vi.fn(() => json(fixture(A)));
    serve({ 'GET /api/fixtures/file': read });
    await open(`/edit/${A}?dir=%2Fw&step=one`);
    await view('YAML');
    fireEvent.change(await screen.findByLabelText('Step YAML'), { target: { value: 'exec: [' } });
    press('Reload');
    expect(read).toHaveBeenCalledOnce();
    confirm.mockReturnValue(true);
    read.mockReturnValueOnce(json({ error: 'Read failed' }, 500));
    press('Reload');
    await screen.findByText(/Read failed/);
    expect(screen.getByLabelText('Step YAML')).toHaveProperty('value', 'exec: [');
    expect(button('Run').disabled).toBe(true);
    press('Reload');
    await waitFor(() => expect(button('Run').disabled).toBe(false));
    await view('YAML');
    expect((await screen.findByLabelText<HTMLTextAreaElement>('Step YAML')).value).toContain('exec: echo 1');
    expect(button('Save').disabled).toBe(true);
  });

  it('keeps the editor open without running when step YAML becomes invalid during save', async () => {
    let finishSave!: () => void;
    const calls = serve({
      'PUT /api/fixtures/file': body => new Promise<Response>(resolve => {
        finishSave = () => resolve(json(fixture(A, { content: String(body.content), mod_time: 't2' })));
      }),
    });
    await open(`/edit/${A}?dir=%2Fw&step=one`);
    fireEvent.change(await screen.findByDisplayValue('echo 1'), { target: { value: 'echo changed' } });
    await view('YAML');
    press('Run');
    await screen.findByText('Saving…');
    fireEvent.change(await screen.findByLabelText('Step YAML'), { target: { value: 'exec: [' } });
    await act(async () => finishSave());

    expect(calls.filter(call => call.key === 'POST /api/rerun')).toEqual([]);
    expect(screen.getByLabelText('Step YAML')).toHaveProperty('value', 'exec: [');
    expect(button('Run').disabled).toBe(true);
  });

  it('blocks saving and running while a focused step has invalid YAML', async () => {
    const calls = serve();
    await open(`/edit/${A}?dir=%2Fw&step=one`);
    fireEvent.change(await screen.findByDisplayValue('echo 1'), { target: { value: 'echo changed' } });
    fireEvent.click(await screen.findByRole('tab', { name: 'YAML' }));
    fireEvent.change(await screen.findByLabelText('Step YAML'), { target: { value: 'exec: [' } });
    expect([button('Save').disabled, button('Run').disabled]).toEqual([true, true]);
    fireEvent.keyDown(document, { key: 's', ctrlKey: true });
    press('Whole file');
    expect(button('Run').disabled).toBe(true);
    expect(calls.some(call => call.key.startsWith('PUT'))).toBe(false);
  });

  it('edits one step in the form, keeping the others', async () => {
    serve();
    await open(`/edit/${A}?dir=%2Fw&step=one`);
    const exec = await screen.findByDisplayValue('echo 1');
    expect(screen.queryByDisplayValue('echo 2')).toBeNull();
    fireEvent.change(exec, { target: { value: 'echo changed' } });
    expect((await source()).value).toBe(text('a').replace('echo 1', 'echo changed'));
  });

  it('shows only the selected step in Source, and the whole file without one', async () => {
    const lines = JSON.stringify(JSON.parse(text('a')), null, 2);
    const one = lines.split('\n').slice(3, 8).map(line => line.slice(4)).join('\n');
    const steps = fixture(A).steps!.map((step, i) => ({ ...step, line: [4, 9][i]! }));
    serve({
      'GET /api/fixtures/file': () => json(fixture(A, { content: lines, steps })),
      'POST /api/fixtures/check': body => json(String(body.content).includes('oops') ? { diagnostics: [{ line: 7, message: 'bad' }, { line: 1, message: 'elsewhere' }] } : { steps }),
    });
    await open(`/edit/${A}?dir=%2Fw&step=one`);
    expect((await source()).value).toBe(one);
    await type(one.replace('echo 1', 'oops'));
    await waitFor(async () => expect((await source()).dataset.marks).toBe('4'));
    fireEvent.click(await screen.findByRole('button', { name: 'Show the whole file' }));
    await waitFor(async () => expect((await source()).value).toBe(lines.replace('echo 1', 'oops')));
  });

  it('runs from the selected step once an earlier run has results', async () => {
    const calls = serve({}, [{ name: 'a one', framework: 'fixture', file: A, work_dir: '/w', passed: true, detail: { step: { id: 'one', kind: 'exec' } } }]);
    await open(`/edit/${A}?dir=%2Fw&step=two`);
    await source();
    press('More ways to run');
    fireEvent.click(await screen.findByText('Run from a two'));
    await waitFor(() => expect(calls.find(c => c.key === 'POST /api/rerun')?.body).toEqual({ fixture: `/w/${A}`, from_step: 'two' }));
  });

  it("shows what the run on screen made of the open file's step, and of no other file's", async () => {
    const result = (file: string, message: string): Test => ({ name: 'one', framework: 'fixture', file, work_dir: '/w', failed: true, message, detail: { step: { id: 'one', kind: 'exec' } } });
    serve({}, [result(B, 'b failed'), result(A, 'a failed')]);
    await open(`/edit/${A}?dir=%2Fw&step=one`);
    await waitFor(() => expect(screen.getByRole('tab', { name: /Result/ }).getAttribute('aria-selected')).toBe('true'));
    expect([!!screen.getByText('a failed'), screen.queryByText('b failed')]).toEqual([true, null]);
    await view('Step');
    expect(screen.queryByText('a failed')).toBeNull();
  });

  it("opens a result's step in the editor", async () => {
    serve({}, [
      { name: 'a one', framework: 'fixture', file: A, work_dir: '/w', passed: true, detail: { step: { id: 'one', kind: 'exec' } } },
      { name: 'a two', framework: 'fixture', file: A, work_dir: '/w', failed: true, detail: { step: { id: 'two', kind: 'exec' } } },
    ]);
    await open('/tests');
    fireEvent.click(await screen.findByText('a two'));
    fireEvent.click(await screen.findByRole('button', { name: 'Edit step' }));
    await waitFor(async () => expect([window.location.pathname, window.location.search, (await source()).dataset.line])
      .toEqual([`/edit/${A}`, '?dir=%2Fw&step=two', '6']));
  });

  it('keeps the dialog open with the reason when a new fixture is refused', async () => {
    const calls = serve({ 'POST /api/fixtures/file': () => new Response('new.fixture.yaml already exists\n', { status: 409 }) });
    await open();
    await source();
    press('New fixture');
    fireEvent.click(await screen.findByRole('button', { name: 'Create' }));
    await screen.findByText('new.fixture.yaml already exists');
    expect(calls.find(c => c.key === 'POST /api/fixtures/file')?.body)
      .toEqual({ root: '/w', rel: 'new.fixture.yaml', content: expect.stringContaining('kind: Fixture') });
  });
});
