import { useMemo, useState } from 'react';
import { Badge, DataTable, type DataTableColumn } from '@flanksource/clicky-ui/data';
import { Button, CopyButton, Section } from '@flanksource/clicky-ui/components';
import { UiPause, UiPlay, UiRestart } from '@flanksource/clicky-ui/icons';
import { formatDuration } from '@flanksource/clicky-ui/utils';
import { apiBase } from '../config';
import { actOnEvents, batchFinished, type EventAction, type EventBatch, type EventFileStatus, type EventSourceStatus, type StoredEvent } from '../events';
import { SendEventDialog } from './SendEventDialog';

type Row<T> = T & Record<string, unknown>;

const BATCH_TONES = { queued: 'neutral', running: 'info', passed: 'success', failed: 'danger', abandoned: 'warning' } as const;
const SOURCE_TONES = { starting: 'neutral', listening: 'success', retrying: 'danger' } as const;

const time = (value: unknown) => (typeof value === 'string' && value ? new Date(value).toLocaleString() : '');

function SourceRow({ source }: { source: EventSourceStatus }) {
  const url = source.path ? window.location.origin + apiBase() + source.path : '';
  const counts = [
    `${source.stored} received`,
    ...(source.duplicate ? [`${source.duplicate} repeated`] : []),
    ...(source.filtered ? [`${source.filtered} filtered out`] : []),
    ...(source.refused ? [`${source.refused} refused`] : []),
  ];
  return (
    <li className="flex flex-wrap items-center gap-x-3 gap-y-1 border-b border-border py-density-2 text-sm last:border-b-0">
      <Badge tone={SOURCE_TONES[source.state]} variant="soft" size="xs">{source.state}</Badge>
      <span className="font-medium">{source.id}</span>
      <span className="text-muted-foreground">{source.kind}</span>
      {url && (
        <span className="inline-flex min-w-0 items-center gap-1">
          <code className="break-all text-xs">{url}</code>
          <CopyButton value={url} label={`Copy the URL of ${source.id}`} />
        </span>
      )}
      <span className="text-xs text-muted-foreground">{counts.join(' · ')}</span>
      {source.error && <span className="w-full break-words text-xs text-destructive">{source.error}</span>}
    </li>
  );
}

function Batches({ file, busy, act }: { file: EventFileStatus; busy: boolean; act: (action: EventAction) => void }) {
  const columns = useMemo<DataTableColumn<Row<EventBatch>>[]>(() => [
    { key: 'status', label: 'Status', filterable: true, shrink: true, render: (_value, batch) => <Badge tone={BATCH_TONES[batch.status]} variant="soft" size="xs">{batch.status}</Badge> },
    { key: 'created', label: 'Batched', kind: 'timestamp', sortable: true, shrink: true, render: time },
    { key: 'group', label: 'Group', filterable: true },
    { key: 'events', label: 'Events', align: 'right', shrink: true, accessor: batch => batch.events?.length ?? 0 },
    { key: 'attempt', label: 'Attempt', align: 'right', shrink: true },
    { key: 'duration', label: 'Duration', align: 'right', shrink: true, accessor: batch => (batch.started && batch.finished ? Date.parse(batch.finished) - Date.parse(batch.started) : null), render: value => (typeof value === 'number' ? formatDuration(value) : '') },
    {
      key: 'run', label: 'Run',
      render: (_value, batch) => (
        <span className="inline-flex flex-wrap items-center gap-2">
          {batch.run && <a className="text-primary no-underline hover:underline" href={`${apiBase()}/runs/${batch.run}/`}>Open results</a>}
          {batch.error && <span className="break-words text-xs text-destructive">{batch.error}</span>}
        </span>
      ),
    },
    {
      key: 'replay', label: '', shrink: true,
      render: (_value, batch) => batchFinished(batch) && (
        <Button type="button" size="sm" variant="ghost" disabled={busy} title="Run these events again" onClick={() => act({ action: 'replay', file: file.file, batch: batch.id })}>
          <UiRestart className="mr-1" />Replay
        </Button>
      ),
    },
  ], [file.file, busy, act]);
  return <DataTable<Row<EventBatch>> data={file.batches as Row<EventBatch>[]} columns={columns} getRowId={batch => batch.id} emptyMessage="No batch yet. One forms when events arrive." />;
}

