import { useEffect, useState } from 'react';
import { apiUrl } from '../config';
import { fetchEvents, type EventFileStatus } from '../events';

export interface EventsState {
  /** The fixture files that events start; empty for a host without any. */
  files: EventFileStatus[];
  error?: string;
}

/** Follows the listeners of `gavel fixtures --ui` when the host has any. */
export function useEvents(): EventsState {
  const [files, setFiles] = useState<EventFileStatus[]>([]);
  const [error, setError] = useState<string>();

  useEffect(() => {
    const abort = new AbortController();
    fetchEvents(abort.signal).then(first => {
      if (first && !abort.signal.aborted) setFiles(first);
    }).catch((e: unknown) => {
      if (!abort.signal.aborted) setError(e instanceof Error ? e.message : String(e));
    });
    return () => abort.abort();
  }, []);

  const listening = files.length > 0;
  useEffect(() => {
    if (!listening || typeof EventSource === 'undefined') return undefined;
    const stream = new EventSource(apiUrl('/api/events/stream'));
    stream.onmessage = event => {
      setFiles((JSON.parse(event.data) as { files: EventFileStatus[] }).files);
      setError(undefined);
    };
    // EventSource reconnects by itself.
    stream.onerror = () => setError('Disconnected from gavel; reconnecting…');
    return () => stream.close();
  }, [listening]);

  return { files, ...(error ? { error } : {}) };
}
