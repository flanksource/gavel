import { useState, type ReactNode } from 'react';
import { Button, Combobox, SegmentedControl, type ComboboxOption } from '@flanksource/clicky-ui/components';
import { UiArrowDown, UiArrowUp, UiCheck, UiEdit, UiFolderGit, UiGitBranch, UiGitCommit, UiHome, UiWarningTriangle } from '@flanksource/clicky-ui/icons';
import { useProjectGit } from '../projectGitQueries';
import { parseProjectRef, worktreeRef } from '../projectRef';
import type { BranchMergeResult, GitBranchInfo, GitWorktree, Project, ProjectGit } from '../types';
import { GIT_HOT_REFRESH_MS, useGitFocus } from '../useGitFocus';
import { useNow } from '../useNow';
import { useIsMobile } from '../useIsMobile';
import { CheckoutSwitch } from './CheckoutSwitch';
import { useBranchActions } from './BranchActions';
import { ProjectBranchChanges } from './ProjectBranchChanges';
import { ProjectCommitHistory } from './ProjectCommitHistory';
import { ProjectStatusView } from './ProjectStatusView';
import { ProjectRebase } from './ProjectRebase';
import { CommitStatusSlotContext } from './commitStatusSlot';
import { RebaseActionContext, useRebaseRecovery } from './rebaseAction';
import { useReportGitScan } from './gitScanStatus';
import { dirtyFileCount, gitStateScannedAt, projectRefAges, projectRefEntries, type ProjectRefEntry } from './projectGitView';

type WorktreeView = 'work' | 'branch' | 'commits';

interface Props {
  project: Project;
  // Raw ?ref= value: "" (main checkout), "wt:<path>" or "br:<name>".
  projectRef: string;
  diffPath: string;
  showResults: boolean;
  onRefChange: (ref: string) => void;
  onDiffPathChange: (path: string) => void;
  onChanged: () => void;
}

interface Landed {
  branch: string;
  result: BranchMergeResult;
}

const shortSha = (sha: string) => sha.slice(0, 7);

/**
 * The project detail pane for one git ref. A picker above the content switches
 * between the main checkout, each linked worktree and each unmerged branch
 * without a worktree. The main checkout and a worktree review and commit
 * working-tree changes; a checkout that is ahead of the base, and a branch,
 * also show their committed changes with the actions that land them.
 */
