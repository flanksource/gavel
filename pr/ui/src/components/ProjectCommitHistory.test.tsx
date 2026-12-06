import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { render, screen, within } from '@testing-library/react';
import { afterEach, describe, expect, it, vi } from 'vitest';
import { ProjectCommitHistory, type ProjectCommit } from './ProjectCommitHistory';

const commit = (hash: string, subject: string, refs?: ProjectCommit['refs']): ProjectCommit => ({
  hash, subject, refs, authorName: 'Ada', authorEmail: 'ada@example.com', authorDate: '2026-10-13T00:00:00Z',
});

afterEach(() => {
  vi.unstubAllGlobals();
});

function renderHistory(commits: ProjectCommit[], ahead: number) {
  vi.stubGlobal('fetch', vi.fn(async () => Response.json(commits)));
  render(
    <QueryClientProvider client={new QueryClient({ defaultOptions: { queries: { retry: false } } })}>
      <ProjectCommitHistory projectName="acme" base="main" ahead={ahead} generation={1} />
    </QueryClientProvider>,
  );
}

describe('ProjectCommitHistory', () => {
  it('decorates commits with their branches, remote branches and tags like git log', async () => {
    renderHistory([
      commit('b'.repeat(40), 'feat: add b', [{ name: 'feat/b', kind: 'branch', current: true }]),
      commit('a'.repeat(40), 'chore: release', [
        { name: 'main', kind: 'branch' },
        { name: 'v1.0.0', kind: 'tag' },
        { name: 'origin/main', kind: 'remote' },
      ]),
      commit('c'.repeat(40), 'chore: initial'),
    ], 1);

    const rows = within(await screen.findByRole('list', { name: 'Commit history' })).getAllByRole('listitem');

    expect(rows.map(row => Array.from(row.querySelectorAll('[aria-label="Refs"] > span')).map(ref => ref.textContent))).toEqual([
      ['HEAD → feat/b'],
      ['main', 'tag: v1.0.0', 'origin/main'],
      [],
    ]);
    expect(rows.map(row => within(row).queryByRole('img', { name: 'Not on main yet' }) !== null)).toEqual([true, false, false]);
    expect(screen.queryByText('ahead')).toBeNull();
  });
});
