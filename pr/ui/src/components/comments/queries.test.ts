import { EMPTY_INBOX_FILTERS, projectScope, type InboxFilters, type NativeListItem } from '@flanksource/clicky-ui/comments/gavel';
import { describe, expect, it } from 'vitest';
import { cacheQueryString } from '@flanksource/clicky-ui/hooks';
import { commentListingsFromRows, commentListParams } from './queries';

const ui = projectScope('Acme UI');
const api = projectScope('API');
const scopes = [ui, api];

function row(id: string, scopeUri: string): NativeListItem & { scopeUri: string } {
  return {
    id, bodyMarkdown: id, author: { kind: 'user', id: 'ada' }, scopeUri,
    target: { scopeUri, uri: `${scopeUri}/files/a.go`, kind: 'file' },
    status: 'open', phase: 'active', version: 1, unread: false, readVersion: 1,
    createdAt: '2026-11-01T10:00:00Z', updatedAt: '2026-11-01T10:00:00Z',
  };
}

const params = (filters: Partial<InboxFilters>, over = scopes) => commentListParams({ scopes: over, filters: { ...EMPTY_INBOX_FILTERS, ...filters } });

describe('commentListParams', () => {
  it('asks only for the given scopes when no facet is set', () => {
    expect(params({})).toEqual({ scopeUri: `in.("${ui}","${api}")` });
  });

  it('maps each facet to its row field, included values to in and excluded values to not.in', () => {
    expect(params({
      status: { open: 'include', in_progress: 'include' }, phase: { final: 'exclude' },
      author: { ada: 'exclude' }, kind: { page: 'exclude', image: 'exclude' },
    }, [ui])).toEqual({
      scopeUri: `in.("${ui}")`,
      status: ['in.("open","in_progress")'],
      phase: ['not.in.("final")'],
      authorId: ['not.in.("ada")'],
      kind: ['not.in.("page","image")'],
    });
  });

  it('sends an included and an excluded value of one facet as two filters, which the registry ANDs', () => {
    expect(params({ status: { open: 'include', closed: 'exclude' } }).status).toEqual(['in.("open")', 'not.in.("closed")']);
  });

  it('filters on the caller\'s unread flag only when asked', () => {
    expect(params({ unread: true })).toMatchObject({ unread: 'is.true' });
    expect(params({})).not.toHaveProperty('unread');
  });

  it('leaves a scope with a comma or a quote intact through the query string', () => {
    const odd = projectScope('weird, "name"');
    const query = new URLSearchParams(cacheQueryString(params({}, [odd])));
    expect(query.get('scopeUri')).toBe(`in.(${JSON.stringify(odd)})`);
  });
});

describe('commentListingsFromRows', () => {
  const sources = [{ scope: ui, project: 'Acme UI' }, { scope: api, project: 'API' }];

  it('files each row under its own project and keeps a listing for a project without threads', () => {
    const listings = commentListingsFromRows(sources, [row('a', ui), row('b', ui)]);

    expect(listings.map(({ project, threads }) => [project, threads.map(thread => thread.id)])).toEqual([
      ['Acme UI', ['a', 'b']],
      ['API', []],
    ]);
  });

  it('refuses a row from a scope the query did not ask for instead of attributing it elsewhere', () => {
    expect(() => commentListingsFromRows(sources, [row('stray', projectScope('Other'))])).toThrow(/Comment stray belongs to .*Other.*not asked for/);
  });
});
