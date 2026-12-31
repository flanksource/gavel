import { useState } from 'react';
import { fireEvent, render, screen, within } from '@testing-library/react';
import { describe, expect, it, vi } from 'vitest';
import type { JsonSchemaObject, JsonSchemaProperty } from '@flanksource/clicky-ui/components';
import type { Test } from '@flanksource/clicky-ui/data';
import { FixtureForm } from './components/FixtureForm';
import { FixtureEditorContext } from './components/fixtureContext';
import type { UseRecentRuns } from './stepHistory';

vi.mock('@flanksource/clicky-ui/monaco', () => ({
  MonacoEditor: ({ value, onChange }: { value: string; onChange: (value: string) => void }) => <textarea aria-label="YAML text" value={value} onChange={event => onChange(event.target.value)} />,
}));

// The shape `gavel fixtures --schema` gives the document's steps: a oneOf with a
// branch per kind, each told apart by a `kind` const; exec alone may omit it.
const branch = (kind: string, extra: Record<string, JsonSchemaProperty>, kindRequired = true): JsonSchemaProperty => ({
  type: 'object',
  title: kind,
  description: `A ${kind} step`,
  required: kindRequired ? ['kind'] : [],
  properties: { kind: { const: kind }, name: { type: 'string', title: 'Name' }, id: { type: 'string', title: 'ID' }, cel: { type: 'string', title: 'Cel' }, if: { type: 'string', title: 'If' }, retry: { type: 'string', title: 'Retry' }, ...extra },
});

const schema: JsonSchemaObject = {
  type: 'object',
  properties: {
    kind: { const: 'Fixture' },
    traces: { anyOf: [{ type: 'string' }, { type: 'array', items: { anyOf: [{ enum: ['terminal'] }, { type: 'object', properties: { kind: { enum: ['terminal'], 'x-enum-labels': { terminal: 'Terminal' } } } }] } }] },
    setup: { type: 'object', properties: {
      dotenv: { type: 'array', title: 'Dotenv files', items: { type: 'string' } },
      checkout: { type: 'object', properties: {
        mode: { type: 'string' }, url: { type: 'string', title: 'URL' }, path: { type: 'string', title: 'Path' }, ref: { type: 'string', title: 'Ref' },
        worktree: { type: 'object', properties: { mode: { type: 'string' }, base: { type: 'string', title: 'Base' }, branch: { type: 'string', title: 'Branch' } } },
      } },
    } },
    steps: {
      type: 'array',
      'x-item': { title: ['name', 'id'], noun: 'step', nounPlural: 'steps' },
      items: {
        oneOf: [
          branch('test', { recursive: { type: 'boolean', title: 'Recursive', default: true }, pretty: { type: 'boolean', title: 'Pretty', default: false }, paths: { type: 'array', title: 'Paths', items: { type: 'string' } } }),
          branch('lint', { linters: { type: 'array', title: 'Linters', items: { type: 'string' } } }),
          branch('ai', { prompt: { type: 'string', title: 'Prompt' } }),
          branch('query', { query: { type: 'string', title: 'Query' } }),
          branch('browser', {}),
          branch('services', {}),
          branch('exec', { exec: { type: 'string', title: 'Exec' }, args: { type: 'array', title: 'Args', items: { oneOf: [
            { type: 'string' }, { type: 'object', required: ['$cel'], properties: { $cel: { type: 'string' } } },
            { type: 'object', required: ['$file'], properties: { $file: { type: 'string' }, format: { enum: ['text', 'json', 'yaml'] } } },
          ] } } }, false),
        ],
      },
    },
  },
};

function Form({ initial, useRecentRuns, onInvalidStep }: { initial: Record<string, unknown>; useRecentRuns?: UseRecentRuns; onInvalidStep?: (invalid: boolean) => void }) {
  const [value, setValue] = useState(initial);
  const [host] = useState(() => ({ results: [], ...(onInvalidStep ? { onInvalidStep } : {}) }));
  return <FixtureEditorContext.Provider value={host}><FixtureForm schema={schema} value={value} onChange={setValue} useRecentRuns={useRecentRuns} /><output>{JSON.stringify(value)}</output></FixtureEditorContext.Provider>;
}

