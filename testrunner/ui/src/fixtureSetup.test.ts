import { describe, expect, it } from 'vitest';
import { checkoutMode, withCheckoutMode, withKey, withWorktreeMode, worktreeMode } from './fixtureSetup';

describe('fixture setup', () => {
  it('reads an unnamed checkout mode as the runner does', () => {
    expect([undefined, {}, { path: '.' }, { url: 'u', path: '.' }, { connection: 'c' }, { mode: 'none', url: 'u' }].map(checkoutMode))
      .toEqual(['none', 'none', 'local', 'remote', 'remote', 'none']);
    expect([undefined, { path: 'x' }, { mode: 'branch' }].map(worktreeMode)).toEqual(['none', 'none', 'branch']);
  });

  it('drops what another mode does not read, and keeps the worktree', () => {
    const remote = { mode: 'remote', url: 'u', ref: 'main', depth: 1, worktree: { mode: 'new', keep: true } };
    expect([withCheckoutMode(remote, 'local'), withCheckoutMode(remote, 'none'), withWorktreeMode(remote.worktree, 'branch'), withWorktreeMode(remote.worktree, 'none')])
      .toEqual([{ mode: 'local', path: '.', ref: 'main', worktree: { mode: 'new', keep: true } }, undefined, { mode: 'branch' }, undefined]);
  });

  it('removes a key left with nothing in it, but keeps an empty list', () => {
    expect([withKey({ a: 1, b: 2 }, 'b', {}), withKey({ a: 1 }, 'b', []), withKey({ a: 1 }, 'a', undefined)]).toEqual([{ a: 1 }, { a: 1, b: [] }, {}]);
  });
});
