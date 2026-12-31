import { useState } from 'react';
import { fireEvent, render, screen, within } from '@testing-library/react';
import { describe, expect, it, vi } from 'vitest';
import type { JsonSchemaObject, JsonSchemaProperty } from '@flanksource/clicky-ui/components';
import { FixtureForm } from './components/FixtureForm';
import { envSource, fromEnvSource } from './components/FixtureEnv';
import { FixtureEditorContext, type FixtureEditorHost } from './components/fixtureContext';
import { celSamples, formatConnection, parseConnection, promptArgsSchema, readRuntime, stepResults, writeRuntime } from './fixtureEditors';
import type { Test } from './types';

// clicky-ui's playground takes longer to load on a busy machine than a test may take. What it is given is checked here.
vi.mock('@flanksource/clicky-ui/profiles', () => ({
  CelEditorDialog: ({ value, rows, scope, onChange, onClose }: {
    value: string; rows: unknown[]; scope: { evaluate: (cel: string, rows: unknown[]) => unknown; predicate: boolean }; onChange: (next: string) => void; onClose: () => void;
  }) => (
    <div role="dialog" aria-label="Playground" data-predicate={scope.predicate}>
      <button type="button" onClick={() => void scope.evaluate(value, rows)}>Evaluate</button>
      <button type="button" onClick={() => { onChange('exitCode == 0'); onClose(); }}>Apply</button>
    </div>
  ),
}));

const cel: JsonSchemaProperty = { type: 'object', properties: { $cel: { type: 'string' } } };
const env: JsonSchemaProperty = { type: 'object', additionalProperties: { type: 'string' } };
const connections: JsonSchemaProperty = { type: 'array', items: { oneOf: [{ type: 'string' }, cel, {
  type: 'object', properties: { connection: { oneOf: [{ type: 'string' }, cel] }, mode: { type: 'string', enum: ['direct', 'proxied'] }, access: { type: 'string' }, env },
}] } };
const schema: JsonSchemaObject = {
  type: 'object',
  properties: {
    connections: { type: 'object' },
    setup: { type: 'object', properties: { envVars: { type: 'array', items: { type: 'object', properties: { name: { type: 'string' }, value: { type: 'string' } } } } } },
    steps: { type: 'array', items: { oneOf: [
      { type: 'object', title: 'exec', properties: {
        kind: { const: 'exec' }, name: { type: 'string' }, id: { type: 'string' }, exec: { type: 'string' }, env, connections, cel: { type: 'string', format: 'cel' }, terminal: { type: 'string', enum: ['', 'pty'] }, retry: { type: 'object', properties: { attempts: { type: 'integer' }, when: { type: 'string', format: 'cel' } } }, records: { type: 'object', properties: { format: { const: 'ndjson' }, columns: { type: 'array' } } }, runsOn: { type: 'string' }, sync: { oneOf: [{ type: 'string', enum: ['git', 'folder'] }, { type: 'object', properties: { mode: { type: 'string', enum: ['git', 'folder'], default: 'git' }, private: { type: 'string', title: 'Private' } } }] }, exitCode: { type: 'integer' },
      } },
      { type: 'object', title: 'ai', required: ['kind'], properties: {
        kind: { const: 'ai' }, name: { type: 'string' }, id: { type: 'string' }, prompt: { oneOf: [{ type: 'string' }, { type: 'object', properties: { name: { type: 'string' }, args: { type: 'object' } } }] },
      } },
      { type: 'object', title: 'lint', required: ['kind'], properties: { kind: { const: 'lint' }, name: { type: 'string' }, id: { type: 'string' }, files: { type: 'string' } } },
    ] } },
  },
};