const row = (title: string) => {
  const found = screen.getAllByRole('button', { name: new RegExp(title) }).find(button => button.hasAttribute('aria-expanded'));
  if (!found) throw new Error(`no row titled ${title}`);
  return found;
};

describe('recent results of the steps', () => {
  const initial = { kind: 'Fixture', steps: [{ id: 'unit', name: 'Unit tests', exec: 'make test' }, { id: 'tidy', name: 'Tidy', exec: 'make tidy' }, { id: 'new', name: 'Just added', exec: 'true' }] };
  const result = (id: string, over: Partial<Test>): Test => ({ name: id, framework: 'exec', detail: { step: { id, kind: 'exec' } }, ...over });
  const runs = [
    { id: 'run-2', label: '#2', tests: [result('unit', { failed: true, duration: 2.5e9, message: 'expected exit code 0, got 1' }), result('tidy', { passed: true })] },
    { id: 'run-1', label: '#1', tests: [result('unit', { passed: true })] },
  ];
  const strips = () => screen.getAllByRole('group', { name: 'Recent runs' });

  it('matches unnamed steps of the same kind by source position in rows and result tabs', () => {
    const tests = [
      { name: 'exec', detail: { step: { kind: 'exec', position: 2 } }, failed: true },
      { name: 'exec', detail: { step: { kind: 'exec', position: 1 } }, passed: true },
    ];
    render(<Form initial={{ kind: 'Fixture', steps: [{ exec: 'true' }, { exec: 'false' }] }}
      useRecentRuns={() => ({ runs: [{ id: 'only', label: '#1', tests }] })} />);
    expect(strips().map(strip => within(strip).getByRole('img').getAttribute('aria-label'))).toEqual(['#1 · Passed', '#1 · Failed']);
    fireEvent.click(row('false'));
    expect(screen.getByRole('tab', { name: /Result/ }).getAttribute('aria-selected')).toBe('true');
  });

  it('shows each run on the step’s row, newest last, and opens the one clicked without opening the step', () => {
    const onSelectRun = vi.fn();
    render(<Form initial={initial} useRecentRuns={() => ({ runs, onSelectRun })} />);
    expect(strips().map(strip => within(strip).getAllByRole('button').map(button => button.getAttribute('aria-label')))).toEqual([['#1 · Passed', '#2 · Failed'], ['#2 · Passed']]);
    expect(screen.getByText('2.5s')).toBeTruthy();
    fireEvent.click(within(strips()[0]!).getByRole('button', { name: '#1 · Passed' }));
    expect(onSelectRun.mock.calls).toEqual([['run-1']]);
    expect(row('Unit tests').getAttribute('aria-expanded')).toBe('false');
  });

  // The open step's tabs, after the document's.
  const tabs = () => {
    const all = screen.getAllByRole('tab').map(tab => `${tab.textContent}${tab.getAttribute('aria-selected') === 'true' ? '*' : ''}`);
    return all.slice(all.findIndex(tab => /^Step\*?$/.test(tab)));
  };

  it('opens a failed step on its Result tab, a passed one on its settings, and has no such tab for one that never ran', () => {
    render(<Form initial={initial} useRecentRuns={() => ({ runs })} />);
    fireEvent.click(row('Unit tests'));
    expect([tabs()[0], tabs().at(-1)]).toEqual(['Step', 'Result*']);
    const panel = screen.getByRole('tabpanel', { name: 'Result' });
    expect(panel.textContent).toContain('#2');
    expect(within(panel).getByText('expected exit code 0, got 1')).toBeTruthy();
    fireEvent.click(screen.getByRole('tab', { name: 'Step' }));
    expect([screen.queryByText('expected exit code 0, got 1'), !!screen.getByLabelText('Exec')]).toEqual([null, true]);
    fireEvent.click(row('Unit tests'));

    fireEvent.click(row('Tidy'));
    expect([tabs()[0], tabs().at(-1)]).toEqual(['Step*', 'Result']);
    fireEvent.click(row('Tidy'));

    fireEvent.click(row('Just added'));
    expect(screen.queryByRole('tab', { name: /Result/ })).toBeNull();
  });

  it('opens an unknown kind on YAML even with a failed result', async () => {
    render(<Form initial={{ kind: 'Fixture', steps: [{ id: 'unit', kind: 'unknown' }] }} useRecentRuns={() => ({ runs })} />);
    fireEvent.click(row('unit'));
    expect(await screen.findByLabelText('YAML text')).toBeTruthy();
    fireEvent.click(screen.getByRole('tab', { name: /Result/ }));
    expect(screen.getByRole('tabpanel', { name: 'Result' })).toBeTruthy();
  });

  it.each([1, 2])('keeps the tab in use when a later run fails after hiding %i runs', hidden => {
    let current = runs.slice(hidden);
    const useRecentRuns = () => ({ runs: current });
    const { rerender } = render(<Form initial={initial} useRecentRuns={useRecentRuns} />);
    fireEvent.click(row('Unit tests'));
    expect(tabs()[0]).toBe('Step*');
    current = runs;
    rerender(<Form initial={initial} useRecentRuns={useRecentRuns} />);
    expect([tabs()[0], strips().length]).toEqual(['Step*', 2]);
  });

  it('shows the selected run instead of the newest', () => {
    render(<Form initial={initial} useRecentRuns={() => ({ runs, selectedRun: 'run-1', onSelectRun: () => {} })} />);
    expect(within(strips()[0]!).getAllByRole('button').map(button => button.getAttribute('aria-pressed'))).toEqual(['true', 'false']);
    expect(screen.queryByText('2.5s')).toBeNull();
    fireEvent.click(row('Unit tests'));
    fireEvent.click(screen.getByRole('tab', { name: /Result/ }));
    expect(screen.getByRole('tabpanel', { name: 'Result' }).textContent).toContain('#1');
    fireEvent.click(row('Unit tests'));
    // Tidy was not in that run.
    fireEvent.click(row('Tidy'));
    expect(screen.queryByRole('tab', { name: /Result/ })).toBeNull();
  });

  it('reads the rest of a long result, and links its files, from where the runs are kept', async () => {
    const files = [{ name: 'report.pdf', path: '/w/report.pdf', size: 9, content_type: 'application/pdf' }];
    const fetched = vi.fn(async (url: string) => (url === '/run/api/tests/detail/abc' ? Response.json({ step: { id: 'tidy', kind: 'exec' }, outputs: { note: 'the whole note' }, files }) : new Response('', { status: 404 })));
    vi.stubGlobal('fetch', fetched);
    const long = { ...result('tidy', { failed: true }), detail_deferred: { id: 'abc', bytes: 90_000 } } as Test;
    render(<Form initial={initial} useRecentRuns={() => ({ runs: [{ id: 'r', label: '#1', tests: [long] }], base: '/run' })} />);
    fireEvent.click(row('Tidy'));
    await vi.waitFor(() => expect(fetched).toHaveBeenCalled());
    await vi.waitFor(() => expect(screen.getByRole('tabpanel', { name: 'Result' }).textContent).toMatch(/the whole note|report\.pdf/));
    expect(screen.queryByText(/passed no fileUrl/)).toBeNull();
    vi.unstubAllGlobals();
  });

  it('shows nothing without a hook', () => {
    render(<Form initial={initial} />);
    fireEvent.click(row('Unit tests'));
    expect([screen.queryByRole('group', { name: 'Recent runs' }), screen.queryByRole('tab', { name: /Result/ })]).toEqual([null, null]);
  });
});

