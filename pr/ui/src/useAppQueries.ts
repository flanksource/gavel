import { useCallback, useEffect, useMemo, useRef, useState } from 'react';
import { useQuery, useQueryClient } from '@tanstack/react-query';
import { useEventSourceFactory } from '@flanksource/clicky-ui/hooks';
import { listingKey } from './cacheListings';
import { openEventStream } from './eventHub';
import { readLocalCache, writeLocalCache } from './localQueryCache';
import { parseProcStatuses, procStatusQueryOptions } from './procStatusQuery';
import { usePRRows } from './prRows';
import { invalidateProjects, parseProjects, useProjectRows } from './projectRows';
import { currentAuthMode, fetchJSON, queryKeys } from './query';
import { useHostedTodoChanges } from './todoChanges';
import type { PRItem, Project, SearchConfig, Snapshot } from './types';
import { useGitStream } from './useGitStream';

const bootstrapStaleTime = 30_000;
const noProjects: Project[] = [];
const noPRs: PRItem[] = [];

// The project catalog changes rarely and every page needs it before it can lay
// out, so the last good response seeds the first render.
export const PROJECTS_CACHE_KEY = 'gavel.pr-ui.cache.projects.v1';

export interface AppQueryState {
  config: SearchConfig;
  prsLoading: boolean;
  prError: string;
  snapshot: Snapshot;
  projects: Project[];
  projectsLoaded: boolean;
  projectError: string;
  processError: string;
  refreshProjects: () => Promise<void>;
  refreshProjectsAndProcesses: () => Promise<void>;
}

