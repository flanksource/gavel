import { useState } from 'react';
import type { FieldTypeProps } from '@flanksource/clicky-ui/components';
import { INPUT } from './FixtureEnv';

interface JsonTextProps {
  id: string;
  label: string;
  value: unknown;
  readOnly: boolean;
  onChange: (value: unknown) => void;
  /** Why a value will not do, or undefined. */
  check?: (value: unknown) => string | undefined;
}

const show = (value: unknown) => (value === undefined ? '' : JSON.stringify(value, null, 2));

/** Any value, as JSON. What does not parse is kept on screen and not written. */
export function JsonText({ id, label, value, readOnly, onChange, check }: JsonTextProps) {
  const [state, setState] = useState(() => ({ text: show(value), written: JSON.stringify(value), error: '' }));
  const current = JSON.stringify(value);
  let shown = state;
  if (current !== state.written) {
    shown = { text: show(value), written: current, error: '' };
    setState(shown);
  }
  const write = (text: string) => {
    let next: unknown;
    try {
      next = text.trim() === '' && !check ? undefined : JSON.parse(text);
    } catch (cause) {
      setState({ ...shown, text, error: cause instanceof Error ? cause.message : String(cause) });
      return;
    }
    const error = check?.(next) ?? '';
    setState({ text, written: error ? shown.written : JSON.stringify(next), error });
    if (!error) onChange(next);
  };
  return (
    <div className="flex min-w-0 flex-col gap-1">
      <textarea id={id} aria-label={label} className={`${INPUT} h-auto py-2`} rows={Math.min(24, shown.text.split('\n').length + 1)} value={shown.text} spellCheck={false} disabled={readOnly} aria-invalid={shown.error !== ''} onChange={event => write(event.target.value)} />
      {shown.error && <p role="alert" className="text-xs text-destructive">Not written until it is valid: {shown.error}</p>}
    </div>
  );
}

/** A value of any type: JSON, where {"$cel": "…"} computes it. */
export const DataField = ({ field, value, onChange, fieldId, readOnly }: FieldTypeProps) => <JsonText id={fieldId} label={field.label} value={value} readOnly={readOnly} onChange={onChange} />;