describe('a step as YAML', () => {
  const steps = () => JSON.parse(document.querySelector('output')!.textContent!).steps;
  const open = async (step: Record<string, unknown>, title: string) => {
    render(<Form initial={{ kind: 'Fixture', steps: [step] }} />);
    fireEvent.click(row(title));
    fireEvent.click(screen.getByRole('tab', { name: 'YAML' }));
    return screen.findByLabelText<HTMLTextAreaElement>('YAML text');
  };

  it('writes the step back while it is one, and says why not otherwise', async () => {
    const editor = await open({ name: 'unit', exec: 'go test' }, 'unit');
    expect(editor.value).toBe('name: unit\nexec: go test\n');

    fireEvent.change(editor, { target: { value: 'name: unit\nexec: [' } });
    expect(screen.getByRole('alert').textContent).toContain('Not saved to the step');
    fireEvent.change(editor, { target: { value: 'just text' } });
    expect(screen.getByRole('alert').textContent).toContain('A step is a set of fields');
    expect(steps()).toEqual([{ name: 'unit', exec: 'go test' }]);

    fireEvent.change(editor, { target: { value: 'name: unit\nexec: go vet # kept\n' } });
    expect([steps(), screen.queryByRole('alert'), editor.value]).toEqual([[{ name: 'unit', exec: 'go vet' }], null, 'name: unit\nexec: go vet # kept\n']);
  });

  it('keeps the text when the document gives the fields back in another order', async () => {
    const step = { name: 'unit', exec: 'go test' };
    function Ordered() {
      const [value, setValue] = useState<Record<string, unknown>>({ kind: 'Fixture', steps: [step] });
      return <FixtureForm schema={schema} value={value} onChange={next => setValue({ ...next, steps: (next.steps as typeof step[]).map(({ name, exec }) => ({ name, exec })) })} />;
    }
    render(<Ordered />);
    fireEvent.click(row('unit'));
    fireEvent.click(screen.getByRole('tab', { name: 'YAML' }));
    const editor = await screen.findByLabelText<HTMLTextAreaElement>('YAML text');
    fireEvent.change(editor, { target: { value: 'exec: go vet # kept\nname: unit\n' } });
    expect(editor.value).toBe('exec: go vet # kept\nname: unit\n');
  });

  it.each(['Remove first', 'Move first down'])('keeps the later invalid draft after %s', async action => {
    const onInvalidStep = vi.fn();
    render(<Form initial={{ kind: 'Fixture', steps: [{ name: 'first', exec: 'ls' }, { name: 'second', exec: 'pwd' }] }} onInvalidStep={onInvalidStep} />);
    fireEvent.click(row('second'));
    fireEvent.click(screen.getByRole('tab', { name: 'YAML' }));
    fireEvent.change(await screen.findByLabelText('YAML text'), { target: { value: 'exec: [' } });
    fireEvent.click(row('second'));
    fireEvent.click(screen.getByRole('button', { name: action }));
    expect(onInvalidStep.mock.calls).toEqual([[true]]);
    fireEvent.click(row('second'));
    fireEvent.click(screen.getByRole('tab', { name: 'YAML' }));
    expect(await screen.findByLabelText('YAML text')).toHaveProperty('value', 'exec: [');
  });

  it('asks before replacing an invalid YAML draft with a form edit', async () => {
    const confirm = vi.spyOn(window, 'confirm').mockReturnValue(false);
    try {
      const step = { name: 'unit', exec: 'go test' };
      render(<Form initial={{ kind: 'Fixture', steps: [step] }} />);
      fireEvent.click(row('unit'));
      fireEvent.click(screen.getByRole('tab', { name: 'YAML' }));
      fireEvent.change(await screen.findByLabelText('YAML text'), { target: { value: 'exec: [' } });
      fireEvent.click(screen.getByRole('tab', { name: 'Step' }));
      fireEvent.change(screen.getByDisplayValue('go test'), { target: { value: 'go vet' } });
      expect(confirm).toHaveBeenCalledOnce();
      expect(steps()).toEqual([step]);
      fireEvent.click(screen.getByRole('tab', { name: 'YAML' }));
      expect(await screen.findByLabelText('YAML text')).toHaveProperty('value', 'exec: [');
    } finally {
      confirm.mockRestore();
    }
  });

  it('keeps invalid YAML and blocks saving across tab changes and collapsing the row', async () => {
    const onInvalidStep = vi.fn();
    render(<Form initial={{ kind: 'Fixture', steps: [{ name: 'unit', exec: 'go test' }] }} onInvalidStep={onInvalidStep} />);
    fireEvent.click(row('unit'));
    fireEvent.click(screen.getByRole('tab', { name: 'YAML' }));
    fireEvent.change(await screen.findByLabelText('YAML text'), { target: { value: 'exec: [' } });
    fireEvent.click(screen.getByRole('tab', { name: 'Step' }));
    fireEvent.click(row('unit'));
    expect(onInvalidStep.mock.calls).toEqual([[true]]);
    fireEvent.click(row('unit'));
    fireEvent.click(screen.getByRole('tab', { name: 'YAML' }));
    expect((await screen.findByLabelText<HTMLTextAreaElement>('YAML text')).value).toBe('exec: [');
    expect(screen.getByRole('alert').textContent).toContain('Not saved to the step');
    fireEvent.change(screen.getByLabelText('YAML text'), { target: { value: 'exec: go vet' } });
    expect(onInvalidStep.mock.calls).toEqual([[true], [false]]);
  });

  it('stays open while the kind is typed, and is where a step of an unknown kind opens', async () => {
    render(<Form initial={{ kind: 'Fixture', steps: [{ name: 'unit', kind: 'nope' }] }} />);
    fireEvent.click(row('unit'));
    const editor = await screen.findByLabelText('YAML text');
    expect(screen.getByRole('alert').textContent).toContain('Unknown step kind nope');
    fireEvent.change(editor, { target: { value: 'name: unit\nkind: test\n' } });
    expect([screen.getByLabelText('YAML text') === editor, steps(), screen.queryByRole('alert')]).toEqual([true, [{ name: 'unit', kind: 'test' }], null]);
  });
});

