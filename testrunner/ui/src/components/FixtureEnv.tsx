import { useState, type ReactNode } from 'react';
import { Button, SecretKeySelector, type FieldTypeProps, type SecretKeyValue, type SecretValueSource } from '@flanksource/clicky-ui/components';
import { UiAdd, UiTrash } from '@flanksource/clicky-ui/icons';

type Values = Record<string, unknown>;
type Row<T> = { name: string; value: T };

export const INPUT = 'h-9 min-w-0 rounded-md border border-input bg-background px-3 font-mono text-sm disabled:opacity-50';

/**
 * Rows kept on screen while a name is empty or repeated, which the value they
 * are written to cannot hold. They are read again when it changes elsewhere.
 */
export function useRows<R, V>({ value, read, write, onChange }: { value: V; read: (value: V) => R[]; write: (rows: R[]) => V; onChange: (value: V) => void }) {
  const [state, setState] = useState(() => ({ rows: read(value), written: JSON.stringify(value) }));
  const current = JSON.stringify(value);
  let rows = state.rows;
  if (current !== state.written) {
    rows = read(value);
    setState({ rows, written: current });
  }
  const setRows = (next: R[]) => {
    const written = write(next);
    setState({ rows: next, written: JSON.stringify(written) });
    onChange(written);
  };
  return [rows, setRows] as const;
}

/** Named rows, each with a value of its own, that can be added and removed. */
export function NamedRows<T>({ rows, onChange, label, noun, empty, readOnly, children }: {
  rows: Row<T>[];
  onChange: (rows: Row<T>[]) => void;
  label: string;
  noun: string;
  empty: T;
  readOnly: boolean;
  children: (value: T, onChange: (value: T) => void, name: string) => ReactNode;
}) {
  const set = (at: number, next: Partial<Row<T>>) => onChange(rows.map((row, i) => (i === at ? { ...row, ...next } : row)));
  return (
    <div role="group" aria-label={label} className="flex min-w-0 flex-col gap-2">
      {rows.map((row, i) => {
        const repeated = row.name !== '' && rows.findIndex(other => other.name === row.name) !== i;
        return (
          <div key={i} className="flex min-w-0 flex-wrap items-start gap-2">
            <input aria-label={`${noun} name`} className={`${INPUT} w-52 ${repeated ? 'border-destructive' : ''}`} value={row.name} placeholder="NAME" spellCheck={false} disabled={readOnly}
              aria-invalid={repeated} title={repeated ? `${row.name} is already set above` : undefined} onChange={event => set(i, { name: event.target.value.trim() })} />
            <div className="min-w-48 flex-1">{children(row.value, value => set(i, { value }), row.name)}</div>
            {!readOnly && (
              <Button type="button" size="sm" variant="ghost" aria-label={`Remove ${row.name || noun}`} title="Remove" onClick={() => onChange(rows.filter((_, at) => at !== i))}><UiTrash /></Button>
            )}
          </div>
        );
      })}
      {!readOnly && (
        <div><Button type="button" size="sm" variant="outline" onClick={() => onChange([...rows, { name: '', value: empty }])}><UiAdd className="mr-1" />Add {noun}</Button></div>
      )}
    </div>
  );
}

const readMap = (value: unknown): Row<unknown>[] => Object.entries((value ?? {}) as Values).map(([name, held]) => ({ name, value: held }));
const writeMap = (rows: Row<unknown>[]): unknown => {
  const named = rows.filter((row, i) => row.name !== '' && rows.findIndex(other => other.name === row.name) === i);
  return named.length > 0 ? Object.fromEntries(named.map(row => [row.name, row.value])) : undefined;
};

