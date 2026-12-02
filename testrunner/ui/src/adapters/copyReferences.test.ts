import { afterEach, describe, expect, it, vi } from 'vitest';
import { copyCurrentViewForAgent } from '../export';
import { parseRoute } from '../routes';
import type { Test } from '../types';
import { promptReferences, recordStoreReferences } from './copyReferences';

const RUN_FILE = '/repo/.gavel/run-2026-11-30T12-57-23Z.json';
const STORE_PATH = '/repo/.gavel/records/d365.db';

const recorded = (name: string, path: string, stream: string): Test => ({
  name,
  framework: 'fixture',
  detail: { outputs: { records: { store: 'd365', path, kind: 'callbacks', stream, rowCount: 37 } } },
});

describe('recordStoreReferences', () => {
  it('cites each record store a node and its steps recorded into, once, by its database path', () => {
    const fixture: Test = {
      name: 'd365-callback-reconcile.fixture.yaml',
      framework: 'fixture',
      children: [recorded('callbacks', STORE_PATH, 'callbacks-1'), recorded('derived', STORE_PATH, 'derived-1'), { name: 'send', framework: 'fixture' }],
    };
    expect(recordStoreReferences(fixture)).toEqual([{ label: 'Record store d365 (callbacks, stream callbacks-1)', value: STORE_PATH }]);
  });

  it('cites nothing for a step without a record ref', () => {
    expect(recordStoreReferences({ name: 'send', framework: 'fixture', detail: { outputs: { json: { failed: 0 } } } })).toEqual([]);
  });
});

describe('promptReferences', () => {
  it('leads with the saved run file, then the record stores', () => {
    expect(promptReferences(RUN_FILE, recorded('callbacks', STORE_PATH, 's1')).map(ref => ref.value)).toEqual([RUN_FILE, STORE_PATH]);
  });

  it('cites no run file before the run is saved', () => {
    expect(promptReferences(undefined)).toEqual([]);
  });
});

describe('copyCurrentViewForAgent', () => {
  afterEach(() => vi.unstubAllGlobals());

  it('names the references on disk between the source URL and the export', async () => {
    const writeText = vi.fn().mockResolvedValue(undefined);
    vi.stubGlobal('navigator', { ...navigator, clipboard: { writeText } });
    vi.stubGlobal('fetch', vi.fn().mockResolvedValue(new Response('# derived\nfailed', { status: 200 })));
    const state = parseRoute({ pathname: '/tests/d365-callback-reconcile-fixture-yaml/derived', search: '' });

    await copyCurrentViewForAgent(state, promptReferences(RUN_FILE, recorded('derived', STORE_PATH, 'derived-1')));

    const prompt = String(writeText.mock.calls[0]?.[0]);
    expect(prompt).toContain(['References on disk:', `- Full results: ${RUN_FILE}`, `- Record store d365 (callbacks, stream derived-1): ${STORE_PATH}`].join('\n'));
    expect(prompt.indexOf('Source URL:')).toBeLessThan(prompt.indexOf('References on disk:'));
    expect(prompt.indexOf('References on disk:')).toBeLessThan(prompt.indexOf('```md'));
  });
});
