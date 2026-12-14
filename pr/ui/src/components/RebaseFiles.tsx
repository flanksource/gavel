import { useState, type ReactNode } from 'react';
import { Button, SegmentedControl } from '@flanksource/clicky-ui/components';
import { UiChevronRight, UiWarningTriangle } from '@flanksource/clicky-ui/icons';
import { useIsMobile } from '../useIsMobile';
import { useRebaseRecovery } from './rebaseAction';

export function RebaseFiles({ children }: { children: ReactNode }) {
  const recovery = useRebaseRecovery();
  const mobile = useIsMobile();
  const [allChangesFor, setAllChangesFor] = useState<string | null>(null);
  const showTabs = mobile && recovery?.resolve && recovery.conflicts.length > 0;
  const conflicts = showTabs && allChangesFor !== recovery.id;

  return (
    <div className="flex h-full min-h-0 flex-col">
      {showTabs && <SegmentedControl<'conflicts' | 'all'>
        aria-label="Worktree changes"
        wrap
        className="mx-3 my-2 shrink-0 self-start [&_button]:min-h-11"
        value={conflicts ? 'conflicts' : 'all'}
        options={[{ id: 'conflicts', label: `Conflicts (${recovery.conflicts.length})` }, { id: 'all', label: 'All changes' }]}
        onChange={choice => setAllChangesFor(choice === 'all' ? recovery.id : null)}
      />}
      {conflicts ? (
        <ul aria-label="Unresolved conflicts" className="min-h-0 flex-1 divide-y divide-border overflow-auto pb-[env(safe-area-inset-bottom)]">
          {recovery.conflicts.map(path => {
            const split = path.lastIndexOf('/');
            return <li key={path}>
              <Button variant="ghost" aria-label={`Resolve ${path}`} disabled={recovery.busy} onClick={() => recovery.resolve?.(path)}
                className="h-auto min-h-11 w-full justify-start gap-3 whitespace-normal rounded-none px-4 py-2 text-left">
                <UiWarningTriangle className="text-amber-600" />
                <span className="min-w-0 flex-1 [overflow-wrap:anywhere]">
                  {path.slice(split + 1)}
                  {split >= 0 && <span className="block text-xs font-normal text-muted-foreground">{path.slice(0, split)}</span>}
                </span>
                <UiChevronRight className="text-muted-foreground" />
              </Button>
            </li>;
          })}
        </ul>
      ) : children}
    </div>
  );
}
