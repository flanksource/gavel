import { afterEach, describe, expect, it, vi } from 'vitest';
import {
  FixtureEditConflict,
  editorSchema,
  fetchFixtureListing,
  fixtureFolders,
  fixtureTree,
  saveFixture,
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
