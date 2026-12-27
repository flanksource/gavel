import { useState } from 'react';
import { SegmentedControl, Slider, type FieldTypeProps } from '@flanksource/clicky-ui/components';
import { AGO_UNITS, parseNumber, readAgo, writeAgo, type NumberRange } from '../fixtureNumbers';
import { DEFAULT_KEY } from '../schemaDefaults';
import { INPUT } from './FixtureEnv';
import { PickerField } from './FixturePicker';

/** A number on a slider, or typed when it is outside the slider's range. Emptied, the file leaves it out. */
export function RangeField({ field, value, onChange, fieldId, readOnly }: FieldTypeProps) {
  const { min, max, step, unit } = field.schema['x-range'] as NumberRange;
  const fallback = field.schema[DEFAULT_KEY];
  const [draft, setDraft] = useState<string>();
  const shown = Number(value ?? fallback ?? min);
  const type = (text: string) => {
    setDraft(text);
    if (text.trim() === '') onChange(undefined);
    else {
      const next = parseNumber(text, field.schema);
      if (next !== undefined) onChange(next);
    }
  };
  const bad = draft !== undefined && draft.trim() !== '' && parseNumber(draft, field.schema) === undefined;
  return (
    <div className="flex min-h-9 min-w-0 items-center gap-3">
      <fieldset disabled={readOnly} className={`min-w-0 max-w-sm flex-1 ${value === undefined ? 'opacity-60' : ''}`}>
        <Slider ariaLabel={`${field.label} slider`} min={min} max={max} step={step} value={Math.min(max, Math.max(min, Number.isFinite(shown) ? shown : min))} onChange={next => { setDraft(undefined); onChange(next); }} />
      </fieldset>
      <input id={fieldId} aria-label={field.label} aria-invalid={bad} inputMode="decimal" className={`${INPUT} w-24 ${bad ? 'border-destructive' : ''}`} value={draft ?? String(value ?? '')} placeholder={String(fallback ?? 'Not set')} disabled={readOnly}
        onChange={event => type(event.target.value)} onBlur={() => setDraft(undefined)} />
      {unit && <span className="text-xs text-muted-foreground">{unit}</span>}
    </div>
  );
}

const SINCE = [{ id: 'ref', label: 'Git ref' }, { id: 'ago', label: 'Time ago' }] as const;

/** Where changes are counted from: a ref, or what HEAD was some time ago. */
export function SinceField(props: FieldTypeProps) {
  const { value, onChange, readOnly, field } = props;
  const ago = readAgo(value);
  const [mode, setMode] = useState<'ref' | 'ago'>(ago ? 'ago' : 'ref');
  const shown = value === undefined ? mode : ago ? 'ago' : 'ref';
  const { count, unit } = ago ?? { count: 1, unit: 'day' as const };
  const pick = (next: 'ref' | 'ago') => {
    if (next === shown) return;
    setMode(next);
    onChange(next === 'ago' ? writeAgo({ count: 1, unit: 'day' }) : undefined);
  };
  return (
    <div className="flex min-w-0 flex-wrap items-center gap-2">
      <SegmentedControl aria-label={`${field.label} source`} size="sm" value={shown} options={SINCE.map(option => ({ ...option, disabled: readOnly }))} onChange={pick} />
      {shown === 'ref' ? <div className="min-w-48 flex-1"><PickerField {...props} /></div> : (
        <>
          <input aria-label="How long ago" type="number" min={1} className={`${INPUT} w-20`} value={count} disabled={readOnly} onChange={event => { const next = Number.parseInt(event.target.value, 10); if (next > 0) onChange(writeAgo({ count: next, unit })); }} />
          <SegmentedControl aria-label="Unit" size="sm" value={unit} options={AGO_UNITS.map(id => ({ id, label: `${id}s`, disabled: readOnly }))} onChange={next => onChange(writeAgo({ count, unit: next }))} />
          <span className="text-xs text-muted-foreground">Read from this clone’s own git history of HEAD, so a fresh CI clone has none to go back to.</span>
        </>
      )}
    </div>
  );
}
