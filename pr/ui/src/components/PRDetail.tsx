import { useState, useMemo, useRef, useCallback, type ReactNode, type ComponentType } from 'react';
import { useQueryClient } from '@tanstack/react-query';
import type { PRItem, PRDetail, PRComment, PRFileInfo, GavelResultsSummary, Project } from '../types';
import { aggregateGavelShards, failedTestsLabel, testDuration, timedOutNote, stateColor, reviewColor, severityIcon, extractCommentTitle, isDeploymentComment, authorProfileURL, commitWebURL, repoWebURL } from '../utils';
import { PREVIEW_LIMIT, ShardLintFindings, ShardTestFailures } from './ShardFindings';
import { newPRTodoFormKey } from './todos/prTodoDraft';
import { PRLinkedTodos } from './PRLinkedTodos';
import { PRLifecycleActions } from './PRLifecycleActions';
import { PRActions, type ExtraAction } from './PRActions';
import { RelativeTime } from './RelativeTime';
import { stripAnsi } from '../ansi';
import { Markdown } from './Markdown';
import { Avatar } from './Avatar';
import { WorkflowRunView } from './WorkflowView';
import { BotCommentBody, BotBadge } from './BotComment';
import type { WorkflowRun } from '../types';
import {
  UiActivity,
  UiAdd,
  UiArrowDown,
  UiBeaker,
  UiCancel,
  UiCheck,
  UiChevronDown,
  UiChevronRight,
  UiChevronUp,
  UiClock,
  UiClose,
  UiComment,
  UiCopy,
  UiDebugStepOver,
  UiDiff,
  UiError,
  UiEye,
  UiGitGraph,
  UiGitMerge,
  UiGraph,
  UiJson,
  UiLinkExternal,
  UiListChecks,
  UiMarkdown,
  UiPass,
  UiRefresh,
  UiServerProcess,
  UiWarningTriangle,
  UiPlayCircle,
} from '@flanksource/clicky-ui/icons';
import type { IconProps } from '@flanksource/clicky-ui/icons';
import { Spinner } from '../icons/Spinner';
import { VercelIcon } from '../icons/VercelIcon';
import { Button, DropdownMenu, useModal } from '@flanksource/clicky-ui/components';
import { AnsiHtml, GitChangedFilesSummary, GitFileList, type GitFileChangeItem } from '@flanksource/clicky-ui/data';
import { useTimeoutFlash } from '../useTimeoutFlash';
import { copyText } from '../clipboard';
import { useContainerWidth } from '../useContainerWidth';
import { prFileDiffQuery } from './oneShotQueries';
import { PRCommitList } from './PRCommitList';
import { buildRoute, emptyRouteState } from '../routes';
import { branchRef } from '../projectRef';

function formatWorkflowsText(runs: WorkflowRun[]): string {
  return runs.map(r => {
    const outcome = r.conclusion || r.status;
    const jobs = (r.jobs || []).map(j => `  - ${j.conclusion || j.status}: ${j.name}`).join('\n');
    return `${r.name} [${outcome}]${jobs ? '\n' + jobs : ''}`;
  }).join('\n\n');
}

function formatWorkflowsMarkdown(runs: WorkflowRun[]): string {
  return runs.map(r => {
    const outcome = r.conclusion || r.status;
    const jobs = (r.jobs || []).map(j => `  - \`${j.conclusion || j.status}\` ${j.name}`).join('\n');
    return `### ${r.name} _(${outcome})_${r.url ? ` · [view](${r.url})` : ''}${jobs ? '\n' + jobs : ''}`;
  }).join('\n\n');
}

// gavelLocation renders a `file:line` suffix, or nothing when the producer
// recorded no source location.
function gavelLocation(file?: string, line?: number): string {
  if (!file) return '';
  return line ? `${file}:${line}` : file;
}

function formatGavelText(g: GavelResultsSummary): string {
  const lines: string[] = [];
  if (g.testsTotal > 0) {
    lines.push(`Tests: ${g.testsPassed} passed / ${failedTestsLabel(g)} / ${g.testsSkipped} skipped (total ${g.testsTotal})`);
  }
  if (g.lintLinters > 0) {
    lines.push(`Lint: ${g.lintViolations} violations across ${g.lintLinters} linters`);
  }
  if (g.hasBench) {
    lines.push(`Bench: ${g.benchRegressions ?? 0} regressions`);
  }
  if (g.failures && g.failures.length) {
    lines.push('', 'Top failures:');
    for (const f of g.failures) {
      const location = gavelLocation(f.file, f.line);
      lines.push(`- ${f.name}${location ? ` (${location})` : ''}${f.message ? ` — ${stripAnsi(f.message)}` : ''}`);
    }
  }
  if (g.lint && g.lint.length) {
    lines.push('', 'Top lint violations:');
    for (const lr of g.lint) {
      for (const v of lr.violations ?? []) {
        lines.push(`- [${lr.linter}] ${gavelLocation(v.file, v.line)}${v.message ? ` — ${stripAnsi(v.message)}` : ''}`);
      }
    }
  }
  if (g.commands && g.commands.length) {
    lines.push('', 'Reproduce locally:');
    for (const command of g.commands) {
      lines.push(`$ ${command}`);
    }
  }
  return lines.join('\n');
}

function formatGavelMarkdown(g: GavelResultsSummary): string {
  const lines: string[] = [];
  if (g.testsTotal > 0) {
    lines.push(`- **Tests**: ✅ ${g.testsPassed} · ❌ ${g.testsFailed}${timedOutNote(g)} ·⏭ ${g.testsSkipped} (total ${g.testsTotal})`);
  }
  if (g.lintLinters > 0) {
    lines.push(`- **Lint**: ${g.lintViolations} violations across ${g.lintLinters} linters`);
  }
  if (g.hasBench) {
    lines.push(`- **Bench**: ${g.benchRegressions ?? 0} regressions`);
  }
  if (g.failures && g.failures.length) {
    lines.push('', '**Top failures**');
    for (const f of g.failures) {
      const location = gavelLocation(f.file, f.line);
      lines.push(`- \`${f.name}\`${location ? ` _${location}_` : ''}${f.message ? ` — ${stripAnsi(f.message)}` : ''}`);
    }
  }
  if (g.lint && g.lint.length) {
    lines.push('', '**Top lint violations**');
    for (const lr of g.lint) {
      for (const v of lr.violations ?? []) {
        lines.push(`- \`${lr.linter}\` ${gavelLocation(v.file, v.line)}${v.message ? ` — ${stripAnsi(v.message)}` : ''}`);
      }
    }
  }
  if (g.commands && g.commands.length) {
    lines.push('', '**Reproduce locally**', '', '```sh', ...g.commands, '```');
  }
  return lines.join('\n');
}

interface Props {
  inbox?: boolean;
  pr: PRItem;
  detail: PRDetail | null;
  loading: boolean;
  // projects are the configured workspaces a PR-derived todo can be created in.
  // The dialog can register one when this list is absent or empty.
  projects?: Project[];
  // onActionDone fires after a merge/approve/auto-merge action lands so the host
  // can re-fetch the PR detail and reflect the new state.
  onActionDone?: () => void;
  // onRefresh, when set, renders a refresh button that re-fetches the PR's
  // detail and workflow status from GitHub, bypassing the server cache.
  onRefresh?: () => void;
  // onClose, when set, renders a close button in the header that dismisses the
  // panel. Only the desktop split-pane layout wires it; the menu-bar view has
  // its own back button and leaves this unset.
  onClose?: () => void;
  // exportAction is the host's copy/download control for the current view,
  // placed with the PR's own actions.
  exportAction?: ReactNode;
}

type DetailTab = 'overview' | 'commits' | 'files';

