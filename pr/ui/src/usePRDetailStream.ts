import { useCallback, useEffect, useRef, useState } from 'react';
import { useQuery, useQueryClient } from '@tanstack/react-query';
import type { EventSourceLike } from '@flanksource/clicky-ui/hooks';
import { openEventStream } from './eventHub';
import { jobLogsKey } from './components/oneShotQueries';
import { queryKeys } from './query';
import type { GavelResultsSummary, PRDetail, PRInfo, PRItem, PRComment, WorkflowRun } from './types';

export interface PRDetailStreamState {
  detail: PRDetail | null;
  loading: boolean;
  refresh: () => void;
}

export function usePRDetailStream(pr: PRItem | null, { listUpdatedAt, revalidateMs }: { listUpdatedAt?: string; revalidateMs?: number } = {}): PRDetailStreamState {
  const queryClient = useQueryClient();
  const streamRef = useRef<EventSourceLike | null>(null);
  const lastListRefresh = useRef('');
  const [loading, setLoading] = useState(false);
  // forced names the PR + revision a refresh asked to re-fetch, so that
  // stream bypasses the server's detail cache while opening a PR still serves
  // the cached detail. A key (not a consume-once flag) survives effect re-runs.
  const [request, setRequest] = useState({ revision: 0, forced: '' });
  const { revision, forced } = request;
  const streamKey = `${pr?.repo ?? ''}#${pr?.number ?? 0}`;
  const refresh = useCallback(() => {
    setRequest(current => ({ revision: current.revision + 1, forced: `${streamKey}@${current.revision + 1}` }));
    // An open job log may still be growing.
    void queryClient.invalidateQueries({ queryKey: jobLogsKey(pr?.repo ?? '') });
  }, [pr?.repo, queryClient, streamKey]);
  const revalidate = useCallback(() => {
    if (streamRef.current || document.hidden) return;
    setRequest(current => ({ revision: current.revision + 1, forced: '' }));
  }, []);
  const detailKey = queryKeys.prDetail(pr?.repo ?? '', pr?.number ?? 0);
  const detailQuery = useQuery<PRDetail>({
    queryKey: detailKey,
    queryFn: async () => queryClient.getQueryData<PRDetail>(detailKey) ?? {},
    enabled: false,
    staleTime: Infinity,
  });

  // react-doctor-disable-next-line react-doctor/effect-needs-cleanup -- the cleanup closes the stream unless done/onerror already closed it
  useEffect(() => {
    if (!pr) {
      setLoading(false);
      return;
    }
    const key = queryKeys.prDetail(pr.repo, pr.number);
    const force = forced === `${pr.repo}#${pr.number}@${revision}`;
    const stream = openEventStream(`/api/prs/detail?repo=${encodeURIComponent(pr.repo)}&number=${pr.number}${force ? '&refresh=1' : ''}`);
    streamRef.current = stream;
    setLoading(true);

    const finish = () => {
      setLoading(false);
      stream.close();
      streamRef.current = null;
    };

    const onPR = (event: Event) => {
      if (streamRef.current !== stream) return;
      try {
        const data = frame((event as MessageEvent<string>).data);
        if (!data.pr || typeof data.pr !== 'object') throw new Error('invalid PR frame');
        // A PR with no actionable comments carries no comments at all — only a
        // present-but-not-a-list value is malformed.
        if (data.comments != null && !Array.isArray(data.comments)) throw new Error('invalid PR frame');
        queryClient.setQueryData<PRDetail>(key, current => ({
          ...current,
          error: undefined,
          pr: data.pr as PRInfo | undefined,
          comments: (data.comments ?? []) as PRComment[],
          ...(typeof data.fetchedAt === 'string' ? { fetchedAt: data.fetchedAt } : {}),
        }));
      } catch {
        failFrame(queryClient, key, 'Pull request detail stream received an invalid PR update.');
      }
    };
    const onRuns = (event: Event) => {
      if (streamRef.current !== stream) return;
      try {
        const data = frame((event as MessageEvent<string>).data);
        if (!data.runs || typeof data.runs !== 'object' || Array.isArray(data.runs)) throw new Error('invalid runs frame');
        queryClient.setQueryData<PRDetail>(key, current => current ? {
          ...current,
          runs: data.runs as Record<string, WorkflowRun> | undefined,
          runsError: typeof data.error === 'string' && data.error ? data.error : undefined,
        } : current);
      } catch {
        failFrame(queryClient, key, 'Pull request detail stream received an invalid runs update.');
      }
    };
    const onGavel = (event: Event) => {
      if (streamRef.current !== stream) return;
      try {
        const data = frame((event as MessageEvent<string>).data);
        if (!Array.isArray(data.gavelResults)) throw new Error('invalid Gavel frame');
        queryClient.setQueryData<PRDetail>(key, current => current ? {
          ...current,
          gavelResults: data.gavelResults as GavelResultsSummary[] | undefined,
        } : current);
      } catch {
        failFrame(queryClient, key, 'Pull request detail stream received an invalid Gavel update.');
      }
    };
    const onErrorFrame = (event: Event) => {
      if (streamRef.current !== stream) return;
      const messageEvent = event as MessageEvent<string>;
      if (!messageEvent.data) return;
      try {
        const data = frame(messageEvent.data);
        const message = typeof data.error === 'string' && data.error ? data.error : 'Load pull request detail failed';
        queryClient.setQueryData<PRDetail>(key, current => ({ ...current, error: message }));
      } catch {
        failFrame(queryClient, key, 'Pull request detail stream received an invalid error update.');
      }
      finish();
    };
    const onDone = () => {
      if (streamRef.current !== stream) return;
      finish();
    };
    stream.addEventListener('pr', onPR);
    stream.addEventListener('runs', onRuns);
    stream.addEventListener('gavel', onGavel);
    stream.addEventListener('error', onErrorFrame);
    stream.addEventListener('done', onDone);
    stream.onerror = () => {
      if (streamRef.current !== stream) return;
      queryClient.setQueryData<PRDetail>(key, current => ({ ...current, error: 'Connection lost' }));
      finish();
    };

    return () => {
      stream.removeEventListener('pr', onPR);
      stream.removeEventListener('runs', onRuns);
      stream.removeEventListener('gavel', onGavel);
      stream.removeEventListener('error', onErrorFrame);
      stream.removeEventListener('done', onDone);
      if (streamRef.current !== stream) return;
      stream.close();
      streamRef.current = null;
    };
  }, [forced, pr?.number, pr?.repo, queryClient, revision]);

  const repo = pr?.repo;
  const number = pr?.number;
  const refreshListRevision = useCallback(() => {
    if (loading || streamRef.current || document.hidden || repo === undefined || number === undefined || !listUpdatedAt) return false;
    const requested = `${streamKey}@${listUpdatedAt}`;
    if (lastListRefresh.current === requested) return false;
    const loadedAt = queryClient.getQueryData<PRDetail>(queryKeys.prDetail(repo, number))?.pr?.updatedAt;
    if (!loadedAt || !(Date.parse(listUpdatedAt) > Date.parse(loadedAt))) return false;
    lastListRefresh.current = requested;
    revalidate();
    return true;
  }, [listUpdatedAt, loading, number, queryClient, repo, revalidate, streamKey]);

  useEffect(() => {
    refreshListRevision();
  }, [refreshListRevision]);

  useEffect(() => {
    if (loading || repo === undefined || number === undefined || !revalidateMs) return;
    const key = queryKeys.prDetail(repo, number);
    const cached = queryClient.getQueryData<PRDetail>(key);
    const remaining = Date.parse(cached?.fetchedAt ?? '') + revalidateMs - Date.now();
    const delay = !cached?.error && remaining > 0 ? Math.min(remaining, revalidateMs) : revalidateMs;
    const onFocus = () => {
      if (refreshListRevision()) return;
      const fetchedAt = queryClient.getQueryData<PRDetail>(key)?.fetchedAt;
      if (!fetchedAt || Date.now() - Date.parse(fetchedAt) >= revalidateMs) revalidate();
    };
    const timer = window.setTimeout(revalidate, delay);
    window.addEventListener('focus', onFocus);
    document.addEventListener('visibilitychange', onFocus);
    return () => {
      window.clearTimeout(timer);
      window.removeEventListener('focus', onFocus);
      document.removeEventListener('visibilitychange', onFocus);
    };
  }, [loading, number, queryClient, refreshListRevision, repo, revalidate, revalidateMs]);

  return {
    detail: pr ? detailQuery.data ?? null : null,
    loading: !!pr && loading,
    refresh,
  };
}

function frame(data: string): Record<string, unknown> {
  const payload: unknown = JSON.parse(data);
  if (!payload || typeof payload !== 'object' || Array.isArray(payload)) throw new Error('invalid frame');
  return payload as Record<string, unknown>;
}

function failFrame(queryClient: ReturnType<typeof useQueryClient>, key: ReturnType<typeof queryKeys.prDetail>, error: string) {
  queryClient.setQueryData<PRDetail>(key, current => ({ ...current, error }));
}
