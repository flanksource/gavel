import { useState } from 'react';
import { sum, type CopyItem, type Test as ClickyTest } from '@flanksource/clicky-ui/data';
import { Button, ConfirmDialog, DropdownMenu, SplitButton } from '@flanksource/clicky-ui/components';
import { UiCopy, UiEdit, UiFile, UiRestart, UiSkipForward, UiSparkles, UiTrash } from '@flanksource/clicky-ui/icons';
import { DownloadMenu } from '../components/ExportControls';
import { buildAgentPrompt } from '../export';
import type { RouteState } from '../routes';
import type { Test, TestEditAction, TestEditScope } from '../types';
import { promptReferences } from './copyReferences';
import { attachedFiles } from '../stepFiles';

export interface NodeActionsConfig {
  /** The route state that exports one node (the view's filters with the node's path), if the node can be exported. */
  nodeRouteState: (node: Test) => RouteState | undefined;
  /** The same, narrowed to failing and timed-out tests, for the AI prompt. */
  failingOnlyRouteState: (node: Test) => RouteState | undefined;
  /** status.test_edit_supported: whether the server can edit test sources. */
  testEditSupported: boolean;
  onTestEdit: (node: Test, action: TestEditAction, scope: TestEditScope) => Promise<void>;
  testEditBusy: boolean;
  /** Reruns a fixture file from the given step, reusing the last run's earlier steps. */
  onRetryFromStep?: ((node: Test, stepId: string) => void) | undefined;
  /** What opens a fixture step in the editor; undefined when the editor does not offer its file. */
  editStep?: ((node: Test, stepId: string) => (() => void) | undefined) | undefined;
  /** Copies the command that does the same from a terminal. */
  onCopyRerunCommand: (node: Test, stepId: string) => void;
  /** A rerun is already running: the server accepts one at a time. */
  rerunBusy: boolean;
  /** The run is in progress: no command can name it until it is saved. */
  runInProgress: boolean;
  /** Where the run was saved (metadata.saved_run_path), which the AI prompt cites as the full results. */
  runFile?: string | undefined;
}

const EDITABLE_FRAMEWORKS = new Set(['go test', 'ginkgo', 'vitest']);

/** The id of the typed fixture step a node is, or undefined for any other node. */
export function fixtureStepId(node: Test): string | undefined {
  if (node.framework !== 'fixture') return undefined;
  const detail = node.detail as { step?: { id?: unknown }; iteration?: number } | undefined;
  if (detail?.iteration !== undefined || node.pending || node.running || node.waiting) return undefined;
  const id = detail?.step?.id;
  return typeof id === 'string' && id !== '' ? id : undefined;
}

export function canEditSource(node: Test, supported: boolean): boolean {
  return supported && node.framework !== 'task' && EDITABLE_FRAMEWORKS.has(node.framework ?? '') && !!node.file;
}

function hasFailingContent(node: Test): boolean {
  if (node.failed || node.timed_out) return true;
  if ((node.children?.length ?? 0) === 0) return false;
  const counts = sum(node as ClickyTest);
  return counts.failed > 0 || counts.timedout > 0;
}

type PendingEdit = { action: TestEditAction; scope: TestEditScope };

