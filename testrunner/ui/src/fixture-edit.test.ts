import { afterEach, describe, expect, it, vi } from 'vitest';
import {
  FixtureEditConflict,
  copyName,
  documentStep,
  editableFixture,
  editorSchema,
  fetchFixtureListing,
  findStep,
  fixtureFolders,
  fixtureTree,
  hasFixtureResults,
  saveFixture,
  stepKey,
  type FixtureEditFile,
  type FixtureTreeNode,
} from './fixture-edit';

const file = (root: string, rel: string): FixtureEditFile => ({
  path: `${root}/${rel}`, rel, root, format: 'yaml', size: 1, mod_time: '2026-12-20T00:00:00Z',
});

describe('fixture editor helpers', () => {
  afterEach(() => vi.unstubAllGlobals());

  it('groups files by folder, naming the root only when there are several', () => {
    const files = [file('/w', 'a.fixture.yaml'), file('/w', 'x/b.fixture.yaml'), file('/w', 'x/c.fixture.yaml')];
    expect(fixtureFolders(files, 1).map(f => [f.label, f.files.map(x => x.rel)])).toEqual([
      ['.', ['a.fixture.yaml']],
      ['x', ['x/b.fixture.yaml', 'x/c.fixture.yaml']],
    ]);
    expect(fixtureFolders([file('/w/one', 'a.fixture.yaml'), file('/w/two', 'a.fixture.yaml')], 2).map(f => f.label))
      .toEqual(['one', 'two']);
  });

  it('picks the document schema for YAML/JSON and the frontmatter schema for markdown', () => {
    const bundle = { document: { type: 'object' as const, title: 'doc' }, frontmatter: { type: 'object' as const, title: 'fm' } };
    expect([editorSchema(bundle, 'yaml')?.title, editorSchema(bundle, 'json')?.title, editorSchema(bundle, 'markdown')?.title, editorSchema(null, 'yaml')])
      .toEqual(['doc', 'doc', 'fm', null]);
  });

  it('nests each file\'s steps under their sections, with kind, section and format icons', () => {
    const docs: FixtureEditFile = { ...file('/w', 'docs.fixture.md'), format: 'markdown', steps: [
      { name: 'Setup', type: 'section', depth: 0 },
      { name: 'greet', type: 'test', kind: 'exec', icon: 'terminal', line: 4, depth: 1 },
      { name: 'untyped', type: 'test', depth: 1 },
      { name: 'verify', type: 'test', kind: 'query', icon: 'database', line: 9, depth: 0 },
    ] };
    const shape = (nodes: FixtureTreeNode[]): unknown[] => nodes.map(n => [n.label, n.icon, ...(n.children.length ? [shape(n.children)] : [])]);
    expect(shape(fixtureTree([docs, { ...file('/w', 'bad.fixture.yaml'), parse_error: 'boom' }], 1))).toEqual([
      ['docs.fixture.md', 'file-text', [['Setup', 'list-tree', [['greet', 'terminal'], ['untyped', 'file-text']]], ['verify', 'database']]],
      ['bad.fixture.yaml', 'warning-triangle'],
    ]);
  });

  it('keeps folders as tree nodes once there is more than the top folder', () => {
    const tree = fixtureTree([file('/w', 'a.fixture.yaml'), file('/w', 'x/b.fixture.yaml')], 1);
    expect(tree.map(n => [n.type, n.label, n.children.map(c => c.label)])).toEqual([
      ['folder', '.', ['a.fixture.yaml']],
      ['folder', 'x', ['b.fixture.yaml']],
    ]);
  });

  it('names a step by its id, or its place when it has none', () => {
    const steps = [{ id: 'build', name: 'Build', type: 'test', depth: 0 }, { name: 'untitled', type: 'test', depth: 0 }];
    expect([stepKey(steps, 0), stepKey(steps, 1), findStep(steps, 'build'), findStep(steps, '2'), findStep(steps, '3'), findStep(steps, 'gone')])
      .toEqual(['build', '2', 0, 1, -1, -1]);
  });

  it('finds a step\'s place in the document past monitors, and none for nested steps', () => {
    const steps = [
      { name: 'watch', type: 'monitor', depth: 0 }, { name: 'one', type: 'test', depth: 0 },
      { name: 'watch', type: 'monitor', depth: 1 }, { name: 'two', type: 'test', depth: 0 }, { name: 'nested', type: 'test', depth: 1 },
    ];
    expect(steps.map((_, i) => documentStep(steps, i))).toEqual([-1, 0, -1, 1, -1]);
  });

  it('matches a result to its file by absolute path, only under the editor\'s roots', () => {
    const listing = { roots: [{ path: '/w', dir: true }], files: [file('/w', 'x/a.fixture.yaml')] };
    const result = (over: object) => ({ name: 's', framework: 'fixture', file: 'a.fixture.yaml', work_dir: '/w/x', detail: {}, ...over });
    expect([
      editableFixture(listing, result({}))?.rel, editableFixture(listing, result({ file: '/w/x/a.fixture.yaml', work_dir: '/other' }))?.rel,
      editableFixture(listing, result({ work_dir: '/other' })), editableFixture(null, result({})),
      hasFixtureResults([{ name: 'root', children: [result({})] }], '/w/x/a.fixture.yaml'), hasFixtureResults([result({})], '/w/b.fixture.yaml'),
    ]).toEqual(['x/a.fixture.yaml', 'x/a.fixture.yaml', undefined, undefined, true, false]);
  });

  it('names a copy after its file, skipping names in use', () => {
    const files = [file('/w', 'x/a.fixture.yaml'), file('/w', 'x/a-copy.fixture.yaml')];
    expect([copyName(files[0]!, [files[0]!]), copyName(files[0]!, files)]).toEqual(['x/a-copy.fixture.yaml', 'x/a-copy-2.fixture.yaml']);
  });

  it('reads a 404 listing as an editor that is not enabled', async () => {
    vi.stubGlobal('fetch', vi.fn(async () => new Response('not enabled', { status: 404 })));
    await expect(fetchFixtureListing()).resolves.toBeNull();
  });

  it('turns a 409 save into a conflict carrying the server reason', async () => {
    vi.stubGlobal('fetch', vi.fn(async () => new Response('a.yaml changed on disk\n', { status: 409 })));
    const saved = saveFixture({ path: '/w/a.yaml', content: 'x', base_mod_time: 't' });
    await expect(saved).rejects.toBeInstanceOf(FixtureEditConflict);
    await expect(saved).rejects.toThrow('a.yaml changed on disk');
  });

  it('reports other failures with the status and body', async () => {
    vi.stubGlobal('fetch', vi.fn(async () => new Response('boom', { status: 500 })));
    await expect(fetchFixtureListing()).rejects.toThrow('list fixtures: 500 boom');
  });
});
