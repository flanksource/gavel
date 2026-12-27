import { useContext } from 'react';
import { Button, type FieldTypeProps } from '@flanksource/clicky-ui/components';
import { UiAdd, UiTrash } from '@flanksource/clicky-ui/icons';
import { previewRows, type RecordColumn } from '../fixtureRecords';
import { FixtureEditorContext, StepContext } from './fixtureContext';
import { INPUT } from './FixtureEnv';
import { Hinted } from './FixtureSection';

interface Records { format: string; kind?: string; columns?: RecordColumn[] }

const KIND = /^[A-Za-z][A-Za-z0-9_]{0,62}$/;
const NOTE = 'text-xs text-muted-foreground';

/** Keeps a command's output as rows: what it must print, whether the last run did, and which columns to show. */
export function RecordsField({ field, value, onChange, fieldId, readOnly }: FieldTypeProps) {
  const { step } = useContext(StepContext);
  const records = value as Records | undefined;
  const set = (next: Partial<Records>) => {
    const { kind, columns, ...rest } = { ...records!, ...next };
    onChange({ ...rest, ...(kind ? { kind } : {}), ...(columns && columns.length > 0 ? { columns } : {}) });
  };
  const badName = records?.kind !== undefined && !KIND.test(records.kind);
  return (
    <div className="flex min-w-0 flex-col gap-2">
      <Hinted id={fieldId} label={field.label} hint="Keep each line it prints as a row to search and check" checked={records !== undefined} disabled={readOnly} onChange={on => onChange(on ? { format: 'ndjson' } : undefined)} />
      {records && (
        <div className="flex min-w-0 flex-col gap-4 border-l-2 border-border pl-3">
          <Part title="1. Print one JSON object per line">
            <code className="w-fit rounded bg-muted px-2 py-1 text-xs">{'{"id": 1, "name": "Ada"}'}</code>
            <LastRun columns={records.columns ?? []} readOnly={readOnly} onUse={names => set({ columns: names.map(name => ({ name })) })} />
            {!step.id && !step.name && <Problem>Give the step an id or a name: its rows are kept under it.</Problem>}
            {step.stdout !== undefined && <Problem>Clear stdout under Checks. A step that records rows checks them with CEL instead.</Problem>}
            {step.terminal === 'pty' && <Problem>Turn off terminal. Rows are read from stdout, which a terminal mixes with stderr.</Problem>}
          </Part>
          <Part title="2. Choose the columns">
            <p className={NOTE}>Optional. Without any, the rows’ own fields are used.</p>
            {(records.columns ?? []).map((column, i) => {
              const change = (next: Partial<RecordColumn>) => set({ columns: records.columns!.map((other, at) => (at === i ? { ...other, ...next } : other)) });
              return (
                <div key={i} className="flex min-w-0 flex-wrap items-center gap-2">
                  <input aria-label="Column field" className={`${INPUT} w-48`} value={column.name} placeholder="field" spellCheck={false} disabled={readOnly} onChange={event => change({ name: event.target.value })} />
                  <input aria-label="Column heading" className={`${INPUT} min-w-32 flex-1`} value={String(column.label ?? '')} placeholder={column.name || 'heading'} disabled={readOnly} onChange={event => change({ label: event.target.value || undefined })} />
                  <Button type="button" size="sm" variant="ghost" aria-label={`Remove column ${column.name}`} title="Remove" disabled={readOnly} onClick={() => set({ columns: records.columns!.filter((_, at) => at !== i) })}><UiTrash /></Button>
                </div>
              );
            })}
            <div><Button type="button" size="sm" variant="outline" disabled={readOnly} onClick={() => set({ columns: [...(records.columns ?? []), { name: '' }] })}><UiAdd className="mr-1" />Add column</Button></div>
          </Part>
          <Part title="3. Check the rows">
            <p className={NOTE}>Under Checks, <code>cel</code> can read them: <code>rowCount &gt; 0</code> or <code>rows.all(r, r.id &gt; 0)</code>.</p>
          </Part>
          <label className="flex flex-col gap-1 text-sm">
            Shared name
            <input className={`${INPUT} max-w-72 ${badName ? 'border-destructive' : ''}`} aria-invalid={badName} value={records.kind ?? ''} placeholder={String(step.id ?? '')} spellCheck={false} disabled={readOnly} onChange={event => set({ kind: event.target.value })} />
            <span className={badName ? 'text-xs text-destructive' : NOTE}>{badName ? 'Start with a letter, then letters, digits or _.' : 'Optional. Steps with the same name keep their rows together.'}</span>
          </label>
        </div>
      )}
    </div>
  );
}

function LastRun({ columns, onUse, readOnly }: { columns: readonly RecordColumn[]; onUse: (names: string[]) => void; readOnly: boolean }) {
  const { results } = useContext(FixtureEditorContext);
  const { step } = useContext(StepContext);
  const ran = results.find(result => (step.id ? result.id === step.id : result.name === step.name));
  const preview = previewRows(ran?.outputs.stdout);
  if (!preview) return <p className={NOTE}>Run the step to see here whether its output fits.</p>;
  if ('line' in preview) return <Problem>In the last run, line {preview.line} was not a JSON object: <code>{preview.text}</code></Problem>;
  const same = columns.map(column => column.name).join() === preview.columns.join();
  return (
    <div className="flex flex-wrap items-center gap-2 text-xs">
      <span>The last run printed {preview.rows} {preview.rows === 1 ? 'row' : 'rows'} with {preview.columns.map((name, i) => <span key={name}>{i > 0 && ', '}<code>{name}</code></span>)}.</span>
      {!same && <Button type="button" size="sm" variant="outline" disabled={readOnly} onClick={() => onUse(preview.columns)}>Use these columns</Button>}
    </div>
  );
}

const Problem = ({ children }: { children: React.ReactNode }) => <p role="alert" className="text-xs text-destructive">{children}</p>;

function Part({ title, children }: { title: string; children: React.ReactNode }) {
  return <section aria-label={title} className="flex min-w-0 flex-col gap-2"><h4 className="text-sm font-medium">{title}</h4>{children}</section>;
}
