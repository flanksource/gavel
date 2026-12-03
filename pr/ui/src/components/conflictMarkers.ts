export type ConflictChoice = 'ours' | 'theirs' | 'both';

/**
 * One <<<<<<< … >>>>>>> region of a conflicted file. start and end are the
 * 0-based lines of its opening and closing markers; base is set for diff3
 * output (a ||||||| section).
 */
export interface ConflictBlock {
  start: number;
  end: number;
  ours: string[];
  base?: string[];
  theirs: string[];
}

// Same rule as the server's: a marker alone on its line, or followed by a label.
const isMarker = (line: string, marker: string) => line === marker || line.startsWith(`${marker} `);
const MARKERS = ['<<<<<<<', '|||||||', '>>>>>>>'];

/** The 1-based line of the first conflict marker, or 0 when none remains. */
export function conflictMarkerLine(content: string): number {
  const index = content.split('\n').findIndex(raw => {
    const line = raw.replace(/\r$/, '');
    return MARKERS.some(marker => isMarker(line, marker));
  });
  return index + 1;
}

export function parseConflictBlocks(content: string): ConflictBlock[] {
  const blocks: ConflictBlock[] = [];
  let open: (ConflictBlock & { section: 'ours' | 'base' | 'theirs' }) | null = null;
  content.split('\n').forEach((raw, index) => {
    const line = raw.replace(/\r$/, '');
    if (!open) {
      if (isMarker(line, '<<<<<<<')) open = { start: index, end: index, ours: [], theirs: [], section: 'ours' };
      return;
    }
    if (open.section === 'ours' && isMarker(line, '|||||||')) {
      open.section = 'base';
      open.base = [];
    } else if (open.section !== 'theirs' && line === '=======') {
      open.section = 'theirs';
    } else if (open.section === 'theirs' && isMarker(line, '>>>>>>>')) {
      const { section: _section, ...block } = open;
      blocks.push({ ...block, end: index });
      open = null;
    } else {
      (open.section === 'base' ? open.base! : open[open.section]).push(raw);
    }
  });
  return blocks;
}

const chosen = (block: ConflictBlock, choice: ConflictChoice) =>
  choice === 'ours' ? block.ours : choice === 'theirs' ? block.theirs : [...block.ours, ...block.theirs];

/** Replaces one block (by index), or every block, with the chosen side. */
export function resolveConflictBlocks(content: string, choice: ConflictChoice, only?: number): string {
  const lines = content.split('\n');
  const blocks = parseConflictBlocks(content);
  // Back to front, so earlier blocks keep their line numbers.
  blocks.map((block, index) => ({ block, index })).reverse().forEach(({ block, index }) => {
    if (only === undefined || only === index) lines.splice(block.start, block.end - block.start + 1, ...chosen(block, choice));
  });
  return lines.join('\n');
}
