import { useQuery, useQueryClient } from '@tanstack/react-query';
import { ActionError, GitCommitList, type GitDiffPayload } from '@flanksource/clicky-ui/data';
import { UiGitCommit } from '@flanksource/clicky-ui/icons';
import { fetchJSON } from '../query';
import { ageShort } from '../utils';
import { useNow } from '../useNow';
import { projectApiUrl } from './projectApiUrl';
import { todoQueryKeys } from './todos/todoQueries';

/** A ref decorating a commit, as `git log --decorate` shows it. */
export interface ProjectCommitRef {
  name: string;
  kind: 'head' | 'branch' | 'remote' | 'tag' | 'other';
  /** HEAD is on this local branch. */
  current?: boolean;
}

/** GET /api/projects/{name}/commits: one commit of a checkout's history. */
export interface ProjectCommit {
  hash: string;
  subject: string;
  body?: string;
  authorName: string;
  authorEmail: string;
  authorDate: string;
  refs?: ProjectCommitRef[];
}

// git log's decoration colours: HEAD cyan, local branches green, remote branches red, tags yellow.
const REF_CLASS: Record<ProjectCommitRef['kind'], string> = {
  head: 'border-cyan-500/40 bg-cyan-500/10 text-cyan-700 dark:text-cyan-400',
  branch: 'border-green-500/40 bg-green-500/10 text-green-700 dark:text-green-400',
  remote: 'border-red-500/40 bg-red-500/10 text-red-700 dark:text-red-400',
  tag: 'border-amber-500/40 bg-amber-500/10 text-amber-700 dark:text-amber-400',
  other: 'border-border bg-muted text-muted-foreground',
};

const REF_TITLE: Record<ProjectCommitRef['kind'], string> = {
  head: 'Detached HEAD',
  branch: 'Local branch',
  remote: 'Remote-tracking branch',
  tag: 'Tag',
  other: 'Ref',
};

/** A commit's refs as git log decorates them: `HEAD -> main`, `tag: v1.0`, `origin/main`. */
export function CommitRefs({ refs }: { refs?: readonly ProjectCommitRef[] }) {
  if (!refs?.length) return null;
  return (
    <span aria-label="Refs" className="flex shrink-0 flex-wrap items-center gap-1">
      {refs.map(ref => (
        <span
          key={`${ref.kind}:${ref.name}`}
          className={`rounded border px-1.5 py-0.5 font-mono text-[10px] font-medium ${REF_CLASS[ref.kind]}`}
          title={ref.current ? `HEAD is on local branch ${ref.name}` : `${REF_TITLE[ref.kind]} ${ref.name}`}
        >
          {ref.current && <span className="text-cyan-700 dark:text-cyan-400">HEAD → </span>}
          {ref.kind === 'tag' && 'tag: '}
          {ref.name}
        </span>
      ))}
    </span>
  );
}

function parseCommits(payload: unknown): ProjectCommit[] {
  if (!Array.isArray(payload) || !payload.every(item => typeof item?.hash === 'string' && typeof item.subject === 'string'
    && typeof item.authorName === 'string' && typeof item.authorDate === 'string')) {
    throw new Error(`Load commit history: invalid response ${JSON.stringify(payload)?.slice(0, 120)}`);
  }
  return payload as ProjectCommit[];
}

/**
 * Checkouts include base history. A branch review lists only commits ahead of base.
 */
export function ProjectCommitHistory({ projectName, worktree, branch, base, ahead, generation }: {
  projectName: string;
  worktree?: string;
  branch?: { name: string; dir: string };
  base: string;
  ahead: number;
  generation: number;
}) {
  useNow();
  const client = useQueryClient();
  const query = useQuery({
    queryKey: ['projects', projectName, 'commits', worktree ?? '', generation, branch?.name],
    queryFn: async ({ signal }) => parseCommits(await fetchJSON<unknown>({
      url: projectApiUrl({ projectName, resource: 'commits', worktree, query: branch ? [['branch', branch.name], ['limit', '500']] : [] }),
      signal,
      context: `Load commit history of ${projectName}`,
    })),
  });
  if (query.isPending) return <p role="status" className="p-4 text-sm text-muted-foreground">Loading commits…</p>;
  if (query.error) return <div className="p-4"><ActionError error={query.error} title="Could not load commits" /></div>;
  if (query.data.length === 0) return <p className="p-4 text-sm text-muted-foreground">No commits yet.</p>;
  if (branch) {
    return <GitCommitList
      commits={query.data.map(commit => ({
        sha: commit.hash, title: commit.subject, body: commit.body, refs: commit.refs,
        authorName: commit.authorName, committedAt: commit.authorDate,
      }))}
      renderBadges={commit => <CommitRefs refs={commit.refs} />}
      loadDiff={commit => client.fetchQuery({
        queryKey: todoQueryKeys.commitDiff(branch.dir, commit.sha, '', ''),
        queryFn: ({ signal }) => fetchJSON<GitDiffPayload>({
          url: `/api/todos/commits/diff?${new URLSearchParams({ dir: branch.dir, hash: commit.sha })}`,
          context: `Load diff for ${commit.sha}`,
          signal,
        }),
        staleTime: Infinity,
      })}
    />;
  }
  return (
    <ol aria-label="Commit history" className="divide-y divide-border">
      {query.data.map((commit, index) => (
        <li key={commit.hash} className="flex items-start gap-2 px-3 py-2 md:px-4">
          {index < ahead
            ? <span role="img" aria-label={`Not on ${base} yet`} title={`Not on ${base} yet`} className="mt-0.5 shrink-0 text-amber-600 dark:text-amber-400"><UiGitCommit /></span>
            : <UiGitCommit className="mt-0.5 shrink-0 text-muted-foreground" />}
          <div className="min-w-0 flex-1">
            <div className="flex items-center gap-2">
              <span className="min-w-0 flex-1 truncate text-sm text-foreground" title={commit.body ? `${commit.subject}\n\n${commit.body}` : commit.subject}>{commit.subject}</span>
              <CommitRefs refs={commit.refs} />
            </div>
            <div className="mt-0.5 flex items-center gap-2 text-xs text-muted-foreground">
              <span className="font-mono" title={commit.hash}>{commit.hash.slice(0, 7)}</span>
              <span className="truncate" title={commit.authorEmail}>{commit.authorName}</span>
              <span className="ml-auto shrink-0 tabular-nums" title={new Date(commit.authorDate).toLocaleString()}>{ageShort(commit.authorDate)}</span>
            </div>
          </div>
        </li>
      ))}
    </ol>
  );
}
