import { apiUrl } from './config';

/** One source of a fixture's `on:` (events.SourceStatus); its counts are since gavel started. */
export interface EventSourceStatus {
  id: string;
  kind: string;
  state: 'starting' | 'listening' | 'retrying';
  error?: string;
  /** A webhook's path on this server. */
  path?: string;
  stored: number;
  duplicate: number;
  filtered: number;
  refused: number;
  lastEvent?: string;
}

/** A stored event, without what it carried (events.EventStatus). */
export interface StoredEvent {
  key: string;
  id: string;
  source: string;
  time: string;
  group?: string;
  bytes: number;
}

export type EventBatchStatus = 'queued' | 'running' | 'passed' | 'failed' | 'abandoned';

/** One batch of events and the run it started (records.Batch). */
export interface EventBatch {
  id: string;
  group: string;
  status: EventBatchStatus;
  attempt: number;
  events: string[] | null;
  created: string;
  started?: string | null;
  finished?: string | null;
  run: string;
  error: string;
}

/** The listener of one fixture file, newest events and batches first (events.Status). */
export interface EventFileStatus {
  file: string;
  paused: boolean;
  pending: number;
  maxPending: number;
  sources: EventSourceStatus[];
  batches: EventBatch[];
  events: StoredEvent[];
}

export type EventAction =
  | { action: 'pause' | 'resume'; file: string }
  | { action: 'replay'; file: string; batch: string }
  | { action: 'send'; file: string; source: string; event: unknown; headers?: Record<string, string> };

/** Fetches the listeners; null when the host has none, such as a saved run's view. */
export async function fetchEvents(signal?: AbortSignal): Promise<EventFileStatus[] | null> {
  const res = await fetch(apiUrl('/api/events'), signal ? { signal } : {});
  // A server without listeners answers this path with its page.
  if (res.status === 404 || !res.headers.get('content-type')?.includes('json')) return null;
  if (!res.ok) throw new Error(`GET /api/events: ${res.status} ${(await res.text()).trim()}`);
  return ((await res.json()) as { files: EventFileStatus[] }).files;
}

/** Performs an action and resolves what became of it, such as "queued" or "duplicate". */
export async function actOnEvents({ action, ...body }: EventAction): Promise<string> {
  const res = await fetch(apiUrl(`/api/events/${action}`), {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify(body),
  });
  const answer = (await res.json()) as { status?: string; error?: string };
  if (!res.ok) throw new Error(answer.error ?? `POST /api/events/${action}: ${res.status}`);
  return answer.status ?? '';
}

export const batchFinished = (batch: EventBatch) => batch.status !== 'queued' && batch.status !== 'running';

/** The newest run a finished batch recorded. */
export function latestEventRun(files: EventFileStatus[]): string | undefined {
  return files
    .flatMap(file => file.batches)
    .filter(batch => batch.run && batch.finished)
    .sort((a, b) => Date.parse(b.finished!) - Date.parse(a.finished!))[0]?.run;
}
