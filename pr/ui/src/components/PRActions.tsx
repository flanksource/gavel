// A pull request's actions: mark ready for review or as a draft (GitHub only), approve, merge with
// a strategy or auto-merge (GitHub auto-merge or Azure DevOps auto-complete), and update-branch,
// each confirmed in a dialog first.
import { useCallback, useLayoutEffect, useMemo } from 'react';
import { useIsMutating } from '@tanstack/react-query';
import { Button, DropdownMenu, SplitButton, useModal, type DropdownMenuItem } from '@flanksource/clicky-ui/components';
import { UiCancel, UiCheck, UiEllipsis, UiEye, UiGitMerge, UiGitPr, UiRocket, UiSync } from '@flanksource/clicky-ui/icons';
import type { IconProps } from '@flanksource/clicky-ui/icons';
import type { ComponentType } from 'react';
import type { PRItem, PRDetail } from '../types';
import { prMergeStatus } from './prMergeStatus';
import { defaultMergeMessage, prActionFormKey, prActionMutationKey, type MergeMessageSource, type MergeMethod, type PendingPRAction, type PRActionAvailability } from './prActionDraft';

// ExtraAction is a caller-supplied button (e.g. "New todo") folded into the PR
// action cluster so it collapses together with the GitHub actions: an outline
// button when the bar is expanded, a menu item once it collapses into the
// overflow dropdown.
export interface ExtraAction {
  label: string;
  icon: ComponentType<IconProps>;
  onClick: () => void;
  title?: string;
  disabled?: boolean;
}

// menuLabel pairs an icon component with text, rendered inside the label of a
// Button/SplitButton/DropdownMenuItem (rather than via their `icon` prop) so the
// label controls the icon's sizing and spacing.
function menuLabel(icon: ComponentType<IconProps>, text: string, iconColor = '') {
  const Icon = icon;
  return (
    <span className="inline-flex items-center gap-1.5">
      <Icon className={`text-xs ${iconColor}`} />
      {text}
    </span>
  );
}

