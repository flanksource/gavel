import { useMemo } from 'react';
import { UiRobotAi } from '@flanksource/clicky-ui/icons';
import { SessionInspector } from '@flanksource/clicky-ui/ai';
import type { AgentSessionsResponse } from '../../types';
import { Spinner } from '../../icons/Spinner';
import { SessionDetail, type SessionDetailProps } from './SessionDetail';
import { SessionList } from './SessionList';
import { sessionFamilies } from './sessionView';
import { useSessionSelection } from './sessionSelection';
import { captainSessionUrl } from '../todos/TodoSessionDetail';

export interface SessionsQueryView {
  data: AgentSessionsResponse | undefined;
  error: Error | null;
}

function ProjectErrors({ errors }: { errors: AgentSessionsResponse['errors'] }) {
  if (errors.length === 0) return null;
  return (
    <div role="alert" className="shrink-0 border-b border-amber-200 bg-amber-50 px-3 py-1.5 text-[11px] text-amber-800 dark:border-amber-900 dark:bg-amber-950/30 dark:text-amber-300">
      {errors.map(entry => <div key={entry.project} className="truncate" title={entry.error}>{entry.project}: {entry.error}</div>)}
    </div>
  );
}

export function SessionsSidebar({ query, selectedId, scopeProject, onSelect }: {
  query: SessionsQueryView;
  selectedId: string;
  scopeProject: string;
  onSelect: (id: string) => void;
}) {
  const selection = useSessionSelection(query.data?.sessions, selectedId);
  // A subagent stays with its parent, so the project scope applies to the family's root.
  const families = useMemo(
    () => sessionFamilies(query.data?.sessions ?? []).filter(family => !scopeProject || family.session.project === scopeProject),
    [query.data, scopeProject],
  );
  if (query.error && !query.data) {
    return <div role="alert" className="p-3 text-xs text-red-600 whitespace-pre-wrap">{query.error.message}</div>;
  }
  if (!query.data) {
    return <div role="status" className="flex items-center gap-2 p-3 text-xs text-muted-foreground"><Spinner /> Loading sessions…</div>;
  }
  return (
    <div className="flex h-full min-h-0 flex-col">
      <ProjectErrors errors={query.data.errors} />
      <div className="min-h-0 flex-1">
        <SessionList families={families} selectedId={selection.id} onSelect={onSelect} />
      </div>
    </div>
  );
}

export function SessionsDetailPane({ query, selectedId, ...actions }: {
  query: SessionsQueryView;
  selectedId: string;
} & Omit<SessionDetailProps, 'session' | 'sessions'>) {
  const { id, session, resolving, error } = useSessionSelection(query.data?.sessions, selectedId);
  if (session) return <SessionDetail key={session.id} session={session} sessions={query.data?.sessions ?? []} {...actions} />;
  if (resolving) return <div role="status" className="flex items-center gap-2 p-3 text-xs text-muted-foreground"><Spinner /> Loading session…</div>;
  if (error) return <div role="alert" className="p-3 text-xs text-red-600 whitespace-pre-wrap">{error.message}</div>;
  if (id) {
    return <SessionInspector key={id} src={captainSessionUrl(id)} className="h-full min-h-0" />;
  }
  return (
    <div className="flex h-full items-center justify-center text-sm text-muted-foreground">
      <div className="text-center">
        <UiRobotAi className="mb-2 text-4xl" />
        <p>Select a session to view details</p>
      </div>
    </div>
  );
}
