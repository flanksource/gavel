import { useState } from 'react';
import { fireEvent, render, screen, within } from '@testing-library/react';
import { describe, expect, it } from 'vitest';
import type { JsonSchemaObject, JsonSchemaProperty } from '@flanksource/clicky-ui/components';
import { FixtureForm } from './components/FixtureForm';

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

function Form({ initial }: { initial: Record<string, unknown> }) {
  const [value, setValue] = useState(initial);
  return <><FixtureForm schema={schema} value={value} onChange={setValue} /><output>{JSON.stringify(value)}</output></>;
}

const row = (title: string) => {
  const found = screen.getAllByRole('button', { name: new RegExp(title) }).find(button => button.hasAttribute('aria-expanded'));
  if (!found) throw new Error(`no row titled ${title}`);
  return found;
};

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

  it('picks whether an argument is text, CEL or a file, keeping what each held', () => {
    render(<Form initial={{ kind: 'Fixture', steps: [{ name: 'unit', exec: 'printf', args: ['hi', '-n'] }] }} />);
    fireEvent.click(row('unit'));
    const args = () => (written().steps as { args: unknown[] }[])[0]!.args;
    const source = () => screen.getAllByRole('radiogroup', { name: /source/ })[0]!;
    const input = () => source().parentElement!.querySelector('input')!;

    fireEvent.click(within(source()).getByRole('radio', { name: 'File' }));
    fireEvent.change(input(), { target: { value: 'a.json' } });
    fireEvent.change(screen.getByLabelText('File format'), { target: { value: 'json' } });
    expect(args()).toEqual([{ $file: 'a.json', format: 'json' }, '-n']);

    fireEvent.click(within(source()).getByRole('radio', { name: 'CEL' }));
    fireEvent.change(input(), { target: { value: 'build.stdout' } });
    expect(args()).toEqual([{ $cel: 'build.stdout' }, '-n']);

    fireEvent.click(within(source()).getByRole('radio', { name: 'Text' }));
    expect(args()).toEqual(['hi', '-n']);
    fireEvent.change(input(), { target: { value: '' } });
    expect(args()).toEqual(['', '-n']);
  });
});
