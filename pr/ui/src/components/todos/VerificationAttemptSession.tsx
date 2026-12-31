import { SessionInspector } from '@flanksource/clicky-ui/ai';
import type { TodoSessionAttempt } from '../../types';
import { runSessionUrl } from './TodoSessionDetail';

/**
 * The Session tab of one verification attempt: the agent thread that produced
 * the definition-of-done verdict, loaded from Captain's session handler only
 * once the tab is opened.
 */
export function VerificationAttemptSession({ attempt }: { attempt: TodoSessionAttempt }) {
  return <SessionInspector src={runSessionUrl(attempt)} className="h-[28rem]" transcriptProps={{ showHeader: false, className: 'text-xs' }} />;
}