export function PRDetailPanel({ pr, detail, loading, projects, onActionDone, onRefresh, onClose, exportAction, inbox }: Props) {
  const { openModal } = useModal();
  const [activeTab, setActiveTab] = useState<DetailTab>('overview');
  const workspaces = useMemo(() => (projects ?? []).filter(p => !!p.dir), [projects]);
  const [containerRef, containerWidth] = useContainerWidth<HTMLDivElement>();

  // Below this the header can't lay Approve / Merge / Update / New todo out
  // beside the title, so they collapse into an overflow dropdown. The menu-bar
  // window is 760 wide by default (min 520) and the desktop split pane can be
  // dragged narrower still, so this tracks the panel's own width, not the viewport.
  const collapsedActions = inbox || (containerWidth > 0 && containerWidth < 560);
  const extraActions = useMemo<ExtraAction[]>(
    () => [{
      label: 'New todo',
      icon: UiAdd,
      onClick: () => openModal(newPRTodoFormKey, { pr, detail, workspaces }),
      title: "Create a todo from this PR's failures and comments",
    }],
    [openModal, pr, detail, workspaces],
  );

  const info = detail?.pr;
  const commits = info?.prCommits ?? [];
  const files = info?.prFiles ?? [];
  const workflows = Object.values(detail?.runs ?? {});
  const failed = workflows.filter(run => run.conclusion?.toLowerCase() === 'failure').length;
  const results = detail?.gavelResults && detail.gavelResults.length > 0 && (
    <GavelResultsSection key={`results:${pr.url}`} shards={detail.gavelResults} pr={pr} inbox={inbox} />
  );

  return (
    <div ref={containerRef} className={`bg-card h-full overflow-y-auto ${inbox ? 'pr-detail' : 'p-4'}`}>
      <PRHeader
        inbox={inbox}
        failed={failed}
        pr={pr}
        detail={detail}
        projects={workspaces}
        action={
          <div className={`flex flex-wrap items-center gap-2 ${inbox ? '' : 'max-md:basis-full'}`}>
            <PRActions
              pr={pr}
              detail={detail}
              onChanged={onActionDone}
              collapsed={collapsedActions}
              extras={extraActions}
            />
            {!inbox && exportAction}
            {onRefresh && (
              <Button
                variant="ghost"
                size="icon"
                type="button"
                onClick={onRefresh}
                disabled={loading}
                title="Refresh PR status and workflows"
                aria-label="Refresh pull request status"
                className="h-8 w-8 shrink-0 rounded-md text-muted-foreground hover:bg-muted hover:text-foreground"
              >
                {loading ? <Spinner className="text-base" /> : <UiRefresh className="text-base" />}
              </Button>
            )}
            {onClose && (
              <Button
                variant="ghost"
                size="icon"
                type="button"
                onClick={onClose}
                title="Close"
                aria-label="Close pull request details"
                className="h-8 w-8 shrink-0 rounded-md text-muted-foreground hover:bg-muted hover:text-foreground"
              >
                <UiClose className="text-base" />
              </Button>
            )}
          </div>
        }
      />

      {/* PR Description / Body */}
      {!inbox && info?.body?.trim() && <PRBodySection body={info.body} />}

      {loading && !detail && (
        <div className="flex items-center gap-2 text-sm text-muted-foreground mt-4">
          <Spinner className="text-blue-500" />
          Loading details...
        </div>
      )}

      {detail?.error && (
        <div className="mt-3 p-2 bg-red-50 border border-red-100 rounded text-xs text-red-700">
          <UiError className="mr-1" />
          {detail.error}
        </div>
      )}

      {/* Detail tabs: Overview | Commits | Files */}
      <DetailTabBar
        action={inbox && exportAction}
        active={activeTab}
        onChange={setActiveTab}
        commitCount={commits.length}
        fileCount={files.length}
      />

      {activeTab === 'overview' && (
        <>
          {inbox && info?.body?.trim() && <PRBodySection key={pr.url} body={info.body} inbox />}
          <PRLinkedTodos prUrl={pr.url} />
          {!inbox && <PRLifecycleActions key={pr.url} pr={pr} info={info} projects={workspaces} />}

          {detail?.runsError && (
            <div role="alert" className="mt-3 p-2 bg-red-50 border border-red-100 rounded text-xs text-red-700 whitespace-pre-wrap">
              <UiError className="mr-1" />
              {detail.runsError}
            </div>
          )}

          {inbox && results}
          {detail?.runs && workflows.length > 0 && (
            <Section
              key={`workflows:${pr.url}`}
              title="Workflows"
              icon={<UiPlayCircle aria-hidden className="size-4 text-muted-foreground" />}
              summary={inbox && (failed ? `${failed} failed` : `${workflows.length} ${workflows.length === 1 ? 'run' : 'runs'}`)}
              actions={{
                json: () => detail.runs,
                text: () => formatWorkflowsText(workflows),
                markdown: () => formatWorkflowsMarkdown(workflows),
              }}
            >
              {workflows.map(run => (
                <WorkflowRunView key={run.databaseId} run={run} repo={pr.repo} inbox={inbox} />
              ))}
            </Section>
          )}

          {!inbox && results}

          {detail?.comments && <DeploymentsSection comments={detail.comments} />}

          {detail?.comments && detail.comments.length > 0 && (
            <CommentsSection pr={pr} comments={detail.comments.filter(c => !isDeploymentComment(c))} />
          )}
        </>
      )}

      {activeTab === 'commits' && (
        <PRCommitList commits={commits} repo={pr.repo} commitURL={sha => commitWebURL(pr, sha)} className="mt-2" diffMaxHeightClassName="max-h-[560px]" />
      )}

      {activeTab === 'files' && (
        <FilesTab files={files} pr={pr} info={info} />
      )}

      {!inbox && <div className="flex flex-wrap items-center justify-between gap-2 pt-3 mt-3 border-t border-border">
        <a href={pr.url} target="_blank" rel="noopener"
          className="inline-flex items-center gap-1 text-sm text-blue-600 hover:text-blue-800 hover:underline">
          <UiLinkExternal />
          Open on GitHub
        </a>
      </div>}

    </div>
  );
}

function PRBodySection({ body, inbox }: { body: string; inbox?: boolean }) {
  const [expanded, setExpanded] = useState(false);
  const isLong = body.length > 500;

  const content = (
    <>
      <div className={`relative ${!expanded && isLong ? 'max-h-40 overflow-hidden' : ''}`}>
        <Markdown text={body} className={inbox ? 'max-w-prose text-sm leading-relaxed' : 'text-xs text-foreground'} />
        {!expanded && isLong && (
          <div className="absolute bottom-0 left-0 right-0 h-12 bg-gradient-to-t from-card to-transparent" />
        )}
      </div>
      {isLong && (
        <Button
          variant="ghost"
          className="text-xs text-blue-600 hover:text-blue-800 mt-1 h-auto p-0"
          onClick={() => setExpanded(!expanded)}
        >
          {expanded ? 'Show less' : 'Show more'}
        </Button>
      )}
    </>
  );
  return inbox ? <div className="my-5">{content}</div> : <Section title="Description">{content}</Section>;
}

