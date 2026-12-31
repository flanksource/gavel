import { useContext, useEffect, useMemo, useRef, useState } from 'react';
import { Button, Combobox, ExpressionInput, SegmentedControl, ValueSourceButton, type FieldOption, type FieldTypeProps, type LookupFetcher } from '@flanksource/clicky-ui/components';
import { UiAdd, UiTrash } from '@flanksource/clicky-ui/icons';
import { declaredConnections, formatConnection, parseConnection, type ConnectionUse } from '../fixtureEditors';
import { DocumentContext } from './fixtureContext';
import { CelTest } from './FixtureCel';
import { INPUT, NamedRows, useRows } from './FixtureEnv';

type Values = Record<string, unknown>;
let nextRowId = 0;
type ConnectionRowValue = ConnectionUse & { rowId: number };

const LOOKUP = { url: '/api/v1/connection', filter: 'connection', searchParam: '__lookup_q', multi: false };
const NAMING = [
  { id: 'plain', label: 'Connection' },
  { id: 'cel', label: 'CEL' },
];
const ACCESS = [
  { id: 'stored', label: 'Stored', title: 'The connection’s own credential' },
  { id: 'temporary', label: 'Temporary', title: 'A new, short-lived credential, if the connection’s type can make one' },
];
const MODES = [
  { id: 'direct', label: 'Given to the command', title: 'The command gets the credential itself' },
  { id: 'proxied', label: 'Held by a proxy', title: 'The command gets a placeholder and a proxy swaps the credential in; for https and Kubernetes connections' },
];
const FIELDS = ['url', 'username', 'password', 'certificate'].map(value => ({ value, label: value }));

// The connections of the run's server, which a fixture's own names come before.
function useConnectionOptions(lookupFetcher: LookupFetcher | undefined) {
  const declared = declaredConnections(useContext(DocumentContext)).join('\n');
  const [found, setFound] = useState<{ options: FieldOption[]; error: string }>({ options: [], error: '' });
  useEffect(() => {
    if (!lookupFetcher) return;
    let live = true;
    Promise.resolve(lookupFetcher({ descriptor: LOOKUP, query: '', rootValue: {} } as Parameters<LookupFetcher>[0])).then(
      options => { if (live) setFound({ options, error: '' }); },
      (cause: unknown) => { if (live) setFound({ options: [], error: cause instanceof Error ? cause.message : String(cause) }); },
    );
    return () => { live = false; };
  }, [lookupFetcher]);
  const options = useMemo(() => [
    ...declared.split('\n').filter(Boolean).map((value): FieldOption => ({ value, label: value, description: 'Declared by this fixture' })),
    ...found.options,
  ], [declared, found.options]);
  return { options, error: found.error };
}

/** The connections a step's commands are given: which, whose credential, and the variables it is read from. */
export function ConnectionsField({ field, value, onChange, readOnly, lookupFetcher }: FieldTypeProps & { lookupFetcher?: LookupFetcher }) {
  const { options, error } = useConnectionOptions(lookupFetcher);
  const [rows, setRows] = useRows<ConnectionRowValue, unknown>({
    value,
    read: held => (Array.isArray(held) ? held : []).map(entry => ({ ...parseConnection(entry), rowId: ++nextRowId })),
    write: next => {
      const named = next.filter(use => use.name !== '');
      return named.length > 0 ? named.map(formatConnection) : undefined;
    },
    onChange,
  });
  return (
    <div role="group" aria-label={field.label} className="flex min-w-0 flex-col gap-2">
      {rows.length > 0 && (
        <ul className="divide-y divide-border rounded-md border border-border">
          {rows.map(use => (
            <ConnectionRow key={use.rowId} use={use} options={options} readOnly={readOnly}
              onChange={next => setRows(rows.map(row => row === use ? { ...next, rowId: use.rowId } : row))} onRemove={() => setRows(rows.filter(row => row !== use))} />
          ))}
        </ul>
      )}
      {error && <p role="alert" className="text-xs text-destructive">Connections could not be listed, so type the name: {error}</p>}
      {!readOnly && (
        <div>
          <Button type="button" size="sm" variant="outline" onClick={() => setRows([...rows, { rowId: ++nextRowId, name: '', cel: false, settings: {} }])}><UiAdd className="mr-1" />Add connection</Button>
        </div>
      )}
    </div>
  );
}