// PRActions renders merge / auto-merge / approve / update-branch controls for an
// OPEN PR. Each action is confirmed in a modal before it hits the PR host. On success
// it calls onChanged so the host can re-fetch the detail and reflect the new state
// (merged / approved), at which point these controls disappear or update.
export function PRActions({
  pr,
  detail,
  onChanged,
  collapsed = false,
  extras = [],
  disabled = false,
}: {
  pr: PRItem;
  detail: PRDetail | null;
  onChanged?: () => void;
  // collapsed folds every action into an overflow dropdown — set by the detail
  // panel when its container is too narrow to lay the buttons out inline.
  collapsed?: boolean;
  extras?: ExtraAction[];
  disabled?: boolean;
}) {
  const { openModal } = useModal();
  const actionBusy = useIsMutating({ mutationKey: prActionMutationKey(pr.repo, pr.number), exact: true }) > 0;
  const availability = useMemo<PRActionAvailability>(() => ({ disabled: false, changes: new EventTarget(), anchor: null }), [pr.repo, pr.number]);
  const setRebaseAnchor = useCallback((node: HTMLSpanElement | null) => {
    availability.anchor = node;
    availability.changes.dispatchEvent(new Event('change'));
  }, [availability]);
  const info = detail?.pr;
  // A pull request a git connection brings (Azure DevOps, GitLab) has no GitHub node ID or
  // update-branch; Azure DevOps auto-merges through auto-complete, GitLab not at all. GitLab
  // rebases in a request of its own, so it merges with a merge commit.
  const provider = info?.provider || 'github';
  const connection = provider !== 'github';
  const defaultMethod = provider === 'gitlab' ? 'merge' : 'rebase';
  const nodeId = info?.nodeId;
  const state = (info?.state || pr.state || '').toUpperCase();
  const isDraft = info?.isDraft ?? pr.isDraft ?? false;
  const { label, reason, block } = useMemo(() => prMergeStatus(pr, info), [pr, info]);
  const blocked = label === 'BLOCKED';
  const autoOnly = blocked && provider !== 'gitlab';
  const autoMerge = info?.autoMerge;
  const mergeLabel = autoMerge ? 'Auto-merge on' : autoOnly ? 'Auto-merge' : 'Merge';
  const MergeIcon = autoMerge ? UiRocket : UiGitMerge;
  const base = info?.baseRefName || pr.target;
  const behind = pr.behind ?? 0;
  // Only OPEN PRs are actionable; merged/closed ones have nothing to merge or
  // approve, but callers may still pass extras (e.g. New todo) to render.
  const isOpen = state === 'OPEN';
  const loading = disabled || actionBusy || !info || (!connection && !nodeId) || (connection && !info.headRefOid);
  useLayoutEffect(() => {
    availability.disabled = disabled;
    availability.mergeBlock = block;
    availability.changes.dispatchEvent(new Event('change'));
  }, [availability, disabled, block]);
  const mergeDisabled = loading || isDraft || label === 'CONFLICTING' || (blocked && !autoOnly);
  const mergeDisabledReason = disabled
    ? 'Wait for the TODO turn to finish'
    : loading
    ? 'Loading PR details…'
    : isDraft
      ? 'PR is a draft — mark it ready for review first'
      : reason;

  // Merging opens one confirmation that picks the method; rebase is the default, and a GitLab
  // merge request's is a merge commit. With auto-merge on, it starts from the method that was
  // enabled, to change it.
  const openMerge = () => open({
    type: 'merge',
    method: autoMerge ? autoMerge.mergeMethod.toLowerCase() as MergeMethod : defaultMethod,
    auto: autoOnly || !!autoMerge,
  });

  // draftToggle flips the draft state: it leads a draft's actions, where it is the next step, and
  // follows the others on a PR already in review.
  const draftToggle = isDraft
    ? { icon: UiEye, label: 'Ready for review', title: 'Mark this draft ready for review', pending: { type: 'ready' as const } }
    : { icon: UiGitPr, label: 'Mark as draft', title: 'Convert this PR to a draft', pending: { type: 'draft' as const } };
  const draftItems: DropdownMenuItem[] = connection ? [] : [{
    label: menuLabel(draftToggle.icon, draftToggle.label),
    title: draftToggle.title,
    disabled: loading,
    onSelect: () => open(draftToggle.pending),
  }];

  const extraItems: DropdownMenuItem[] = extras.map(x => ({
    label: menuLabel(x.icon, x.label),
    title: x.title,
    disabled: x.disabled,
    onSelect: x.onClick,
  }));

  const approveItem: DropdownMenuItem = {
    label: menuLabel(UiCheck, 'Approve'),
    title: 'Submit an approving review',
    disabled: loading,
    onSelect: () => open({ type: 'approve' }),
  };
  const mergeItem: DropdownMenuItem = {
    label: menuLabel(MergeIcon, mergeLabel, autoMerge ? 'text-green-600' : undefined),
    title: mergeDisabledReason ?? 'Merge options',
    disabled: mergeDisabled,
    onSelect: openMerge,
  };
  const disableAutoMergeItems: DropdownMenuItem[] = autoMerge ? [{
    label: menuLabel(UiCancel, 'Disable auto-merge'),
    title: 'Stop this PR from merging on its own',
    disabled: loading,
    onSelect: () => open({ type: 'disable-auto-merge' }),
  }] : [];

  // menuItems is the flat overflow list: PR actions (only when OPEN) then extras.
  const menuItems: DropdownMenuItem[] = [
    ...(isOpen
      ? [
          ...(isDraft ? draftItems : []),
          approveItem,
          mergeItem,
          ...disableAutoMergeItems,
          ...(!connection && behind > 0
            ? [
                {
                  label: menuLabel(UiSync, 'Update branch'),
                  title: `Branch is ${behind} commit${behind !== 1 ? 's' : ''} behind ${base}`,
                  disabled: loading,
                  onSelect: () => open({ type: 'update-branch' as const }),
                },
              ]
            : []),
          ...(isDraft ? [] : draftItems),
        ]
      : []),
    ...extraItems,
  ];

  function open(pending: PendingPRAction) {
    if (loading || (pending.type === 'merge' && mergeDisabled)) return;
    const mergeSource: MergeMessageSource | undefined = info && {
      number: pr.number, title: info.title, body: info.body,
      headRef: `${pr.repo.split('/')[0]}/${info.headRefName}`, commits: info.prCommits ?? [],
    };
    const message = pending.type === 'merge' && autoMerge && mergeSource
      ? defaultMergeMessage(pending.method, mergeSource)
      : { title: '', body: '' };
    openModal(prActionFormKey(pending.type), {
      repo: pr.repo, number: pr.number, url: pr.url, base,
      nodeId: nodeId ?? '', headSha: info?.headRefOid ?? '', provider,
      pending, comment: '', commitTitle: message.title, commitBody: message.body,
      availability, mergeSource, autoMergeOn: !!autoMerge, onChanged,
    });
  }

  if (menuItems.length === 0) return null;

  // A lone action reads better as its own button than hidden behind a kebab, so
  // only collapse once there are at least two.
  if (collapsed && menuItems.length > 1) {
    return (
      <>
        <DropdownMenu
          align="right"
          title="Actions"
          menuLabel="Pull request actions"
          trigger={
            <Button
              variant="outline"
              size="sm"
              className="h-7 shrink-0 px-2 text-xs"
              aria-label="Pull request actions"
            >
              <UiEllipsis className="text-sm" />
            </Button>
          }
          items={menuItems}
        />
        <span ref={setRebaseAnchor} className="contents" />
      </>
    );
  }

  // The split button leads with the PR's next step: marking a draft ready where the host supports
  // it, otherwise merging. The rest stay in its menu, reachable while the next step is blocked.
  const [primary, ...secondary] = isDraft
    ? [...draftItems, mergeItem, approveItem, ...disableAutoMergeItems]
    : [mergeItem, approveItem, ...disableAutoMergeItems, ...draftItems];

  return (
    <>
      {isOpen && (
        <>
          <span className="inline-flex shrink-0" title={primary.title}>
            <SplitButton
              variant="outline"
              size="sm"
              className="[&_button]:h-7 [&_button]:text-xs"
              title="More pull request actions"
              label={primary.label}
              onClick={primary.onSelect}
              primaryDisabled={primary.disabled}
              items={secondary}
            />
          </span>

          {!connection && behind > 0 && (
            <Button
              variant="outline"
              size="sm"
              className="h-7 shrink-0 gap-1 px-2 text-xs"
              onClick={() => open({ type: 'update-branch' })}
              disabled={loading}
              title={`Branch is ${behind} commit${behind !== 1 ? 's' : ''} behind ${base} — update to bring it up to date`}
            >
              <UiSync className="text-xs" />
              Update
            </Button>
          )}
        </>
      )}

      {extras.map((x) => {
        const Icon = x.icon;
        return (
          <Button
            key={x.label}
            variant="outline"
            size="sm"
            className="h-7 shrink-0 gap-1 px-2 text-xs"
            onClick={x.onClick}
            disabled={x.disabled}
            title={x.title}
          >
            <Icon className="text-xs" />
            {x.label}
          </Button>
        );
      })}

      <span ref={setRebaseAnchor} className="contents" />
    </>
  );
}