function DetailTabBar({ active, onChange, commitCount, fileCount, action }: {
  action?: ReactNode;
  active: DetailTab;
  onChange: (t: DetailTab) => void;
  commitCount: number;
  fileCount: number;
}) {
  const tabs: { id: DetailTab; label: string; icon: ComponentType<IconProps>; count?: number }[] = [
    { id: 'overview', label: 'Overview', icon: UiActivity },
    { id: 'commits', label: 'Commits', icon: UiGitGraph, count: commitCount },
    { id: 'files', label: 'Files', icon: UiDiff, count: fileCount },
  ];

  return (
    <div className="pr-tabs flex items-center gap-1 mt-3 mb-1 overflow-x-auto border-b border-border">
      {tabs.map(t => {
        const Icon = t.icon;
        return (
        <Button
          key={t.id}
          aria-pressed={active === t.id}
          variant="ghost"
          className={`inline-flex items-center gap-1.5 px-3 py-1.5 text-xs rounded-none border-b-2 transition-colors h-auto max-sm:flex-1 max-sm:px-1 max-sm:gap-1 ${
            active === t.id
              ? 'border-blue-600 text-blue-600 font-medium'
              : 'border-transparent text-muted-foreground hover:text-foreground hover:border-border'
          }`}
          onClick={() => onChange(t.id)}
        >
          <Icon className="text-xs max-sm:hidden" />
          {t.label}
          {t.count != null && t.count > 0 && (
            <span className="text-[10px] bg-muted rounded-full px-1.5 py-0 font-medium">{t.count}</span>
          )}
        </Button>
        );
      })}
      {action && <div className="ml-auto">{action}</div>}
    </div>
  );
}

function FilesTab({ files, pr, info }: { files: PRFileInfo[]; pr: PRItem; info?: import('../types').PRInfo }) {
  const queryClient = useQueryClient();
  const totalAdds = info?.additions ?? files.reduce((s, f) => s + f.additions, 0);
  const totalDels = info?.deletions ?? files.reduce((s, f) => s + f.deletions, 0);
  const items = useMemo<GitFileChangeItem[]>(() => files.map(file => ({
    id: file.path,
    path: file.path,
    status: normalizePRFileStatus(file.changeType),
    additions: file.additions,
    deletions: file.deletions,
    href: `${pr.url}/files#diff-${btoa(file.path).replace(/=/g, '')}`,
  })), [files, pr.url]);

  const loadDiff = useCallback(
    (file: GitFileChangeItem) => queryClient.fetchQuery(prFileDiffQuery(pr.repo, pr.number, file.path)),
    [pr.number, pr.repo, queryClient],
  );

  return (
    <div className="mt-2 space-y-2">
      <GitChangedFilesSummary files={files.length} additions={totalAdds} deletions={totalDels} />
      <GitFileList
        files={items}
        loadDiff={loadDiff}
        diffMaxHeightClassName="max-h-[560px]"
      />
    </div>
  );
}

function normalizePRFileStatus(changeType: string): string {
  switch (changeType.toUpperCase()) {
    case 'ADDED':
      return 'added';
    case 'DELETED':
    case 'REMOVED':
      return 'deleted';
    case 'RENAMED':
      return 'renamed';
    case 'COPIED':
      return 'copied';
    default:
      return 'modified';
  }
}

// prBranchHref links a PR branch to the project checking out its repo: the
// repo's default branch is the main checkout, any other branch its ?ref=br:
// view. Undefined when no local project tracks the repo.
export function prBranchHref({ pr, projects, branch }: { pr: PRItem; projects: Project[]; branch: string }): string | undefined {
  const project = projects.find(item => item.repos.includes(pr.repo));
  if (!project) return undefined;
  const projectRef = branch === pr.repoDefaultBranch ? '' : branchRef(branch);
  return buildRoute({ ...emptyRouteState(), tab: 'projects', selectedPath: project.name, projectRef });
}

function BranchLink({ pr, projects, branch }: { pr: PRItem; projects: Project[]; branch: string }) {
  const href = prBranchHref({ pr, projects, branch });
  const className = 'text-cyan-600 font-mono text-xs';
  return href
    ? <a href={href} className={`${className} hover:underline`} title={`Open ${branch} in the project`}>{branch}</a>
    : <span className={className}>{branch}</span>;
}

function PRHeader({ pr, detail, projects, action, inbox, failed }: { pr: PRItem; detail: PRDetail | null; projects: Project[]; action?: ReactNode; inbox?: boolean; failed: number }) {
  const info = detail?.pr;
  const authorAvatarUrl = pr.authorAvatarUrl || info?.author?.avatarUrl;
  return (
    <div>
      <div className="flex flex-wrap items-start gap-3 mb-2">
        {!inbox && <Avatar
          src={pr.repoAvatarUrl}
          alt={pr.repo}
          size={36}
          rounded="md"
          href={repoWebURL(pr)}
          title={pr.repo}
        />}
        <div className="flex-1 min-w-0">
          {!inbox && <h2 className="text-base font-semibold text-foreground [overflow-wrap:anywhere]">{pr.title}</h2>}
          <div className="flex flex-wrap items-center gap-1 text-xs text-muted-foreground mt-0.5 [overflow-wrap:anywhere]">
            <a href={pr.url} target="_blank" rel="noopener" className="text-blue-600 hover:underline max-md:basis-full">
              {pr.repo}#{pr.number}
              {inbox && <UiLinkExternal className="ml-1 inline-block" />}
            </a>
            <span className="mx-1 max-md:hidden">·</span>
            <Avatar
              src={authorAvatarUrl}
              alt={pr.author}
              size={16}
              href={authorProfileURL(pr)}
              title={pr.author}
            />
            <a
              href={authorProfileURL(pr)}
              target="_blank"
              rel="noopener"
              className="hover:text-blue-600 hover:underline"
            >
              @{pr.author}
            </a>
            <span className="mx-1">·</span>
            <RelativeTime iso={pr.updatedAt} />
          </div>
        </div>
        {action}
      </div>
      {inbox && <h2 className="mb-3 text-xl font-semibold tracking-tight [overflow-wrap:anywhere]">{pr.title}</h2>}
      <div className="pr-meta flex flex-wrap gap-x-4 gap-y-1 text-sm mb-3 [overflow-wrap:anywhere]">
        <div>
          <BranchLink pr={pr} projects={projects} branch={pr.source} />
          <span className="text-muted-foreground mx-1">→</span>
          <BranchLink pr={pr} projects={projects} branch={pr.target} />
        </div>
        <div className="pr-states flex flex-wrap gap-2">
          {inbox && failed > 0 && <span className="text-red-600">Checks failing</span>}
          <span className={stateColor(pr.state, pr.isDraft)}>
            {pr.isDraft ? 'Draft' : pr.state}
          </span>
          {(pr.reviewDecision || info?.reviewDecision) && (
            <>
              {!inbox && <span className="text-muted-foreground/50">|</span>}
              <span className={reviewColor(pr.reviewDecision || info?.reviewDecision || '')}>
                {(pr.reviewDecision || info?.reviewDecision || '').replace(/_/g, ' ')}
              </span>
            </>
          )}
          {(pr.mergeable || info?.mergeable) && (() => {
            const m = pr.mergeable || info?.mergeable || '';
            return (
              <>
                {!inbox && <span className="text-muted-foreground/50">|</span>}
                <span className={m === 'MERGEABLE' ? 'text-green-600' : m === 'CONFLICTING' ? 'text-red-600' : 'text-yellow-600'}>
                  {m === 'CONFLICTING' && <UiGitMerge className="mr-0.5" />}
                  {m}
                </span>
              </>
            );
          })()}
        </div>
      </div>
    </div>
  );
}

