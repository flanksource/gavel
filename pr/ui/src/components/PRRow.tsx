import type { ComponentType } from 'react';
import { ListMenuItem } from '@flanksource/clicky-ui/components';
import type { IconProps } from '@flanksource/clicky-ui/icons';
import {
  UiCircleX,
  UiWarningTriangle,
  UiGitGraph,
  UiGitMerge,
  UiGitPr,
  UiCircleFilled,
  UiPass,
  UiError,
  UiDebugStepOver,
  UiArrowDown,
  UiGitBranch,
} from '@flanksource/clicky-ui/icons';
import type { PRItem, PRLinkedTodo, PRSyncStatus, GavelResultsSummary } from '../types';
import { StatusIcon as TodoStatusIcon, statusLabel } from './todos/format';
import { reviewColor, checkSummaryText, timedOutNote, ageShort, authorProfileURL } from '../utils';
import { useNow } from '../useNow';
import { SyncIndicator } from './SyncIndicator';
import { Avatar } from './Avatar';

interface Props {
  inbox?: { compact: boolean; repo?: string; showStatus: boolean };
  pr: PRItem;
  selected: boolean;
  unread?: boolean;
  syncStatus?: PRSyncStatus;
  gavelResults?: GavelResultsSummary;
  // The signed-in GitHub login; the author avatar is left out of their own PRs.
  viewer?: string;
  // Phone layout: the status icon is the row's only status indicator.
  mobile?: boolean;
  // Todos linked to the PR; undefined while unknown.
  linkedTodos?: PRLinkedTodo[];
  linkedTodosError?: string;
  onClick: () => void;
}

const MAX_TODO_BADGES = 3;

// LinkedTodoStatus shows each linked todo's status icon, so a PR row says
// whether its tracked work is still open, in review or done.
export function LinkedTodoStatus({ todos = [], error }: { todos?: PRLinkedTodo[]; error?: string }) {
  if (error) return <UiWarningTriangle className="shrink-0 text-yellow-600" title={`Linked todos unavailable: ${error}`} aria-label="Linked todos unavailable" />;
  if (todos.length === 0) return null;
  const summary = todos.map(todo => `${todo.shortId || todo.id} ${todo.title}: ${statusLabel(todo.status)}`).join('\n');
  return (
    <span className="inline-flex shrink-0 items-center gap-0.5" title={summary} aria-label={`Linked todos: ${todos.map(todo => statusLabel(todo.status)).join(', ')}`}>
      {todos.slice(0, MAX_TODO_BADGES).map(todo => <TodoStatusIcon key={todo.id} status={todo.status} />)}
      {todos.length > MAX_TODO_BADGES && <span className="text-[11px] tabular-nums">+{todos.length - MAX_TODO_BADGES}</span>}
    </span>
  );
}

export const statusOrder = ['Failing', 'Warnings', 'Running', 'Open', 'Passing', 'Draft', 'Merged', 'Closed'] as const;

export function prStatusIcon(pr: PRItem, gavel?: GavelResultsSummary): { group: typeof statusOrder[number]; icon: ComponentType<IconProps>; color: string; title: string } {
  // Gavel failures override draft/open status so a draft PR with a failing
  // test suite still shows up as a red PR row.
  if (gavel) {
    if (gavel.testsFailed > 0) {
      return { group: 'Failing', icon: UiCircleX, color: 'text-red-600', title: `${gavel.testsFailed} gavel test${gavel.testsFailed !== 1 ? 's' : ''} failed${timedOutNote(gavel)}` };
    }
    if (gavel.lintViolations > 0) {
      return { group: 'Warnings', icon: UiWarningTriangle, color: 'text-yellow-600', title: `${gavel.lintViolations} lint violation${gavel.lintViolations !== 1 ? 's' : ''}` };
    }
    if ((gavel.benchRegressions ?? 0) > 0) {
      return { group: 'Failing', icon: UiGitGraph, color: 'text-red-600', title: `${gavel.benchRegressions} bench regression${gavel.benchRegressions !== 1 ? 's' : ''}` };
    }
  }
  if (pr.state === 'MERGED') return { group: 'Merged', icon: UiGitMerge, color: 'text-purple-600', title: 'Merged' };
  if (pr.state === 'CLOSED') return { group: 'Closed', icon: UiGitPr, color: 'text-red-600', title: 'Closed' };
  if (pr.isDraft) return { group: 'Draft', icon: UiGitPr, color: 'text-muted-foreground', title: 'Draft' };
  if (pr.checkStatus) {
    if (pr.checkStatus.failed > 0) return { group: 'Failing', icon: UiCircleX, color: 'text-red-600', title: `${pr.checkStatus.failed} checks failed` };
    if (pr.checkStatus.running > 0) return { group: 'Running', icon: UiCircleFilled, color: 'text-yellow-600', title: `${pr.checkStatus.running} checks running` };
    if (pr.checkStatus.passed > 0) return { group: 'Passing', icon: UiPass, color: 'text-green-600', title: 'All checks passed' };
  }
  return { group: 'Open', icon: UiGitPr, color: 'text-green-600', title: 'Open' };
}

