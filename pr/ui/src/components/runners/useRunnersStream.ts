import { useEffect, useState } from 'react';
import { skipToken, useQuery, useQueryClient } from '@tanstack/react-query';
import { openEventStream } from '../../eventHub';
import { useDocumentVisible } from '../../useDocumentVisible';
import { parseRunnersReport, type RunnersReport } from './report';

const queryKey = ['runners'] as const;

// Why nothing newer arrives. `final` streams are not reconnected by the hub.
export interface StreamLoss {
  reason: string;
  final: boolean;
}

// The reason an error event carries: a subscription the hub gave up on says so in an
// ErrorEvent, a server that failed to check sends {"error": …}, a dropped connection nothing.
function lossReason(event: Event): string {
  if (event instanceof ErrorEvent) return event.message;
  if (!(event instanceof MessageEvent)) return '';
  try {
    const payload: unknown = JSON.parse(event.data);
    if (payload && typeof payload === 'object' && 'error' in payload && typeof payload.error === 'string' && payload.error.trim()) {
      return payload.error;
    }
    return 'Invalid runner stream error: expected a non-empty error string';
  } catch {
    return 'Invalid runner stream error: malformed JSON';
  }
}

/** The runners as last streamed, held in the query cache so a revisit starts from them. */
export function useRunnersStream() {
  const visible = useDocumentVisible();
  const queryClient = useQueryClient();
  const { data: report } = useQuery<RunnersReport>({ queryKey, queryFn: skipToken });
  const [loss, setLoss] = useState<StreamLoss | null>(null);
  const [invalid, setInvalid] = useState('');

  // react-doctor-disable-next-line react-doctor/effect-needs-cleanup -- the cleanup closes the stream, which drops its listeners
  useEffect(() => {
    if (!visible) return;
    const es = openEventStream('/api/runners/stream');
    const onMessage = (event: Event) => {
      try {
        queryClient.setQueryData(queryKey, parseRunnersReport(JSON.parse((event as MessageEvent).data)));
        setInvalid('');
        setLoss(null);
      } catch (error) {
        setInvalid(error instanceof Error ? error.message : String(error));
      }
    };
    // Not `onerror`: the hub routes a server's "error" frame only to addEventListener subscribers.
    const onError = (event: Event) => {
      const reason = lossReason(event);
      // The server says why and then closes the stream, which raises a second, bare error.
      setLoss(current => ({ reason: reason || (current?.reason ?? ''), final: es.readyState === 2 }));
    };
    es.addEventListener('message', onMessage);
    es.addEventListener('error', onError);
    return () => {
      es.removeEventListener('message', onMessage);
      es.removeEventListener('error', onError);
      es.close();
    };
  }, [queryClient, visible]);

  return { report, loss, invalid };
}
