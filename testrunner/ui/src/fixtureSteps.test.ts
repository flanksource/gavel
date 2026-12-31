import { describe, expect, it } from 'vitest';
import type { FieldControl } from '@flanksource/clicky-ui/components';
import { fixtureStepRows, fixtureStepSummary } from './fixtureSteps';

// A row names no icon: the form takes it from the step kind's x-icon in the schema.
function row(step: unknown, index = 0) {
  return fixtureStepSummary({ step, index });
}

describe('fixtureStepSummary', () => {
  it.each([
    ['a named exec step', { name: 'unit tests', exec: 'go test ./...\necho done' }, {
      title: 'unit tests', summary: 'go test ./...', glyph: { tone: 'slate', label: 'exec' },
    }],
    ['a kindless step as exec, titled by its command', { exec: 'make lint' }, {
      title: 'make lint', summary: 'make lint', glyph: { tone: 'slate', label: 'exec' },
    }],
    ['a test step without paths as every package', { kind: 'test', id: 'tests' }, {
      title: 'tests', summary: 'all packages', glyph: { tone: 'emerald', label: 'test' },
    }],
    ['a lint step by its linters', { kind: 'lint', linters: ['golangci-lint', 'tsc'] }, {
      title: 'lint', summary: 'golangci-lint, tsc', glyph: { tone: 'amber', label: 'lint' },
    }],
    ['a PR step by action and url', { kind: 'pull_request', action: 'push', url: 'https://example.com/pr/1' }, {
      title: 'pull_request', summary: 'push https://example.com/pr/1', glyph: { tone: 'violet', label: 'pull_request' },
    }],
    ['a request by its method and address', { kind: 'http', method: 'POST', url: 'https://example.com/users' }, {
      title: 'http', summary: 'POST https://example.com/users', glyph: { tone: 'neutral', label: 'http' },
    }],
    ['a notification by its title', { kind: 'notification', id: 'alert', title: 'Deploy failed', message: 'see the log' }, {
      title: 'alert', summary: 'Deploy failed', glyph: { tone: 'neutral', label: 'notification' },
    }],
    ['a kind without a tone as neutral', { kind: 'services', name: 'db' }, {
      title: 'db', glyph: { tone: 'neutral', label: 'services' },
    }],
  ])('summarizes %s', (_name, step, want) => {
    expect(row(step)).toEqual(want);
  });

  it('badges how the step runs', () => {
    expect(fixtureStepSummary({
      step: { exec: 'true', timeout: '5m', background: true, continueOnError: true }, index: 2,
    }).badges).toEqual(['timeout 5m', 'background', 'continue on error']);
  });

  it('falls back to the row number for a step with nothing to show', () => {
    expect(fixtureStepSummary({ step: null, index: 2 }).title).toBe('Step 3');
  });
});

describe('fixtureStepRows', () => {
  const field = (key: string): FieldControl => ({
    key, kind: 'array', label: key, required: false, arrayDisplay: 'accordion', value: [], onChange: () => {},
    schema: { type: 'array' },
    itemSchema: { type: 'object', properties: { kind: { type: 'string', enum: ['exec'] } } },
  });

  it('gives the document steps a kind-aware row summary and leaves other arrays alone', () => {
    const steps = fixtureStepRows(field('steps'), { key: 'steps', prop: { type: 'array' }, value: [] });
    const other = fixtureStepRows(field('paths'), { key: 'paths', prop: { type: 'array' }, value: [] });

    expect(steps?.itemSummary?.({ item: { exec: 'true' }, index: 0 }).glyph?.label).toBe('exec');
    expect(other?.itemSummary).toBeUndefined();
  });
});
