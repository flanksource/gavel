import { describe, expect, it } from 'vitest';
import { previewRows } from './fixtureRecords';

describe('previewRows', () => {
  it.each([
    ['rows with every column they have', '{"id":1}\n\n{"id":2,"name":"b"}\n', { rows: 2, columns: ['id', 'name'] }],
    ['the first line that is not an object', '{"id":1}\nhello', { line: 2, text: 'hello' }],
    ['a list as not a row', '[1]', { line: 1, text: '[1]' }],
    ['nothing before a run', undefined, undefined],
    ['nothing in empty output', ' \n', undefined],
  ])('reads %s', (_name, stdout, preview) => {
    expect(previewRows(stdout)).toEqual(preview);
  });
});
