import { copyText } from '@flanksource/clicky-ui/components';
import { buildExportRoute, type ExportFormat, type RouteState } from './routes';
import type { CopyReference } from './adapters/copyReferences';

function exportFilename(state: RouteState, format: ExportFormat): string {
  const path = state.selectedPath ? state.selectedPath.replace(/\//g, '-') : state.tab;
  return `${path || state.tab}.${format}`;
}

/** Saves `href` under `filename` through a temporary download link. */
export function downloadUrl(href: string, filename: string) {
  const link = document.createElement('a');
  link.href = href;
  link.download = filename;
  document.body.appendChild(link);
  link.click();
  link.remove();
}

export function downloadCurrentView(state: RouteState, format: Exclude<ExportFormat, 'pdf'>) {
  downloadUrl(buildExportRoute(state, format), exportFilename(state, format));
}

function promptHeader(state: RouteState): string {
  if (state.tab === 'lint') return 'Use this gavel lint report as context for your analysis or code changes.';
  if (state.tab === 'bench') return 'Use this gavel benchmark report as context for your analysis or code changes.';
  return 'Use this gavel test report as context for your analysis or code changes.';
}

/**
 * Copies the view's Markdown export, framed as an AI prompt (buildAgentPrompt);
 * rejects when the export or the clipboard fails.
 */
export async function copyCurrentViewForAgent(state: RouteState, references: CopyReference[] = []) {
  await copyText(await buildAgentPrompt(state, references));
}

/**
 * The view's Markdown export, framed as an AI prompt that also names where its
 * evidence lives on disk (the run's results file, record stores); rejects when
 * the export fails.
 */
export async function buildAgentPrompt(state: RouteState, references: CopyReference[] = []): Promise<string> {
  const exportPath = buildExportRoute(state, 'md');
  const exportURL = new URL(exportPath, window.location.origin).toString();
  const response = await fetch(exportPath, {
    headers: { Accept: 'text/markdown' },
  });
  if (!response.ok) {
    throw new Error(`Markdown export failed (${response.status})`);
  }

  const markdown = (await response.text()).trimEnd();
  return [
    promptHeader(state),
    '',
    `Source URL: ${exportURL}`,
    ...(references.length > 0 ? ['', 'References on disk:', ...references.map(({ label, value }) => `- ${label}: ${value}`)] : []),
    '',
    '```md',
    markdown,
    '```',
  ].join('\n');
}
