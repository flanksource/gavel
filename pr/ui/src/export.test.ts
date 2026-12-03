import { describe, expect, it } from 'vitest';
import { sameOriginURL } from './export';

describe('sameOriginURL', () => {
  it('resolves a dashboard route against the page origin', () => {
    expect(sameOriginURL('/prs/acme/1.md?state=open')).toBe(`${window.location.origin}/prs/acme/1.md?state=open`);
  });

  it.each(['//evil.example/prs.md', 'https://evil.example/prs.md'])('refuses %s, which leaves the dashboard origin', route => {
    expect(() => sameOriginURL(route)).toThrow('Refusing to leave the dashboard');
  });
});
