import { useCallback, useMemo } from 'react';
import { useQueryClient } from '@tanstack/react-query';
import { GitCommitList } from '@flanksource/clicky-ui/data';
import type { PRCommitInfo } from '../types';
import { prCommitDiffQuery } from './oneShotQueries';
import { RelativeTime } from './RelativeTime';

// PRCommitList lists a PR's commits with each commit's diff loaded on expand —
// the PR's Commits tab and the commits a merge lands.
export function PRCommitList({ commits, repo, commitURL, className, diffMaxHeightClassName }: {
  commits: PRCommitInfo[];
  repo: string;
  /** The page of a commit on the PR's host; without it, the commit's page on GitHub. */
  commitURL?: (sha: string) => string;
  className?: string;
  diffMaxHeightClassName?: string;
}) {
  const queryClient = useQueryClient();
  const items = useMemo(() => commits.map(commit => ({
    id: commit.oid,
    sha: commit.oid,
    shortSha: commit.oid.slice(0, 7),
    title: commit.messageHeadline,
    body: commit.messageBody,
    authorName: commit.authorName,
    authorLogin: commit.authorLogin,
    authorAvatarUrl: commit.authorAvatarUrl,
    committedAt: commit.committedDate,
    additions: commit.additions,
    deletions: commit.deletions,
    // GitCommitList's built-in count always uses the plural.
    fileCount: commit.changedFiles,
    href: commitURL ? commitURL(commit.oid) : `https://github.com/${repo}/commit/${commit.oid}`,
  })), [commits, repo, commitURL]);

  const loadDiff = useCallback(
    (commit: (typeof items)[number]) => queryClient.fetchQuery(prCommitDiffQuery(repo, commit.sha)),
    [repo, queryClient],
  );

  return (
    <GitCommitList
      commits={items}
      loadDiff={loadDiff}
      renderBadges={({ fileCount }) => fileCount > 0 && (
        <span className="text-xs text-muted-foreground">{fileCount} {fileCount === 1 ? 'file' : 'files'}</span>
      )}
      renderTime={iso => <RelativeTime iso={iso} />}
      className={className}
      diffMaxHeightClassName={diffMaxHeightClassName}
    />
  );
}