function Form({ initial, host = { results: [] } }: { initial: Record<string, unknown>; host?: FixtureEditorHost }) {
  const [value, setValue] = useState(initial);
  return <FixtureEditorContext.Provider value={host}><FixtureForm schema={schema} value={value} onChange={setValue} /><output>{JSON.stringify(value)}</output></FixtureEditorContext.Provider>;
}
const written = () => JSON.parse(document.querySelector('output')!.textContent!) as Record<string, unknown> & { steps: Record<string, unknown>[] };
const openStep = (step: Record<string, unknown>, rest: Record<string, unknown> = {}, host?: FixtureEditorHost) => {
  render(<Form initial={{ ...rest, steps: [step] }} {...(host ? { host } : {})} />);
  fireEvent.click(screen.getAllByRole('button', { name: /ls|list|build/ }).find(button => button.hasAttribute('aria-expanded'))!);
};
const type = (label: string | RegExp, value: string) => fireEvent.change(screen.getByLabelText(label), { target: { value } });

describe('step breadcrumbs', () => {
  it('edit the id and name in place, on Enter or leaving, and drop the edit on Escape', () => {
    openStep({ exec: 'ls', name: 'list' });
    fireEvent.click(screen.getByRole('button', { name: 'Step id: none' }));
    type('Step id', 'files');
    fireEvent.keyDown(screen.getByLabelText('Step id'), { key: 'Enter' });
    fireEvent.click(screen.getByRole('button', { name: 'Step name: list' }));
    type('Step name', 'dropped');
    fireEvent.keyDown(screen.getByLabelText('Step name'), { key: 'Escape' });
    expect(written().steps).toEqual([{ exec: 'ls', name: 'list', id: 'files' }]);
  });

  it('change the kind, keeping the shared fields', async () => {
    openStep({ exec: 'ls', name: 'list' });
    fireEvent.click(screen.getByRole('button', { name: 'Step kind: exec' }));
    fireEvent.mouseDown(await screen.findByRole('option', { name: /lint/ }));
    expect(written().steps).toEqual([{ kind: 'lint', name: 'list' }]);
  });
});

describe('variables', () => {
  it('are added, renamed and removed, and a repeated name is flagged rather than written', () => {
    openStep({ exec: 'ls', env: { A: '1' } });
    fireEvent.click(screen.getAllByRole('tab', { name: /Environment/ }).pop()!);
    const group = within(screen.getByRole('group', { name: 'env' }));
    fireEvent.click(group.getByRole('button', { name: 'Add variable' }));
    const names = () => group.getAllByLabelText('variable name');
    fireEvent.change(names()[1]!, { target: { value: 'A' } });
    expect([names()[1]!.getAttribute('aria-invalid'), written().steps[0]!.env]).toEqual(['true', { A: '1' }]);
    fireEvent.change(names()[1]!, { target: { value: 'B' } });
    fireEvent.change(group.getAllByLabelText('Static value')[1]!, { target: { value: '$HOME' } });
    fireEvent.click(group.getByRole('button', { name: 'Remove A' }));
    expect(written().steps[0]!.env).toEqual({ B: '$HOME' });
  });

  it('of a step can be read from a secret, which is kept as written', () => {
    const TOKEN = { valueFrom: { secretKeyRef: { name: 'api', key: 'token' } } };
    openStep({ exec: 'ls', env: { TOKEN, A: '1' } });
    fireEvent.click(screen.getAllByRole('tab', { name: /Environment/ }).pop()!);
    const group = within(screen.getByRole('group', { name: 'env' }));
    expect(group.queryByDisplayValue(/object Object/)).toBeNull();
    fireEvent.change(group.getByLabelText('Static value'), { target: { value: '2' } });
    expect(written().steps[0]!.env).toEqual({ TOKEN, A: '2' });
  });

  it.each([
    [{ value: 'a' }, { kind: 'value', value: 'a' }],
    [{ valueFrom: { secretKeyRef: { name: 'db', key: 'password' } } }, { kind: 'secret', name: 'db', key: 'password' }],
    [{ valueFrom: { configMapKeyRef: { name: 'app', key: 'url' } } }, { kind: 'configmap', name: 'app', key: 'url' }],
    [{ valueFrom: { helmRef: { name: 'app', key: '$.url' } } }, { kind: 'helm', name: 'app', key: '$.url' }],
    [{ valueFrom: { serviceAccount: 'ci' } }, { kind: 'serviceaccount', name: 'ci' }],
    [{ valueFrom: { onePassword: 'op://a/b/c' } }, { kind: 'onepassword', ref: 'op://a/b/c' }],
  ])('read and write %j', (entry, source) => {
    expect([envSource(entry), fromEnvSource(envSource(entry))]).toEqual([source, entry]);
  });
});

