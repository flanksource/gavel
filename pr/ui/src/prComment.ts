import type { PRComment } from './types';

const severityBadge = /_(?:🔴|🟠|🟡|🧹)\s*(critical|major|minor|nitpick)_/i;

export function parsePRComment(comment: PRComment) {
  const report = comment.body.match(/<!--\s*sticky-comment:gavel-([\w.-]+)\s*-->/)?.[1];
  const body = comment.body.replace(/<!--\s*(?:coderabbit-ai-generated|sticky-comment):[\s\S]*?-->/gi, '').trim();
  const summary = report ? `Gavel ${report} summary` : '';
  let severity = comment.severity?.toLowerCase();
  let title = '';
  for (const line of body.replace(/<!--[\s\S]*?-->/g, '').split('\n', 15)) {
    const trimmed = line.replace(/<\/?[a-z][^>]*>/gi, '').trim();
    if (!trimmed || trimmed.startsWith('> [!')) continue;
    if (trimmed.startsWith('_')) {
      severity ||= trimmed.match(severityBadge)?.[1].toLowerCase();
      continue;
    }
    title = trimmed.match(/\*\*(.+?)\*\*/)?.[1] ?? trimmed.replace(/^#{1,6}\s+/, '');
    if (report && (title === 'Gavel summary' || title.startsWith('[View full results]'))) title = summary;
    break;
  }
  return { body, severity, title: title || summary || `Comment by @${comment.author}` };
}