const EVENT_COLUMNS: DataTableColumn<Row<StoredEvent>>[] = [
  { key: 'time', label: 'Time', kind: 'timestamp', shrink: true, render: time },
  { key: 'source', label: 'Source', filterable: true, shrink: true },
  { key: 'id', label: 'Id', render: value => <code className="break-all text-xs">{String(value)}</code> },
  { key: 'group', label: 'Group', filterable: true },
  { key: 'bytes', label: 'Bytes', align: 'right', shrink: true },
];

function EventFile({ file }: { file: EventFileStatus }) {
  const [busy, setBusy] = useState(false);
  const [sending, setSending] = useState(false);
  const [notice, setNotice] = useState<{ text: string; failed?: boolean }>();
  const act = useMemo(() => (action: EventAction) => {
    setBusy(true);
    setNotice(undefined);
    actOnEvents(action)
      .then(outcome => { if (action.action === 'replay') setNotice({ text: `Replay ${outcome}` }); })
      .catch((e: unknown) => setNotice({ text: e instanceof Error ? e.message : String(e), failed: true }))
      .finally(() => setBusy(false));
  }, []);

  return (
    <article className="flex flex-col gap-density-4" aria-label={file.file}>
      <header className="flex flex-wrap items-center gap-2">
        <h2 className="w-full min-w-0 break-all font-mono text-sm font-medium sm:w-auto sm:flex-1">{file.file}</h2>
        {file.paused && <Badge tone="warning" variant="soft" size="xs">paused</Badge>}
        <span className="text-xs text-muted-foreground">{file.pending} of {file.maxPending} waiting to run</span>
        <Button type="button" size="sm" variant="outline" disabled={busy} title={file.paused ? 'Run waiting batches' : 'Keep receiving events, but start no runs'} onClick={() => act({ action: file.paused ? 'resume' : 'pause', file: file.file })}>
          {file.paused ? <UiPlay className="mr-1" /> : <UiPause className="mr-1" />}
          {file.paused ? 'Resume' : 'Pause'}
        </Button>
        <Button type="button" size="sm" variant="outline" onClick={() => setSending(true)}>Send test event</Button>
      </header>
      {notice && <p role={notice.failed ? 'alert' : 'status'} className={notice.failed ? 'text-sm text-destructive' : 'text-sm text-muted-foreground'}>{notice.text}</p>}
      <ul className="m-0 list-none p-0">{file.sources.map(source => <SourceRow key={source.id} source={source} />)}</ul>
      <Section title="Batches" defaultOpen><Batches file={file} busy={busy} act={act} /></Section>
      <Section title="Recent events" defaultOpen>
        <DataTable<Row<StoredEvent>> data={file.events as Row<StoredEvent>[]} columns={EVENT_COLUMNS} getRowId={event => event.key} emptyMessage="No events since gavel started." />
      </Section>
      {sending && <SendEventDialog file={file} onSent={outcome => setNotice({ text: `Test event ${outcome}` })} onClose={() => setSending(false)} />}
    </article>
  );
}

/** What starts the fixtures with `on:`: their sources, events and the runs of each batch. */
export function EventsTab({ files }: { files: EventFileStatus[] }) {
  if (files.length === 0) return <p className="p-density-4 text-sm text-muted-foreground">No fixture here is started by events. One is when it declares on:.</p>;
  return <div className="flex flex-col gap-density-6 p-density-4">{files.map(file => <EventFile key={file.file} file={file} />)}</div>;
}
