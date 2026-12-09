// @vitest-environment node
import { dirname, resolve } from 'node:path';
import { existsSync } from 'node:fs';
import { fileURLToPath } from 'node:url';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import type { ConfigEnv } from 'vite';
import config from '../vite.config';

// The sibling checkout's package.json, so the spec runs without one (CI).
const siblingExports = {
  '.': { import: './dist/index.js' },
  './components': './dist/components.js',
  './styles.css': './dist/styles.css',
  './mdx-editor.css': './dist/mdx-editor.css',
};

vi.mock('node:fs', async importOriginal => {
  const actual = await importOriginal<typeof import('node:fs')>();
  return {
    ...actual,
    existsSync: vi.fn(() => true),
    readFileSync: vi.fn((path: Parameters<typeof actual.readFileSync>[0], ...rest: unknown[]) =>
      String(path).endsWith('clicky-ui/packages/ui/package.json')
        ? JSON.stringify({ exports: siblingExports })
        : (actual.readFileSync as (...args: unknown[]) => unknown)(path, ...rest)),
  };
});

async function aliases(command: ConfigEnv['command']) {
  if (typeof config !== 'function') throw new Error('Expected a Vite config factory');
  const resolved = await config({ command, mode: command === 'serve' ? 'development' : 'production' });
  return resolved.resolve?.alias;
}

describe('Clicky UI dependency resolution', () => {
  beforeEach(() => vi.stubEnv('CI', 'false'));
  afterEach(() => {
    vi.unstubAllEnvs();
    vi.mocked(existsSync).mockReturnValue(true);
  });

  it('uses local JavaScript and generated CSS when serving the dev UI', async () => {
    const localPackage = resolve(dirname(fileURLToPath(import.meta.url)), '../../../../clicky-ui/packages/ui');
    expect(await aliases('serve')).toEqual(expect.arrayContaining([
      { find: /^@flanksource\/clicky-ui$/, replacement: resolve(localPackage, 'src/index.ts') },
      { find: /^@flanksource\/clicky-ui\/components$/, replacement: resolve(localPackage, 'src/components.ts') },
      { find: /^@flanksource\/clicky-ui\/styles\.css$/, replacement: resolve(localPackage, 'dist/styles.css') },
      { find: /^@flanksource\/clicky-ui\/mdx-editor\.css$/, replacement: resolve(localPackage, 'dist/mdx-editor.css') },
    ]));
  });

  it('uses the same local exports for production builds and the dev UI', async () => {
    expect(await aliases('build')).toEqual(await aliases('serve'));
  });

  it.each([
    { condition: 'when the sibling checkout is absent', ci: 'false', siblingExists: false },
    { condition: 'in CI even with a sibling checkout', ci: 'true', siblingExists: true },
  ])('uses the published package $condition', async ({ ci, siblingExists }) => {
    vi.stubEnv('CI', ci);
    vi.mocked(existsSync).mockReturnValue(siblingExists);
    const localAliases = expect.arrayContaining([
      expect.objectContaining({ replacement: expect.stringContaining('clicky-ui/packages/ui') }),
    ]);
    expect(await aliases('serve')).not.toEqual(localAliases);
    expect(await aliases('build')).not.toEqual(localAliases);
  });
});
