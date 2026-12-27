import { useMemo, useState } from 'react';
import { Button, Combobox, DropdownMenu, JsonSchemaForm, SegmentedControl, Switch, type FieldTypeProps, type FormExtension, type JsonSchemaProperty } from '@flanksource/clicky-ui/components';
import { UiAdd, UiChevronDown, UiChevronRight, UiTrash } from '@flanksource/clicky-ui/icons';
import { SERVICE_TYPES, freeName, nameProblem, readServices, serviceFields, serviceType, writeServices, type ServiceRow, type ServiceType } from '../fixtureServices';
import { INPUT, useRows } from './FixtureEnv';

type Values = Record<string, unknown>;
const NOTE = 'text-xs text-muted-foreground';

/** The services a step starts: each added by what it is, then asked for what that needs. */
export function ServicesField({ field, value, onChange, readOnly, extensions }: FieldTypeProps & { extensions: FormExtension[] }) {
  const entrySchema = field.schema['x-service'] as JsonSchemaProperty;
  const asList = Array.isArray(value);
  const [rows, setRows] = useRows<ServiceRow, unknown>({ value, read: readServices, write: next => writeServices(next, asList), onChange });
  const [open, setOpen] = useState(rows.length === 1 ? 0 : -1);
  const add = (type: ServiceType) => {
    setOpen(rows.length);
    setRows([...rows, { name: freeName(type.name, rows.map(row => row.name)), entry: type.start }]);
  };
  return (
    <div role="group" aria-label={field.label} className="flex min-w-0 flex-col gap-2">
      {rows.length === 0 && <p className={NOTE}>Started in order before the steps that follow, and stopped at the end.</p>}
      {rows.length > 0 && (
        <ul className="divide-y divide-border rounded-md border border-border">
          {rows.map((row, i) => (
            <Service key={i} row={row} schema={entrySchema} others={rows.filter((_, at) => at !== i).map(other => other.name)} open={open === i} readOnly={readOnly} extensions={extensions}
              onOpen={() => setOpen(open === i ? -1 : i)} onChange={next => setRows(rows.map((other, at) => (at === i ? next : other)))}
              onRemove={() => { setOpen(-1); setRows(rows.filter((_, at) => at !== i)); }} />
          ))}
        </ul>
      )}
      {!readOnly && (
        <div>
          <DropdownMenu label="Add service" align="left" icon={UiAdd} size="sm" variant="outline" items={SERVICE_TYPES.map(type => ({
            label: <span className="flex max-w-96 flex-col whitespace-normal text-left"><span>{type.label}</span><span className={NOTE}>{type.description}</span></span>,
            onSelect: () => add(type),
          }))} />
        </div>
      )}
    </div>
  );
}

interface ServiceProps {
  row: ServiceRow; schema: JsonSchemaProperty; others: string[]; open: boolean; readOnly: boolean; extensions: FormExtension[];
  onOpen: () => void; onChange: (row: ServiceRow) => void; onRemove: () => void;
}

function Service({ row, schema, others, open, readOnly, extensions, onOpen, onChange, onRemove }: ServiceProps) {
  const type = serviceType(row.entry);
  const problem = nameProblem(row.name, others);
  const what = typeof row.entry.deps === 'string' && row.entry.deps ? row.entry.deps : type?.label ?? 'Unknown service';
  const set = (entry: Values) => onChange({ ...row, entry: Object.fromEntries(Object.entries(entry).filter(([, held]) => held !== undefined)) });
  return (
    <li className="flex min-w-0 flex-col gap-3 px-3 py-2">
      <div className="flex min-w-0 items-center gap-2">
        <button type="button" className="flex min-w-0 flex-1 items-center gap-2 text-left text-sm" aria-expanded={open} onClick={onOpen}>
          {open ? <UiChevronDown /> : <UiChevronRight />}<span className="font-medium">{row.name || 'Unnamed'}</span><span className={NOTE}>{what}</span>
        </button>
        {!readOnly && <Button type="button" size="sm" variant="ghost" aria-label={`Remove ${row.name}`} title="Remove" onClick={onRemove}><UiTrash /></Button>}
      </div>
      {open && (
        <div className="flex min-w-0 flex-col gap-3 pl-6">
          <Labelled label="Name" note={problem ?? <>Later steps read it as <code>{`{{.services.${row.name}.url}}`}</code>.</>} bad={problem !== undefined}>
            <input aria-label="Service name" className={`${INPUT} max-w-72 ${problem ? 'border-destructive' : ''}`} value={row.name} aria-invalid={problem !== undefined} spellCheck={false} disabled={readOnly} onChange={event => onChange({ ...row, name: event.target.value.trim() })} />
          </Labelled>
          {type ? <Settings type={type} entry={row.entry} schema={schema} readOnly={readOnly} extensions={extensions} onChange={set} />
            : <p role="alert" className="text-xs text-destructive">This service has no type. Remove it and add it again, or edit it in Source.</p>}
        </div>
      )}
    </li>
  );
}

