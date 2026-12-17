import { useEffect, useRef, useState } from 'react';
import { useQuery, useQueryClient, type Query } from '@tanstack/react-query';
import { useCacheChanges, useChangeSnapshotRetry } from '@flanksource/clicky-ui/hooks';
import { CACHE_BASE, changeRecordID, listingKey, patchListingRows } from './cacheListings';
import { openEventStream } from './eventHub';
import { dashboardFetch, HttpError } from './query';
import type { TodoRow } from './components/todos/todoRows';

const changesURL = `${CACHE_BASE}/todos/changes`;

export function useHostedTodoChanges(enabled: boolean) {
  const client = useQueryClient();
  const [closedAt, setClosedAt] = useState<number | null>(null);
  const refreshTimer = useRef<ReturnType<typeof setTimeout> | null>(null);
  const snapshot = useQuery({
    queryKey: ['todos', 'change-cursor'],
    queryFn: async ({ signal }) => {
      const response = await dashboardFetch(changesURL, { method: 'HEAD', signal });
      if (!response.ok) throw new HttpError(`Subscribe to TODO changes: HTTP ${response.status}`, response.status);
      return response.headers.get('X-Change-Cursor');
    },
    enabled,
    staleTime: Infinity,
  });
  useChangeSnapshotRetry(enabled && (snapshot.dataUpdatedAt === closedAt || snapshot.dataUpdatedAt === 0), snapshot);
  const refreshLists = () => {
    if (refreshTimer.current !== null) return;
    refreshTimer.current = setTimeout(() => {
      refreshTimer.current = null;
      void client.invalidateQueries({ queryKey: listingKey('todos') });
      void client.invalidateQueries({ queryKey: listingKey('projects') });
    }, 100);
  };
  useEffect(() => () => {
    if (refreshTimer.current !== null) clearTimeout(refreshTimer.current);
    refreshTimer.current = null;
  }, [client, enabled]);
  useEffect(() => {
    // A project read may have started before the feed's first snapshot.
    if (enabled && snapshot.dataUpdatedAt) void client.invalidateQueries({ queryKey: listingKey('projects') });
  }, [client, enabled, snapshot.dataUpdatedAt]);

  useCacheChanges({
    url: changesURL,
    cursor: enabled && snapshot.dataUpdatedAt !== closedAt ? snapshot.data ?? null : null,
    createEventSource: openEventStream,
    onChange: change => {
      const id = change && changeRecordID(change.key);
      if (id) {
        const filter = { predicate: (query: Query) => todoQueryMatches(query, id) };
        if (change.kind === 'removed') {
          patchListingRows<TodoRow>(client, 'todos', rows => rows.filter(row => row.id !== id && row.ref !== id));
          void client.resetQueries(filter);
        } else {
          void client.invalidateQueries(filter);
        }
      }
      refreshLists();
    },
    onReset: ({ reason }) => {
      setClosedAt(snapshot.dataUpdatedAt);
      if (reason === 'permissions' || reason === 'visibility') {
        void client.resetQueries({ queryKey: ['todos'], predicate: query => query.queryKey[1] !== 'change-cursor' });
        void client.resetQueries({ queryKey: listingKey('todos') });
        void client.resetQueries({ queryKey: listingKey('projects') });
      } else {
        void client.invalidateQueries({ queryKey: ['todos'], predicate: query => query.queryKey[1] !== 'change-cursor' });
        refreshLists();
      }
      void snapshot.refetch();
    },
  });
}

function todoQueryMatches(query: Query, id: string) {
  if (query.queryKey[0] !== 'todos') return false;
  if (query.queryKey.some(part => part !== null && typeof part === 'object' && 'ref' in part && part.ref === id)) return true;
  const data = query.state.data;
  return data !== null && typeof data === 'object' && 'id' in data && data.id === id;
}