function CommentView({ pr, comment }: { pr: PRItem; comment: PRComment }) {
  const [expanded, setExpanded] = useState(false);
  const resolved = comment.isResolved || comment.isOutdated;
  const title = extractCommentTitle(comment.body);

  return (
    <div className={`text-xs border-b border-border ${resolved ? 'opacity-50' : ''}`}>
      <div
        className="flex items-start gap-1.5 py-1.5 cursor-pointer hover:bg-muted rounded px-1 -mx-1"
        role="button"
        tabIndex={0}
        aria-expanded={expanded}
        onClick={() => setExpanded(!expanded)}
        onKeyDown={e => {
          if (e.target !== e.currentTarget || (e.key !== 'Enter' && e.key !== ' ')) return;
          e.preventDefault();
          setExpanded(!expanded);
        }}
      >
        <span className="shrink-0 mt-0.5">{severityIcon(comment.severity)}</span>
        <div className="flex-1 min-w-0">
          <div className="flex items-center gap-1.5">
            {comment.path && (
              <span className="text-cyan-600 font-mono truncate">{comment.path}
                {comment.line ? `:${comment.line}` : ''}
              </span>
            )}
            {resolved && <span className="text-muted-foreground text-[10px]">({comment.isOutdated ? 'outdated' : 'resolved'})</span>}
          </div>
          <div className={`mt-0.5 ${resolved ? 'line-through text-muted-foreground' : 'text-foreground'}`}>
            {title.length > 120 ? title.slice(0, 117) + '...' : title}
          </div>
        </div>
        <span className="inline-flex items-center gap-1 text-muted-foreground shrink-0">
          <Avatar
            src={comment.avatarUrl}
            alt={comment.author}
            size={14}
            href={authorProfileURL(pr, comment.author)}
            title={comment.author}
          />
          @{comment.author}
          {comment.botType && <BotBadge botType={comment.botType} />}
        </span>
        {expanded
          ? <UiChevronUp className="text-muted-foreground shrink-0 text-[10px] mt-1" />
          : <UiChevronDown className="text-muted-foreground shrink-0 text-[10px] mt-1" />}
      </div>
      {expanded && (
        <div className="ml-5 mb-2 mt-1">
          {comment.path && (
            <div className="text-[11px] text-cyan-700 bg-cyan-50 rounded px-2 py-1 mb-2 font-mono">
              {comment.path}{comment.line ? `:${comment.line}` : ''}
            </div>
          )}
          {comment.botType
            ? <BotCommentBody comment={comment} />
            : <Markdown text={comment.body} className="text-xs text-foreground" />}
        </div>
      )}
    </div>
  );
}

interface VercelProject {
  name: string;
  previewUrl: string;
  inspectorUrl: string;
  status: string; // DEPLOYED, BUILDING, ERROR, CANCELED, QUEUED
}