function Settings({ type, entry, schema, readOnly, extensions, onChange }: { type: ServiceType; entry: Values; schema: JsonSchemaProperty; readOnly: boolean; extensions: FormExtension[]; onChange: (entry: Values) => void }) {
  const set = type.more.filter(key => entry[key] !== undefined).length;
  const [more, setMore] = useState(set > 0);
  const extra = useMemo(() => serviceFields(schema, type, type.more), [schema, type]);
  const dbtest = useMemo(() => ({ ...schema.properties?.dbtest, type: 'object' as const, title: '', description: '' }), [schema]);
  const form = { layout: { mode: 'inline', help: 'hover' }, readOnly, extensions } as const;
  const git = (entry.git ?? {}) as { files?: Record<string, string>; commit?: boolean };
  return (
    <>
      {type.id === 'deps' && (
        <div className="flex flex-wrap gap-4">
          <Labelled label="Service" note="Installed on first use.">
            <Combobox ariaLabel="Service" className="w-64" value={String(entry.deps ?? '')} allowCustomValue disabled={readOnly} placeholder="postgres"
              options={((schema.properties?.deps?.examples ?? []) as string[]).map(name => ({ value: name, label: name }))} onChange={next => onChange({ ...entry, deps: next ?? '' })} />
          </Labelled>
          <Labelled label="Version" note="Optional. The latest when empty.">
            <input aria-label="Version" className={`${INPUT} w-40`} value={String(entry.version ?? '')} placeholder="16" disabled={readOnly} onChange={event => onChange({ ...entry, version: event.target.value || undefined })} />
          </Labelled>
        </div>
      )}
      {type.id === 'exec' && (
        <>
          <Labelled label="Command" note={<>Runs in a shell. <code>{'{{.port}}'}</code> is a free port picked for it.</>}>
            <textarea aria-label="Command" className={`${INPUT} h-auto py-2`} rows={Math.min(8, Math.max(1, String(entry.exec ?? '').split('\n').length))} value={String(entry.exec ?? '')} placeholder="./server --port {{.port}}" spellCheck={false} disabled={readOnly} onChange={event => onChange({ ...entry, exec: event.target.value })} />
          </Labelled>
          <Ready value={(entry.ready ?? {}) as Values} readOnly={readOnly} onChange={ready => onChange({ ...entry, ready })} />
        </>
      )}
      {type.id === 'dbtest' && <JsonSchemaForm {...form} idPrefix="dbtest" schema={dbtest} value={(entry.dbtest ?? {}) as Values} onChange={next => onChange({ ...entry, dbtest: next })} />}
      {type.id === 'git' && (
        <>
          <Files files={git.files ?? {}} readOnly={readOnly} onChange={files => onChange({ ...entry, git: { ...git, files } })} />
          <label className="flex items-center gap-2 text-sm"><Switch aria-label="Commit the files" checked={git.commit === true} disabled={readOnly} onChange={on => onChange({ ...entry, git: { ...git, commit: on || undefined } })} />Commit the files</label>
        </>
      )}
      <div>
        <Button type="button" size="sm" variant="ghost" aria-expanded={more} onClick={() => setMore(!more)}>
          {more ? <UiChevronDown className="mr-1" /> : <UiChevronRight className="mr-1" />}More settings{!more && set > 0 && ` (${set})`}
        </Button>
      </div>
      {more && <JsonSchemaForm {...form} idPrefix={`service-${type.id}`} schema={extra} value={Object.fromEntries(type.more.map(key => [key, entry[key]]).filter(([, held]) => held !== undefined))}
        onChange={next => onChange({ ...Object.fromEntries(Object.entries(entry).filter(([key]) => !type.more.includes(key))), ...next })} />}
    </>
  );
}

