import { Button, DropdownMenu } from '@flanksource/clicky-ui/components';
import { UiCheck, UiCopy, UiDownload, UiFile, UiFileCode, UiFileText, UiJson, UiLoader, UiMarkdown, UiWarningCircle } from '@flanksource/clicky-ui/icons';
import { copyCurrentViewForAgent, downloadCurrentView, downloadUrl } from '../export';
import type { AttachedFile } from '../stepFiles';
import { useCopyAction } from '../hooks/use-copy-feedback';
import { buildExportRoute, type RouteState } from '../routes';
import type { CopyReference } from '../adapters/copyReferences';

/** A file the node's step attached, with the URL the server serves it at. */
export type DownloadableFile = AttachedFile & { url: string };

function fileIcon(mime: string) {
  const type = mime.split(';', 1)[0]!.trim().toLowerCase();
  if (type === 'text/html') return UiFileCode;
  if (type === 'application/pdf') return UiFileText;
  return UiFile;
}

/**
 * Download of the view (or one node of it) as JSON or Markdown, served by the
 * export routes, and of the files its step attached (a facet report's HTML/PDF).
 */
export function DownloadMenu({ routeState, files = [], title }: { routeState: RouteState; files?: DownloadableFile[]; title?: string }) {
  const exportGroup = files.length > 0 ? { group: 'Export' } : {};
  return (
    <DropdownMenu
      label="Download"
      icon={UiDownload}
      variant="outline"
      size="sm"
      items={[
        { label: 'JSON', icon: UiJson, ...exportGroup, title: buildExportRoute(routeState, 'json'), onSelect: () => downloadCurrentView(routeState, 'json') },
        { label: 'Markdown', icon: UiMarkdown, ...exportGroup, title: buildExportRoute(routeState, 'md'), onSelect: () => downloadCurrentView(routeState, 'md') },
        ...files.map(file => ({
          label: file.title ?? file.name,
          icon: fileIcon(file.mime),
          group: 'Attached files',
          title: `${file.name} · ${file.mime}`,
          onSelect: () => downloadUrl(file.url, file.name),
        })),
      ]}
      {...(title ? { title } : {})}
    />
  );
}

const COPY_LABEL = { idle: 'Copy AI Prompt', copying: 'Copying...', copied: 'Copied', error: 'Copy failed' } as const;
const COPY_ICON = { idle: UiCopy, copying: UiLoader, copied: UiCheck, error: UiWarningCircle } as const;

/** Copies the Markdown export of `routeState` framed as an AI prompt, citing `references` (places on disk). */
export function CopyAIPromptButton({ routeState, references, disabled, disabledTitle, title }: { routeState: RouteState; references?: CopyReference[]; disabled?: boolean; disabledTitle?: string; title?: string }) {
  const { copyState, copyError, run } = useCopyAction(() => copyCurrentViewForAgent(routeState, references));
  const Icon = COPY_ICON[copyState];
  return (
    <Button
      type="button"
      variant="outline"
      size="sm"
      disabled={disabled || copyState === 'copying'}
      onClick={() => { void run(); }}
      title={disabled ? disabledTitle : copyError || title || buildExportRoute(routeState, 'md')}
    >
      <Icon className={copyState === 'copying' ? 'mr-1 animate-spin' : 'mr-1'} />
      {COPY_LABEL[copyState]}
    </Button>
  );
}