/** Names given as text, such as a step’s exports. */
export function TextMapField({ field, value, onChange, readOnly }: FieldTypeProps) {
  const [rows, setRows] = useRows<Row<unknown>, unknown>({ value, read: readMap, write: writeMap, onChange });
  return (
    <NamedRows rows={rows} onChange={setRows} label={field.label} noun="variable" empty="" readOnly={readOnly}>
      {(held, set, name) => (
        <input aria-label={`${name || 'variable'} value`} className={`${INPUT} w-full`} value={String(held ?? '')} spellCheck={false} disabled={readOnly}
          placeholder="text, $VAR or {{.step.stdout}}" onChange={event => set(event.target.value)} />
      )}
    </NamedRows>
  );
}

const SOURCES: SecretValueSource[] = ['value', 'secret', 'configmap', 'onepassword', 'helm', 'serviceaccount'];
const REFS = { secret: 'secretKeyRef', configmap: 'configMapKeyRef', helm: 'helmRef' } as const;

/** Reads a variable's value or `valueFrom` as the source picker's value. */
export function envSource(entry: Values): SecretKeyValue | undefined {
  const from = (entry.valueFrom ?? {}) as Values;
  for (const [kind, ref] of Object.entries(REFS)) {
    const held = from[ref] as { name?: string; key?: string } | undefined;
    if (held) return { kind: kind as keyof typeof REFS, name: held.name ?? '', key: held.key ?? '' };
  }
  if (typeof from.serviceAccount === 'string') return { kind: 'serviceaccount', name: from.serviceAccount };
  if (typeof from.onePassword === 'string') return { kind: 'onepassword', ref: from.onePassword };
  return { kind: 'value', value: String(entry.value ?? '') };
}

/** Writes the picker's value as the `value` or `valueFrom` of a variable. */
export function fromEnvSource(source: SecretKeyValue | undefined): Values {
  if (!source) return {};
  switch (source.kind) {
    case 'value': return { value: source.value };
    case 'serviceaccount': return { valueFrom: { serviceAccount: source.name } };
    case 'onepassword': return { valueFrom: { onePassword: source.ref } };
    default: {
      const { kind } = source;
      if (!('key' in source)) throw new Error(`a fixture variable cannot be read from ${kind}`);
      return { valueFrom: { [REFS[source.kind]]: { name: source.name, key: source.key } } };
    }
  }
}

const entryOf = (held: unknown): Values => (held !== null && typeof held === 'object' ? held as Values : { value: held });

/** Variables as a map, each given as text or read from elsewhere as a list's are. */
export function EnvField({ field, value, onChange, readOnly }: FieldTypeProps) {
  const [rows, setRows] = useRows<Row<unknown>, unknown>({ value, read: readMap, write: writeMap, onChange });
  return (
    <NamedRows rows={rows} onChange={setRows} label={field.label} noun="variable" empty="" readOnly={readOnly}>
      {(held, set) => <SecretKeySelector value={envSource(entryOf(held))} sources={SOURCES} onChange={next => {
        const entry = fromEnvSource(next);
        set(entry.valueFrom ? entry : entry.value ?? '');
      }} />}
    </NamedRows>
  );
}

const readVars = (value: unknown): Row<Values>[] => ((value ?? []) as Values[]).map(({ name, ...held }) => ({ name: String(name ?? ''), value: held }));
const writeVars = (rows: Row<Values>[]): unknown => (rows.length > 0 ? rows.map(row => ({ name: row.name, ...row.value })) : undefined);

/** Variables as a list, each given as text or read from a secret, config map, 1Password, Helm release or service account. */
export function EnvVarsField({ field, value, onChange, readOnly }: FieldTypeProps) {
  const [rows, setRows] = useRows<Row<Values>, unknown>({ value, read: readVars, write: writeVars, onChange });
  return (
    <NamedRows rows={rows} onChange={setRows} label={field.label} noun="variable" empty={{ value: '' }} readOnly={readOnly}>
      {(held, set) => <SecretKeySelector value={envSource(held)} onChange={next => set(fromEnvSource(next))} sources={SOURCES} />}
    </NamedRows>
  );
}