function borderColor(pr: PRItem, gavel?: GavelResultsSummary): string {
  if (pr.isDraft || pr.state === 'MERGED' || pr.state === 'CLOSED') return 'border-transparent';
  if (pr.checkStatus?.failed) return 'border-red-400';
  if (gavel && gavel.testsFailed > 0) return 'border-red-400';
  if (pr.checkStatus?.running) return 'border-yellow-400';
  if (gavel && (gavel.lintViolations > 0 || (gavel.benchRegressions ?? 0) > 0)) return 'border-yellow-400';
  return 'border-transparent';
}

function GavelBadges({ g }: { g: GavelResultsSummary }) {
  if (g.error) {
    return (
      <span className="inline-flex items-center text-yellow-600" title={`gavel: ${g.error}`}>
        <UiWarningTriangle />
      </span>
    );
  }
  const items: { icon: ComponentType<IconProps>; color: string; count: number; title: string }[] = [];
  if (g.testsPassed > 0) {
    items.push({
      icon: UiPass,
      color: 'text-green-600',
      count: g.testsPassed,
      title: `${g.testsPassed} test${g.testsPassed !== 1 ? 's' : ''} passed`,
    });
  }
  if (g.testsFailed > 0) {
    items.push({
      icon: UiError,
      color: 'text-red-600',
      count: g.testsFailed,
      title: `${g.testsFailed} test${g.testsFailed !== 1 ? 's' : ''} failed${timedOutNote(g)}`,
    });
  }
  if (g.testsSkipped > 0) {
    items.push({
      icon: UiDebugStepOver,
      color: 'text-muted-foreground',
      count: g.testsSkipped,
      title: `${g.testsSkipped} skipped`,
    });
  }
  if (g.lintViolations > 0) {
    items.push({
      icon: UiWarningTriangle,
      color: 'text-yellow-600',
      count: g.lintViolations,
      title: `${g.lintViolations} lint violation${g.lintViolations !== 1 ? 's' : ''}`,
    });
  }
  if ((g.benchRegressions ?? 0) > 0) {
    items.push({
      icon: UiArrowDown,
      color: 'text-red-600',
      count: g.benchRegressions ?? 0,
      title: `${g.benchRegressions} bench regression${g.benchRegressions !== 1 ? 's' : ''}`,
    });
  }
  if (items.length === 0) return null;
  return (
    <span className="inline-flex items-center gap-1" aria-label="gavel results">
      {items.map((it) => {
        const Icon = it.icon;
        return (
          <span key={it.title} className={`inline-flex items-center ${it.color} tabular-nums leading-none`} title={it.title}>
            <Icon className="text-[12px]" />
            <span className="text-[11px] font-medium">{it.count}</span>
          </span>
        );
      })}
    </span>
  );
}

// RowAge is its own leaf so the shared one-second clock re-renders the age
// token, not the whole row.
function RowAge({ iso }: { iso: string }) {
  useNow();
  return <span className="whitespace-nowrap tabular-nums" title={iso}>{ageShort(iso)}</span>;
}

