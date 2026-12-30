import { useState } from 'react';
import { fireEvent, render, screen, within } from '@testing-library/react';
import { describe, expect, it } from 'vitest';
import type { JsonSchemaObject, JsonSchemaProperty } from '@flanksource/clicky-ui/components';
import { FixtureForm } from './components/FixtureForm';
import { FixtureEditorContext, type FixtureEditorHost } from './components/fixtureContext';
import { pasteItems } from './fixtureLists';
import { ruledOut, stepUrls } from './fixturePullRequest';
import { changeQuestionType, questionType, readQuestions, writeQuestions } from './fixtureQuestions';
import { optionValue, readReport, writeReport } from './fixtureReport';

const text = { type: 'string' } as const;
const list: JsonSchemaProperty = { type: 'array', items: text };
const kind = (title: string, properties: Record<string, JsonSchemaProperty>, rest: Record<string, unknown> = {}) => ({ type: 'object', title, required: ['kind'], properties: { kind: { const: title }, id: text, name: text, ...properties }, ...rest });
const map: JsonSchemaProperty = { type: 'object', additionalProperties: text };
const hookList: JsonSchemaProperty = { type: 'array', items: { type: 'object', properties: { enabled: { type: 'boolean' }, kind: text, name: text, on: { type: 'object', properties: { kinds: list, steps: list } } } } };
const schema = {
  type: 'object',
  properties: {
    params: { type: 'object' },
    steps: { type: 'array', items: { oneOf: [
      kind('ai', { prompt: text, criteria: list, checklist: list }),
      kind('agent-browser', { commands: list, session: text }, { required: ['kind', 'commands'] }),
      kind('form', { title: text, schema: { type: 'object' }, page: text, runtime: text }),
      kind('facet', { template: text, data: {}, mode: text, format: { type: 'string', enum: ['html', 'pdf', 'png'] }, formats: list, options: { type: 'object', additionalProperties: true } }),
      kind('telltale', { server: text, agent: text, operation: text, params: { type: 'object', additionalProperties: true } }),
      kind('test', { cwd: text, 'work-dir': text, 'changed-files': list, since: text, retry: { type: 'object', properties: { attempts: { type: 'integer', minimum: 1 } } }, hooks: hookList, paths: list, focus: text, framework: list, runtime: { type: 'object', properties: { env: map, mem: { ...text, title: 'mem' } } } }),
      kind('pull_request', { action: { enum: ['status', 'commit', 'push', 'resolve'] }, url: text, headSha: text, readiness: { oneOf: [{ type: 'object', properties: { $cel: text } }, { type: 'object', properties: { checks: text } }] }, files: list, threads: list }, { allOf: [
        { if: { properties: { action: { const: 'status' } } }, then: { properties: { files: false } } },
        { if: { required: ['action'], properties: { action: { const: 'commit' } } }, then: { properties: { url: false, headSha: false, threads: false } } },
      ] }),
      kind('services', { services: { oneOf: [map, list] } }, { definitions: { stringMap: map, entry: { type: 'object', properties: {
        deps: { type: 'string', examples: ['postgres'] }, version: text, exec: text, ready: { type: 'object' }, git: { type: 'object' }, dbtest: { type: 'object', properties: {} }, export: { $ref: '#/definitions/stringMap' }, runtime: { type: 'string', enum: ['binary', 'docker'] },
      } } } }),
    ] } },
  },
} as unknown as JsonSchemaObject;

function Form({ initial, host = { results: [] } }: { initial: Record<string, unknown>; host?: FixtureEditorHost }) {
  const [value, setValue] = useState(initial);
  return <FixtureEditorContext.Provider value={host}><FixtureForm schema={schema} value={value} onChange={setValue} /><output>{JSON.stringify(value)}</output></FixtureEditorContext.Provider>;
}
const steps = () => (JSON.parse(document.querySelector('output')!.textContent!) as { steps: Record<string, unknown>[] }).steps;
const open = (step: Record<string, unknown>, rest: Record<string, unknown> = {}, host?: FixtureEditorHost) => {
  render(<Form initial={{ ...rest, steps: [{ id: 'one', ...step }] }} {...(host ? { host } : {})} />);
  fireEvent.click(screen.getAllByRole('button', { name: /one/ }).find(button => button.hasAttribute('aria-expanded'))!);
};
const type = (label: string | RegExp, value: string) => fireEvent.change(screen.getByLabelText(label), { target: { value } });
const press = (name: string | RegExp) => fireEvent.click(screen.getByRole('button', { name }));
const toggle = (name: string) => fireEvent.click(screen.getByRole('switch', { name }));

