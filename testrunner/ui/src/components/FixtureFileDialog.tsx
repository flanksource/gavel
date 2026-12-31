import { useState, type FormEvent } from 'react';
import { Button, Modal } from '@flanksource/clicky-ui/components';

export interface FixtureFileRequest {
  title: string;
  submitLabel: string;
  /** The directories to choose from; one is used without asking. */
  roots: string[];
  rel: string;
  submit: (target: { root: string; rel: string }) => Promise<void>;
}

const INPUT = 'w-full rounded border border-border bg-background px-2 py-1.5 font-mono text-sm';

/** Asks where a new, copied or renamed fixture goes, and keeps the answer when the server refuses it. */
export function FixtureFileDialog({ request, onClose }: { request: FixtureFileRequest; onClose: () => void }) {
  const [root, setRoot] = useState(request.roots[0] ?? '');
  const [rel, setRel] = useState(request.rel);
  const [error, setError] = useState('');
  const [busy, setBusy] = useState(false);

  const submit = async (event: FormEvent) => {
    event.preventDefault();
    if (busy) return;
    setBusy(true);
    setError('');
    try {
      await request.submit({ root, rel: rel.trim() });
      onClose();
    } catch (e: unknown) {
      setError(e instanceof Error ? e.message : String(e));
      setBusy(false);
    }
  };

  return (
    <Modal open onClose={onClose} title={request.title} size="md">
      <form className="flex flex-col gap-3" onSubmit={event => void submit(event)}>
        {request.roots.length > 1 && (
          <label className="flex flex-col gap-1 text-sm">
            Directory
            <select className={INPUT} value={root} onChange={event => setRoot(event.target.value)}>
              {request.roots.map(path => <option key={path} value={path}>{path}</option>)}
            </select>
          </label>
        )}
        <label className="flex flex-col gap-1 text-sm">
          File
          <input className={INPUT} value={rel} onChange={event => setRel(event.target.value)} autoFocus spellCheck={false} />
        </label>
        <p className="text-xs text-muted-foreground">Ends in .fixture.yaml, .fixture.json or .fixture.md. Folders that do not exist are created.</p>
        {error && <p role="alert" className="text-sm text-destructive">{error}</p>}
        <div className="flex justify-end gap-2">
          <Button type="button" size="sm" variant="outline" onClick={onClose}>Cancel</Button>
          <Button type="submit" size="sm" disabled={busy || !rel.trim()}>{request.submitLabel}</Button>
        </div>
      </form>
    </Modal>
  );
}
