import { useCallback, useEffect, useRef, useState } from 'react';
import { useQuery, useQueryClient } from '@tanstack/react-query';
import { useCacheChanges, useEventSourceFactory, type EventSourceLike } from '@flanksource/clicky-ui/hooks';
import { openEventStream } from './eventHub';
import { CACHE_BASE, changeRecordID } from './cacheListings';
import { jobLogsKey } from './components/oneShotQueries';
import { mutationJSON, queryKeys } from './query';
import type { GavelResultsSummary, PRDetail, PRInfo, PRItem, PRComment, WorkflowRun } from './types';

export interface PRDetailStreamState {
  detail: PRDetail | null;
  loading: boolean;
  refresh: () => void;
}

const detailRenewalMs = 10_000;

export function usePRDetailStream(pr: PRItem | null, active = true): PRDetailStreamState {
  const queryClient = useQueryClient();
  const openStream = useEventSourceFactory(openEventStream);
  const streamRef = useRef<EventSourceLike | null>(null);
  const [loading, setLoading] = useState(false);
  // forced names the PR + revision a refresh asked to re-fetch, so that
  // stream bypasses the server's detail cache while opening a PR still serves
  // the cached detail. A key (not a consume-once flag) survives effect re-runs.
  const [request, setRequest] = useState({ revision: 0, forced: '' });
  const { revision, forced } = request;
  const streamKey = `${pr?.repo ?? ''}#${pr?.number ?? 0}`;
  const [snapshot, setSnapshot] = useState<{ key: string; cursor: string } | null>(null);
  const refresh = useCallback(() => {
    setRequest(current => ({ revision: current.revision + 1, forced: `${streamKey}@${current.revision + 1}` }));
    // An open job log may still be growing.
    void queryClient.invalidateQueries({ queryKey: jobLogsKey(pr?.repo ?? '') });
  }, [pr?.repo, queryClient, streamKey]);
  const detailKey = queryKeys.prDetail(pr?.repo ?? '', pr?.number ?? 0);
  const detailQuery = useQuery<PRDetail>({
    queryKey: detailKey,
    queryFn: async () => queryClient.getQueryData<PRDetail>(detailKey) ?? {},
    enabled: false,
    staleTime: Infinity,
  });

  usePRDetailRenewal(active ? pr : null);
  useCacheChanges({
    url: `${CACHE_BASE}/pr-details/changes`,
    cursor: active && snapshot?.key === streamKey ? snapshot.cursor : null,
    createEventSource: openEventStream,
    onChange: change => {
      if (!change || changeRecordID(change.key) !== streamKey) return;
      if (change.kind === 'removed') queryClient.setQueryData<PRDetail>(detailKey, {});
      setRequest(current => ({ revision: current.revision + 1, forced: '' }));
    },
    onReset: ({ reason }) => {
      if (reason === 'permissions' || reason === 'visibility') queryClient.setQueryData<PRDetail>(detailKey, {});
      setSnapshot(null);
      setRequest(current => ({ revision: current.revision + 1, forced: '' }));
    },
  });

  // react-doctor-disable-next-line react-doctor/effect-needs-cleanup -- the cleanup closes the stream unless done/onerror already closed it
  useEffect(() => {
    if (!pr || !active) {
      setLoading(false);
      return;
    }
    const key = queryKeys.prDetail(pr.repo, pr.number);
    const force = forced === `${pr.repo}#${pr.number}@${revision}`;
    const stream = openStream(`/api/prs/detail?repo=${encodeURIComponent(pr.repo)}&number=${pr.number}${force ? '&refresh=1' : ''}`);
    streamRef.current = stream;
    setLoading(true);

    const finish = () => {
      setLoading(false);
      stream.close();
      streamRef.current = null;
    };

    const onPR = (event: Event) => {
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
        }));
      } catch {
        failFrame(queryClient, key, 'Pull request detail stream received an invalid PR update.');
      }
    };
    const onRuns = (event: Event) => {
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
    const onCursor = (event: Event) => {
      try {
        const cursor: unknown = JSON.parse((event as MessageEvent<string>).data);
        if (typeof cursor !== 'string') throw new Error('invalid cursor');
        setSnapshot(current => current?.key === streamKey ? current : { key: streamKey, cursor });
      } catch {
        failFrame(queryClient, key, 'Pull request detail stream received an invalid change cursor.');
      }
    };
    stream.addEventListener('cursor', onCursor);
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
      stream.removeEventListener('cursor', onCursor);
      stream.removeEventListener('pr', onPR);
      stream.removeEventListener('runs', onRuns);
      stream.removeEventListener('gavel', onGavel);
      stream.removeEventListener('error', onErrorFrame);
      stream.removeEventListener('done', onDone);
      if (streamRef.current !== stream) return;
      stream.close();
      streamRef.current = null;
    };
  }, [active, forced, openStream, pr?.number, pr?.repo, queryClient, revision, streamKey]);

  return {
    detail: pr ? detailQuery.data ?? null : null,
    loading: !!pr && loading,
    refresh,
  };
}

function usePRDetailRenewal(pr: PRItem | null) {
  const repo = pr?.repo;
  const number = pr?.number;
  useEffect(() => {
    if (!repo || !number) return;
    const controller = new AbortController();
    let pending = false;
    const renew = () => {
      if (pending) return;
      pending = true;
      void mutationJSON({ url: '/api/prs/detail/touch', method: 'POST', body: { repo, number },
        signal: controller.signal, context: 'Renew pull request detail' }).catch(error => {
        if (!controller.signal.aborted) console.error(error);
      }).finally(() => { pending = false; });
    };
    renew();
    const timer = setInterval(renew, detailRenewalMs);
    return () => { clearInterval(timer); controller.abort(); };
  }, [repo, number]);
}


function frame(data: string): Record<string, unknown> {
  const payload: unknown = JSON.parse(data);
  if (!payload || typeof payload !== 'object' || Array.isArray(payload)) throw new Error('invalid frame');
  return payload as Record<string, unknown>;
}

function failFrame(queryClient: ReturnType<typeof useQueryClient>, key: ReturnType<typeof queryKeys.prDetail>, error: string) {
  queryClient.setQueryData<PRDetail>(key, current => ({ ...current, error }));
}