// hostData turns on the host's process statuses and git state, which a hosted
// dashboard doesn't serve. Projects load either way: a hosted dashboard serves its
// organization's repositories as projects, its todo workspaces.
export function useAppQueries({ enabled, prsEnabled = true, hostData, initialConfig }: { enabled: boolean; prsEnabled?: boolean; hostData: boolean; initialConfig: SearchConfig }): AppQueryState {
  const queryClient = useQueryClient();
  const openStream = useEventSourceFactory(openEventStream);
  useHostedTodoChanges(enabled && currentAuthMode() === 'clerk');
  const hostEnabled = enabled && hostData;
  const [processStreamError, setProcessStreamError] = useState('');
  const initialSnapshot = useRef(emptySnapshot(initialConfig)).current;
  // The poller's status envelope (fetchedAt, paused, viewer, rate limit, error,
  // config) lives in this snapshot query. Its rows come from the cached `prs`
  // listing instead, so the snapshot is stored without them.
  const prQuery = useQuery({
    queryKey: queryKeys.prSnapshot(),
    queryFn: async ({ signal }) => mergeSnapshot(
      queryClient.getQueryData<Snapshot>(queryKeys.prSnapshot()) ?? initialSnapshot,
      withoutRows(parseSnapshot(await fetchJSON<unknown>({ url: '/api/prs', signal, context: 'Load pull requests' }))),
    ),
    enabled: enabled && prsEnabled,
    staleTime: bootstrapStaleTime,
  });
  const prRows = usePRRows({ enabled: enabled && prsEnabled });
  const configQuery = useQuery({
    queryKey: queryKeys.config(),
    queryFn: ({ signal }) => fetchJSON<SearchConfig>({ url: '/api/config', signal, context: 'Load dashboard configuration' }),
    enabled: enabled && !prsEnabled,
    staleTime: bootstrapStaleTime,
  });
  // The catalog is retried until it loads, and the last good response seeds the
  // first render: every page needs it before it can lay out.
  useState(() => queryClient.setQueryDefaults(listingKey('projects'), {
    retry: true,
    retryDelay: attempt => Math.min(1000 * (2 ** attempt), 15_000),
  }));
  const [seededProjects] = useState(() => hostData ? readLocalCache(PROJECTS_CACHE_KEY, parseProjects) : undefined);
  const projectsQuery = useProjectRows({ enabled });
  const projectRows = useMemo(() => {
    if (!projectsQuery.data) return { projects: undefined, error: '' };
    try {
      return { projects: parseProjects(projectsQuery.data.rows), error: '' };
    } catch (cause) {
      return { projects: undefined, error: errorMessage(cause) };
    }
  }, [projectsQuery.data]);
  useEffect(() => {
    if (hostData && projectRows.projects) writeLocalCache(PROJECTS_CACHE_KEY, projectRows.projects);
  }, [hostData, projectRows.projects]);
  // The app root loads the process-status map but only watches its error:
  // stream frames change it every few seconds, and re-rendering the whole
  // dashboard on each one wipes in-progress forms. Components that display it
  // subscribe through useProcStatus instead.
  const procQuery = useQuery({
    ...procStatusQueryOptions,
    enabled: hostEnabled,
    staleTime: bootstrapStaleTime,
    notifyOnChangeProps: ['error'],
  });

  useEffect(() => {
    if (enabled) return;
    void queryClient.cancelQueries({ queryKey: queryKeys.prSnapshot(), exact: true });
    void queryClient.cancelQueries({ queryKey: listingKey('projects') });
    void queryClient.cancelQueries({ queryKey: queryKeys.processStatuses(), exact: true });
  }, [enabled, queryClient]);

  // react-doctor-disable-next-line react-doctor/effect-needs-cleanup -- the cleanup closes the stream, which drops its listeners
  useEffect(() => {
    if (!enabled || !prsEnabled) return;
    const stream = openStream('/api/prs/stream');
    const onMessage = (event: Event) => {
      try {
        const incoming = withoutRows(parseSnapshot(JSON.parse((event as MessageEvent<string>).data)));
        const config = queryClient.getQueryData<SearchConfig>(queryKeys.config());
        if (config && JSON.stringify(config) !== JSON.stringify(incoming.config)) {
          void queryClient.invalidateQueries({ queryKey: queryKeys.config(), exact: true });
        }
        queryClient.setQueryData<Snapshot>(queryKeys.prSnapshot(), current => mergeSnapshot(current ?? initialSnapshot, incoming));
      } catch {
        queryClient.setQueryData<Snapshot>(queryKeys.prSnapshot(), current => ({
          ...(current ?? initialSnapshot),
          error: 'Pull request stream received an invalid update.',
        }));
      }
    };
    stream.addEventListener('message', onMessage);
    stream.onerror = () => {
      queryClient.setQueryData<Snapshot>(queryKeys.prSnapshot(), current => ({
        ...(current ?? initialSnapshot),
        error: 'Connection lost — retrying...',
      }));
    };
    return () => {
      stream.removeEventListener('message', onMessage);
      stream.close();
    };
  }, [enabled, prsEnabled, initialSnapshot, openStream, queryClient]);

  useEffect(() => {
    if (enabled && prsEnabled) return;
    void queryClient.cancelQueries({ queryKey: queryKeys.prSnapshot(), exact: true });
    void queryClient.cancelQueries({ queryKey: listingKey('prs') });
  }, [enabled, prsEnabled, queryClient]);

  // react-doctor-disable-next-line react-doctor/effect-needs-cleanup -- the cleanup closes the stream, which drops its listeners
  useEffect(() => {
    if (!hostEnabled) return;
    const stream = openStream('/api/proc/status/stream');
    const onMessage = (event: Event) => {
      try {
        queryClient.setQueryData(queryKeys.processStatuses(), parseProcStatuses(JSON.parse((event as MessageEvent<string>).data)));
        setProcessStreamError('');
      } catch {
        setProcessStreamError('Process status stream received an invalid update.');
      }
    };
    stream.addEventListener('message', onMessage);
    stream.onerror = () => setProcessStreamError(current => current || 'Process status stream disconnected; reconnecting…');
    return () => {
      stream.removeEventListener('message', onMessage);
      stream.close();
    };
  }, [hostEnabled, openStream, queryClient]);

  // Git state is pushed, not polled: a generation change invalidates the
  // project git queries wherever they are mounted.
  const gitStream = useGitStream({ enabled: hostEnabled });

  const refreshProjects = useCallback(async () => {
    await invalidateProjects(queryClient);
  }, [queryClient]);
  const refreshProjectsAndProcesses = useCallback(async () => {
    await Promise.all([
      invalidateProjects(queryClient),
      queryClient.invalidateQueries({ queryKey: queryKeys.processStatuses(), exact: true }),
    ]);
  }, [queryClient]);

  const projectFailure = projectsQuery.failureReason ?? projectsQuery.error;
  const prList = useMemo(() => {
    const rows = prRows.data?.rows ?? noPRs;
    if (prQuery.data?.showClosed) return rows;
    return rows.filter(pr => pr.state !== 'CLOSED' && pr.state !== 'MERGED');
  }, [prQuery.data?.showClosed, prRows.data?.rows]);
  const snapshot = useMemo(() => {
    const status = prQuery.data ?? (prQuery.error ? { ...initialSnapshot, error: errorMessage(prQuery.error) } : initialSnapshot);
    return { ...status, prs: prList };
  }, [prQuery.data, prQuery.error, initialSnapshot, prList]);
  const prFailure = prQuery.error ?? prRows.error;
  const seeded = projectsQuery.isPending ? seededProjects : undefined;
  return {
    config: configQuery.data ?? prQuery.data?.config ?? initialConfig,
    prsLoading: enabled && prsEnabled && (prQuery.isPending || prRows.isPending),
    prError: prsEnabled && prFailure ? errorMessage(prFailure) : '',
    snapshot,
    projects: projectRows.projects ?? seeded ?? noProjects,
    projectsLoaded: projectsQuery.data !== undefined || seeded !== undefined || projectsQuery.failureCount > 0,
    projectError: configQuery.error ? errorMessage(configQuery.error) : projectRows.error || (projectFailure ? errorMessage(projectFailure) : ''),
    processError: processStreamError || gitStream.error || (procQuery.error ? errorMessage(procQuery.error) : ''),
    refreshProjects,
    refreshProjectsAndProcesses,
  };
}