function SourceActions({ node, busy, onEdit }: { node: Test; busy: boolean; onEdit: NodeActionsConfig['onTestEdit'] }) {
  const [pending, setPending] = useState<PendingEdit | null>(null);
  const target = pending?.scope === 'file' ? (node.file || 'file') : (node.name || 'test');
  const verb = pending?.action === 'skip' ? 'Skip' : 'Delete';
  const scopeLabel = pending?.scope === 'file' ? 'file' : 'test';
  const choose = (action: TestEditAction, scope: TestEditScope) => () => setPending({ action, scope });
  return (
    <>
      <DropdownMenu
        label="Source"
        title="Edit the test source"
        items={[
          { label: 'Skip Test', icon: UiSkipForward, disabled: busy, onSelect: choose('skip', 'test') },
          { label: 'Delete Test', icon: UiTrash, disabled: busy, onSelect: choose('delete', 'test') },
          { label: 'Skip File', icon: UiFile, disabled: busy, onSelect: choose('skip', 'file') },
          { label: 'Delete File', icon: UiTrash, disabled: busy, onSelect: choose('delete', 'file') },
        ]}
      />
      <ConfirmDialog
        open={pending !== null}
        title={`${verb} ${scopeLabel} ${target}?`}
        message="This edits the source file on disk."
        confirmLabel={verb}
        variant={pending?.action === 'delete' ? 'destructive' : 'default'}
        onCancel={() => setPending(null)}
        onConfirm={() => {
          const edit = pending;
          setPending(null);
          if (edit) void onEdit(node, edit.action, edit.scope);
        }}
      />
    </>
  );
}

/**
 * The node's "Copy AI prompt" entry in the header's copy button: its failing
 * output and repro steps as a prompt citing the evidence on disk. A node with
 * failures makes it the button's default; one without lists it disabled.
 */
export function aiPromptCopyItems(node: Test, config: NodeActionsConfig): CopyItem[] {
  const failingOnly = node.framework === 'task' || !config.nodeRouteState(node) ? undefined : config.failingOnlyRouteState(node);
  if (!failingOnly) return [];
  const label = 'Copy AI prompt';
  if (!hasFailingContent(node)) return [{ label, icon: UiSparkles, reason: 'No failures to copy' }];
  return [{
    label,
    icon: UiSparkles,
    primary: true,
    value: () => buildAgentPrompt(failingOnly, promptReferences(config.runFile, node)),
  }];
}

/**
 * The header actions of a test node: download of its export and of the files
 * its step attached, and, for a Go, Ginkgo or vitest test with a source file,
 * the Skip / Delete source edits, and, for a fixture step, Edit step and Retry from here.
 */
export function NodeActions({ node, config, fileUrl }: { node: Test; config: NodeActionsConfig; fileUrl: (path: string) => string }) {
  const nodeRouteState = node.framework === 'task' ? undefined : config.nodeRouteState(node);
  const files = attachedFiles(node.detail).map(file => ({ ...file, url: fileUrl(file.path) }));
  const stepId = fixtureStepId(node);
  const retry = config.onRetryFromStep;
  const edit = stepId ? config.editStep?.(node, stepId) : undefined;
  const loop = (node.detail as { foreach?: { count: number; completed: number } } | undefined)?.foreach;
  return (
    <>
      {loop && (
        <span className="text-xs text-muted-foreground tabular-nums" role="status">
          {loop.count === 0 ? '0 items' : `${loop.completed} of ${loop.count} items complete`}
        </span>
      )}
      {edit && (
        <Button type="button" size="sm" variant="outline" onClick={edit} title="Open this step in the fixture editor">
          <UiEdit className="mr-1" />Edit step
        </Button>
      )}
      {stepId && retry && (
        <SplitButton
          label="Retry from here"
          icon={UiRestart}
          variant="outline"
          size="sm"
          primaryDisabled={config.rerunBusy}
          onClick={() => retry(node, stepId)}
          title="More ways to rerun this fixture from this step"
          items={[{
            label: 'Copy rerun command',
            icon: UiCopy,
            disabled: config.runInProgress,
            title: config.runInProgress ? 'Available once the run finishes' : "Copy the command that reruns this fixture from this step, reusing the earlier steps' results",
            onSelect: () => config.onCopyRerunCommand(node, stepId),
          }]}
        />
      )}
      {nodeRouteState && (
        <DownloadMenu
          routeState={nodeRouteState}
          files={files}
          title={files.length > 0 ? 'Download this node as JSON or Markdown, or the files its step attached' : 'Download this node as JSON or Markdown'}
        />
      )}
      {canEditSource(node, config.testEditSupported) && (
        <SourceActions node={node} busy={config.testEditBusy} onEdit={config.onTestEdit} />
      )}
    </>
  );
}
