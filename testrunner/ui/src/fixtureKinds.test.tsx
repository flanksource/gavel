import { useState } from 'react';
import { fireEvent, render, screen, within } from '@testing-library/react';
import { describe, expect, it } from 'vitest';
import type { JsonSchemaObject, JsonSchemaProperty } from '@flanksource/clicky-ui/components';
import { FixtureForm } from './components/FixtureForm';
import { pasteItems } from './fixtureLists';
import { ruledOut, stepUrls } from './fixturePullRequest';
import { changeQuestionType, questionType, readQuestions, writeQuestions } from './fixtureQuestions';
import { optionValue, readReport, writeReport } from './fixtureReport';

const text = { type: 'string' } as const;
const list: JsonSchemaProperty = { type: 'array', items: text };
const kind = (title: string, properties: Record<string, JsonSchemaProperty>, rest: Record<string, unknown> = {}) => ({ type: 'object', title, required: ['kind'], properties: { kind: { const: title }, id: text, name: text, ...properties }, ...rest });
const map: JsonSchemaProperty = { type: 'object', additionalProperties: text };
const schema = {
  type: 'object',
  properties: {
    params: { type: 'object' },
    steps: { type: 'array', items: { oneOf: [
      kind('ai', { prompt: text, criteria: list, checklist: list }),
      kind('agent-browser', { commands: list, session: text }, { required: ['kind', 'commands'] }),
      kind('form', { title: text, schema: { type: 'object' }, page: text, runtime: text }),
      kind('facet', { template: text, data: {}, mode: text, format: { type: 'string', enum: ['html', 'pdf', 'png'] }, formats: list, options: { type: 'object', additionalProperties: true } }),
      kind('test', { paths: list, runtime: { type: 'object', properties: { env: map, mem: { ...text, title: 'mem' } } } }),
      kind('pull_request', { action: { enum: ['status', 'commit', 'push', 'resolve'] }, url: text, headSha: text, readiness: { oneOf: [{ type: 'object', properties: { $cel: text } }, { type: 'object', properties: { checks: text } }] }, files: list, threads: list }, { allOf: [
        { if: { properties: { action: { const: 'status' } } }, then: { properties: { files: false } } },
        { if: { required: ['action'], properties: { action: { const: 'commit' } } }, then: { properties: { url: false, headSha: false, threads: false } } },
      ] }),
      kind('services', { services: { oneOf: [map, list] } }, { definitions: { stringMap: map, entry: { type: 'object', properties: {
        deps: { type: 'string', examples: ['postgres'] }, version: text, exec: text, ready: { type: 'object' }, git: { type: 'object' }, dbtest: { type: 'object', properties: {} }, export: { $ref: '#/definitions/stringMap' },
      } } } }),
    ] } },
  },
} as unknown as JsonSchemaObject;

function Form({ initial }: { initial: Record<string, unknown> }) {
  const [value, setValue] = useState(initial);
  return <><FixtureForm schema={schema} value={value} onChange={setValue} /><output>{JSON.stringify(value)}</output></>;
}
const steps = () => (JSON.parse(document.querySelector('output')!.textContent!) as { steps: Record<string, unknown>[] }).steps;
const open = (step: Record<string, unknown>, rest: Record<string, unknown> = {}) => {
  render(<Form initial={{ ...rest, steps: [{ id: 'one', ...step }] }} />);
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
    toggle('readiness');
    fireEvent.click(screen.getByRole('radio', { name: 'Commit' }));
    expect(steps()[0]).toEqual({ id: 'one', kind: 'pull_request', action: 'commit' });
    expect(screen.queryByText('url')).toBeNull();
    fireEvent.click(screen.getByRole('radio', { name: 'Push' }));
    expect(steps()[0]).toEqual({ id: 'one', kind: 'pull_request', action: 'push', url: 'https://x/pull/1', headSha: 'abc' });
  });

  it('takes its URL from a link, a parameter or an earlier step', () => {
    open({ kind: 'pull_request', url: 'https://x/pull/1' }, { params: { properties: { pr: { type: 'object', properties: { url: { type: 'string' } } } } } });
    expect(screen.getByRole<HTMLButtonElement>('radio', { name: 'Earlier step' }).disabled).toBe(true);
    fireEvent.click(screen.getByRole('radio', { name: 'Parameter' }));
    expect(steps()[0]!.url).toEqual({ $cel: 'params.pr.url' });
    const second = { id: 'b', kind: 'pull_request' };
    expect(stepUrls({ steps: [{ id: 'a', kind: 'pull_request' }, second] }, second)).toEqual([{ label: 'a', cel: 'a.pr.url' }]);
    expect(ruledOut({ type: 'object' }, {})).toEqual([]);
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
    expect(steps()[0]!.services).toEqual({ api: { exec: './server', ready: { tcp: '127.0.0.1:{{.port}}' } } });
    expect([screen.queryByLabelText('Version'), screen.getByRole('button', { name: 'More settings' }).getAttribute('aria-expanded')]).toEqual([null, 'false']);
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