describe('verification steps form', () => {
  it('collapses each step to a kind-aware row that opens onto a kind picker and its kind’s fields', () => {
    render(<Form initial={{ kind: 'Fixture', steps: [{ name: 'unit tests', exec: 'go test ./...' }, { kind: 'test', id: 'suite' }] }} />);

    expect(row('unit tests')).toBeTruthy();
    expect(screen.getByText('go test ./...')).toBeTruthy();
    expect(screen.getByText('all packages')).toBeTruthy();

    fireEvent.click(row('suite'));

    expect(screen.getByRole('button', { name: 'Step kind: test' })).toBeTruthy();
    expect(screen.getByText('Paths')).toBeTruthy();
    expect(screen.queryByText('Exec')).toBeNull();
  });

  it('shows a tab of fields at a time', () => {
    render(<Form initial={{ kind: 'Fixture', steps: [{ name: 'unit', exec: 'go test', cel: 'true' }] }} />);
    fireEvent.click(row('unit'));
    expect([screen.queryByLabelText('Cel'), screen.queryByLabelText('If')]).toEqual([null, null]);
    expect(screen.getByRole('tab', { name: /Checks/ }).textContent).toContain('1');

    fireEvent.click(screen.getByRole('tab', { name: /Flow/ }));
    expect(screen.getByLabelText('If')).toBeTruthy();
    fireEvent.change(screen.getByLabelText('Retry'), { target: { value: '3' } });
    expect(JSON.parse(document.querySelector('output')!.textContent!).steps).toEqual([{ name: 'unit', exec: 'go test', cel: 'true', retry: '3' }]);
  });

  const written = () => JSON.parse(document.querySelector('output')!.textContent!) as Record<string, unknown>;

  it('picks a checkout and worktree, showing only what each mode reads', () => {
    render(<Form initial={{ kind: 'Fixture', steps: [] }} />);
    fireEvent.click(screen.getByRole('tab', { name: 'Setup' }));
    expect([screen.queryByLabelText('Path'), screen.queryByRole('region', { name: 'Worktree' })]).toEqual([null, null]);
    fireEvent.click(screen.getByText('Local repository'));
    expect([screen.getByLabelText<HTMLInputElement>('Path').value, screen.queryByLabelText('URL')]).toEqual(['.', null]);
    fireEvent.click(within(screen.getByRole('region', { name: 'Worktree' })).getByText('Branch'));
    fireEvent.change(screen.getByLabelText('Branch'), { target: { value: 'fix' } });
    expect(written().setup).toEqual({ checkout: { mode: 'local', path: '.', worktree: { mode: 'branch', branch: 'fix' } } });
  });

  it('arms the traces picked, or none', () => {
    render(<Form initial={{ kind: 'Fixture', steps: [] }} />);
    fireEvent.click(screen.getByRole('tab', { name: 'Traces' }));
    fireEvent.click(screen.getByRole('button', { name: 'Add trace' }));
    fireEvent.click(screen.getByText('Terminal'));
    expect(written().traces).toEqual(['terminal']);
    fireEvent.change(screen.getByLabelText(/Must hold/), { target: { value: 'count > 0' } });
    expect(written().traces).toEqual([{ kind: 'terminal', require: 'count > 0' }]);
    fireEvent.click(screen.getByRole('button', { name: 'Remove Terminal' }));
    expect(written()).not.toHaveProperty('traces');
    fireEvent.click(screen.getByRole('button', { name: 'Add trace' }));
    fireEvent.click(screen.getByText('Record nothing'));
    expect(written().traces).toEqual([]);
  });

  it('writes no defaults when a step is opened, and shows a switch that is on by default as on', () => {
    render(<Form initial={{ kind: 'Fixture', steps: [{ kind: 'test', id: 'suite' }] }} />);
    fireEvent.click(row('suite'));
    expect([written().steps, screen.queryByLabelText('Pretty')]).toEqual([[{ kind: 'test', id: 'suite' }], null]);
    fireEvent.click(screen.getByRole('tab', { name: /Selection/ }));
    const recursive = () => screen.getByRole('switch', { name: 'Recursive' });
    expect(recursive().getAttribute('aria-checked')).toBe('true');
    fireEvent.click(recursive());
    expect(written().steps).toEqual([{ kind: 'test', id: 'suite', recursive: false }]);
    fireEvent.click(recursive());
    expect(written().steps).toEqual([{ kind: 'test', id: 'suite' }]);
  });

  it('opens values given by CEL or a file without changing them', () => {
    const steps = [{ name: 'unit', exec: 'printf', args: ['hi', { $cel: 'build.stdout' }, { $file: 'a.json', format: 'json' }] }];
    render(<Form initial={{ kind: 'Fixture', steps }} />);
    fireEvent.click(row('unit'));
    expect([screen.getByDisplayValue('build.stdout').tagName, screen.getByDisplayValue('a.json').tagName, written().steps]).toEqual(['TEXTAREA', 'INPUT', steps]);
  });

  it('picks whether an argument is text, CEL or a file, keeping what each held', async () => {
    render(<Form initial={{ kind: 'Fixture', steps: [{ name: 'unit', exec: 'printf', args: ['hi', '-n'] }] }} />);
    fireEvent.click(row('unit'));
    const args = () => (written().steps as { args: unknown[] }[])[0]!.args;
    const source = () => screen.getAllByRole('button', { name: /is given/ })[0]!;
    const input = () => source().closest('[data-jsf-control]')!.querySelector<HTMLElement>('input, textarea')!;
    const pick = async (name: string) => {
      fireEvent.click(source());
      fireEvent.click(within(await screen.findByRole('menu')).getByRole('menuitem', { name }));
    };

    expect(screen.queryByRole('radio', { name: 'CEL' })).toBeNull();
    await pick('File');
    fireEvent.change(input(), { target: { value: 'a.json' } });
    fireEvent.change(screen.getByLabelText('File format'), { target: { value: 'json' } });
    expect(args()).toEqual([{ $file: 'a.json', format: 'json' }, '-n']);

    await pick('CEL');
    fireEvent.change(input(), { target: { value: 'build.stdout' } });
    expect(args()).toEqual([{ $cel: 'build.stdout' }, '-n']);

    await pick('Plain');
    expect(args()).toEqual(['hi', '-n']);
    fireEvent.change(input(), { target: { value: '' } });
    expect(args()).toEqual(['', '-n']);
  });
});
