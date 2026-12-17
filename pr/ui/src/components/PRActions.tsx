import { useCallback, useLayoutEffect, useMemo } from 'react';
import { useIsMutating } from '@tanstack/react-query';
import { Button, DropdownMenu, useModal, type DropdownMenuItem } from '@flanksource/clicky-ui/components';
import { UiAdd, UiCheck, UiDotsVertical, UiGitGraph, UiGitMerge, UiSync } from '@flanksource/clicky-ui/icons';
import type { PRItem, PRDetail, Project } from '../types';
import { newPRTodoFormKey } from './todos/prTodoDraft';
import { hasMergeConflict, mergeBlocker } from './prStatus';
import { prActionFormKey, prActionMutationKey, type MergeMessageSource, type PendingPRAction, type PRActionAvailability } from './prActionDraft';

export function PRActions({
  pr, detail, onChanged, workspaces, items = [], disabled = false,
}: {
  pr: PRItem;
  detail: PRDetail | null;
  onChanged?: () => void;
  workspaces?: Project[];
  items?: DropdownMenuItem[];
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
  const azure = info?.provider === 'azuredevops';
  const nodeId = info?.nodeId;
  const state = (info?.state || pr.state || '').toUpperCase();
  const isDraft = info?.isDraft ?? pr.isDraft ?? false;
  const base = info?.baseRefName || pr.target;
  const behind = pr.behind ?? 0;
  const isOpen = state === 'OPEN';
  const hasIdentity = azure ? !!info?.headRefOid : !!nodeId;
  const loading = disabled || actionBusy || !hasIdentity;
  useLayoutEffect(() => {
    availability.disabled = disabled;
    availability.changes.dispatchEvent(new Event('change'));
  }, [availability, disabled]);
  const conflicting = isOpen && hasMergeConflict(pr, info);
  const mergeDisabled = loading || isDraft || conflicting;
  const mergeDisabledReason = disabled
    ? 'Wait for the TODO turn to finish'
    : loading
    ? 'Loading PR details…'
    : isDraft
      ? 'PR is a draft — mark it ready for review first'
      : conflicting
        ? 'Resolve merge conflicts before merging'
        : undefined;

  function open(pending: PendingPRAction) {
    if (loading || (pending.type === 'merge' && mergeDisabled)) return;
    const mergeSource: MergeMessageSource | undefined = info && {
      number: pr.number, title: info.title, body: info.body,
      headRef: `${pr.repo.split('/')[0]}/${info.headRefName}`, commits: info.prCommits ?? [],
    };
    openModal(prActionFormKey(pending.type), {
      repo: pr.repo, number: pr.number, url: pr.url, base,
      nodeId: nodeId ?? '', headSha: info?.headRefOid ?? '', azure,
      pending, comment: '', commitTitle: '', commitBody: '', availability, mergeSource, onChanged, info,
    });
  }

  const merge = {
    label: 'Merge', icon: UiGitMerge, title: mergeDisabledReason ?? 'Merge options',
    disabled: mergeDisabled, onSelect: () => open({ type: 'merge', method: 'rebase', auto: false }),
  };
  const todo = {
    label: 'New todo', icon: UiAdd, title: "Create a todo from this PR's failures and comments",
    disabled, onSelect: () => openModal(newPRTodoFormKey, { pr, detail, workspaces }),
  };
  const rebase = {
    label: 'Rebase todo', icon: UiGitGraph, title: 'Create a todo to resolve merge conflicts',
    disabled, onSelect: () => openModal(newPRTodoFormKey, { pr, detail, workspaces, rebase: true }),
  };
  const mergeCandidate = isOpen && !isDraft && !conflicting && hasIdentity;
  const blocker = mergeCandidate ? mergeBlocker(pr, detail) : undefined;
  const primary = conflicting ? rebase : mergeCandidate && !blocker ? merge : todo;

  const menu: DropdownMenuItem[] = [];
  if (primary !== todo) menu.push(todo);
  if (isOpen && primary !== merge) menu.push(merge);
  if (isOpen && !azure) {
    menu.push({
      label: 'Approve', icon: UiCheck, title: 'Submit an approving review',
      disabled: loading, onSelect: () => open({ type: 'approve' }),
    });
    if (behind > 0) menu.push({
      label: 'Update branch', icon: UiSync, title: `Branch is ${behind} commit${behind !== 1 ? 's' : ''} behind ${base}`,
      disabled: loading, onSelect: () => open({ type: 'update-branch' }),
    });
  }
  menu.push(...items);
  const PrimaryIcon = primary.icon;
  return (
    <>
      {blocker && (
        <span className="max-w-56 truncate text-xs text-muted-foreground" title={blocker.details ?? blocker.label}>{blocker.label}</span>
      )}
      <Button type="button" size="sm" onClick={primary.onSelect} disabled={primary.disabled} title={primary.title}>
        <PrimaryIcon />
        {primary.label}
      </Button>
      {menu.length > 0 && (
        <DropdownMenu
          align="right"
          menuLabel="Pull request actions"
          trigger={
            <Button type="button" variant="outline" size="icon" className="size-8" aria-label="Pull request actions" title="Pull request actions">
              <UiDotsVertical />
            </Button>
          }
          items={menu}
        />
      )}
      <span ref={setRebaseAnchor} className="contents" />
    </>
  );
}
