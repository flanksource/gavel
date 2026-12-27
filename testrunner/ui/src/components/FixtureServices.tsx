import { useState } from 'react';
import { Button, type FieldTypeProps, type FormExtension, type JsonSchemaProperty } from '@flanksource/clicky-ui/components';
import { UiAdd, UiChevronDown, UiChevronRight, UiTrash } from '@flanksource/clicky-ui/icons';
import { readServices, serviceType, writeServices, type ServiceRow } from '../fixtureServices';
import { catalogEntry } from '../serviceCatalog';
import { useRows } from './FixtureEnv';
import { ServiceName, ServiceSettings } from './FixtureServiceSettings';
import { ServiceIcon, ServiceWizard } from './FixtureServiceWizard';

type Values = Record<string, unknown>;
const NOTE = 'text-xs text-muted-foreground';

/** The services a step starts: each added by what it is, then asked for what that needs. */
export function ServicesField({ field, value, onChange, readOnly, extensions }: FieldTypeProps & { extensions: FormExtension[] }) {
  const entrySchema = field.schema['x-service'] as JsonSchemaProperty;
  const asList = Array.isArray(value);
  const [rows, setRows] = useRows<ServiceRow, unknown>({ value, read: readServices, write: next => writeServices(next, asList), onChange });
  const [open, setOpen] = useState(rows.length === 1 ? 0 : -1);
  const [adding, setAdding] = useState(false);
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
          <Button type="button" size="sm" variant="outline" aria-haspopup="dialog" onClick={() => setAdding(true)}><UiAdd className="mr-1" />Add service</Button>
          {adding && <ServiceWizard schema={entrySchema} others={rows.map(row => row.name)} extensions={extensions} onClose={() => setAdding(false)} onAdd={row => { setOpen(rows.length); setRows([...rows, row]); }} />}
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
  const what = typeof row.entry.deps === 'string' && row.entry.deps ? catalogEntry(row.entry.deps).label : type?.label ?? 'Unknown service';
  const set = (entry: Values) => onChange({ ...row, entry: Object.fromEntries(Object.entries(entry).filter(([, held]) => held !== undefined)) });
  return (
    <li className="flex min-w-0 flex-col gap-3 px-3 py-2">
      <div className="flex min-w-0 items-center gap-2">
        <button type="button" className="flex min-w-0 flex-1 items-center gap-2 text-left text-sm" aria-expanded={open} onClick={onOpen}>
          {open ? <UiChevronDown /> : <UiChevronRight />}<ServiceIcon row={row} /><span className="font-medium">{row.name || 'Unnamed'}</span><span className={NOTE}>{what}</span>
        </button>
        {!readOnly && <Button type="button" size="sm" variant="ghost" aria-label={`Remove ${row.name}`} title="Remove" onClick={onRemove}><UiTrash /></Button>}
      </div>
      {open && (
        <div className="flex min-w-0 flex-col gap-3 pl-6">
          <ServiceName row={row} others={others} readOnly={readOnly} onChange={onChange} />
          {type ? <ServiceSettings type={type} entry={row.entry} schema={schema} readOnly={readOnly} extensions={extensions} onChange={set} />
            : <p role="alert" className="text-xs text-destructive">This service has no type. Remove it and add it again, or edit it in Source.</p>}
        </div>
      )}
    </li>
  );
}