describe('criteria', () => {
  it('grow a row at a time from the keyboard, and take a pasted checklist', () => {
    open({ kind: 'ai', criteria: ['It builds'] });
    expect(screen.queryByText('checklist')).toBeNull();
    fireEvent.keyDown(screen.getByLabelText('criterion 1'), { key: 'Enter' });
    expect(document.activeElement).toBe(screen.getByLabelText('criterion 2'));
    type('criterion 2', 'It has a test');
    expect(steps()[0]!.criteria).toEqual(['It builds', 'It has a test']);
    type('criterion 2', '');
    fireEvent.keyDown(screen.getByLabelText('criterion 2'), { key: 'Backspace' });
    expect(screen.queryByLabelText('criterion 2')).toBeNull();
    expect(pasteItems({ items: ['a', 'bd'], at: 1, start: 1, end: 1, text: '- [ ] x\n- [x] y\n' })).toEqual(['a', 'bx', 'yd']);
    expect(pasteItems({ items: ['a'], at: 0, start: 0, end: 0, text: 'one line' })).toBeUndefined();
  });
});

describe('commands', () => {
  it('are edited as a list or as a script', () => {
    open({ kind: 'agent-browser', commands: ['snapshot'] });
    fireEvent.click(screen.getByRole('radio', { name: 'Script' }));
    type('commands', 'open https://example.com\n\nsnapshot\n');
    expect(steps()[0]!.commands).toEqual(['open https://example.com', 'snapshot']);
    fireEvent.click(screen.getByRole('radio', { name: 'List' }));
    expect(screen.getByLabelText<HTMLInputElement>('command 2').value).toBe('snapshot');
  });
});

describe('a form', () => {
  it('has its questions built one by one, and its page behind a switch', () => {
    open({ kind: 'form', schema: { type: 'object', 'x-keep': 1, properties: {} } });
    press('Add question');
    type('Answer name', 'env');
    type('Answer type', 'choice');
    type('Options', 'dev\nprod');
    expect(steps()[0]!.schema).toEqual({ type: 'object', 'x-keep': 1, required: ['env'], properties: { env: { type: 'string', enum: ['dev', 'prod'] } } });
    expect(screen.queryByLabelText('page value')).toBeNull();
    expect(screen.queryByRole('tab', { name: 'Flow' })).toBeNull();
    toggle('page');
    type('page value', 'pages/a.tsx');
    expect(steps()[0]!.page).toBe('pages/a.tsx');
    toggle('page');
    expect(steps()[0]).not.toHaveProperty('page');
  });

  it('keeps what a question cannot show, and its wording when its type changes', () => {
    const answer = { type: 'object', required: ['a'], properties: { a: { type: 'integer', minimum: 1 }, b: { type: 'string', enum: { $cel: 'rows' } } } };
    expect(writeQuestions(readQuestions(answer), answer)).toEqual(answer);
    expect(readQuestions(answer).map(question => questionType(question.schema))).toEqual(['integer', undefined]);
    expect(changeQuestionType({ type: 'string', enum: ['x'], title: 'Which?' }, 'choices')).toEqual({ title: 'Which?', type: 'array', items: { type: 'string', enum: ['x'] } });
  });
});

