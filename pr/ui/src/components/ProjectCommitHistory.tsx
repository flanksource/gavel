import { useQuery } from '@tanstack/react-query';
import { ActionError } from '@flanksource/clicky-ui/data';
import { UiGitCommit } from '@flanksource/clicky-ui/icons';
import { fetchJSON } from '../query';
import { ageShort } from '../utils';
import { useNow } from '../useNow';
import { projectApiUrl } from './projectApiUrl';

/** GET /api/projects/{name}/commits: one commit of a checkout's history. */
export interface ProjectCommit {
  hash: string;
  subject: string;
  body?: string;
  authorName: string;
  authorEmail: string;
  authorDate: string;
}

function parseCommits(payload: unknown): ProjectCommit[] {
  if (!Array.isArray(payload) || !payload.every(item => typeof item?.hash === 'string' && typeof item.subject === 'string'
    && typeof item.authorName === 'string' && typeof item.authorDate === 'string')) {
    throw new Error(`Load commit history: invalid response ${JSON.stringify(payload)?.slice(0, 120)}`);
  }
  return payload as ProjectCommit[];
}

/**
 * The newest commits of a checkout's HEAD, newest first. The first `ahead` are
 * not yet on the base branch. `generation` is the git state's, so a new commit
 * refetches the list.
 */
export function ProjectCommitHistory({ projectName, worktree, base, ahead, generation }: {
  projectName: string;
  worktree?: string;
  base: string;
  ahead: number;
  generation: number;
}) {
  useNow();
  const query = useQuery({
    queryKey: ['projects', projectName, 'commits', worktree ?? '', generation],
    queryFn: async ({ signal }) => parseCommits(await fetchJSON<unknown>({
      url: projectApiUrl({ projectName, resource: 'commits', worktree }),
      signal,
      context: `Load commit history of ${projectName}`,
    })),
  });
  if (query.isPending) return <p role="status" className="p-4 text-sm text-muted-foreground">Loading commits…</p>;
  if (query.error) return <div className="p-4"><ActionError error={query.error} title="Could not load commits" /></div>;
  if (query.data.length === 0) return <p className="p-4 text-sm text-muted-foreground">No commits yet.</p>;
  return (
    <ol aria-label="Commit history" className="divide-y divide-border">
      {query.data.map((commit, index) => (
        <li key={commit.hash} className="flex items-start gap-2 px-3 py-2 md:px-4">
          <UiGitCommit className="mt-0.5 shrink-0 text-muted-foreground" />
          <div className="min-w-0 flex-1">
            <div className="flex items-center gap-2">
              <span className="min-w-0 flex-1 truncate text-sm text-foreground" title={commit.body ? `${commit.subject}\n\n${commit.body}` : commit.subject}>{commit.subject}</span>
              {index < ahead && <span className="shrink-0 rounded bg-amber-500/15 px-1.5 py-0.5 text-[10px] font-medium text-amber-700 dark:text-amber-400" title={`Not on ${base} yet`}>ahead</span>}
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
