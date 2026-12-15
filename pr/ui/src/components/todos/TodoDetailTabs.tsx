import type { ComponentType } from 'react';
import { Button } from '@flanksource/clicky-ui/components';
import type { IconProps } from '@flanksource/clicky-ui/icons';
import { UiComment, UiListDashes, UiListFlat, UiServer } from '@flanksource/clicky-ui/icons';

export const TODO_DETAIL_TABS = ['overview', 'verification', 'session', 'plan', 'sandbox'] as const;
export type TodoDetailTabKey = typeof TODO_DETAIL_TABS[number];

export function isTodoDetailTab(value: string): value is TodoDetailTabKey {
  return (TODO_DETAIL_TABS as readonly string[]).includes(value);
}

export interface TodoDetailBadge {
  count: number;
  /** Highlights the tab red — the last verification attempt did not pass. */
  failing: boolean;
  title: string;
}

export function TodoDetailTabs({
  tab,
  onSelect,
  verification,
  sessionAttempts,
  sandbox = false,
}: {
  tab: TodoDetailTabKey;
  onSelect: (tab: TodoDetailTabKey) => void;
  verification: TodoDetailBadge;
  /** Every attempt the todo has made — the entries of the Session tab's picker. */
  sessionAttempts: number;
  /** Offers the Sandbox tab, the todo's sandbox runs: only where runs execute in sandboxes. */
  sandbox?: boolean;
}) {
  return (
    <div className="todo-tabs flex shrink-0 flex-nowrap gap-1 overflow-x-auto border-b border-border bg-background px-4 pt-2 max-sm:gap-0 max-sm:px-1 max-sm:pt-0 max-sm:[&>button]:flex-auto max-sm:[&>button]:gap-1 max-sm:[&>button]:px-1 max-sm:[&>button]:py-3 max-sm:[&>button>svg]:hidden">
      <DetailTab active={tab === 'overview'} onClick={() => onSelect('overview')} icon={UiListFlat} label="Overview" />
      <DetailTab
        active={tab === 'verification'}
        onClick={() => onSelect('verification')}
        icon={UiListDashes}
        label="Verification"
        count={verification.count}
        tone={verification.failing ? 'danger' : 'default'}
        title={verification.title}
      />
      <DetailTab
        active={tab === 'session'}
        onClick={() => onSelect('session')}
        icon={UiComment}
        label="Session"
        count={sessionAttempts}
        title={`${sessionAttempts} ${sessionAttempts === 1 ? 'attempt' : 'attempts'}`}
      />
      <DetailTab active={tab === 'plan'} onClick={() => onSelect('plan')} icon={UiListDashes} label="Plan" />
      {sandbox && <DetailTab active={tab === 'sandbox'} onClick={() => onSelect('sandbox')} icon={UiServer} label="Sandbox" />}
    </div>
  );
}

export function DetailTab({
  active,
  onClick,
  icon: Icon,
  label,
  count,
  tone = 'default',
  title,
}: {
  active: boolean;
  onClick: () => void;
  icon: ComponentType<IconProps>;
  label: string;
  count?: number;
  tone?: 'default' | 'danger';
  title?: string;
}) {
  return (
    <Button
      variant="ghost"
      type="button"
      onClick={onClick}
      aria-pressed={active}
      title={title}
      className={`-mb-px inline-flex h-auto shrink-0 items-center gap-1.5 border-b-2 px-2.5 py-1.5 text-xs font-medium transition-colors ${
        tone === 'danger'
          ? `bg-red-500/10 text-red-700 hover:bg-red-500/15 hover:text-red-700 [[data-theme=dark]_&]:text-red-400 [[data-theme=dark]_&]:hover:text-red-400 ${active ? 'border-red-500' : 'border-transparent'}`
          : active
          ? 'border-primary text-foreground'
          : 'border-transparent text-muted-foreground hover:text-foreground'
      }`}
    >
      <Icon className="text-sm" />
      {label}
      {typeof count === 'number' && count > 0 && (
        <span
          className={`ml-0.5 inline-flex min-w-[1.25rem] items-center justify-center rounded-full border px-1.5 py-0.5 text-[10px] tabular-nums ${
            tone === 'danger'
              ? 'border-red-500/25 bg-red-500/10 text-red-700 [[data-theme=dark]_&]:text-red-400'
              : 'border-border bg-background text-muted-foreground'
          }`}
        >
          {count}
        </span>
      )}
    </Button>
  );
}