export function ProjectRefPane({ project, projectRef, diffPath, showResults, onRefChange, onDiffPathChange, onChanged }: Props) {
  const reviewing = useIsMobile() && diffPath !== '';
  const gitQuery = useProjectGit(project.name, { refetchIntervalMs: GIT_HOT_REFRESH_MS });
  const [landed, setLanded] = useState<Landed | null>(null);
  const [commitSlot, setCommitSlot] = useState<HTMLElement | null>(null);
  const [viewChoice, setViewChoice] = useState<{ ref: string; view: WorktreeView } | null>(null);
  const ref = parseProjectRef(projectRef);
  const git = gitQuery.data;
  // ProjectStatusView holds the lease for the main checkout and for a worktree
  // shown by its working changes; a branch without a worktree has no status
  // view, so it keeps the project's main checkout fresh.
  const focus = useGitFocus({ project: project.name, enabled: ref.kind === 'branch' });
  const shownWorktree = ref.kind === 'worktree'
    ? git?.worktrees.find(candidate => !candidate.primary && candidate.path === ref.path)
    : ref.kind === 'main' ? git?.worktrees.find(candidate => candidate.primary) : undefined;
  const branchWorktree = ref.kind === 'branch'
    ? git?.worktrees.find(candidate => candidate.branch === ref.name && !candidate.primary && !candidate.prunable)
    : undefined;
  const notices = [
    git?.error && `Git refresh failed: ${git.error}`,
    shownWorktree?.statusError && `Working tree status failed: ${shownWorktree.statusError}`,
    focus.error && `Git tracker focus failed: ${focus.error}`,
  ].filter((notice): notice is string => !!notice);
  useReportGitScan(git ? { project: project.name, scannedAt: gitStateScannedAt(git.computedAt, shownWorktree) } : null);

  const onMerged = (branch: string) => (result: BranchMergeResult) => {
    setLanded({ branch, result });
    onRefChange('');
  };

  let body;
  if (git && shownWorktree) {
    const view = viewChoice?.ref === projectRef ? viewChoice.view : undefined;
    body = <WorktreeBody project={project} git={git} worktree={shownWorktree} view={view} onViewChange={next => setViewChoice({ ref: projectRef, view: next })} diffPath={diffPath} showResults={showResults} onDiffPathChange={onDiffPathChange} onChanged={onChanged} onMerged={onMerged(shownWorktree.branch)} />;
  } else if (ref.kind === 'main') {
    body = <ProjectStatusView key={`${project.name}\0`} project={project} diffPath={diffPath} showResults={showResults} onDiffPathChange={onDiffPathChange} onChanged={onChanged} />;
  } else if (!git) {
    body = gitQuery.error
      ? <Gone message={gitQuery.error.message} onBack={() => onRefChange('')} />
      : <div className="flex h-full items-center justify-center p-6 text-sm text-muted-foreground">Loading git state…</div>;
  } else if (ref.kind === 'worktree') {
    body = <Gone message={`Worktree ${ref.path} no longer exists.`} onBack={() => onRefChange('')} />;
  } else {
    const branch = git.branches.find(candidate => candidate.name === ref.name);
    const history = viewChoice?.ref === projectRef && viewChoice.view === 'commits';
    body = branch
      ? <div className="flex h-full min-h-0 flex-col">
          <div className="shrink-0 border-b border-border px-3 py-1 md:px-4 md:py-1.5">
            <SegmentedControl<'branch' | 'commits'>
              aria-label="Branch changes"
              size="sm"
              value={history ? 'commits' : 'branch'}
              onChange={view => setViewChoice({ ref: projectRef, view })}
              options={[
                { id: 'branch', label: `Committed changes (${branch.ahead} ahead)` },
                { id: 'commits', label: 'Commits' },
              ]}
            />
          </div>
          <div className="min-h-0 flex-1 overflow-auto">
            {history
              ? <ProjectCommitHistory projectName={project.name} branch={{ name: branch.name, dir: project.dir }} base={git.base} ahead={branch.ahead} generation={git.generation} />
              : <ProjectBranchChanges projectName={project.name} base={git.base} branch={branch} baseCheckedOut={git.baseCheckedOut} dirtyCount={branchWorktree ? dirtyFileCount(branchWorktree.changes) : 0} {...(branchWorktree && { worktreePath: branchWorktree.path })} onMerged={onMerged(branch.name)} />}
          </div>
        </div>
      : <Gone message={`Branch ${ref.name} no longer has commits to review.`} onBack={() => onRefChange('')} />;
  }

  return (
    <CommitStatusSlotContext.Provider value={commitSlot}>
    <ProjectRebase key={`${project.name}:${projectRef}`}projectName={project.name} worktree={shownWorktree?.path} branch={shownWorktree?.branch} generation={git?.generation}>
      {({ action, status }) => (
        <RebaseActionContext.Provider value={action}>
        <div className="flex h-full min-h-0 flex-col">
          <div hidden={reviewing} className={reviewing ? 'hidden' : 'contents'}>
          <RefBar projectName={project.name} git={git} loading={gitQuery.isPending} error={gitQuery.error?.message ?? ''} notices={notices} value={branchWorktree ? worktreeRef(branchWorktree.path) : projectRef} onChange={onRefChange} commitSlotRef={setCommitSlot} />
          {landed && <LandedBanner landed={landed} onDismiss={() => setLanded(null)} />}
          </div>
          <div className="relative flex min-h-0 flex-1 flex-col">
            <div hidden={reviewing} className={reviewing ? 'hidden' : 'contents'}>{status}</div>
            <div className="min-h-0 flex-1">{body}</div>
          </div>
        </div>
        </RebaseActionContext.Provider>
      )}
    </ProjectRebase>
    </CommitStatusSlotContext.Provider>
  );
}

