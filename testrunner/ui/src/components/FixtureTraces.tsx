import { useMemo, useState } from 'react';
import { Button, DropdownMenu, JsonSchemaForm, SegmentedControl, type JsonSchemaProperty } from '@flanksource/clicky-ui/components';
import { UiAdd, UiChevronDown, UiChevronRight, UiTrash } from '@flanksource/clicky-ui/icons';
import { formatTraces, parseTraces, traceKinds, type TraceEntry, type TraceKind } from '../fixtureTraces';

/** The traces a fixture or step records: each added from a menu, and opened onto its settings. */
export function FixtureTraces({ schema, value, onChange }: { schema: JsonSchemaProperty; value: unknown; onChange: (next: unknown) => void }) {
  const kinds = useMemo(() => traceKinds(schema), [schema]);
  const { mode, entries } = parseTraces(value);
  const [added, setAdded] = useState('');
  const write = (next: TraceEntry[]) => onChange(formatTraces(next, value));
  const add = (kind: string) => { setAdded(kind); write([...entries, { kind }]); };
  const left = kinds.filter(kind => !entries.some(entry => entry.kind === kind.kind));
  const items = [
    ...left.map(kind => ({ label: <MenuLabel title={kind.label} detail={kind.description} />, onSelect: () => add(kind.kind) })),
    ...(mode === 'default' ? [{ label: <MenuLabel title="Record nothing" detail="Whatever the file or the run asks for." />, onSelect: () => onChange([]) }] : []),
  ];
  return (
    <fieldset className="flex min-w-0 flex-col gap-2">
      <legend className="mb-1 text-sm font-medium">Record traces</legend>
      {mode === 'default' && <p className="text-xs text-muted-foreground">Records what the file asks for, or else the run’s --traces.</p>}
      {mode === 'none' && (
        <div className="flex items-center gap-2 text-xs text-muted-foreground">
          Records nothing, whatever the file or the run asks for.
          <Button type="button" size="sm" variant="ghost" onClick={() => onChange(undefined)}>Undo</Button>
        </div>
      )}
      {entries.length > 0 && (
        <ul className="divide-y divide-border rounded-md border border-border">
          {entries.map((entry, i) => (
            <TraceRow key={entry.kind} kind={kinds.find(kind => kind.kind === entry.kind) ?? { kind: entry.kind, label: entry.kind, description: '', scopes: [], params: null }} entry={entry} opened={entry.kind === added}
              onChange={next => write(entries.map((other, at) => (at === i ? next : other)))} onRemove={() => write(entries.filter((_, at) => at !== i))} />
          ))}
        </ul>
      )}
      {items.length > 0 && <div><DropdownMenu label="Add trace" align="left" icon={UiAdd} size="sm" variant="outline" items={items} /></div>}
    </fieldset>
  );
}

function MenuLabel({ title, detail }: { title: string; detail: string }) {
  return <span className="flex max-w-96 flex-col whitespace-normal text-left"><span>{title}</span>{detail && <span className="text-xs text-muted-foreground">{detail}</span>}</span>;
}

const SCOPES = [
  { id: 'test', label: 'This step', title: 'A capture of its own' },
  { id: 'file', label: 'File', title: 'One capture the file’s steps share' },
  { id: 'run', label: 'Run', title: 'One capture the whole run shares' },
];
const INPUT = 'w-full rounded-md border border-input bg-background px-3 py-1.5 font-mono text-sm';

function TraceRow({ kind, entry, opened, onChange, onRemove }: { kind: TraceKind; entry: TraceEntry; opened: boolean; onChange: (next: TraceEntry) => void; onRemove: () => void }) {
  const [open, setOpen] = useState(opened || [entry.params, entry.scope, entry.require].some(setting => setting !== undefined));
  return (
    <li className="flex min-w-0 flex-col gap-2 px-3 py-2">
      <div className="flex min-w-0 items-start gap-2">
        <button type="button" className="flex min-w-0 flex-1 items-start gap-2 text-left" aria-expanded={open} onClick={() => setOpen(!open)}>
          {open ? <UiChevronDown className="mt-1 shrink-0" /> : <UiChevronRight className="mt-1 shrink-0" />}
          <span className="min-w-0">
            <span className="text-sm font-medium">{kind.label}</span>
            {kind.label !== kind.kind && <code className="ml-2 text-xs text-muted-foreground">{kind.kind}</code>}
            {kind.description && <span className="block text-xs text-muted-foreground">{kind.description}</span>}
          </span>
        </button>
        <Button type="button" size="sm" variant="ghost" aria-label={`Remove ${kind.label}`} title="Remove" onClick={onRemove}><UiTrash /></Button>
      </div>
      {open && (
        <div className="flex min-w-0 flex-col gap-3 pl-6">
          <label className="flex flex-col gap-1 text-sm">
            Must hold
            <input className={INPUT} value={entry.require ?? ''} placeholder="count > 0" spellCheck={false} onChange={event => onChange({ ...entry, require: event.target.value })} />
            <span className="text-xs text-muted-foreground">CEL over what was recorded; false fails the step.</span>
          </label>
          {kind.scopes.length > 1 && <div className="flex flex-col gap-1 text-sm">
            Shared with
            <div><SegmentedControl aria-label={`${kind.label} scope`} size="sm" value={entry.scope ?? 'test'} options={SCOPES.filter(scope => kind.scopes.includes(scope.id))} onChange={scope => onChange({ ...entry, scope: scope === 'test' ? '' : scope })} /></div>
          </div>}
          {kind.params && (
            <JsonSchemaForm idPrefix={`trace-${kind.kind}`} schema={kind.params} value={entry.params ?? {}} onChange={params => onChange({ ...entry, params })}
              layout={{ mode: 'inline', help: 'hover', valueMaxWidth: '1200px' }} />
          )}
        </div>
      )}
    </li>
  );
}