function emptySnapshot(config: SearchConfig): Snapshot {
  return {
    prs: [],
    fetchedAt: '',
    nextFetchIn: 60,
    incremental: false,
    paused: false,
    config,
  };
}

// mergeSnapshot folds a streamed snapshot into the cached one, preserving the
// cached object's identity when the merge changes nothing.
//
// That identity guard is the point. The stream's liveness cadence can deliver a
// frame carrying the same state we already hold, and the fetchedAt check below
// cannot catch it — a resend repeats the same fetchedAt, so `>` is false and
// the merge falls through to a fresh spread. A new object here re-renders the
// entire app through every consumer of the snapshot, including routes that
// display no PR data at all, so an unchanged frame must return `current`
// untouched rather than an equal-but-new object.
//
// The server now dedupes these frames too (handleSSE sends a `: ping` comment
// instead), so this path should rarely run; it stays as the client-side
// guarantee that an inert frame can never cost a render.
export function mergeSnapshot(current: Snapshot, incoming: Snapshot): Snapshot {
  const currentFetchedAt = Date.parse(current.fetchedAt);
  const incomingFetchedAt = Date.parse(incoming.fetchedAt);
  if (Number.isFinite(currentFetchedAt) && Number.isFinite(incomingFetchedAt) && currentFetchedAt > incomingFetchedAt) {
    return current;
  }
  const merged = buildMergedSnapshot(current, incoming);
  return sameSnapshot(current, merged) ? current : merged;
}

// sameSnapshot compares two snapshots by value. Both sides are JSON-derived and
// built by the same code path, so their key order matches and a serialised
// comparison is sound; a false negative would only cost the re-render we have
// always paid.
function sameSnapshot(a: Snapshot, b: Snapshot): boolean {
  return JSON.stringify(a) === JSON.stringify(b);
}

function buildMergedSnapshot(current: Snapshot, incoming: Snapshot): Snapshot {
  return {
    ...current,
    ...incoming,
    prs: incoming.prs,
    // The server omits error/errorKind once a fetch succeeds, so absence
    // clears them — spreading `current` would pin a stale no-token banner.
    error: incoming.error,
    errorKind: incoming.errorKind,
    viewer: incoming.viewer || current.viewer,
    unread: incoming.unread ?? {},
    config: {
      ...incoming.config,
      org: incoming.config.org || current.config.org,
      all: incoming.config.all || current.config.all,
    },
    rateLimit: incoming.rateLimit ?? current.rateLimit,
    syncStatus: incoming.syncStatus ?? current.syncStatus,
    // The server omits gavelResults once no PR has any.
    gavelResults: incoming.gavelResults,
  };
}

export function parseSnapshot(payload: unknown): Snapshot {
  if (!payload || typeof payload !== 'object' || !('prs' in payload) || !Array.isArray(payload.prs) || !('config' in payload) || !payload.config || typeof payload.config !== 'object' || !('fetchedAt' in payload) || typeof payload.fetchedAt !== 'string') {
    throw new Error('Load pull requests: invalid response');
  }
  if ('errorKind' in payload && payload.errorKind !== 'no-token') {
    throw new Error(`Load pull requests: unknown errorKind ${JSON.stringify(payload.errorKind)}`);
  }
  return payload as Snapshot;
}

// The snapshot's rows are served by the cached `prs` listing; the snapshot cache
// holds only the poller's status, so a row change never re-renders through it.
function withoutRows(snapshot: Snapshot): Snapshot {
  return { ...snapshot, prs: [] };
}

function errorMessage(cause: unknown): string {
  return cause instanceof Error ? cause.message : 'Request failed';
}