describe('a name or an object', () => {
  it('has its names as segments, and keeps the one picked when settings are added and removed', () => {
    openStep({ exec: 'ls', runsOn: 'linux' });
    fireEvent.click(screen.getAllByRole('tab', { name: /Environment/ }).pop()!);
    expect(screen.queryByRole('radio', { name: /Choice|Object/ })).toBeNull();
    fireEvent.click(screen.getByRole('radio', { name: 'folder' }));
    expect(written().steps[0]!.sync).toBe('folder');
    fireEvent.click(screen.getByRole('button', { name: 'Settings' }));
    expect(written().steps[0]!.sync).toBe('folder');
    type('Private', 'secrets');
    expect(written().steps[0]!.sync).toEqual({ mode: 'folder', private: 'secrets' });
    fireEvent.click(screen.getByRole('radio', { name: 'git' }));
    expect(written().steps[0]!.sync).toEqual({ mode: 'git', private: 'secrets' });
    fireEvent.click(screen.getByRole('button', { name: 'Clear sync' }));
    expect(written().steps[0]!).not.toHaveProperty('sync');
  });
});

describe('settings behind a switch', () => {
  const tab = (name: RegExp) => fireEvent.click(screen.getAllByRole('tab', { name }).pop()!);

  it('are hidden until it is on, write nothing by themselves, and leave the file when it is off', () => {
    openStep({ exec: 'ls' });
    tab(/Flow/);
    expect(screen.queryByLabelText('attempts')).toBeNull();
    fireEvent.click(screen.getByRole('switch', { name: 'retry' }));
    expect(written().steps[0]).toEqual({ exec: 'ls' });
    type('attempts', '3');
    expect(written().steps[0]!.retry).toEqual({ attempts: 3 });
    fireEvent.click(screen.getByRole('switch', { name: 'retry' }));
    expect(written().steps[0]).toEqual({ exec: 'ls' });
  });

  it('turn a terminal on and off', () => {
    openStep({ exec: 'ls' });
    fireEvent.click(screen.getByRole('switch', { name: 'terminal' }));
    expect(written().steps[0]!.terminal).toBe('pty');
    fireEvent.click(screen.getByRole('switch', { name: 'terminal' }));
    expect(written().steps[0]).toEqual({ exec: 'ls' });
  });

  it('record rows, offering the columns the last run printed and saying what stands in the way', () => {
    openStep({ exec: 'ls', id: 'build', stdout: 'x' }, {}, { results: [{ id: 'build', name: 'build', outputs: { stdout: '{"id":1}\n{"id":2,"name":"b"}' }, exports: {} }] });
    tab(/Outputs/);
    fireEvent.click(screen.getByRole('switch', { name: 'records' }));
    expect(written().steps[0]!.records).toEqual({ format: 'ndjson' });
    expect(screen.getByRole('alert').textContent).toContain('Clear stdout');
    fireEvent.click(screen.getByRole('button', { name: 'Use these columns' }));
    fireEvent.change(screen.getAllByLabelText('Column heading')[1]!, { target: { value: 'Name' } });
    expect(written().steps[0]!.records).toEqual({ format: 'ndjson', columns: [{ name: 'id' }, { name: 'name', label: 'Name' }] });
  });
});

