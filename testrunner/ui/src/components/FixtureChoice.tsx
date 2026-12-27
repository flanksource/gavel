import { useMemo, useRef, useState } from 'react';
import { Button, JsonSchemaForm, SegmentedControl, type FieldTypeProps, type JsonSchemaObject, type JsonSchemaProperty, type LookupFetcher } from '@flanksource/clicky-ui/components';
import { UiChevronDown, UiChevronRight, UiClose } from '@flanksource/clicky-ui/icons';
import { choice, readChoice, writeChoice } from '../fixtureChoice';
import { CelTest } from './FixtureCel';
import { INPUT } from './FixtureEnv';

type Values = Record<string, unknown>;
const OBJECT = '{}';

/** The names a value can be as segments, with the rest of what it can set opened beside them. */
export function ChoiceField({ field, value, onChange, fieldId, readOnly, lookupFetcher }: FieldTypeProps & { lookupFetcher?: LookupFetcher | undefined }) {
  const spec = choice(field.schema);
  const { name, settings } = readChoice(spec, value);
  const [open, setOpen] = useState(Object.keys(settings).length > 0);
  const drafts = useRef<{ object?: Values }>({});
  const cel = spec.object.properties?.$cel !== undefined;
  const isObject = !spec.key && value !== null && typeof value === 'object';
  const pick = (next: string) => {
    if (next === OBJECT) onChange(drafts.current.object ?? (cel ? { $cel: '' } : {}));
    else if (spec.key) onChange(writeChoice(spec, next, settings));
    else {
      if (isObject) drafts.current.object = settings;
      onChange(next);
    }
  };
  const options = [...spec.options.map(id => ({ id, label: id })), ...(spec.key ? [] : [{ id: OBJECT, label: cel ? 'CEL' : 'Settings' }])];
  const count = Object.values(settings).filter(held => held !== undefined).length;
  return (
    <div className="flex min-w-0 flex-col gap-2">
      <div className="flex min-w-0 flex-wrap items-center gap-2">
        <SegmentedControl aria-label={field.label} size="sm" wrap value={isObject ? OBJECT : name ?? ''} options={options.map(option => ({ ...option, disabled: readOnly }))} onChange={pick} />
        {spec.key && (
          <Button type="button" size="sm" variant="ghost" aria-expanded={open} onClick={() => setOpen(!open)}>
            {open ? <UiChevronDown className="mr-1" /> : <UiChevronRight className="mr-1" />}Settings{!open && count > 0 && ` (${count})`}
          </Button>
        )}
        {isObject && cel && (
          <>
            <input id={fieldId} aria-label={`${field.label} CEL`} className={`${INPUT} flex-1`} value={String(settings.$cel ?? '')} spellCheck={false} disabled={readOnly} onChange={event => onChange({ $cel: event.target.value })} />
            <CelTest value={String(settings.$cel ?? '')} onChange={next => onChange({ $cel: next })} title={field.label} before disabled={readOnly} />
          </>
        )}
        {value !== undefined && !field.required && !readOnly && (
          <Button type="button" size="sm" variant="ghost" aria-label={`Clear ${field.label}`} title="Clear" onClick={() => { setOpen(false); onChange(undefined); }}><UiClose /></Button>
        )}
      </div>
      {!cel && (spec.key ? open : isObject) && (
        <Settings id={fieldId} spec={spec.object} value={settings} readOnly={readOnly} lookupFetcher={lookupFetcher}
          onChange={next => onChange(spec.key ? writeChoice(spec, name, next) : next)} />
      )}
    </div>
  );
}

const capital = (text: string) => text.charAt(0).toUpperCase() + text.slice(1);

/** The names of an optional enum as segments, after one that leaves it out. */
export function SegmentsField({ field, value, onChange, readOnly }: FieldTypeProps) {
  const options = ['', ...(field.schema.enum ?? []).map(String)].map(id => ({ id, label: id === '' ? 'Automatic' : capital(id), disabled: readOnly }));
  return <div><SegmentedControl aria-label={field.label} size="sm" wrap value={String(value ?? '')} options={options} onChange={next => onChange(next === '' ? undefined : next)} /></div>;
}

function Settings({ id, spec, value, onChange, readOnly, lookupFetcher }: {
  id: string; spec: JsonSchemaProperty; value: Values; onChange: (value: Values) => void; readOnly: boolean; lookupFetcher?: LookupFetcher | undefined;
}) {
  const schema = useMemo<JsonSchemaObject>(() => ({ ...spec, type: 'object', title: '', description: '' }), [spec]);
  return (
    <div className="min-w-0 border-l-2 border-border pl-3">
      <JsonSchemaForm idPrefix={`${id}-settings`} schema={schema} value={value} onChange={onChange} readOnly={readOnly} layout={{ mode: 'inline', help: 'hover' }} {...(lookupFetcher ? { lookupFetcher } : {})} />
    </div>
  );
}
