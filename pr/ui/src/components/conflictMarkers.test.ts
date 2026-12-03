import { describe, expect, it } from 'vitest';
import { conflictMarkerLine, parseConflictBlocks, resolveConflictBlocks } from './conflictMarkers';

const twoBlocks = [
  'package git',
  '<<<<<<< HEAD',
  'func Merge() error {',
  '=======',
  'func Merge(opts Options) error {',
  '>>>>>>> caed350e (feat: options)',
  '\treturn nil',
  '<<<<<<< HEAD',
  '// upstream',
  '||||||| base',
  '// original',
  '=======',
  '// branch',
  '>>>>>>> caed350e (feat: options)',
  '}',
  '',
].join('\n');

describe('conflict markers', () => {
  it('parses two-way and diff3 blocks with their line ranges and sides', () => {
    expect(parseConflictBlocks(twoBlocks)).toEqual([
      { start: 1, end: 5, ours: ['func Merge() error {'], theirs: ['func Merge(opts Options) error {'] },
      { start: 7, end: 13, ours: ['// upstream'], base: ['// original'], theirs: ['// branch'] },
    ]);
  });

  it.each([
    { choice: 'ours' as const, only: undefined, want: ['package git', 'func Merge() error {', '\treturn nil', '// upstream', '}', ''] },
    { choice: 'theirs' as const, only: undefined, want: ['package git', 'func Merge(opts Options) error {', '\treturn nil', '// branch', '}', ''] },
    { choice: 'both' as const, only: 1, want: ['package git', '<<<<<<< HEAD', 'func Merge() error {', '=======', 'func Merge(opts Options) error {', '>>>>>>> caed350e (feat: options)', '\treturn nil', '// upstream', '// branch', '}', ''] },
  ])('resolves $choice for block $only', ({ choice, only, want }) => {
    expect(resolveConflictBlocks(twoBlocks, choice, only)).toBe(want.join('\n'));
  });

  it('reports the first marker line, ignoring a bare ======= underline', () => {
    expect(conflictMarkerLine(twoBlocks)).toBe(2);
    expect(conflictMarkerLine('Title\n=======\nbody\n')).toBe(0);
    expect(conflictMarkerLine(resolveConflictBlocks(twoBlocks, 'ours'))).toBe(0);
  });
});