const PROBES = [
  { id: 'http', label: 'URL answers', placeholder: 'http://127.0.0.1:{{.port}}/healthz' },
  { id: 'tcp', label: 'Port opens', placeholder: '127.0.0.1:{{.port}}' },
  { id: 'exec', label: 'Command passes', placeholder: 'curl -sf http://127.0.0.1:{{.port}}' },
];

function Ready({ value, onChange, readOnly }: { value: Values; onChange: (value: Values) => void; readOnly: boolean }) {
  const probe = PROBES.find(item => value[item.id] !== undefined) ?? PROBES[0]!;
  return (
    <Labelled label="Ready when" note="The next step waits for this.">
      <div className="flex flex-wrap items-center gap-2">
        <SegmentedControl aria-label="Ready when" size="sm" value={probe.id} options={PROBES.map(({ id, label }) => ({ id, label, disabled: readOnly }))} onChange={id => id !== probe.id && onChange({ [id]: PROBES.find(item => item.id === id)!.placeholder })} />
        <input aria-label={probe.label} className={`${INPUT} min-w-64 flex-1`} value={String(value[probe.id] ?? '')} placeholder={probe.placeholder} spellCheck={false} disabled={readOnly} onChange={event => onChange({ ...value, [probe.id]: event.target.value })} />
        {probe.id === 'http' && <input aria-label="Expected status" className={`${INPUT} w-20`} inputMode="numeric" value={String(value.status ?? '')} placeholder="200" disabled={readOnly} onChange={event => onChange({ ...value, status: Number.parseInt(event.target.value, 10) || undefined })} />}
      </div>
    </Labelled>
  );
}

function Files({ files, onChange, readOnly }: { files: Record<string, string>; onChange: (files: Record<string, string>) => void; readOnly: boolean }) {
  const [rows, setRows] = useRows<[string, string], Record<string, string>>({ value: files, read: value => Object.entries(value), write: next => Object.fromEntries(next.filter(([path]) => path !== '')), onChange });
  const set = (at: number, next: [string, string]) => setRows(rows.map((row, i) => (i === at ? next : row)));
  return (
    <div role="group" aria-label="Files" className="flex min-w-0 flex-col gap-2">
      <span className="text-sm">Files</span>
      {rows.map(([path, content], i) => (
        <div key={i} className="flex min-w-0 items-start gap-2">
          <input aria-label="File path" className={`${INPUT} w-52`} value={path} placeholder="src/main.go" spellCheck={false} disabled={readOnly} onChange={event => set(i, [event.target.value, content])} />
          <textarea aria-label={`Content of ${path}`} className={`${INPUT} h-auto flex-1 py-2`} rows={Math.min(10, content.split('\n').length)} value={content} placeholder="content" spellCheck={false} disabled={readOnly} onChange={event => set(i, [path, event.target.value])} />
          {!readOnly && <Button type="button" size="sm" variant="ghost" aria-label={`Remove ${path}`} title="Remove" onClick={() => setRows(rows.filter((_, at) => at !== i))}><UiTrash /></Button>}
        </div>
      ))}
      {!readOnly && <div><Button type="button" size="sm" variant="outline" onClick={() => setRows([...rows, ['', '']])}><UiAdd className="mr-1" />Add file</Button></div>}
    </div>
  );
}

function Labelled({ label, note, bad, children }: { label: string; note: React.ReactNode; bad?: boolean; children: React.ReactNode }) {
  return <div className="flex min-w-0 flex-col gap-1"><span className="text-sm">{label}</span>{children}<span className={bad ? 'text-xs text-destructive' : NOTE}>{note}</span></div>;
}
