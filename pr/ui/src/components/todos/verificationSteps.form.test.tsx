import { useState } from 'react';
import { fireEvent, render, screen } from '@testing-library/react';
import { describe, expect, it } from 'vitest';
import { JsonSchemaForm, type JsonSchemaObject, type JsonSchemaProperty } from '@flanksource/clicky-ui/components';
import { verificationStepRows } from './verificationSteps';

// The shape `gavel fixtures --schema` gives the document's steps: a oneOf with a
// branch per kind, each told apart by a `kind` const; exec alone may omit it.
const branch = (kind: string, extra: Record<string, JsonSchemaProperty>, kindRequired = true): JsonSchemaProperty => ({
  type: 'object',
  title: kind,
  description: `A ${kind} step`,
  required: kindRequired ? ['kind'] : [],
  properties: { kind: { const: kind }, name: { type: 'string', title: 'Name' }, id: { type: 'string', title: 'ID' }, ...extra },
});

const schema: JsonSchemaObject = {
  type: 'object',
  properties: {
    kind: { const: 'Fixture' },
    steps: {
      type: 'array',
      'x-item': { title: ['name', 'id'], noun: 'step', nounPlural: 'steps' },
      items: {
        oneOf: [
          branch('test', { paths: { type: 'array', title: 'Paths', items: { type: 'string' } } }),
          branch('lint', { linters: { type: 'array', title: 'Linters', items: { type: 'string' } } }),
          branch('ai', { prompt: { type: 'string', title: 'Prompt' } }),
          branch('query', { query: { type: 'string', title: 'Query' } }),
          branch('browser', {}),
          branch('services', {}),
          branch('exec', { exec: { type: 'string', title: 'Exec' } }, false),
        ],
      },
    },
  },
};

function Form({ initial }: { initial: Record<string, unknown> }) {
  const [value, setValue] = useState(initial);
  return <JsonSchemaForm schema={schema} value={value} onChange={setValue} pre={[verificationStepRows]} />;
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

    expect(screen.getByRole('combobox', { name: /format/i })).toBeTruthy();
    expect(screen.getByText('Paths')).toBeTruthy();
    expect(screen.queryByText('Exec')).toBeNull();
  });
});
