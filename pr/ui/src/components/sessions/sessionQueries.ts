import { useEffect, useState } from 'react';
import { useQuery, useQueryClient } from '@tanstack/react-query';
import { useCacheChanges, useChangeSnapshotRetry } from '@flanksource/clicky-ui/hooks';
import { changeRecordID } from '../../cacheListings';
import { openEventStream } from '../../eventHub';
import { fetchJSON, queryKeys } from '../../query';
import type { AgentSessionsResponse } from '../../types';

interface SessionsSnapshot {
  cursor: string | null;
  data: AgentSessionsResponse;
}

export function useAgentSessions({ enabled }: { enabled: boolean }) {
  const client = useQueryClient();
  const queryKey = queryKeys.agentSessions();
  const [cursor, setCursor] = useState<string | null>(null);
  const [resetAt, setResetAt] = useState<number | null>(null);
  const result = useQuery({
    queryKey,
    queryFn: async ({ signal }): Promise<SessionsSnapshot> => {
      let snapshotCursor: string | null = null;
      const body = await fetchJSON<unknown>({
        url: '/api/v1/sessions',
        signal,
        context: 'Load agent sessions',
        onResponse: response => { snapshotCursor = response.headers.get('X-Change-Cursor'); },
      });
      return { data: parseAgentSessions(body), cursor: snapshotCursor };
    },
    enabled,
    retry: false,
    staleTime: Infinity,
  });
  const readCursor = result.data?.cursor;
  const version = result.dataUpdatedAt;
  useChangeSnapshotRetry(enabled && resetAt !== null && cursor === null, result);
  useEffect(() => {
    if (enabled && cursor === null && typeof readCursor === 'string' && version !== resetAt) setCursor(readCursor);
  }, [cursor, enabled, readCursor, resetAt, version]);

  useCacheChanges({
    url: '/api/v1/sessions/changes',
    cursor: enabled ? cursor : null,
    createEventSource: openEventStream,
    onChange: change => {
      if (change?.kind === 'removed') {
        void client.cancelQueries({ queryKey }, { revert: false });
        client.setQueryData<SessionsSnapshot>(queryKey, current => current && {
          ...current,
          data: { ...current.data, sessions: current.data.sessions.filter(session => changeRecordID(change.key) !== session.id) },
        });
      }
      void client.invalidateQueries({ queryKey });
    },
    onReset: ({ reason }) => {
      setResetAt(version);
      setCursor(null);
      if (reason === 'permissions' || reason === 'visibility') {
        void client.resetQueries({ queryKey });
      } else {
        void client.invalidateQueries({ queryKey });
      }
    },
  });
  return { ...result, data: result.data?.data };
}

function isRecord(value: unknown): value is Record<string, unknown> {
  return typeof value === 'object' && value !== null && !Array.isArray(value);
}

// Every row is read field by field by the list, so the shape is checked at the
// boundary: a malformed payload fails the query instead of rendering NaN.
export function parseAgentSessions(payload: unknown): AgentSessionsResponse {
  if (!isRecord(payload) || !Array.isArray(payload.sessions) || !Array.isArray(payload.errors)) {
    throw new Error('Load agent sessions: invalid response, expected {sessions, errors}');
  }
  for (const session of payload.sessions) {
    if (!isRecord(session)
      || typeof session.id !== 'string'
      || typeof session.title !== 'string'
      || typeof session.activityState !== 'string'
      || typeof session.processActive !== 'boolean'
      || typeof session.lastActivityAt !== 'string'
      || !isRecord(session.tokens)
      || typeof session.costUsd !== 'number') {
      throw new Error(`Load agent sessions: invalid session ${JSON.stringify(session)}`);
    }
  }
  const ids = new Set(payload.sessions.map(session => (session as { id: string }).id));
  for (const session of payload.sessions as Record<string, unknown>[]) {
    if (session.parentId !== undefined && (typeof session.parentId !== 'string' || !ids.has(session.parentId))) {
      throw new Error(`Load agent sessions: session ${session.id} names parent ${JSON.stringify(session.parentId)}, which is not listed`);
    }
  }
  return payload as unknown as AgentSessionsResponse;
}
