import { describe, expect, it } from 'vitest';
import { stepFileUrl } from './stepFiles';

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