describe('report formats', () => {
  it('are a switch each, with their options under them', () => {
    open({ kind: 'facet', format: 'html' });
    toggle('PDF');
    press('PDF options');
    press('landscape');
    type('Value of landscape', 'true');
    expect(steps()[0]).toEqual({ id: 'one', kind: 'facet', formats: ['html', 'pdf'], options: { pdf: { landscape: true } } });
    toggle('PDF');
    expect(steps()[0]).toEqual({ id: 'one', kind: 'facet', formats: ['html'] });
    toggle('PDF');
    expect(steps()[0]!.options).toEqual({ pdf: { landscape: true } });
  });

  it('show the data a file sets, and write it only when it is valid', () => {
    open({ kind: 'facet', format: 'html', data: { rows: { $cel: 'rows' } } });
    expect(JSON.parse(screen.getByLabelText<HTMLTextAreaElement>('data').value)).toEqual({ rows: { $cel: 'rows' } });
    type('data', '{"rows": ');
    expect([steps()[0]!.data, screen.getByRole('alert').textContent]).toEqual([{ rows: { $cel: 'rows' } }, expect.stringContaining('Not written')]);
    type('data', '[1]');
    expect(steps()[0]!.data).toEqual([1]);
  });

  it('keep the form the file used, and read numbers and yes or no as such', () => {
    const step = { format: 'pdf', options: { theme: 'a', pdf: { pageSize: 'A4' } } };
    expect(writeReport(step, readReport(step))).toEqual(step);
    expect(['true', '10', '010', 'A4'].map(optionValue)).toEqual([true, 10, '010', 'A4']);
  });
});

describe('a pull request step', () => {
  it('shows only what its action uses, and gives the rest back when it is picked again', () => {
    open({ kind: 'pull_request', url: 'https://x/pull/1', headSha: 'abc' });
    expect(screen.queryByText('files')).toBeNull();
    toggle('readiness');
    type('checks', 'all');
    expect(steps()[0]!.readiness).toEqual({ checks: 'all' });
    press('Use CEL for readiness');
    fireEvent.change(screen.getByLabelText('readiness', { selector: 'textarea' }), { target: { value: 'params.ready' } });
    expect(steps()[0]!.readiness).toEqual({ $cel: 'params.ready' });
    press('Use a plain value for readiness');
    expect(steps()[0]!.readiness).toEqual({ checks: 'all' });
    toggle('readiness');
    fireEvent.click(screen.getByRole('radio', { name: 'Commit' }));
    expect(steps()[0]).toEqual({ id: 'one', kind: 'pull_request', action: 'commit' });
    expect(screen.queryByText('url')).toBeNull();
    fireEvent.click(screen.getByRole('radio', { name: 'Push' }));
    expect(steps()[0]).toEqual({ id: 'one', kind: 'pull_request', action: 'push', url: 'https://x/pull/1', headSha: 'abc' });
  });

  it('takes its URL from a link, a parameter or an earlier step', async () => {
    open({ kind: 'pull_request', url: 'https://x/pull/1' }, { params: { properties: { pr: { type: 'object', properties: { url: { type: 'string' } } } } } });
    const menu = async () => {
      press(/^How url is given/);
      return within(await screen.findByRole('menu'));
    };
    const ways = await menu();
    expect(ways.getAllByRole('menuitem').map(item => item.textContent)).toEqual(['Link', 'Parameter', 'CEL']);
    fireEvent.click(ways.getByRole('menuitem', { name: 'Parameter' }));
    fireEvent.click(await screen.findByRole('menuitem', { name: 'pr.url' }));
    expect(steps()[0]!.url).toEqual({ $cel: 'params.pr.url' });
    fireEvent.click((await menu()).getByRole('menuitem', { name: 'Link' }));
    expect(steps()[0]!.url).toBe('https://x/pull/1');
    const second = { id: 'b', kind: 'pull_request' };
    expect(stepUrls({ steps: [{ id: 'a', kind: 'pull_request' }, second] }, second)).toEqual([{ label: 'a', cel: 'a.pr.url' }]);
    expect(ruledOut({ type: 'object' }, {})).toEqual([]);
    expect(ruledOut({ allOf: [{ properties: { background: { const: false }, action: {} } }] } as never, {})).toEqual(['background']);
  });
});