function ConnectionRow({ use, options, readOnly, onChange, onRemove }: {
  use: ConnectionRowValue; options: FieldOption[]; readOnly: boolean; onChange: (next: ConnectionUse) => void; onRemove: () => void;
}) {
  const [open, setOpen] = useState(Object.keys(use.settings).length > 0);
  const [switched, setSwitched] = useState(false);
  // What the other way of naming it held, unless another connection has taken this row since.
  const held = useRef({ now: '', other: '' });
  const at = ({ cel, name }: Pick<ConnectionUse, 'cel' | 'name'>) => JSON.stringify([use.rowId, cel, name]);
  const other = () => (held.current.now === at(use) ? held.current.other : '');
  const name = (next: string) => {
    held.current = { now: at({ cel: use.cel, name: next }), other: other() };
    onChange({ ...use, name: next });
  };
  const pick = () => {
    const next = { cel: !use.cel, name: other() };
    held.current = { now: at(next), other: use.name };
    setSwitched(true);
    onChange({ ...use, ...next });
  };
  const source = <ValueSourceButton label="Connection" value={use.cel ? 'cel' : 'plain'} options={NAMING} disabled={readOnly} onPick={pick} takeFocus={() => { if (switched) setSwitched(false); return switched; }} />;
  return (
    <li className="flex min-w-0 flex-col gap-3 p-2">
      <div className="flex min-w-0 flex-wrap items-center gap-2">
        {use.cel ? (
          <ExpressionInput aria-label="Connection expression" className="min-w-48 flex-1" value={use.name} placeholder="params.db" readOnly={readOnly} onChange={name} prefix={source}
            suffix={<CelTest value={use.name} onChange={name} title="Connection" before disabled={readOnly} />} />
        ) : (
          <Combobox ariaLabel="Connection" className="min-w-48 flex-1" options={options} value={use.name} allowCustomValue disabled={readOnly} prefix={source}
            placeholder="Pick one, or type a name or params.<name>" onChange={next => name(next ?? '')} />
        )}
        <button type="button" className="shrink-0 text-xs text-primary hover:underline" aria-expanded={open} onClick={() => setOpen(shown => !shown)}>{open ? 'Hide settings' : 'Settings'}</button>
        {!readOnly && <Button type="button" size="sm" variant="ghost" aria-label={`Remove ${use.name || 'connection'}`} title="Remove" onClick={onRemove}><UiTrash /></Button>}
      </div>
      {open && <ConnectionSettings settings={use.settings} readOnly={readOnly} onChange={settings => onChange({ ...use, settings })} />}
    </li>
  );
}

function ConnectionSettings({ settings, readOnly, onChange }: { settings: Values; readOnly: boolean; onChange: (next: Values) => void }) {
  const set = (key: string, next: unknown) => onChange({ ...settings, [key]: next });
  const temporary = settings.access === 'temporary';
  const maps = (key: string) => ({
    value: settings[key],
    read: (held: unknown) => Object.entries((held ?? {}) as Values).map(([name, value]) => ({ name, value: String(value) })),
    write: (rows: { name: string; value: string }[]) => {
      const named = rows.filter(row => row.name !== '');
      return named.length > 0 ? Object.fromEntries(named.map(row => [row.name, row.value])) : undefined;
    },
    onChange: (next: unknown) => set(key, next),
  });
  const [env, setEnv] = useRows(maps('env'));
  const [scope, setScope] = useRows(maps('scope'));
  // A scope can hold lists, which only Source edits.
  const plainScope = Object.values((settings.scope ?? {}) as Values).every(value => typeof value === 'string');
  return (
    <div className="grid min-w-0 gap-x-3 gap-y-2 text-sm sm:grid-cols-[max-content_minmax(0,1fr)] sm:items-start">
      <span className="py-1">Credential</span>
      <div className="flex min-w-0 flex-wrap items-center gap-2">
        <SegmentedControl aria-label="Credential" size="sm" value={temporary ? 'temporary' : 'stored'} options={ACCESS.map(item => ({ ...item, disabled: readOnly }))}
          onChange={id => onChange(id === 'temporary' ? { ...settings, access: id } : { ...settings, access: undefined, ttl: undefined, scope: undefined })} />
        {temporary && <input aria-label="Lasts" className={`${INPUT} w-40`} value={String(settings.ttl ?? '')} placeholder="lasts, like 30m" disabled={readOnly} onChange={event => set('ttl', event.target.value)} />}
      </div>
      {temporary && plainScope && (
        <>
          <span className="py-1">Allowed to</span>
          <NamedRows rows={scope} onChange={setScope} label="Credential scope" noun="limit" empty="" readOnly={readOnly}>
            {(held, write) => <input aria-label="limit value" className={`${INPUT} w-full`} value={held} placeholder="as its type names it, like a role" disabled={readOnly} onChange={event => write(event.target.value)} />}
          </NamedRows>
        </>
      )}
      <span className="py-1">Who holds it</span>
      <div>
        <SegmentedControl aria-label="Who holds the credential" size="sm" wrap value={settings.mode === 'proxied' ? 'proxied' : 'direct'} options={MODES.map(item => ({ ...item, disabled: readOnly }))}
          onChange={id => set('mode', id === 'proxied' ? id : undefined)} />
      </div>
      <span className="py-1" title="In place of the variables the connection’s type sets by itself">Variables</span>
      <NamedRows rows={env} onChange={setEnv} label="Variables from the connection" noun="variable" empty="url" readOnly={readOnly}>
        {(held, write) => (
          <Combobox ariaLabel="Connection field" options={FIELDS} value={held} allowCustomValue disabled={readOnly} placeholder="url, password or properties.<name>" onChange={next => write(next ?? '')} />
        )}
      </NamedRows>
    </div>
  );
}
