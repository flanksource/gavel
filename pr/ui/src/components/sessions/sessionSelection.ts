import { useQuery } from '@tanstack/react-query';
import { fetchJSON } from '../../query';
import type { AgentSession } from '../../types';
import { captainSessionUrl } from '../todos/TodoSessionDetail';

export function useSessionSelection(sessions: AgentSession[] | undefined, id: string) {
  const listed = sessions?.find(session => session.id === id);
  const enabled = Boolean(id && sessions?.length && !listed);
  const resolution = useQuery({
    queryKey: ['sessions', 'identity', id],
    queryFn: async ({ signal }) => {
      const payload = await fetchJSON<unknown>({
        url: `${captainSessionUrl(id)}?tail=1`, signal, context: 'Resolve session',
      });
      if (typeof payload !== 'object' || payload === null || !('id' in payload) || typeof payload.id !== 'string' || !payload.id.trim()) {
        throw new Error('Resolve session: Captain did not return a session ID');
      }
      return payload.id;
    },
    enabled,
    retry: false,
    staleTime: 15_000,
  });

  if (!enabled) return { id, session: listed, resolving: false, error: null };
  return {
    id: resolution.data ?? id,
    session: sessions?.find(session => session.id === resolution.data),
    resolving: resolution.isPending,
    error: resolution.error,
  };
}
