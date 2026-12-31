import { expect, it } from 'vitest';
import { setupRoute, bookmarklet } from './setup';

it('keeps the complete review destination through setup', () => {
  const target = 'https://example.org/path?q=a&x=b#section';
  expect(setupRoute(new URL('https://dashboard.test/review/?method=bookmarklet&step=2#' + target)))
    .toEqual({ method: 'bookmarklet', step: 2, target });
});

it.each(['javascript:alert(1)', 'https://user:pass@example.org/', 'file:///a'])('rejects %s', url => {
  expect(() => setupRoute(new URL('https://dashboard.test/review/#' + url))).toThrow();
});

it('loads the script only from the installing dashboard', () => {
  expect(bookmarklet('https://dashboard.test')).toContain('https://dashboard.test/_assets/review/bookmarklet.js');
});
