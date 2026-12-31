import type { FixtureFormat } from './fixture-edit';

/** The lines one step takes in its file, counted from 1, and how far they are indented. */
export interface StepSpan { from: number; to: number; indent: number }

const indentOf = (line: string): number => line.length - line.trimStart().length;
const isText = (line: string): boolean => line.trim() !== '' && !line.trimStart().startsWith('#');

function yamlEnd(lines: readonly string[], from: number, indent: number): number {
  const next = lines.findIndex((line, i) => i >= from && line.trim() !== '' && indentOf(line) <= indent && !line.trimStart().startsWith('#'));
  let to = next < 0 ? lines.length : next;
  // Blank lines and comments before the next step belong to it.
  while (to > from && !isText(lines[to - 1]!) && (lines[to - 1]!.trim() === '' || indentOf(lines[to - 1]!) <= indent)) to -= 1;
  return to;
}

function jsonEnd(lines: readonly string[], from: number): number | undefined {
  let depth = 0;
  let quoted = false;
  for (let at = from - 1; at < lines.length; at += 1) {
    const line = lines[at]!;
    for (let i = 0; i < line.length; i += 1) {
      const char = line[i];
      if (quoted) {
        if (char === '\\') i += 1;
        else if (char === '"') quoted = false;
      } else if (char === '"') quoted = true;
      else if (char === '{' || char === '[') depth += 1;
      else if (char === '}' || char === ']') {
        depth -= 1;
        if (depth === 0) return /^,?\s*$/.test(line.slice(i + 1)) ? at + 1 : undefined;
      }
    }
  }
  return undefined;
}

/** Where the step that starts on line is, or undefined when it does not have its lines to itself. */
export function stepSpan(text: string, format: FixtureFormat, line: number): StepSpan | undefined {
  const lines = text.split('\n');
  const first = lines[line - 1];
  if (first === undefined) return undefined;
  const indent = indentOf(first);
  if (format === 'yaml' && /^\s*-(\s|$)/.test(first)) return { from: line, to: yamlEnd(lines, line, indent), indent };
  const to = format === 'json' && first.trimStart().startsWith('{') ? jsonEnd(lines, line) : undefined;
  return to === undefined ? undefined : { from: line, to, indent };
}

/** The step's own text, without the indentation it has in the file. */
export const readStep = (text: string, { from, to, indent }: StepSpan): string =>
  text.split('\n').slice(from - 1, to).map(line => line.slice(Math.min(indent, indentOf(line)))).join('\n');

/** Puts the step's text back in its place, and says where it is now. */
export function writeStep(text: string, span: StepSpan, step: string): { text: string; span: StepSpan } {
  const lines = text.split('\n');
  const own = step.split('\n').map(line => (line.trim() === '' ? line : ' '.repeat(span.indent) + line));
  return { text: [...lines.slice(0, span.from - 1), ...own, ...lines.slice(span.to)].join('\n'), span: { ...span, to: span.from + own.length - 1 } };
}

/** Moves places in the file to places in the step's text, leaving out those elsewhere. */
export function withinStep<T extends { line?: number; column?: number }>(places: readonly T[], { from, to, indent }: StepSpan): T[] {
  return places.flatMap(place => (place.line && place.line >= from && place.line <= to
    ? [{ ...place, line: place.line - from + 1, ...(place.column ? { column: Math.max(1, place.column - indent) } : {}) }] : []));
}
