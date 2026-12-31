import { describe, expect, it } from 'vitest';
import { readStep, stepSpan, withinStep, writeStep } from './stepSource';

const YAML = 'kind: Fixture\nsteps:\n  - id: a\n    exec: |\n      one\n\n      # kept\n      two\n\n  # about b\n  - id: b\n    exec: x\nenv:\n  A: 1\n';
const JSON_TEXT = '{\n  "steps": [\n    {\n      "id": "a",\n      "exec": "echo }"\n    },\n    { "id": "b" }\n  ]\n}';

describe('the text of one step', () => {
  it('ends before the next step’s own comment, or the document’s next field', () => {
    expect([stepSpan(YAML, 'yaml', 3), stepSpan(YAML, 'yaml', 11)]).toEqual([{ from: 3, to: 8, indent: 2 }, { from: 11, to: 12, indent: 2 }]);
    expect(readStep(YAML, stepSpan(YAML, 'yaml', 3)!)).toBe('- id: a\n  exec: |\n    one\n\n    # kept\n    two');
  });

  it('is found in a list that is not indented, and in JSON around a brace in a string', () => {
    expect(stepSpan('steps:\n- id: a\n  exec: x\n- id: b\nname: n', 'yaml', 2)).toEqual({ from: 2, to: 3, indent: 0 });
    expect([stepSpan(JSON_TEXT, 'json', 3), stepSpan(JSON_TEXT, 'json', 7)]).toEqual([{ from: 3, to: 6, indent: 4 }, { from: 7, to: 7, indent: 4 }]);
  });

  it('is not cut out where the step shares its lines', () => {
    expect([stepSpan('steps: [{id: a}]', 'yaml', 1), stepSpan('{"steps":[{"id":"a"}]}', 'json', 1), stepSpan('# a', 'markdown', 1), stepSpan('', 'yaml', 9)])
      .toEqual([undefined, { from: 1, to: 1, indent: 0 }, undefined, undefined]);
  });

  it('goes back unchanged, and moves what follows when it grows', () => {
    const span = stepSpan(YAML, 'yaml', 3)!;
    expect(writeStep(YAML, span, readStep(YAML, span)).text).toBe(YAML);
    const grown = writeStep(YAML, span, '- id: a\n  exec: y\n\n  cel: z\n  name: n\n  if: b\n  cwd: c');
    expect(grown.span).toEqual({ from: 3, to: 9, indent: 2 });
    expect(readStep(grown.text, stepSpan(grown.text, 'yaml', 12)!)).toBe('- id: b\n  exec: x');
  });

  it('has the places inside it counted from its own start', () => {
    expect(withinStep([{ line: 4, column: 5 }, { line: 2 }, {}], { from: 3, to: 8, indent: 2 })).toEqual([{ line: 2, column: 3 }]);
  });
});