function RefBar({ projectName, git, loading, error, notices, value, onChange, commitSlotRef }: { projectName: string; git: ProjectGit | undefined; loading: boolean; error: string; notices: string[]; value: string; onChange: (ref: string) => void; commitSlotRef: (slot: HTMLElement | null) => void }) {
  const mobile = useIsMobile();
  const recovery = useRebaseRecovery();
  const branchActions = useBranchActions({ projectName, git, value, onDeleted: () => onChange('') });
  const checkoutSwitch = git && <CheckoutSwitch projectName={projectName} git={git} items={branchActions.items} branch={branchActions.branch} />;
  const entries = git ? projectRefEntries(git) : [];
  const selected = entries.find(entry => entry.value === value);
  const options: ComboboxOption[] = entries.map(entry => ({
    value: optionValue(entry.value),
    label: entry.label,
    group: entry.group,
    title: entry.title,
    icon: GROUP_ICONS[entry.group],
    selectedLabel: `${projectName} · ${mobile && recovery && entry.value === value ? recovery.branch : entry.label}`,
    layout: 'responsive',
    trailing: <RefSummary entry={entry} />,
  }));
  const picker = error ? <span role="alert" className="flex min-w-0 items-center gap-1 text-xs text-destructive">
    <UiWarningTriangle />Worktrees and branches unavailable: {error}
  </span> : loading ? <span className="text-xs text-muted-foreground">Loading git state…</span> : entries.length > 1 ? <Combobox
    ariaLabel="Worktree or branch"
    value={optionValue(value)}
    onChange={next => onChange(next === MAIN_OPTION ? '' : next)}
    options={selected ? options : [...options, { value, label: 'Unavailable', disabled: true }]}
    allowCustomValue={false}
    required
    placeholder="Worktree or branch"
    menuWidth={720}
    className="w-full min-w-0 @min-[48rem]/project-ref:max-w-[42rem] @min-[48rem]/project-ref:flex-1"
  /> : <span className="font-semibold">{projectName}</span>;

  if (mobile) {
    return (
      <div className="shrink-0 border-b border-border">
        <div data-slot="ref-bar-picker" className="flex items-center gap-2 px-3 pt-1.5">
          <div className="min-w-0 flex-1">{picker}</div>
          <span ref={commitSlotRef} data-slot="commit-status" className="flex shrink-0 items-center empty:hidden" />
        </div>
        {selected && !recovery && (
          <div data-slot="ref-bar-summary" className="flex items-center justify-between gap-2 px-3 py-1 text-xs">
            <RefSummary entry={selected} compact />
          </div>
        )}
        {git && !recovery && <div className="flex flex-wrap items-center gap-2 px-3 pb-1 empty:hidden">{checkoutSwitch}</div>}
        {notices.length > 0 && <div className="flex flex-col gap-0.5 px-3 pb-1"><GitNotices notices={notices} /></div>}
        {branchActions.dialog}
      </div>
    );
  }

  return (
    <div className="@container/project-ref shrink-0 border-b border-border">
      <div className="flex flex-wrap items-center gap-x-3 gap-y-1.5 px-3 py-2 md:px-4">
        {picker}
        {selected && <RefSummary entry={selected} compact />}
        {checkoutSwitch}
        <GitNotices notices={notices} />
      </div>
      {branchActions.dialog}
    </div>
  );
}

// A failed scan leaves the rest of the state stale rather than empty, so the
// failure is shown beside the age that tells how stale it is.
function GitNotices({ notices }: { notices: string[] }) {
  return (
    <>
      {notices.map(notice => (
        <span key={notice} role="alert" className="flex min-w-0 items-center gap-1 text-xs text-amber-700 dark:text-amber-400" title={notice}>
          <UiWarningTriangle className="shrink-0" /><span className="truncate">{notice}</span>
        </span>
      ))}
    </>
  );
}

// Combobox treats "" as no selection, so the main checkout's empty ref is
// carried as a sentinel inside the picker only.
const MAIN_OPTION = '@main';
const optionValue = (ref: string) => ref || MAIN_OPTION;

const GROUP_ICONS: Record<ProjectRefEntry['group'], ReactNode> = {
  Checkout: <UiHome />,
  Worktrees: <UiFolderGit />,
  Branches: <UiGitBranch />,
};

const plural = (n: number, noun: string) => `${n} ${noun}${n === 1 ? '' : 's'}`;

/** Counts and ages wrap as groups when the picker has limited space. */
function RefSummary({ entry: { stats, lastCommitAt, touchedAt }, className = 'flex', compact = false }: { entry: ProjectRefEntry; className?: string; compact?: boolean }) {
  useNow();
  const { committed, touched } = projectRefAges({ lastCommitAt, touchedAt });
  const upstream = stats.upstream;
  const upstreamLabel = upstream && `${plural(upstream.ahead, 'commit')} ahead of ${upstream.name}, ${upstream.behind} behind`;
  return (
    <span className={`${className} min-w-0 flex-wrap items-center gap-x-2 gap-y-1 whitespace-nowrap text-xs tabular-nums text-muted-foreground`}>
      {upstream && (upstream.ahead > 0 || upstream.behind > 0) && (
        <span className="flex items-center gap-1" title={upstreamLabel} aria-label={upstreamLabel}>
          {upstream.ahead > 0 && <span className="flex items-center"><UiArrowUp />{upstream.ahead}</span>}
          {upstream.behind > 0 && <span className="flex items-center"><UiArrowDown />{upstream.behind}</span>}
        </span>
      )}
      {stats.commits > 0 && <span>{plural(stats.commits, 'commit')}</span>}
      {stats.uncommitted > 0 && <span>{stats.uncommitted} uncommitted</span>}
      {stats.lines && (
        <span className="flex items-center gap-1 font-medium">
          <span className="text-green-600 dark:text-green-400">+{stats.lines.adds}</span>
          <span className="text-red-600 dark:text-red-400">−{stats.lines.dels}</span>
        </span>
      )}
      {committed && <span className={`${compact ? 'hidden md:flex' : 'flex'} items-center gap-0.5`} title={`Last commit ${new Date(lastCommitAt).toLocaleString()}`}><UiGitCommit />{committed}</span>}
      {touched && touchedAt && <span className={`${compact ? 'hidden md:flex' : 'flex'} items-center gap-0.5`} title={`Uncommitted files last touched ${new Date(touchedAt).toLocaleString()}`}><UiEdit />{touched}</span>}
    </span>
  );
}

