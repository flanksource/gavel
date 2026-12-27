export interface RecordColumn { name: string; [key: string]: unknown }

/** What a command's output looks like as rows: how many, and the columns they have, or the first line that is not one. */
export type RowPreview = { rows: number; columns: string[] } | { line: number; text: string };

const isRow = (value: unknown): value is Record<string, unknown> => value !== null && typeof value === 'object' && !Array.isArray(value);

function parse(line: string): unknown {
  try { return JSON.parse(line); } catch { return undefined; }
}

/** Reads output as NDJSON, one object per line. Undefined when there is none to read. */
export function previewRows(stdout: unknown): RowPreview | undefined {
  if (typeof stdout !== 'string' || stdout.trim() === '') return undefined;
  const columns = new Set<string>();
  let rows = 0;
  for (const [i, text] of stdout.split('\n').entries()) {
    if (text.trim() === '') continue;
    const row = parse(text);
    if (!isRow(row)) return { line: i + 1, text: text.slice(0, 80) };
    Object.keys(row).forEach(name => columns.add(name));
    rows += 1;
  }
  return { rows, columns: [...columns] };
}
