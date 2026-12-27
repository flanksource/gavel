import { useMemo, useState } from 'react';
import { JsonSchemaForm, Switch, type FieldTypeProps, type FormExtension, type JsonSchemaObject } from '@flanksource/clicky-ui/components';
import { flagValue } from '../fixtureEditors';
import { INPUT } from './FixtureEnv';

const HINTS: Record<string, string> = {
  retry: 'Run it again when it fails',
  wait: 'Check it repeatedly until a condition holds',
  backoff: 'Wait longer before each try',
  defaults: 'Set timeouts and retries for every step',
  group: 'Schedule it together with other documents',
  runtime: 'Limit the time, memory and CPU of its processes',
  connection: 'Use a saved connection when there is one, and start this only when there is not',
  migrations: 'Run migrations on it before the steps that follow',
  'form.page': 'Show a TSX or MDX page of your own instead of these questions. It needs the UI.',
  'form.runtime': 'Render the form with something other than clicky-ui',
  readiness: 'Choose what makes it ready: checks, approvals, threads',
  pty: 'Run it in a terminal',
};

const PLACEHOLDERS: Record<string, string> = { page: 'pages/approve.tsx', runtime: 'facet' };

/** Settings most steps leave out, behind a switch. Off leaves them out of the file. */
export function SectionField({ field, value, onChange, fieldId, readOnly, extensions }: FieldTypeProps & { extensions: FormExtension[] }) {
  const [on, setOn] = useState(false);
  const shown = on || value !== undefined;
  const cel = (value as { $cel?: string } | undefined)?.$cel;
  const schema = useMemo<JsonSchemaObject>(() => ({ ...field.schema, type: 'object', title: '', description: '', format: '' }), [field.schema]);
  const set = (next: Record<string, unknown>) => {
    const held = Object.fromEntries(Object.entries(next).filter(([, item]) => item !== undefined));
    setOn(true);
    onChange(Object.keys(held).length > 0 ? held : undefined);
  };
  return (
    <div className="flex min-w-0 flex-col gap-2">
      <Hinted id={fieldId} label={field.label} hint={HINTS[field.key]} checked={shown} disabled={readOnly} onChange={next => { setOn(next); if (!next) onChange(undefined); }} />
      {shown && cel !== undefined && <input aria-label={`${field.label} expression`} className={INPUT} value={cel} spellCheck={false} disabled={readOnly} onChange={event => onChange({ $cel: event.target.value })} />}
      {shown && cel === undefined && (
        <div className="min-w-0 border-l-2 border-border pl-3">
          <JsonSchemaForm idPrefix={`${fieldId}-section`} schema={schema} value={(value ?? {}) as Record<string, unknown>} onChange={set} readOnly={readOnly} layout={{ mode: 'inline', help: 'hover' }} extensions={extensions} />
        </div>
      )}
    </div>
  );
}

/** A field with one value to set, as a switch. */
export function FlagField({ field, value, onChange, fieldId, readOnly }: FieldTypeProps) {
  const only = flagValue(field.schema)!;
  return <Hinted id={fieldId} label={field.label} hint={HINTS[only]} checked={value === only} disabled={readOnly} onChange={on => onChange(on ? only : undefined)} />;
}

/** A line of text most steps leave out, behind a switch. */
export function OptionalField({ field, value, onChange, fieldId, readOnly }: FieldTypeProps) {
  const [on, setOn] = useState(false);
  const shown = on || value !== undefined;
  return (
    <div className="flex min-w-0 flex-col gap-1">
      <Hinted id={fieldId} label={field.label} hint={HINTS[`form.${field.key}`]} checked={shown} disabled={readOnly} onChange={next => { setOn(next); if (!next) onChange(undefined); }} />
      {shown && <input aria-label={`${field.label} value`} className={INPUT} value={String(value ?? '')} placeholder={PLACEHOLDERS[field.key]} spellCheck={false} disabled={readOnly} onChange={event => { setOn(true); onChange(event.target.value || undefined); }} />}
    </div>
  );
}

export function Hinted({ id, label, hint, checked, disabled, onChange }: { id: string; label: string; hint?: string | undefined; checked: boolean; disabled: boolean; onChange: (on: boolean) => void }) {
  return (
    <div className="flex min-h-9 min-w-0 items-center gap-2">
      <Switch id={id} aria-label={label} checked={checked} disabled={disabled} onChange={onChange} />
      {hint && <span className="text-xs text-muted-foreground">{hint}</span>}
    </div>
  );
}