export function PRRow({ pr, selected, unread, syncStatus, gavelResults, viewer, mobile, linkedTodos, linkedTodosError, onClick, inbox }: Props) {
  const hasConflict = !pr.isDraft && pr.mergeable === 'CONFLICTING';
  const status = prStatusIcon(pr, gavelResults);
  const StatusIcon = status.icon;
  const showAuthor = !!pr.author && pr.author.toLowerCase() !== viewer?.toLowerCase();

  if (mobile && !inbox) inbox = { compact: false, showStatus: true };
  if (inbox) return (
    <button type="button" className="inbox-row flex w-full items-center gap-2 text-left" aria-current={selected} onClick={onClick} title={`${pr.repo} #${pr.number} · ${status.title}`}>
      {inbox.showStatus && <StatusIcon className={`size-5 shrink-0 ${status.color}`} title={status.title} aria-label={status.title} />}
      {inbox.compact && <span className="text-xs leading-5 tabular-nums text-muted-foreground">#{pr.number}</span>}
      <span className={`min-w-0 flex-1 ${inbox.compact ? 'flex items-center gap-3' : ''}`}>
        <span className={inbox.compact ? 'truncate text-[13px] font-medium leading-5' : 'block truncate text-sm font-medium'} title={pr.title}>{pr.title}</span>
        {!inbox.compact && !inbox.repo && <span className="mt-1 block truncate text-xs text-muted-foreground">
          #{pr.number}{mobile && <> · <RowAge iso={pr.updatedAt} /></>}{pr.isDraft && ' · Draft'}{showAuthor && !pr.repo.startsWith(`${pr.author}/`) && ` · ${pr.author}`}
        </span>}
        {inbox.repo && <span className={`flex min-w-0 gap-1.5 text-xs text-muted-foreground ${inbox.compact ? 'ml-auto max-w-[40%] shrink-0' : 'mt-1'}`} title={pr.repo}>
          <span className="truncate">{inbox.repo}</span>{!inbox.compact && <span>#{pr.number}{mobile && <> · <RowAge iso={pr.updatedAt} /></>}</span>}
        </span>}
      </span>
      <span className="flex items-center gap-2 text-xs leading-5 tabular-nums text-muted-foreground empty:hidden">
        {hasConflict && <UiGitMerge className="text-red-500" title="Merge conflicts" />}
        {unread && <span className="size-1.5 rounded-full bg-primary" aria-label="unread" />}
        {(!mobile || inbox.compact) && <RowAge iso={pr.updatedAt} />}
      </span>
    </button>
  );

  return (
    <ListMenuItem
      active={selected}
      accentClassName={borderColor(pr, gavelResults)}
      className="relative py-2 pl-10 pr-2"
      onClick={onClick}
    >
      <div className="flex items-center gap-2">
        <span
          className={`absolute left-1 top-1/2 size-1.5 -translate-y-1/2 rounded-full ${unread ? 'bg-primary' : 'bg-transparent'}`}
          title={unread ? 'Unread — updated since last view' : ''}
          aria-label={unread ? 'unread' : ''}
        />
        <StatusIcon className={`absolute left-3 top-1/2 size-5 -translate-y-1/2 ${status.color}`} title={status.title} />
        <span className="text-sm truncate min-w-0 flex-1 font-medium text-foreground" title={pr.title}>{pr.title}</span>
        <a
          href={pr.url}
          target="_blank"
          rel="noopener"
          onClick={(e) => e.stopPropagation()}
          className="text-xs text-muted-foreground hover:text-foreground hover:underline shrink-0"
          title={`Open #${pr.number} on GitHub`}
        >
          #{pr.number}
        </a>
        <LinkedTodoStatus todos={linkedTodos} error={linkedTodosError} />
        {hasConflict && (
          <span className="text-xs text-red-500" title="Merge conflicts">
            <UiGitMerge className="text-red-500" />
          </span>
        )}
        {pr.isCurrent && (
          <span className="text-xs bg-yellow-100 text-yellow-700 px-1.5 py-0.5 rounded" title="Current branch">
            current
          </span>
        )}
        {pr.isDraft && (
          <span className="text-xs bg-muted text-muted-foreground px-1.5 py-0.5 rounded">draft</span>
        )}
      </div>

      <div className="mt-1 flex items-center gap-2 whitespace-nowrap text-xs text-muted-foreground">
        <span className="flex min-w-0 items-center gap-1 overflow-hidden">
          <span className="inline-flex min-w-0 items-center gap-0.5 underline decoration-dotted underline-offset-2" title={pr.source}>
            <UiGitBranch className="text-muted-foreground/70 shrink-0" />
            <span className="truncate">{pr.source}</span>
          </span>
          {pr.target !== pr.repoDefaultBranch && (
            <>
              <span className="shrink-0">→</span>
              <span className="inline-flex min-w-0 items-center gap-0.5 underline decoration-dotted underline-offset-2" title={pr.target}>
                <UiGitBranch className="text-muted-foreground/70 shrink-0" />
                <span className="truncate">{pr.target}</span>
              </span>
            </>
          )}
        </span>

        {pr.isCurrent && (pr.ahead ?? 0) + (pr.behind ?? 0) > 0 && (
          <span className="text-yellow-600">↑{pr.ahead ?? 0}↓{pr.behind ?? 0}</span>
        )}

        {pr.reviewDecision && (
          <span className={`${reviewColor(pr.reviewDecision)} font-medium`}>
            {pr.reviewDecision.replace(/_/g, ' ')}
          </span>
        )}

        {hasConflict && <span className="text-red-500 font-medium">CONFLICTS</span>}

        {pr.checkStatus && <span>{checkSummaryText(pr.checkStatus)}</span>}

        {gavelResults && <GavelBadges g={gavelResults} />}

        <span className="ml-auto inline-flex shrink-0 items-center gap-1.5 text-muted-foreground">
          {syncStatus && <SyncIndicator status={syncStatus} />}
          {showAuthor && (
            <Avatar
              src={pr.authorAvatarUrl}
              alt={pr.author}
              size={20}
              href={authorProfileURL(pr)}
              title={`@${pr.author}`}
            />
          )}
          <RowAge iso={pr.updatedAt} />
        </span>
      </div>
    </ListMenuItem>
  );
}
