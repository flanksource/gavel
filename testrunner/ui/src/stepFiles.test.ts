import { describe, expect, it } from 'vitest';
import { attachedFiles, stepFileUrl } from './stepFiles';

describe('attachedFiles', () => {
  const report = { path: '/w/report.pdf', name: 'report.pdf', mime: 'application/pdf', title: 'Report' };

  it("reads the files a step attached from its detail", () => {
    expect(attachedFiles({ step: { id: 'r' }, files: [report] })).toEqual([report]);
  });

  it.each([undefined, {}, { files: null }])('has no files for a detail without any (%j)', detail => {
    expect(attachedFiles(detail)).toEqual([]);
  });

  it.each([
    ['a non-array', { files: {} }, 'detail.files must be an array'],
    ['a non-object entry', { files: ['report.pdf'] }, 'detail.files[0] must be an object'],
    ['a missing mime', { files: [{ ...report, mime: undefined }] }, 'detail.files[0].mime must be a non-empty string'],
    ['a non-string title', { files: [{ ...report, title: 3 }] }, 'detail.files[0].title must be a string'],
  ])('fails loudly on %s', (_name, detail, message) => {
    expect(() => attachedFiles(detail)).toThrow(message);
  });
});

describe('stepFileUrl', () => {
  const path = '/work/out dir/report #1.html';
  const encoded = '%2Fwork%2Fout%20dir%2Freport%20%231.html';

  it("serves an attached file's path from the server's step-files endpoint, url-encoded", () => {
    expect(stepFileUrl('')(path)).toBe(`/api/step-files?path=${encoded}`);
  });

  it("keeps the page's base, so a multi-run server's file route is used", () => {
    expect(stepFileUrl('/results/r9')(path)).toBe(`/results/r9/api/step-files?path=${encoded}`);
  });
});
