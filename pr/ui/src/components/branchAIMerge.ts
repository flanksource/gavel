import { useRef } from 'react';
import { useQueryClient } from '@tanstack/react-query';
import { compactAISpecRuntime, type AISpecRuntimeValue } from '@flanksource/clicky-ui/ai';
import { mutationJSON, queryKeys } from '../query';
import type { BranchMergeMode, BranchMergeResult } from '../types';
import { projectDiffQueryKey } from './projectMutations';
import { usePromptRun } from './promptRun';

/** The runtime-discovered prompt (prompts/library/branch-merge.prompt) that rebases, resolves and lands. */
const BRANCH_MERGE_PROMPT = 'branch-merge';

type AIMergeSource = 'existing' | 'new';

interface PreparedBranchAIMerge {
  repo: string;
  worktree: string;
  executable: string;
}

interface BranchAIMergeInput {
  branch: string;
  base: string;
  source: AIMergeSource;
  mode: BranchMergeMode;
  /** Optional squash commit message. */
  message: string;
  /** Paths the failed land conflicted on, listed for the agent. */
  conflicts: string[];
  failure?: string;
  /** Commits ahead of base when the run started, reported once it lands. */
  ahead: number;
}

/**
 * Runs the branch-merge prompt. Its own post-verify steps land the branch and
 * remove its worktree, so success reports a merge.
 */
export function useBranchAIMerge({ projectName, onMerged }: {
  projectName: string;
  onMerged?: (result: BranchMergeResult) => void;
}) {
  const client = useQueryClient();
  const input = useRef<BranchAIMergeInput | null>(null);
  const run = usePromptRun({
    prompt: BRANCH_MERGE_PROMPT,
    label: 'merge run',
    // The prompt's after steps either all ran or failed the run, so a success
    // means the branch landed and its worktree and branch are gone.
    onSuccess: () => {
      const landing = input.current;
      if (!landing) return;
      onMerged?.({
        targetBranch: landing.base, landedSha: '', mode: landing.mode, commits: landing.ahead,
        worktreeRemoved: true, branchDeleted: true,
      });
    },
    onSettled: () => void Promise.all([
      client.invalidateQueries({ queryKey: queryKeys.projectGitSummary() }),
      client.invalidateQueries({ queryKey: queryKeys.projectGit(projectName) }),
      client.invalidateQueries({ queryKey: queryKeys.projectStatusScope(projectName) }),
      client.invalidateQueries({ queryKey: projectDiffQueryKey(projectName) }),
    ]),
  });

  const start = (next: BranchAIMergeInput, runtime: AISpecRuntimeValue) => {
    input.current = next;
    const { branch, base, source, mode, message, conflicts, failure } = next;
    return run.start(async () => {
      const { repo, worktree, executable } = await mutationJSON<PreparedBranchAIMerge>({
        url: `/api/projects/${encodeURIComponent(projectName)}/branch/merge/prepare`,
        method: 'POST',
        body: { branch, target: base, source },
        context: 'Could not prepare the AI merge worktree',
      });
      if (!repo || !worktree || !executable) throw new Error('AI merge preparation did not report a target checkout, source worktree and executable.');
      return { repo, worktree, gavelExecutable: executable, branch, base, mode, message: message.trim(), conflicts, ...(failure && { failure }) };
    }, { spec: compactAISpecRuntime(runtime) });
  };

  return { state: run.state, active: run.active, start, stop: run.stop };
}
