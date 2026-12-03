import { Button } from '@flanksource/clicky-ui/components';
import type { WorktreeRecovery, WorktreeUnavailable } from './sessionChat';

const SHORT_SHA = 8;

function recoveryLabel(recovery: WorktreeRecovery, offer: WorktreeUnavailable): string {
  return recovery === 'new' ? 'New worktree from HEAD' : `Restore last commit ${offer.head?.slice(0, SHORT_SHA) ?? ''}`.trim();
}

function recoveryTitle(recovery: WorktreeRecovery, offer: WorktreeUnavailable): string {
  return recovery === 'new'
    ? `Recreate ${offer.branch} from the repository's current HEAD at ${offer.path}`
    : `Recreate ${offer.branch} at ${offer.head ?? 'its last commit'}, the commit the session's worktree last had, at ${offer.path}`;
}

/**
 * Asks how to continue a session whose worktree and branch are both gone:
 * Captain recreates the worktree at its original path (the provider files the
 * session under it) on the recovery picked, and the refused message is resent.
 */
export function WorktreeRecoveryPrompt({ message, offer, recover, dismiss }: {
  message: string;
  offer: WorktreeUnavailable;
  recover: (recovery: WorktreeRecovery) => void;
  dismiss: () => void;
}) {
  return (
    <div role="alert" className="flex flex-col gap-2 border-t border-border bg-muted/40 px-3 py-2 text-xs">
      <p className="break-words text-foreground">{message}</p>
      <div className="flex flex-wrap items-center gap-2">
        {offer.recoveries.map((recovery, index) => (
          <Button
            key={recovery}
            type="button"
            size="xs"
            variant={index === 0 ? 'default' : 'outline'}
            title={recoveryTitle(recovery, offer)}
            onClick={() => recover(recovery)}
          >
            {recoveryLabel(recovery, offer)}
          </Button>
        ))}
        <Button type="button" size="xs" variant="ghost" onClick={dismiss}>Cancel</Button>
      </div>
    </div>
  );
}
