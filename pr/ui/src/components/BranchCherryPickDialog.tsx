import { useState } from 'react';
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { Button, Combobox, Modal, SegmentedControl, SplitButton, type SegmentedOption } from '@flanksource/clicky-ui/components';
import { UiGitBranch, UiGitCommit, UiGitPr } from '@flanksource/clicky-ui/icons';
import { fetchJSON, mutationJSON, queryKeys } from '../query';
import type { BranchCherryPickCandidates, BranchCherryPickRequest, BranchCherryPickResult } from '../types';
import { ageShort } from '../utils';
import { landFailure } from './projectGitMutations';
import { projectDiffQueryKey } from './projectMutations';

type TargetKind = 'origin' | 'local';

const TARGET_KINDS: SegmentedOption<TargetKind>[] = [
  { id: 'origin', label: 'Origin', icon: UiGitPr, title: 'Cherry-pick onto an origin branch through a pull request' },
  { id: 'local', label: 'Local', icon: UiGitBranch, title: 'Cherry-pick onto a local branch checked out in a project checkout' },
];

export function cherryPickCandidatesUrl({ projectName, branch, remote, target }: { projectName: string; branch: string; remote: boolean; target: string }) {
  const params = new URLSearchParams({ branch, remote: String(remote) });
  if (target) params.set('target', target);
  return `/api/projects/${encodeURIComponent(projectName)}/branch/cherry-pick?${params}`;
}

/**
 * Cherry-picks chosen commits of a branch onto a target. An origin target
 * opens a pull request carrying just those commits against it; a local target
 * gets them straight onto the branch a project checkout has checked out. The
 * source branch is kept either way, and commits apply in history order.
 */