describe('connections', () => {
  it('loads and adds connections on HTTP without randomUUID', () => {
    vi.stubGlobal('crypto', {});
    try {
      openStep({ exec: 'ls', connections: ['db'] });
      fireEvent.click(screen.getAllByRole('tab', { name: /Environment/ }).pop()!);
      fireEvent.click(screen.getByRole('button', { name: 'Add connection' }));
      expect(screen.getAllByRole('combobox', { name: 'Connection' })).toHaveLength(2);
    } finally {
      vi.unstubAllGlobals();
    }
  });

  it('does not transfer a deleted connection’s expression to another row with the same name', () => {
    openStep({ exec: 'ls', connections: ['db', 'db'] });
    fireEvent.click(screen.getAllByRole('tab', { name: /Environment/ }).pop()!);
    const switchFirst = () => fireEvent.click(screen.getAllByRole('button', { name: 'Use CEL for Connection' })[0]!);
    switchFirst();
    fireEvent.change(screen.getByLabelText('Connection expression'), { target: { value: 'params.archive' } });
    fireEvent.click(screen.getByRole('button', { name: 'Use a plain value for Connection' }));
    fireEvent.click(screen.getAllByRole('button', { name: 'Remove db' })[0]!);
    switchFirst();
    expect(screen.getByLabelText('Connection expression')).toHaveProperty('value', '');
  });

  it.each(['db', { $cel: 'params.db' }, { connection: 'db', mode: 'proxied' }, { connection: { $cel: 'params.db' }, env: { URL: 'url' } }])('keep %j as written', entry => {
    expect(formatConnection(parseConnection(entry))).toEqual(entry);
  });

  it('offer the fixture’s own, and write settings only once one is set', async () => {
    openStep({ exec: 'ls' }, { connections: { search: 'connection://search' } });
    fireEvent.click(screen.getAllByRole('tab', { name: /Environment/ }).pop()!);
    fireEvent.click(screen.getByRole('button', { name: 'Add connection' }));
    fireEvent.focus(screen.getByRole('combobox', { name: 'Connection' }));
    fireEvent.mouseDown(await screen.findByRole('option', { name: /search/ }));
    expect(written().steps[0]!.connections).toEqual(['search']);
    fireEvent.click(screen.getByRole('button', { name: 'Settings' }));
    fireEvent.click(screen.getByRole('radio', { name: 'Held by a proxy' }));
    expect(written().steps[0]!.connections).toEqual([{ connection: 'search', mode: 'proxied' }]);
    fireEvent.click(screen.getByRole('radio', { name: 'Given to the command' }));
    expect(written().steps[0]!.connections).toEqual(['search']);
    fireEvent.click(screen.getByRole('button', { name: 'Use CEL for Connection' }));
    fireEvent.change(screen.getByLabelText('Connection expression'), { target: { value: 'params.db' } });
    expect(written().steps[0]!.connections).toEqual([{ $cel: 'params.db' }]);
    fireEvent.click(screen.getByRole('button', { name: 'Use a plain value for Connection' }));
    expect(written().steps[0]!.connections).toEqual(['search']);
  });
});

describe('CEL', () => {
  const results = [
    { id: 'build', name: 'build', outputs: { stdout: 'ok' }, exports: { OUT: 'dist' } },
    { id: 'each', name: 'each', outputs: { count: 2, items: [{ stdout: 'a' }, { stdout: 'b' }] }, exports: {} },
  ];

  it('is tried on earlier steps’ outputs and the step’s own, a sample per item', () => {
    const sample = (step: Record<string, unknown>, before = false) => celSamples({ results, document: { env: { MODE: 1 } }, step, kind: 'exec', before });
    expect(sample({ id: 'each', foreach: '["a", "b"]' }).map(({ stdout, index, env: vars, steps }) => ({ stdout, index, vars, steps }))).toEqual([
      { stdout: 'a', index: 0, vars: { MODE: '1', OUT: 'dist' }, steps: { build: { stdout: 'ok' } } },
      { stdout: 'b', index: 1, vars: { MODE: '1', OUT: 'dist' }, steps: { build: { stdout: 'ok' } } },
    ]);
    expect([sample({ id: 'build' }, true)[0]!.stdout, sample({ id: 'new' })[0]!.exitCode]).toEqual([undefined, 0]);
  });

  it('reads results from the run’s tree', () => {
    const step = { name: 'build', framework: 'fixture', file: 'a', detail: { step: { id: 'build' }, outputs: { stdout: 'ok' }, exports: { OUT: { value: 'dist', step: 'build' } } } } as unknown as Test;
    expect(stepResults([{ name: 'file', children: [step, { ...step, file: 'b' }] } as unknown as Test], test => test.file === 'a')).toEqual([results[0]]);
  });

  it('shows every check, and tests an expression on the host’s engine', async () => {
    const evaluateCel = vi.fn(async (_cel: string, _rows: unknown[]) => ({ results: [{ index: 0, value: true, type: 'bool' }] }));
    openStep({ id: 'build', exec: 'ls', cel: 'stdout == "ok"' }, {}, { results, evaluateCel });
    fireEvent.click(screen.getByRole('tab', { name: /Checks/ }));
    expect(screen.getByLabelText('exitCode')).toBeTruthy();
    fireEvent.click(screen.getByRole('button', { name: 'Test cel' }));
    expect((await screen.findByRole('dialog', { name: 'Playground' })).dataset.predicate).toBe('true');
    fireEvent.click(screen.getByRole('button', { name: 'Evaluate' }));
    expect([evaluateCel.mock.calls[0]![0], (evaluateCel.mock.calls[0]![1][0] as Record<string, unknown>).stdout]).toEqual(['stdout == "ok"', 'ok']);
    fireEvent.click(screen.getByRole('button', { name: 'Apply' }));
    expect([written().steps[0]!.cel, screen.queryByRole('dialog', { name: 'Playground' })]).toEqual(['exitCode == 0', null]);
  });
});