// Vercel comments embed a base64 JSON blob: [vc]: #<hash>:<base64json>\n...
function parseVercelProjects(body: string): VercelProject[] {
  const m = body.match(/^\[vc\]:\s*#[^:]+:(\S+)/);
  if (!m) return [];
  try {
    const data = JSON.parse(atob(m[1]));
    return (data.projects || []).map((p: any) => ({
      name: p.name || '',
      previewUrl: p.previewUrl?.startsWith('http') ? p.previewUrl : `https://${p.previewUrl}`,
      inspectorUrl: p.inspectorUrl || '',
      status: (p.nextCommitStatus || '').toUpperCase(),
    }));
  } catch { return []; }
}

const deployStatusConfig: Record<string, { icon: ComponentType<IconProps>; color: string; label: string }> = {
  DEPLOYED:  { icon: UiPass,    color: 'text-green-600', label: 'Deployed' },
  BUILDING:  { icon: Spinner,   color: 'text-yellow-600', label: 'Building' },
  QUEUED:    { icon: UiClock,   color: 'text-muted-foreground',  label: 'Queued' },
  ERROR:     { icon: UiError,   color: 'text-red-600',   label: 'Error' },
  CANCELED:  { icon: UiCancel,  color: 'text-muted-foreground',  label: 'Canceled' },
};

function DeploymentRow({ project }: { project: VercelProject }) {
  const [hover, setHover] = useState(false);
  const ref = useRef<HTMLDivElement>(null);
  const st = deployStatusConfig[project.status] || deployStatusConfig.QUEUED;
  const StatusIcon = st.icon;

  return (
    <div className="relative" ref={ref}
      onMouseEnter={() => setHover(true)} onMouseLeave={() => setHover(false)}
    >
      <div className="flex items-center gap-2 py-1.5 px-1 -mx-1 rounded hover:bg-muted text-sm transition-colors">
        <StatusIcon className={`${st.color} text-xs`} />
        <a href={project.previewUrl} target="_blank" rel="noopener"
          className="text-blue-600 hover:underline font-medium flex-1 truncate"
        >
          {project.name}
        </a>
        <a href={project.inspectorUrl} target="_blank" rel="noopener"
          className="text-muted-foreground hover:text-muted-foreground p-0.5 rounded hover:bg-muted transition-colors"
          title="Build output"
          onClick={(e) => e.stopPropagation()}
        >
          <UiServerProcess className="text-xs" />
        </a>
      </div>
      {hover && (
        <div className="absolute left-0 top-full z-50 mt-0.5 w-72 bg-popover border border-border rounded-lg shadow-lg p-3 text-xs">
          <div className="flex items-center gap-1.5 mb-2">
            <VercelIcon className="text-sm" />
            <span className="font-semibold text-foreground">{project.name}</span>
            <span className={`ml-auto inline-flex items-center gap-1 ${st.color}`}>
              <StatusIcon className="text-[10px]" />
              {st.label}
            </span>
          </div>
          <div className="space-y-1.5 text-muted-foreground">
            <div className="flex items-center gap-1.5">
              <UiLinkExternal className="text-muted-foreground text-[10px] shrink-0" />
              <a href={project.previewUrl} target="_blank" rel="noopener"
                className="text-blue-600 hover:underline truncate">
                {project.previewUrl.replace(/^https?:\/\//, '')}
              </a>
            </div>
            <div className="flex items-center gap-1.5">
              <UiServerProcess className="text-muted-foreground text-[10px] shrink-0" />
              <a href={project.inspectorUrl} target="_blank" rel="noopener"
                className="text-blue-600 hover:underline truncate">
                Build output
              </a>
            </div>
          </div>
        </div>
      )}
    </div>
  );
}

function DeploymentsSection({ comments }: { comments: PRComment[] }) {
  const projects = useMemo(() => {
    for (const c of comments) {
      if (!isDeploymentComment(c)) continue;
      const p = parseVercelProjects(c.body);
      if (p.length > 0) return p;
    }
    return [];
  }, [comments]);
  if (projects.length === 0) return null;

  return (
    <Section
      title="Deployments"
      actions={{
        json: () => projects,
        text: () => projects.map(p => `${p.name}: ${p.status}${p.previewUrl ? ' ' + p.previewUrl : ''}`).join('\n'),
        markdown: () => projects.map(p => `- **${p.name}** — ${p.status}${p.previewUrl ? ` ([preview](${p.previewUrl}))` : ''}`).join('\n'),
      }}
    >
      {projects.map(p => <DeploymentRow key={p.name} project={p} />)}
    </Section>
  );
}

const SEVERITY_DEFS = [
  { key: 'critical', icon: '🔴', label: 'Critical', color: 'border-red-300 bg-red-50' },
  { key: 'major', icon: '🟠', label: 'Major', color: 'border-orange-300 bg-orange-50' },
  { key: 'minor', icon: '🟡', label: 'Minor', color: 'border-yellow-300 bg-yellow-50' },
  { key: 'nitpick', icon: '🧹', label: 'Nitpick', color: 'border-border bg-muted' },
];

function CommentsSection({ pr, comments }: { pr: PRItem; comments: PRComment[] }) {
  const [showOutdated, setShowOutdated] = useState(false);
  const [severityFilter, setSeverityFilter] = useState<Set<string>>(new Set());

  const severityCounts = useMemo<Record<string, number>>(() => {
    const c: Record<string, number> = {};
    let outdated = 0;
    for (const comment of comments) {
      const sev = comment.severity || '';
      c[sev] = (c[sev] || 0) + 1;
      if (comment.isResolved || comment.isOutdated) outdated++;
    }
    return { ...c, _outdated: outdated };
  }, [comments]);

  const filtered = useMemo(() => {
    return comments.filter(c => {
      if (!showOutdated && (c.isResolved || c.isOutdated)) return false;
      if (severityFilter.size > 0 && !severityFilter.has(c.severity || '')) return false;
      return true;
    });
  }, [comments, showOutdated, severityFilter]);

  function toggleSeverity(key: string) {
    setSeverityFilter(prev => {
      const next = new Set(prev);
      if (next.has(key)) next.delete(key);
      else next.add(key);
      return next;
    });
  }

  return (
    <Section
      title={`Comments (${filtered.length}/${comments.length})`}
      actions={{
        json: () => filtered,
        text: () => filtered.map(c => `@${c.author}${c.path ? ` [${c.path}${c.line ? ':' + c.line : ''}]` : ''}\n${c.body}`).join('\n\n---\n\n'),
        markdown: () => filtered.map(c => `**@${c.author}**${c.path ? ` _(${c.path}${c.line ? ':' + c.line : ''})_` : ''}\n\n${c.body}`).join('\n\n---\n\n'),
      }}
    >
      <div className="flex items-center gap-1.5 flex-wrap mb-2">
        {SEVERITY_DEFS.map(sf => {
          const count = severityCounts[sf.key] || 0;
          if (count === 0) return null;
          const active = severityFilter.has(sf.key);
          return (
            <Button key={sf.key}
              variant="ghost"
              className={`inline-flex items-center gap-1 text-[11px] px-1.5 py-0.5 rounded-full border transition-colors h-auto ${
                active ? `${sf.color} font-medium` : 'border-border text-muted-foreground hover:bg-muted'
              }`}
              onClick={() => toggleSeverity(sf.key)}
            >
              <span>{sf.icon}</span>
              <span>{count}</span>
            </Button>
          );
        })}
        {severityCounts[''] > 0 && (
          <Button
            variant="ghost"
            className={`inline-flex items-center gap-1 text-[11px] px-1.5 py-0.5 rounded-full border transition-colors h-auto ${
              severityFilter.has('') ? 'border-border bg-muted font-medium' : 'border-border text-muted-foreground hover:bg-muted'
            }`}
            onClick={() => toggleSeverity('')}
          >
            <UiComment className="text-[11px]" />
            <span>{severityCounts['']}</span>
          </Button>
        )}
        {severityCounts._outdated > 0 && (
          <>
            <span className="text-muted-foreground/50 mx-0.5">|</span>
            <Button
              variant="ghost"
              className={`inline-flex items-center gap-1 text-[11px] px-1.5 py-0.5 rounded-full border transition-colors h-auto ${
                showOutdated ? 'border-border bg-muted font-medium' : 'border-border text-muted-foreground hover:bg-muted'
              }`}
              onClick={() => setShowOutdated(!showOutdated)}
            >
              <UiEye className="text-[10px]" />
              {severityCounts._outdated} resolved
            </Button>
          </>
        )}
        {severityFilter.size > 0 && (
          <Button variant="ghost" className="text-[11px] text-muted-foreground hover:text-muted-foreground ml-0.5 h-auto p-0"
            onClick={() => setSeverityFilter(new Set())}>
            Clear
          </Button>
        )}
      </div>
      {filtered.map(c => (
        <CommentView key={`${c.threadId ?? ''}:${c.id}`} pr={pr} comment={c} />
      ))}
      {filtered.length === 0 && (
        <div className="text-xs text-muted-foreground py-2">No comments match filters</div>
      )}
    </Section>
  );
}

interface MetricCardProps {
  href?: string;
  icon: ComponentType<IconProps>;
  label: string;
  value: string | number;
  sub?: string;
  tone: 'pass' | 'fail' | 'warn' | 'info' | 'neutral';
}

function MetricCard({ href, icon: Icon, label, value, sub, tone }: MetricCardProps) {
  const toneClass = {
    pass: href ? 'bg-green-50 border-green-200 text-green-700 hover:bg-green-100' : 'bg-green-50 border-green-200 text-green-700',
    fail: href ? 'bg-red-50 border-red-200 text-red-700 hover:bg-red-100' : 'bg-red-50 border-red-200 text-red-700',
    warn: href ? 'bg-yellow-50 border-yellow-200 text-yellow-700 hover:bg-yellow-100' : 'bg-yellow-50 border-yellow-200 text-yellow-700',
    info: href ? 'bg-blue-50 border-blue-200 text-blue-700 hover:bg-blue-100' : 'bg-blue-50 border-blue-200 text-blue-700',
    neutral: href ? 'bg-muted border-border text-muted-foreground hover:bg-muted' : 'bg-muted border-border text-muted-foreground',
  }[tone];
  const body = (
    <>
      <div className="flex items-center justify-between">
        <Icon className="text-lg" />
        {href && <UiChevronRight className="text-xs opacity-30 group-hover:opacity-70" />}
      </div>
      <div className="text-2xl font-semibold tabular-nums leading-tight mt-1">{value}</div>
      <div className="text-[11px] font-medium uppercase tracking-wide opacity-80">{label}</div>
      {sub && <div className="text-[11px] mt-0.5 opacity-70 truncate">{sub}</div>}
    </>
  );
  const cls = `pr-metric group block rounded-lg border px-3 py-2 transition-colors ${toneClass}`;
  return href ? <a href={href} className={cls} title={sub}>{body}</a> : <div className={cls} title={sub}>{body}</div>;
}

function GavelResultsSection({ shards, pr, inbox }: { shards: GavelResultsSummary[]; pr: PRItem; inbox?: boolean }) {
  const agg = useMemo(() => aggregateGavelShards(shards), [shards]);
  const [breakdownOpen, setBreakdownOpen] = useState(false);
  if (!agg) return null;

  const multi = shards.length > 1;

  // With several shards the header cards open every shard's results merged
  // into one run, filterable back down to individual shards.
  const mergeable = mergeableShards(shards);
  const overviewLink = !multi
    ? (tab: string) => shardLink(pr, agg, tab)
    : mergeable.length > 0 ? (tab: string) => resultsLink(pr, mergeable, tab, true) : null;
  const headerCards = buildMetricCards(agg, overviewLink);
  // A shard that produced no cards but carries an error knows why it produced
  // nothing — say that instead of the generic "no data" text.
  const errored = shards.filter(s => s.error);
  const outdated = shards.filter(s => s.outdated);

  return (
    <Section
      title="Gavel Results"
      icon={<UiListChecks aria-hidden className="size-4 text-muted-foreground" />}
      expanded={agg.testsFailed > 0 || agg.lintViolations > 0 || errored.length > 0}
      summary={inbox && <>
        <ShardSummaryBadges g={agg} labels />
        {outdated.length > 0 && ' · Outdated results'}
        {errored.length > 0 && ' · Results incomplete'}
      </>}
      actions={{
        json: () => (multi ? { aggregate: agg, shards } : agg),
        text: () => formatGavelText(agg),
        markdown: () => formatGavelMarkdown(agg),
      }}
    >
      {outdated.length > 0 && <OutdatedResultsBanner outdated={outdated} all={outdated.length === shards.length} />}
      {headerCards.length > 0 ? (
        <div className={inbox ? 'flex flex-wrap gap-x-6 gap-y-2 py-2' : 'grid grid-cols-[repeat(auto-fit,minmax(8rem,1fr))] gap-2'}>
          {headerCards.map((c) => (
            <MetricCard key={c.label} {...c} />
          ))}
        </div>
      ) : errored.length > 0 ? (
        <div className="divide-y divide-border">
          {errored.map(s => (
            <div key={s.stickyId || s.artifactId} className="py-1 first:pt-0">
              {multi && (
                <div className="text-[11px] font-mono text-muted-foreground">
                  {s.stickyId || `artifact ${s.artifactId}`}
                </div>
              )}
              <ShardError results={s} href={shardLink(pr, s, 'tests')} />
            </div>
          ))}
        </div>
      ) : (
        <div className="text-xs text-muted-foreground py-1">
          {multi
            ? `${shards.length} shard${shards.length !== 1 ? 's' : ''} reported but produced no test, lint, or bench data.`
            : 'No test, lint, or bench data in this artifact.'}
        </div>
      )}

      <ReproduceCommands commands={agg.commands ?? []} />

      {/* The aggregate carries every shard's failures, so the overview previews them across shards too. */}
      <ShardExtras results={agg} link={overviewLink} />

      {multi && (
        <div className="mt-3">
          <Button
            type="button"
            variant="ghost"
            className="flex items-center gap-1 text-[11px] uppercase tracking-wide text-muted-foreground hover:text-foreground justify-start h-auto p-0"
            onClick={() => setBreakdownOpen(o => !o)}
            aria-expanded={breakdownOpen}
          >
            {breakdownOpen
              ? <UiChevronDown className="text-muted-foreground" />
              : <UiChevronRight className="text-muted-foreground" />}
            <span className="font-semibold">Per-shard breakdown</span>
            <span className="text-muted-foreground normal-case tracking-normal">
              ({shards.length} shard{shards.length !== 1 ? 's' : ''})
            </span>
          </Button>
          {breakdownOpen && (
            <div className="mt-2 divide-y divide-border border border-border rounded">
              {shards.map(s => (
                <GavelShardRow key={s.stickyId || s.artifactId} results={s} pr={pr} />
              ))}
            </div>
          )}
        </div>
      )}
    </Section>
  );
}

// OutdatedResultsBanner warns that results come from a run of an earlier
// commit, naming each such shard with a link to its run and how long ago it ran.
function OutdatedResultsBanner({ outdated, all }: { outdated: GavelResultsSummary[]; all: boolean }) {
  return (
    <div role="status" className="mb-2 flex items-start gap-2 rounded-md border border-amber-500/40 bg-amber-500/10 px-3 py-2 text-xs text-amber-800 dark:text-amber-300">
      <UiWarningTriangle className="mt-0.5 shrink-0 text-sm" />
      <div className="min-w-0 space-y-0.5">
        <div className="font-semibold">
          {all ? 'These results are from an earlier run, not the head commit.' : 'Some results are from an earlier run, not the head commit.'}
        </div>
        <ul className="space-y-0.5">
          {outdated.map(shard => {
            const label = shard.stickyId || `artifact ${shard.artifactId}`;
            return (
              <li key={shard.stickyId || shard.artifactId} className="flex flex-wrap items-center gap-x-1.5">
                {shard.runUrl
                  ? <a href={shard.runUrl} target="_blank" rel="noreferrer" className="font-mono underline hover:no-underline" title={`Open the workflow run of ${label}`}>{label}</a>
                  : <span className="font-mono">{label}</span>}
                {shard.finishedAt
                  ? <span className="text-amber-700/80 dark:text-amber-300/80">ran <RelativeTime iso={shard.finishedAt} title={new Date(shard.finishedAt).toLocaleString()} /></span>
                  : <span className="text-amber-700/80 dark:text-amber-300/80">run time unknown</span>}
              </li>
            );
          })}
        </ul>
      </div>
    </div>
  );
}

// ReproduceCommands shows the `gavel test --pr` / `gavel lint --pr` invocations
// that re-run the PR's failures locally. Each is one click from the clipboard —
// the whole point is to paste it into a terminal.
function ReproduceCommands({ commands }: { commands: string[] }) {
  const [flash, setFlash] = useTimeoutFlash<string | null>(null, 1200);
  if (commands.length === 0) return null;
  return (
    <div className="mt-3">
      <div className="text-[11px] uppercase tracking-wide font-semibold text-muted-foreground mb-1">
        Reproduce locally
      </div>
      <div className="divide-y divide-border border border-border rounded">
        {commands.map(command => (
          <div key={command} className="flex items-center justify-between gap-2 px-2 py-1.5">
            <code className="font-mono text-xs text-foreground truncate">
              <span className="text-muted-foreground select-none">$ </span>
              {command}
            </code>
            <Button
              type="button"
              variant="ghost"
              title={flash === command ? 'Copied!' : `Copy \`${command}\``}
              className="p-0.5 rounded hover:bg-muted hover:text-foreground h-auto shrink-0"
              onClick={() => copyText(command).then(() => setFlash(command)).catch(() => setFlash(null))}
            >
              {flash === command
                ? <UiCheck className="text-sm text-green-600" />
                : <UiCopy className="text-sm text-muted-foreground" />}
            </Button>
          </div>
        ))}
      </div>
    </div>
  );
}

function shardLink(pr: PRItem, results: GavelResultsSummary, tab: string): string {
  return resultsLink(pr, [results], tab, false);
}

// resultsLink opens the results page over the given shards merged into one
// run. With filterable set, every shard is listed as ?shard={artifactId}:{label}
// so the page can narrow the merged view to a subset.
function resultsLink(pr: PRItem, shards: GavelResultsSummary[], tab: string, filterable: boolean): string {
  const [tabPath, tabQuery = ''] = tab.split('?');
  const params = new URLSearchParams(tabQuery);
  params.set('backTo', `${window.location.pathname}${window.location.search}`);
  if (filterable) {
    for (const s of shards) params.append('shard', `${s.artifactId}:${s.stickyId || `artifact ${s.artifactId}`}`);
  }
  const ids = shards.map(s => s.artifactId).join(',');
  return `/results/${pr.repo}/${ids}/${tabPath}?${params.toString()}`;
}

// The shards a merged results page can load: an errored shard has no results
// payload to merge.
function mergeableShards(shards: GavelResultsSummary[]): GavelResultsSummary[] {
  return shards.filter(s => s.artifactId > 0 && !s.error);
}

function buildMetricCards(
  results: GavelResultsSummary,
  link: ((tab: string) => string) | null,
): MetricCardProps[] {
  const cards: MetricCardProps[] = [];
  const href = (tab: string) => (link ? link(tab) : undefined);

  if (results.testsTotal > 0) {
    cards.push({
      href: href('tests?filter=passed'),
      icon: UiPass,
      label: 'Passed',
      value: results.testsPassed,
      sub: `of ${results.testsTotal} test${results.testsTotal !== 1 ? 's' : ''}`,
      tone: 'pass',
    });
    cards.push({
      href: href('tests?filter=failed'),
      icon: UiError,
      label: 'Failed',
      value: results.testsFailed,
      sub: results.testsFailed > 0 ? `need triage${timedOutNote(results)}` : 'none',
      tone: results.testsFailed > 0 ? 'fail' : 'neutral',
    });
    if (results.testsSkipped > 0) {
      cards.push({
        href: href('tests?filter=skipped'),
        icon: UiDebugStepOver,
        label: 'Skipped',
        value: results.testsSkipped,
        sub: 'not run',
        tone: 'warn',
      });
    }
    if ((results.duration ?? 0) > 0) {
      cards.push({
        href: href('tests'),
        icon: UiClock,
        label: 'Duration',
        value: testDuration(results.duration!),
        sub: 'total test time',
        tone: 'neutral',
      });
    }
  }

  if (results.lintLinters > 0) {
    cards.push({
      href: href('lint'),
      icon: results.lintViolations > 0 ? UiWarningTriangle : UiPass,
      label: 'Lint',
      value: results.lintViolations,
      sub: (results.lintViolations > 0
        ? `from ${results.lintLinters} linter${results.lintLinters !== 1 ? 's' : ''}`
        : `${results.lintLinters} linter${results.lintLinters !== 1 ? 's' : ''} clean`)
        + ((results.lintDuration ?? 0) > 0 ? ` · ${testDuration(results.lintDuration!)}` : ''),
      tone: results.lintViolations > 0 ? 'warn' : 'pass',
    });
  }

  if (results.hasBench) {
    const regs = results.benchRegressions ?? 0;
    cards.push({
      href: href('bench'),
      icon: regs > 0 ? UiArrowDown : UiGraph,
      label: 'Bench',
      value: regs,
      sub: regs > 0
        ? `regression${regs !== 1 ? 's' : ''}`
        : 'no regressions',
      tone: regs > 0 ? 'fail' : 'info',
    });
  }

  return cards;
}

// LOG_TAIL_LINES bounds how much of a crash log is rendered inline; the full
// log is uploaded alongside the artifact.
const LOG_TAIL_LINES = 40;

// ShardError explains an artifact that carries no results: either gavel crashed
// before producing any (exit code + log tail) or the artifact could not be read.
function ShardError({ results, href }: { results: GavelResultsSummary; href?: string }) {
  const lines = (results.logTail ?? '').replace(/\n+$/, '').split('\n');
  const tail = lines.slice(-LOG_TAIL_LINES).join('\n');
  const dropped = lines.length - LOG_TAIL_LINES;

  return (
    <div className="text-xs py-1 space-y-1.5">
      <div className="flex items-start gap-1.5">
        <UiWarningTriangle className="text-yellow-500 shrink-0 mt-0.5" />
        <span className="text-foreground">{results.error}</span>
      </div>
      {results.exitCode !== undefined && (
        <div className="text-muted-foreground">
          Exit code <span className="font-mono tabular-nums text-foreground">{results.exitCode}</span>
        </div>
      )}
      {tail && (
        <details>
          <summary className="cursor-pointer text-muted-foreground hover:text-foreground">
            Log tail{dropped > 0 ? ` (last ${LOG_TAIL_LINES} of ${lines.length} lines)` : ''}
          </summary>
          <AnsiHtml
            as="pre"
            text={tail}
            className="mt-1 max-h-64 overflow-auto rounded bg-black p-2 text-[11px] leading-snug text-gray-100 whitespace-pre-wrap"
          />
        </details>
      )}
      {href && <a className="text-blue-600 hover:underline" href={href}>Open results</a>}
    </div>
  );
}

// ShardExtras renders the artifact's failing tests and lint findings with
// clicky-ui's test runner and lint results, so a shard row in the PR dashboard
// reads like the results page it links to instead of a parallel rendering of
// the same data. Each previews the first few findings as a list, and links to
// that results page for the rest.
function ShardExtras({ results, link }: { results: GavelResultsSummary; link: ((tab: string) => string) | null }) {
  const failures = results.failures ?? [];
  const lint = results.lint ?? [];
  const violations = countViolations(lint);
  // A linter that crashed or timed out reports no violations, so it never
  // reaches the lint tree — surface it explicitly or the shard reads as clean.
  const brokenLinters = lint.filter(lr => lr.timed_out || (!lr.success && !!lr.error));
  if (failures.length === 0 && violations === 0 && brokenLinters.length === 0) return null;
  return (
    <>
      {failures.length > 0 && (
        <FailureList
          title="Test failures"
          icon={UiBeaker}
          iconColor="text-red-600"
          shown={Math.min(failures.length, PREVIEW_LIMIT)}
          total={results.testsFailed}
          moreHref={link?.('tests?filter=failed')}
        >
          <ShardTestFailures failures={failures} />
        </FailureList>
      )}
      {violations > 0 && (
        <FailureList
          title="Lint violations"
          icon={UiWarningTriangle}
          iconColor="text-yellow-600"
          shown={Math.min(violations, PREVIEW_LIMIT)}
          total={results.lintViolations}
          moreHref={link?.('lint')}
        >
          <ShardLintFindings lint={lint} />
        </FailureList>
      )}
      {brokenLinters.length > 0 && (
        <FailureList
          title="Linters that failed to run"
          icon={UiWarningTriangle}
          iconColor="text-red-600"
          shown={brokenLinters.length}
        >
          {brokenLinters.map((lr) => (
            <div key={lr.linter} className="px-2 py-1.5 text-xs">
              <div className="font-medium text-foreground">
                {lr.linter}
                {lr.timed_out && <span className="ml-1 text-muted-foreground">timed out</span>}
              </div>
              {lr.error && (
                <AnsiHtml
                  as="pre"
                  text={lr.error}
                  className="mt-1 max-h-40 overflow-auto rounded bg-black p-2 text-[11px] leading-snug text-gray-100 whitespace-pre-wrap"
                />
              )}
            </div>
          ))}
        </FailureList>
      )}
    </>
  );
}

function countViolations(lint: GavelResultsSummary['lint']): number {
  return (lint ?? []).reduce((total, lr) => total + (lr.violations?.length ?? 0), 0);
}

function ShardSummaryBadges({ g, labels }: { g: GavelResultsSummary; labels?: boolean }) {
  if (g.error) {
    return (
      <span className="inline-flex items-center text-yellow-600" title={g.error}>
        <UiWarningTriangle />
      </span>
    );
  }
  const items: { icon: ComponentType<IconProps>; color: string; count: number; title: string }[] = [];
  if (g.testsPassed > 0) {
    items.push({ icon: UiPass, color: 'text-green-600', count: g.testsPassed, title: `${g.testsPassed} passed` });
  }
  if (g.testsFailed > 0) {
    items.push({ icon: UiError, color: 'text-red-600', count: g.testsFailed, title: failedTestsLabel(g) });
  }
  if (g.testsSkipped > 0) {
    items.push({ icon: UiDebugStepOver, color: 'text-muted-foreground', count: g.testsSkipped, title: `${g.testsSkipped} skipped` });
  }
  if (g.lintViolations > 0) {
    items.push({ icon: UiWarningTriangle, color: 'text-yellow-600', count: g.lintViolations, title: `${g.lintViolations} lint` });
  }
  // A linter that could not run reports zero violations; without its own badge
  // the row would read clean.
  const broken = (g.lint ?? []).filter(lr => lr.timed_out || (!lr.success && !!lr.error)).length;
  if (broken > 0) {
    items.push({ icon: UiWarningTriangle, color: 'text-red-600', count: broken, title: `${broken} linter${broken !== 1 ? 's' : ''} failed to run` });
  }
  if ((g.benchRegressions ?? 0) > 0) {
    items.push({ icon: UiArrowDown, color: 'text-red-600', count: g.benchRegressions ?? 0, title: `${g.benchRegressions} bench regression` });
  }
  if (items.length === 0) return null;
  return (
    <span className={`inline-flex flex-wrap items-center tabular-nums ${labels ? 'gap-3' : 'gap-1'}`}>
      {items.map((it) => {
        const Icon = it.icon;
        return (
        <span key={it.title} className={`inline-flex items-center ${labels ? '' : it.color} leading-none`} title={it.title}>
          {labels ? it.title : <><Icon className="text-[12px]" />
          <span className="text-[11px] font-medium">{it.count}</span></>}
        </span>
        );
      })}
    </span>
  );
}

// ShardDuration is the shard's test plus lint time; the title splits it when a
// shard ran both.
function ShardDuration({ results }: { results: GavelResultsSummary }) {
  const tests = results.duration ?? 0;
  const lint = results.lintDuration ?? 0;
  if (tests + lint <= 0) return null;
  const title = [tests > 0 && `Total test time ${testDuration(tests)}`, lint > 0 && `Total lint time ${testDuration(lint)}`].filter(Boolean).join(' · ');
  return (
    <span className="ml-auto inline-flex shrink-0 items-center gap-1 text-[11px] tabular-nums text-muted-foreground" title={title}>
      <UiClock className="text-[12px]" />{testDuration(tests + lint)}
    </span>
  );
}

function GavelShardRow({ results, pr }: { results: GavelResultsSummary; pr: PRItem }) {
  const [open, setOpen] = useState(false);
  const label = results.stickyId || `artifact ${results.artifactId}`;
  const link = (tab: string) => shardLink(pr, results, tab);
  const cards = buildMetricCards(results, link);

  return (
    <div>
      <Button
        type="button"
        variant="ghost"
        className="w-full flex items-center gap-2 px-2 py-1.5 hover:bg-muted text-left justify-start h-auto"
        onClick={() => setOpen(o => !o)}
        aria-expanded={open}
      >
        {open
          ? <UiChevronDown className="text-muted-foreground text-[12px] shrink-0" />
          : <UiChevronRight className="text-muted-foreground text-[12px] shrink-0" />}
        <span className="text-xs font-mono text-foreground truncate">{label}</span>
        <ShardSummaryBadges g={results} />
        <ShardDuration results={results} />
      </Button>
      {open && (
        <div className="px-2 pb-3 pt-1">
          {results.error ? (
            <ShardError results={results} href={link('tests')} />
          ) : cards.length === 0 ? (
            <div className="text-xs text-muted-foreground py-1">
              No test, lint, or bench data in this artifact.{' '}
              <a className="text-blue-600 hover:underline" href={link('tests')}>Open results</a>
            </div>
          ) : (
            <>
              <div className="grid grid-cols-[repeat(auto-fill,minmax(7rem,1fr))] gap-2">
                {cards.map((c) => (
                  <MetricCard key={c.label} {...c} />
                ))}
              </div>
              <ShardExtras results={results} link={link} />
            </>
          )}
        </div>
      )}
    </div>
  );
}

function FailureList({ title, icon: Icon, iconColor, shown, total, moreHref, children }: {
  title: string;
  icon: ComponentType<IconProps>;
  iconColor: string;
  // shown is passed explicitly because a section may render its rows through a
  // single child component (ShardLintFindings) rather than one node per finding.
  shown: number;
  // total is the artifact's real count. Omit it (or pass the same number) when
  // nothing was dropped — "showing 2 of 2" is noise.
  total?: number;
  // moreHref is the full view of the findings, linked when some were dropped.
  moreHref?: string;
  children: ReactNode;
}) {
  const rows = children;
  const truncated = total !== undefined && total > shown;
  return (
    <div className="pr-findings mt-2">
      <div className="flex items-center gap-1.5 text-[11px] uppercase tracking-wide text-muted-foreground mb-0.5">
        <Icon className={iconColor} />
        <span className="font-semibold">{title}</span>
        {truncated && (
          <span className="text-muted-foreground normal-case tracking-normal">
            showing {shown} of {total}
          </span>
        )}
      </div>
      <div className="divide-y divide-border border border-border rounded">
        {rows}
      </div>
      {truncated && moreHref && (
        <a href={moreHref} className="mt-1 inline-flex items-center gap-0.5 text-xs text-blue-600 hover:underline">
          Show all {total}
          <UiChevronRight className="text-[10px]" />
        </a>
      )}
    </div>
  );
}

interface SectionActions {
  text?: () => string;
  markdown?: () => string;
  json?: () => unknown;
}

function Section({ title, icon, children, actions, summary, expanded }: { title: string; icon?: ReactNode; children: ReactNode; actions?: SectionActions; summary?: ReactNode; expanded?: boolean }) {
  if (summary) return (
    <details open={expanded} className="group/check relative border-t border-border text-sm">
      <summary className="flex min-h-12 cursor-pointer list-none items-center gap-2 py-3 hover:text-primary group-open/check:pr-24 [&::-webkit-details-marker]:hidden">
        {icon}
        <span className="mr-auto font-semibold">{title}</span>
        <span className="text-[13px] text-muted-foreground group-open/check:hidden">{summary}</span>
        <UiChevronRight className="size-4 shrink-0 text-muted-foreground group-open/check:rotate-90" />
      </summary>
      {actions && <div className="absolute right-0 top-2"><SectionActionsBar actions={actions} title={title} menu /></div>}
      <div className="check-content mb-4 rounded-xl bg-muted/50 px-4 py-1.5">
        {children}
      </div>
    </details>
  );
  return (
    <div className="mt-4">
      <div className="flex items-center justify-between mb-2 border-b border-border pb-1">
        <h3 className="text-xs font-semibold text-muted-foreground uppercase tracking-wide">{title}</h3>
        {actions && <SectionActionsBar actions={actions} title={title} />}
      </div>
      {children}
    </div>
  );
}

type CopyKind = 'text' | 'markdown' | 'json';
type CopyFlash = { kind: CopyKind; status: 'copied' | 'error' };

function SectionActionsBar({ actions, title, menu }: { actions: SectionActions; title: string; menu?: boolean }) {
  const [flash, setFlash] = useTimeoutFlash<CopyFlash | null>(null, 1200);

  const copy = (kind: CopyKind, content: string) => {
    copyText(content)
      .then(() => setFlash({ kind, status: 'copied' }))
      .catch(() => setFlash({ kind, status: 'error' }));
  };

  if (menu) return (
    <DropdownMenu
      align="right"
      menuLabel={`Copy ${title}`}
      trigger={<Button variant="ghost" size="sm" aria-label={`Copy ${title}`} className="gap-1 text-muted-foreground">
        {flash ? (flash.status === 'copied' ? 'Copied' : 'Copy failed') : 'Copy'} <UiChevronDown />
      </Button>}
      items={[
        { label: 'Plain text', onSelect: () => copy('text', actions.text!()) },
        { label: 'Markdown', onSelect: () => copy('markdown', actions.markdown!()) },
        { label: 'JSON', onSelect: () => copy('json', JSON.stringify(actions.json!(), null, 2)) },
      ]}
    />
  );
  return (
    <div className="flex items-center gap-1 text-muted-foreground">
      {actions.text && (
        <CopyActionButton kind="text" idle={UiCopy} label={`Copy ${title} as text`} flash={flash}
          onCopy={() => copy('text', actions.text!())} />
      )}
      {actions.markdown && (
        <CopyActionButton kind="markdown" idle={UiMarkdown} label={`Copy ${title} as Markdown`} flash={flash}
          onCopy={() => copy('markdown', actions.markdown!())} />
      )}
      {actions.json && (
        <CopyActionButton kind="json" idle={UiJson} label={`Copy ${title} as JSON`} flash={flash}
          onCopy={() => copy('json', JSON.stringify(actions.json!(), null, 2))} />
      )}
    </div>
  );
}

function CopyActionButton({ kind, idle: Idle, label, flash, onCopy }: {
  kind: CopyKind;
  idle: ComponentType<IconProps>;
  label: string;
  flash: CopyFlash | null;
  onCopy: () => void;
}) {
  const status = flash?.kind === kind ? flash.status : null;
  const tone = status === 'copied' ? 'text-green-600' : status === 'error' ? 'text-red-600' : '';
  return (
    <Button
      type="button"
      variant="ghost"
      title={status === 'copied' ? 'Copied!' : status === 'error' ? 'Copy failed' : label}
      className={`p-0.5 rounded hover:bg-muted hover:text-foreground h-auto ${tone}`}
      onClick={(e) => { e.stopPropagation(); onCopy(); }}
    >
      {status === 'copied'
        ? <UiCheck className="text-sm" />
        : status === 'error'
          ? <UiCancel className="text-sm" />
          : <Idle className="text-sm" />}
    </Button>
  );
}