export function BranchCherryPickDialog({ projectName, branch, onClose }: { projectName: string; branch: string; onClose: () => void }) {
  const client = useQueryClient();
  const [kind, setKind] = useState<TargetKind>('origin');
  const [target, setTarget] = useState('');
  const [selected, setSelected] = useState<ReadonlySet<string>>(new Set());
  const remote = kind === 'origin';
  const candidates = useQuery({
    queryKey: ['projects', projectName, 'branch', 'cherry-pick', branch, kind, target],
    queryFn: ({ signal }) => fetchJSON<BranchCherryPickCandidates>({
      url: cherryPickCandidatesUrl({ projectName, branch, remote, target }),
      signal,
      context: `Load ${branch}'s commits to cherry-pick`,
    }),
  });
  const pick = useMutation({
    mutationFn: (request: BranchCherryPickRequest) => mutationJSON<BranchCherryPickResult>({
      url: `/api/projects/${encodeURIComponent(projectName)}/branch/cherry-pick`,
      method: 'POST',
      body: request,
      context: `Could not cherry-pick ${branch} onto ${request.remote ? 'origin/' : ''}${request.target}`,
    }),
    onSettled: () => Promise.all([
      client.invalidateQueries({ queryKey: queryKeys.projectGitSummary() }),
      client.invalidateQueries({ queryKey: queryKeys.projectGit(projectName) }),
      client.invalidateQueries({ queryKey: queryKeys.projectStatusScope(projectName) }),
      client.invalidateQueries({ queryKey: projectDiffQueryKey(projectName) }),
      client.invalidateQueries({ queryKey: ['projects', projectName, 'branch', 'cherry-pick'] }),
    ]),
  });
  const resolvedTarget = target || candidates.data?.target || '';
  const commits = candidates.data?.commits ?? [];
  const chosen = commits.filter(commit => selected.has(commit.hash)).map(commit => commit.hash);
  const busy = pick.isPending;
  const retarget = (next: { kind?: TargetKind; target?: string }) => {
    if (next.kind) setKind(next.kind);
    setTarget(next.target ?? '');
    setSelected(new Set());
    pick.reset();
  };
  const toggle = (hash: string) => setSelected(current => {
    const next = new Set(current);
    if (!next.delete(hash)) next.add(hash);
    return next;
  });
  const submit = (draft: boolean) => {
    if (chosen.length === 0 || busy || !resolvedTarget) return;
    pick.mutate({ branch, target: resolvedTarget, remote, commits: chosen, ...(draft ? { draft } : {}) });
  };
  const disabled = chosen.length === 0 || busy || !resolvedTarget || pick.isSuccess;
  const failure = pick.error ? landFailure(pick.error) : undefined;
  const result = pick.data;
  const targetLabel = remote ? `origin/${resolvedTarget}` : resolvedTarget;
  const countLabel = `${chosen.length} commit${chosen.length === 1 ? '' : 's'}`;

  return (
    <Modal
      open
      onClose={() => { if (!busy) onClose(); }}
      title={`Cherry-pick from ${branch}`}
      size="lg"
      footer={
        <div className="flex justify-end gap-2">
          <Button variant="outline" disabled={busy} onClick={onClose}>{result ? 'Close' : 'Cancel'}</Button>
          {remote
            ? <SplitButton
                label={<span className="flex items-center gap-1"><UiGitPr />Open PR with {countLabel}</span>}
                title="Pull request options"
                disabled={disabled}
                loading={busy}
                onClick={() => submit(false)}
                items={[{ label: <span className="flex items-center gap-2"><UiGitPr />Open draft PR</span>, disabled, onSelect: () => submit(true) }]}
              />
            : <Button disabled={disabled} loading={busy} onClick={() => submit(false)}><UiGitCommit />Cherry-pick {countLabel} onto {resolvedTarget}</Button>}
        </div>
      }
    >
      <div className="space-y-3 text-sm text-foreground">
        <div className="flex flex-wrap items-center gap-2">
          <SegmentedControl aria-label="Target kind" size="sm" value={kind} options={TARGET_KINDS} onChange={next => retarget({ kind: next })} />
          <Combobox
            ariaLabel="Target branch"
            className="w-64 max-w-full"
            value={resolvedTarget}
            onChange={next => retarget({ target: next })}
            options={(candidates.data?.targets ?? []).map(name => ({ value: name, label: remote ? `origin/${name}` : name }))}
            loading={candidates.isPending}
            disabled={busy}
            allowCustomValue={false}
            required
          />
        </div>
        <p className="text-muted-foreground">
          {remote
            ? `Opens a pull request against ${resolvedTarget || 'the PR base'} carrying only the chosen commits.`
            : `Cherry-picks the chosen commits onto ${resolvedTarget || 'the base branch'} in the checkout that has it checked out.`}
          {' '}{branch} is kept.
        </p>
        {candidates.error
          ? <p role="alert" className="text-destructive">{candidates.error.message}</p>
          : candidates.isPending
            ? <p role="status" className="text-muted-foreground">Loading commits…</p>
            : commits.length === 0
              ? <p className="text-muted-foreground">{branch} has no commits that are not on {targetLabel}.</p>
              : (
                <ul aria-label="Commits to cherry-pick" className="max-h-80 divide-y divide-border overflow-y-auto rounded border border-border">
                  {commits.map(commit => (
                    <li key={commit.hash}>
                      <label className="flex cursor-pointer items-start gap-2 px-3 py-1.5 hover:bg-accent">
                        <input type="checkbox" className="mt-1" checked={selected.has(commit.hash)} disabled={busy} onChange={() => toggle(commit.hash)} />
                        <span className="min-w-0 flex-1">
                          <span className="block truncate" title={commit.body ? `${commit.subject}\n\n${commit.body}` : commit.subject}>{commit.subject}</span>
                          <span className="flex items-center gap-2 text-xs text-muted-foreground">
                            <span className="font-mono" title={commit.hash}>{commit.hash.slice(0, 7)}</span>
                            <span className="truncate" title={commit.authorEmail}>{commit.authorName}</span>
                            <span className="ml-auto shrink-0 tabular-nums">{ageShort(commit.authorDate)}</span>
                          </span>
                        </span>
                      </label>
                    </li>
                  ))}
                </ul>
              )}
        {pick.error && (
          <div role="alert" className="whitespace-pre-wrap text-destructive">
            {pick.error.message}
            {(failure?.conflicts.length ?? 0) > 0 && <ul className="mt-0.5 list-none font-mono text-xs">{failure?.conflicts.map(path => <li key={path}>{path}</li>)}</ul>}
          </div>
        )}
        {result && (
          <p role="status">
            {result.url
              ? <>Opened <a href={result.url} target="_blank" rel="noreferrer" className="text-primary underline">#{result.number}</a> from {result.topicBranch} with {result.commits} commit{result.commits === 1 ? '' : 's'}.</>
              : <>Cherry-picked {result.commits} commit{result.commits === 1 ? '' : 's'} onto {result.targetBranch} at <span className="font-mono">{result.landedSha?.slice(0, 8)}</span>.</>}
          </p>
        )}
      </div>
    </Modal>
  );
}