describe('ai steps', () => {
  it('pick a library prompt and fill in what its schema asks for', async () => {
    const loadPrompts = async () => [{
      name: 'greet', description: 'Says hello',
      input_schema: { type: 'object', properties: { who: { type: 'string', title: 'Who', default: 'you' } } } as JsonSchemaObject,
      output_schema: { type: 'object', properties: { greeting: { type: 'string' } } } as JsonSchemaObject,
    }];
    openStep({ kind: 'ai', id: 'build', prompt: 'Say hello.' }, {}, { results: [], loadPrompts });
    fireEvent.click(screen.getByRole('radio', { name: 'Library' }));
    expect(written().steps[0]!.prompt).toBe('Say hello.');
    fireEvent.focus(await screen.findByRole('combobox', { name: 'Library prompt' }));
    fireEvent.mouseDown(await screen.findByRole('option', { name: /greet/ }));
    expect(written().steps[0]!.prompt).toEqual({ name: 'greet' });
    fireEvent.change(await screen.findByLabelText('Who'), { target: { value: 'Ada' } });
    expect(written().steps[0]!.prompt).toEqual({ name: 'greet', args: { who: 'Ada' } });
    expect(screen.getByText('output.data.greeting')).toBeTruthy();
    fireEvent.click(screen.getByRole('radio', { name: 'Write' }));
    expect(written().steps[0]!.prompt).toBe('Say hello.');
  });

  it('take text where a prompt’s own picker has no server here', () => {
    const lookup = (url: string) => ({ type: 'string', 'x-clicky-lookup': { url, filter: 'name' } }) as JsonSchemaProperty;
    const { properties } = promptArgsSchema({ type: 'object', properties: { branch: lookup('/api/v1/git/branch'), db: lookup('/api/v1/connection') } });
    expect([properties!.branch!['x-clicky-lookup'], properties!.db!['x-clicky-lookup']?.url]).toEqual([undefined, '/api/v1/connection']);
  });

  it.each([
    [{ model: 'cli:sonnet' }, { model: 'sonnet', mode: 'cli' }], [{ model: 'sonnet' }, { model: 'sonnet' }],
    [{ spec: { model: 'sonnet', effort: 'high' } }, { model: 'sonnet', effort: 'high' }], [{}, {}],
  ])('read and write the runtime of %j', (runtime, spec) => {
    expect([readRuntime(runtime), writeRuntime({ prompt: 'x', ...runtime }, spec, true)]).toEqual([spec, { prompt: 'x', ...runtime }]);
  });

  it('move to a spec once more than the model is set, and use only a spec where there is no model field', () => {
    expect([writeRuntime({ model: 'cli:sonnet' }, { model: 'sonnet', mode: 'cli', effort: 'high' }, true), writeRuntime({}, { model: 'sonnet' }, false)])
      .toEqual([{ spec: { model: 'sonnet', mode: 'cli', effort: 'high' } }, { spec: { model: 'sonnet' } }]);
  });
});
