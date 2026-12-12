import { QueryClient } from '@tanstack/react-query';
import { cacheQueryString, cacheResourceKey, type CacheResourcePage } from '@flanksource/clicky-ui/hooks';
import { describe, expect, it } from 'vitest';
import { CACHE_BASE, filterEq, filterIn, filterNotIn, invalidateListing, listingKey, patchListingRows, snapshotListing } from './cacheListings';
import { quotedInValues } from './testSupport/cacheResponse';

interface Row { id: string; title: string }

const page = (rows: Row[]): CacheResourcePage<Row> => ({ rows, total: rows.length, cursor: null });
const key = (resource: 'todos' | 'prs', params: Record<string, string>) => cacheResourceKey(CACHE_BASE, resource, params, true);

describe('PostgREST operands', () => {
  // The registry splits an in-list on top-level commas and reads quoted items with Go's strconv.Unquote.
  const awkward = ['plain', 'gavel://project/Acme UI', 'a,b', 'paren (x)', 'say "hi"', 'back\\slash', 'dotted.name'];

  it.each(awkward)('quotes %j so it survives an eq operand', value => {
    expect(filterEq(value)).toBe(`eq.${JSON.stringify(value)}`);
  });

  it('round-trips every awkward value through an in list', () => {
    expect(quotedInValues(filterIn(awkward))).toEqual(awkward);
  });

  it('negates an in list with the not. prefix the registry parses', () => {
    expect(filterNotIn(['closed', 'a,b'])).toBe('not.in.("closed","a,b")');
    expect(quotedInValues(filterNotIn(['closed', 'a,b']))).toEqual(['closed', 'a,b']);
  });

  it('survives query-string encoding as one parameter per repeated filter', () => {
    const query = cacheQueryString({ status: [filterIn(['open']), filterNotIn(['closed'])], scopeUri: filterIn(['x,y']) });
    expect(new URLSearchParams(query).getAll('status')).toEqual(['in.("open")', 'not.in.("closed")']);
    expect(new URLSearchParams(query).get('scopeUri')).toBe('in.("x,y")');
  });
});

describe('listing cache helpers', () => {
  const todosA = key('todos', { dir: filterEq('/a') });
  const todosB = key('todos', { hidden: 'is.false' });
  const prs = key('prs', { order: 'updatedAt.desc' });

  function seeded() {
    const client = new QueryClient();
    client.setQueryData(todosA, page([{ id: '1', title: 'one' }, { id: '2', title: 'two' }]));
    client.setQueryData(todosB, page([{ id: '1', title: 'one' }]));
    client.setQueryData(prs, page([{ id: '1', title: 'pr' }]));
    return client;
  }
  const titles = (client: QueryClient, queryKey: readonly unknown[]) => client.getQueryData<CacheResourcePage<Row>>(queryKey)?.rows.map(row => row.title);

  it('rewrites the rows of every query of one resource and no other resource', () => {
    const client = seeded();

    patchListingRows<Row>(client, 'todos', rows => rows.map(row => row.id === '1' ? { ...row, title: 'patched' } : row));

    expect(titles(client, todosA)).toEqual(['patched', 'two']);
    expect(titles(client, todosB)).toEqual(['patched']);
    expect(titles(client, prs)).toEqual(['pr']);
  });

  it('restores every cached page of a resource from a snapshot taken before an optimistic change', () => {
    const client = seeded();
    const restore = snapshotListing<Row>(client, 'todos');
    patchListingRows<Row>(client, 'todos', () => []);
    expect(titles(client, todosA)).toEqual([]);

    restore();

    expect(titles(client, todosA)).toEqual(['one', 'two']);
    expect(titles(client, todosB)).toEqual(['one']);
  });

  it('invalidates every query of one resource only', async () => {
    const client = seeded();

    await invalidateListing(client, 'todos');

    expect(client.getQueryState(todosA)?.isInvalidated).toBe(true);
    expect(client.getQueryState(todosB)?.isInvalidated).toBe(true);
    expect(client.getQueryState(prs)?.isInvalidated).toBe(false);
  });

  it('keys a resource under the prefix its change feed invalidates', () => {
    expect(listingKey('todos')).toEqual(['cache-resource', CACHE_BASE, 'todos']);
    expect(todosA.slice(0, 3)).toEqual(listingKey('todos'));
  });
});