describe('services', () => {
  it('are added by type, and ask first for what that type needs', () => {
    open({ kind: 'services' });
    press('Add service');
    fireEvent.click(screen.getByText('Your own server'));
    type('Command', './server');
    fireEvent.click(screen.getByRole('radio', { name: 'Port opens' }));
    type('Service name', 'api');
    expect(steps()[0]!.services).toBeUndefined();
    fireEvent.click(within(screen.getByRole('dialog')).getByRole('button', { name: 'Add service' }));
    expect(screen.queryByRole('dialog')).toBeNull();
    expect(steps()[0]!.services).toEqual({ api: { exec: './server', ready: { tcp: '127.0.0.1:{{.port}}' } } });
    expect([screen.queryByLabelText('Version'), screen.getByRole('button', { name: 'More settings' }).getAttribute('aria-expanded')]).toEqual([null, 'false']);
  });
});

describe('a test step', () => {
  it('keeps the work-dir a file sets, without offering cwd beside it', () => {
    open({ kind: 'test', 'work-dir': 'service' });
    expect(screen.getByRole<HTMLInputElement>('textbox', { name: /^work.dir/i }).value).toBe('service');
    expect(screen.queryByRole('textbox', { name: /^Working directory/ })).toBeNull();
  });

  it('has its working directory first, a slider for a number, and a time for what it counts changes from', () => {
    open({ kind: 'test', retry: { attempts: 30 } });
    expect(screen.getByRole<HTMLInputElement>('textbox', { name: /^Working directory/ }).placeholder).toBe('The root of the repository');
    expect(screen.queryByRole('textbox', { name: /^work.dir/i })).toBeNull();
    type(/^Working directory/, '../service');
    expect([steps()[0]!.cwd, steps()[0]!['work-dir']]).toEqual(['../service', undefined]);
    fireEvent.click(screen.getByRole('tab', { name: 'Selection' }));
    fireEvent.click(screen.getByRole('radio', { name: 'Time ago' }));
    expect(steps()[0]!.since).toBe('HEAD@{1.day.ago}');
    type('How long ago', '3');
    fireEvent.click(screen.getByRole('radio', { name: 'hours' }));
    expect(steps()[0]!.since).toBe('HEAD@{3.hours.ago}');
    fireEvent.click(screen.getByRole('radio', { name: 'Git ref' }));
    expect(steps()[0]!.since).toBeUndefined();
    fireEvent.click(screen.getByRole('tab', { name: /^Flow/ }));
    expect([screen.getByLabelText<HTMLInputElement>('attempts').value, screen.getByLabelText<HTMLInputElement>('attempts slider').value]).toEqual(['30', '20']);
    type('attempts slider', '4');
    expect(steps()[0]!.retry).toEqual({ attempts: 4 });
    type('attempts', '0');
    expect([steps()[0]!.retry, screen.getByLabelText('attempts').getAttribute('aria-invalid')]).toEqual([{ attempts: 4 }, 'true']);
    type('attempts', '');
    expect(steps()[0]!.retry ?? {}).toEqual({});
  });
});

describe('ready-made services', () => {
  it('are picked from the catalog, one that is not in it by name, and going back keeps the file as it was', () => {
    open({ kind: 'services' });
    press('Add service');
    fireEvent.click(screen.getByText('Ready-made service'));
    type('Search services', 'redis');
    expect(screen.queryByText('Postgres')).toBeNull();
    press('Use “redis”');
    expect(screen.getByLabelText<HTMLInputElement>('Service name').value).toBe('redis');
    press('Previous');
    fireEvent.click(screen.getByText('Postgres'));
    press('More settings');
    fireEvent.click(screen.getByRole('radio', { name: 'Docker' }));
    expect(steps()[0]!.services).toBeUndefined();
    fireEvent.click(within(screen.getByRole('dialog')).getByRole('button', { name: 'Add service' }));
    expect(steps()[0]!.services).toEqual({ postgres: { deps: 'postgres', runtime: 'docker' } });
    fireEvent.click(screen.getByRole('radio', { name: 'Automatic' }));
    expect(steps()[0]!.services).toEqual({ postgres: { deps: 'postgres' } });
  });
});