function WorktreeBody({ project, git, worktree, view, onViewChange, diffPath, showResults, onDiffPathChange, onChanged, onMerged }: {
  project: Project;
  git: ProjectGit;
  worktree: GitWorktree;
  view: WorktreeView | undefined;
  onViewChange: (view: WorktreeView) => void;
  diffPath: string;
  showResults: boolean;
  onDiffPathChange: (path: string) => void;
  onChanged: () => void;
  onMerged: (result: BranchMergeResult) => void;
}) {
  const dirty = dirtyFileCount(worktree.changes);
  const branch: GitBranchInfo | undefined = git.branches.find(candidate => candidate.name === worktree.branch);
  const canReviewBranch = worktree.ahead > 0 && !!branch;
  const chosen = view === 'branch' && !canReviewBranch ? undefined : view;
  const recovery = useRebaseRecovery();
  const recovering = useIsMobile() && !!recovery;
  const active = recovering ? 'work' : chosen ?? (canReviewBranch && dirty === 0 ? 'branch' : 'work');
  // The status view holds the lease while it is mounted; the committed-changes
  // and history views have none of their own.
  const checkoutPath = worktree.primary ? undefined : worktree.path;
  const focus = useGitFocus({ project: project.name, worktree: checkoutPath, enabled: active !== 'work' });

  return (
    <div className="flex h-full min-h-0 flex-col">
      <div hidden={recovering} className="shrink-0 border-b border-border px-3 py-1 md:px-4 md:py-1.5">
        <SegmentedControl<WorktreeView>
          aria-label="Worktree changes"
          size="sm"
          value={active}
          onChange={onViewChange}
          options={[
            { id: 'work', label: 'Working changes' },
            ...(canReviewBranch ? [{ id: 'branch' as const, label: `Committed changes (${worktree.ahead} ahead)` }] : []),
            { id: 'commits', label: 'Commits' },
          ]}
        />
      </div>
      {focus.error && <div role="alert" className="shrink-0 border-b border-border px-4 py-1.5 text-xs text-amber-700 dark:text-amber-400">Git tracker focus failed: {focus.error}</div>}
      <div className="min-h-0 flex-1 overflow-auto">
        {active === 'commits' ? (
          <ProjectCommitHistory projectName={project.name} worktree={checkoutPath} base={git.base} ahead={worktree.ahead} generation={git.generation} />
        ) : active === 'branch' && branch ? (
          <ProjectBranchChanges projectName={project.name} base={git.base} branch={branch} baseCheckedOut={git.baseCheckedOut} dirtyCount={dirty} worktreePath={worktree.path} onMerged={onMerged} />
        ) : (
          <ProjectStatusView key={`${project.name}\0${checkoutPath ?? ''}`} project={project} worktree={checkoutPath} diffPath={diffPath} showResults={showResults} onDiffPathChange={onDiffPathChange} onChanged={onChanged} />
        )}
      </div>
    </div>
  );
}

function Gone({ message, onBack }: { message: string; onBack: () => void }) {
  return (
    <div className="flex h-full flex-col items-center justify-center gap-3 p-6 text-sm text-muted-foreground">
      <span role="alert">{message}</span>
      <Button type="button" variant="outline" size="sm" onClick={onBack}>Back to main checkout</Button>
    </div>
  );
}

function LandedBanner({ landed: { branch, result }, onDismiss }: { landed: Landed; onDismiss: () => void }) {
  const cleanup = [result.worktreeRemoved && 'worktree removed', result.branchDeleted && 'branch deleted'].filter(Boolean).join(', ');
  return (
    <div role="status" className="flex shrink-0 items-center gap-2 border-b border-border bg-green-500/10 px-4 py-1.5 text-xs text-green-700 dark:text-green-300">
      <UiCheck className="shrink-0" />
      <span className="min-w-0 flex-1">
        Merged {branch} into {result.targetBranch}{result.landedSha && ` as ${shortSha(result.landedSha)}`} ({result.commits} {result.commits === 1 ? 'commit' : 'commits'}, {result.mode}){cleanup && `; ${cleanup}`}.
      </span>
      <Button type="button" variant="ghost" size="sm" onClick={onDismiss}>Dismiss</Button>
    </div>
  );
}
