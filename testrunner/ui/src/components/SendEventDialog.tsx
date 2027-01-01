import { useState, type FormEvent } from 'react';
import { Button, Modal } from '@flanksource/clicky-ui/components';
import { actOnEvents, type EventFileStatus } from '../events';

const INPUT = 'w-full rounded border border-border bg-background px-2 py-1.5 font-mono text-sm';

function parseHeaders(text: string): Record<string, string> {
  return Object.fromEntries(text.split('\n').filter(line => line.trim()).map(line => {
    const colon = line.indexOf(':');
    if (colon < 1) throw new Error(`Header "${line}" must be written as Name: value`);
    return [line.slice(0, colon).trim(), line.slice(colon + 1).trim()];
  }));
}

/** Gives a source an event as if it had received it. */
export function SendEventDialog({ file, onSent, onClose }: { file: EventFileStatus; onSent: (outcome: string) => void; onClose: () => void }) {
  const [source, setSource] = useState(file.sources[0]?.id ?? '');
  const [body, setBody] = useState('{}');
  const [headers, setHeaders] = useState('');
  const [error, setError] = useState('');
  const [busy, setBusy] = useState(false);

  const submit = async (event: FormEvent) => {
    event.preventDefault();
    if (busy) return;
    setBusy(true);
    setError('');
    try {
      onSent(await actOnEvents({ action: 'send', file: file.file, source, event: JSON.parse(body), ...(headers.trim() ? { headers: parseHeaders(headers) } : {}) }));
      onClose();
    } catch (e: unknown) {
      setError(e instanceof Error ? e.message : String(e));
      setBusy(false);
    }
  };

  return (
    <Modal open onClose={onClose} title="Send a test event" size="md">
      <form className="flex flex-col gap-3" onSubmit={event => void submit(event)}>
        <label className="flex flex-col gap-1 text-sm">
          Source
          <select className={INPUT} value={source} onChange={event => setSource(event.target.value)}>
            {file.sources.map(({ id, kind }) => <option key={id} value={id}>{id} ({kind})</option>)}
          </select>
        </label>
        <label className="flex flex-col gap-1 text-sm">
          Body (JSON)
          <textarea className={INPUT} rows={8} value={body} onChange={event => setBody(event.target.value)} spellCheck={false} />
        </label>
        <label className="flex flex-col gap-1 text-sm">
          Headers (optional, one per line)
          <textarea className={INPUT} rows={2} value={headers} onChange={event => setHeaders(event.target.value)} placeholder="X-GitHub-Delivery: test-1" spellCheck={false} />
        </label>
        <p className="text-xs text-muted-foreground">The event is filtered, stored and batched like any other.</p>
        {error && <p role="alert" className="text-sm text-destructive">{error}</p>}
        <div className="flex justify-end gap-2">
          <Button type="button" size="sm" variant="outline" onClick={onClose}>Cancel</Button>
          <Button type="submit" size="sm" disabled={busy || !source}>Send event</Button>
        </div>
      </form>
    </Modal>
  );
}