describe('hooks', () => {
  it('pick their steps and names from the file itself', async () => {
    open({ kind: 'test', hooks: [{ kind: 'github', on: { steps: [] } }] }, { hooks: [{ kind: 'github', name: 'summary' }] }, { results: [], loadOptions: () => Promise.reject(new Error('not asked')) });
    fireEvent.click(screen.getByRole('tab', { name: /^Flow/ }));
    if (!screen.queryByRole('combobox', { name: 'name' })) fireEvent.click(screen.getByRole('button', { name: 'Item 1' }));
    expect(screen.getByRole('switch', { name: 'enabled' }).getAttribute('aria-checked')).toBe('true');
    const pick = screen.getByRole('combobox', { name: 'name' });
    fireEvent.focus(pick);
    fireEvent.click(pick);
    fireEvent.mouseDown(await screen.findByText('summary'));
    expect(steps()[0]!.hooks).toEqual([{ kind: 'github', on: { steps: [] }, name: 'summary' }]);
  });
});

describe('fields the server can list', () => {
  const asked: unknown[] = [];
  const host = (answer: Record<string, unknown[]>): FixtureEditorHost => ({ results: [], loadOptions: async request => { asked.push(request); return (answer[request.field] ?? []) as never; } });

  it('are asked for when first used, and add a test to those already focused', async () => {
    asked.length = 0;
    open({ kind: 'test', paths: ['./a'], focus: '^TestOne$' }, {}, host({ tests: [{ value: '^TestTwo$', label: 'TestTwo' }] }));
    expect(asked).toEqual([]);
    const pick = screen.getByRole('combobox', { name: 'Add a test' });
    fireEvent.focus(pick);
    fireEvent.click(pick);
    fireEvent.mouseDown(await screen.findByText('TestTwo'));
    expect(asked[0]).toEqual({ field: 'tests', step: { paths: ['./a'] }, env: {} });
    expect(steps()[0]!.focus).toBe('^TestOne$|^TestTwo$');
  });

  it('say when there is nothing to pick, and show params no agent describes as they are', async () => {
    open({ kind: 'telltale', agent: 'api', operation: 'gc', params: { source: 'x' } }, {}, host({}));
    fireEvent.focus(screen.getByRole('combobox', { name: 'agent' }));
    await screen.findByText('Nothing to pick from: no agent is connected');
    expect(JSON.parse(screen.getByLabelText<HTMLTextAreaElement>('params').value)).toEqual({ source: 'x' });
  });

  it('describe the params of the Telltale operation picked, on the server the file names', async () => {
    asked.length = 0;
    open({ kind: 'telltale', agent: 'api', operation: 'gc' }, { env: { TELLTALE_URL: 'http://t' } }, host({ operations: [{ value: 'gc', label: 'gc', schema: { type: 'object', properties: { full: { type: 'string', title: 'Full' } } } }] }));
    fireEvent.change(await screen.findByLabelText('Full'), { target: { value: 'yes' } });
    expect(asked[0]).toEqual({ field: 'operations', step: { agent: 'api' }, env: { TELLTALE_URL: 'http://t' } });
    expect(steps()[0]!.params).toEqual({ full: 'yes' });
  });
});

describe('a test step', () => {
  it('has its variables with every other step’s, and its limits behind a switch', () => {
    open({ kind: 'test', runtime: { env: { A: '1' } } });
    fireEvent.click(screen.getAllByRole('tab', { name: /Environment/ }).pop()!);
    expect(within(screen.getByRole('group', { name: 'env' })).getByDisplayValue('A')).toBeTruthy();
    fireEvent.click(screen.getAllByRole('tab', { name: /Flow/ }).pop()!);
    toggle('limits');
    type('mem', '2GiB');
    expect(steps()[0]!.runtime).toEqual({ env: { A: '1' }, mem: '2GiB' });
  });
});
