import { useMemo, useState } from 'react';
import { OperationCatalog, QueryClient, QueryClientProvider, createOperationsApiClient, type RenderLink } from '@flanksource/clicky-ui/rpc';

/** The ref a recorded query step's outputs carry instead of its rows. */
export interface RecordsRef {
  store: string;
  kind: string;
  stream: string;
  rowCount?: number;
  path?: string;
}

/** The server serves each record store read-only at RecordsMount/<store> (testrunner/ui/records.go). */
export const RECORDS_MOUNT = '/records';

/**
 * The x-clicky surface of a recorded kind's profile list operation: commons-db
 * publishes profile records/<kind> as `profile-` + its slug (profiles.SurfaceKey),
 * which lower-cases and turns `_` and `/` into `-`.
 */
export function recordsSurfaceKey(kind: string): string {
  return `profile-records-${kind.toLowerCase().replace(/[^a-z0-9]+/g, '-').replace(/^-+|-+$/g, '')}`;
}

/** The ref a fixture step's detail carries under outputs.records, undefined for a rows-mode step. */
export function recordsRefOf(detail: unknown): RecordsRef | undefined {
  const evidence = detail as { outputs?: { records?: unknown }; query?: { sourceRecords?: unknown } } | undefined;
  return readRecordsRef(evidence?.outputs?.records ?? evidence?.query?.sourceRecords);
}

function readRecordsRef(value: unknown): RecordsRef | undefined {
  const ref = value as Partial<RecordsRef> | null | undefined;
  if (!ref || typeof ref.store !== 'string' || typeof ref.kind !== 'string' || typeof ref.stream !== 'string') return undefined;
  return {
    store: ref.store, kind: ref.kind, stream: ref.stream,
    ...(typeof ref.rowCount === 'number' ? { rowCount: ref.rowCount } : {}),
    ...(typeof ref.path === 'string' ? { path: ref.path } : {}),
  };
}

const renderLink: RenderLink = ({ to, className, children, title }) => (
  <a href={to} className={className} title={title}>{children}</a>
);

/**
 * A recorded step's rows, paged from its record store, scoped to the step's
 * stream. It brings its own react-query client: the test UI is embedded by
 * hosts that provide none.
 */
export function RecordsPanel({ base, records }: { base: string; records: RecordsRef }) {
  const [queryClient] = useState(() => new QueryClient());
  const client = useMemo(
    () => createOperationsApiClient({ baseUrl: `${base}${RECORDS_MOUNT}/${encodeURIComponent(records.store)}` }),
    [base, records.store],
  );
  const surfaceKey = recordsSurfaceKey(records.kind);
  return (
    <QueryClientProvider client={queryClient}>
      <div className="flex h-full min-h-0 min-w-0 flex-1 flex-col p-density-4" data-records-panel="">
        <RecordsCatalog client={client} surfaceKey={surfaceKey} records={records} />
      </div>
    </QueryClientProvider>
  );
}

function RecordsCatalog({ client, surfaceKey, records }: { client: ReturnType<typeof createOperationsApiClient>; surfaceKey: string; records: RecordsRef }) {
  return (
    <OperationCatalog
      definition={{ key: surfaceKey, title: records.kind, description: `Recorded rows of stream ${records.stream}` }}
      entities={[]}
      surfaceKey={surfaceKey}
      client={client}
      renderLink={renderLink}
      selectionNoun="rows"
      lockedValues={{ stream: records.stream }}
      urlState={false}
    />
  );
}
