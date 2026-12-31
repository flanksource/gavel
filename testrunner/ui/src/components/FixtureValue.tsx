import { useRef } from 'react';
import { SegmentedControl, type FieldTypeProps } from '@flanksource/clicky-ui/components';
import { valueMode, valueModes, type ValueMode } from '../fixtureValue';
import { CelTest } from './FixtureCel';

const MODES: Record<ValueMode, { label: string; title: string; placeholder: string }> = {
  text: { label: 'Text', title: 'Used as written; $VAR and {{ }} are filled in', placeholder: '' },
  cel: { label: 'CEL', title: 'Computed by a CEL expression', placeholder: 'build.stdout' },
  file: { label: 'File', title: 'Read from a file', placeholder: 'testdata/input.json' },
};
const FORMATS = ['text', 'json', 'yaml'];
const CONTROL = 'h-9 rounded-md border border-input bg-background px-3 text-sm disabled:opacity-50';

/** Picks how a value is given and edits it, on one row. */
export function FixtureValue({ field, value, onChange, fieldId, readOnly, ctx }: FieldTypeProps) {
  const drafts = useRef(new Map<ValueMode, unknown>());
  const mode = valueMode(value);
  const source = (value ?? {}) as { $cel?: string; $file?: string; format?: string };
  // An item keeps its place in a list when emptied; a field is left out.
  const inList = /[/.[]\d+\]?$/.test(String(ctx.instancePath));
  const empty = inList || field.required ? '' : undefined;
  const text = mode === 'text' ? String(value ?? '') : (mode === 'cel' ? source.$cel : source.$file) ?? '';

  const write = (next: string) => {
    if (mode === 'text') onChange(next === '' ? empty : next);
    else onChange(mode === 'cel' ? { $cel: next } : { ...source, $file: next });
  };
  const setMode = (next: ValueMode) => {
    if (next === mode) return;
    drafts.current.set(mode, value);
    onChange(drafts.current.has(next) ? drafts.current.get(next) : next === 'text' ? empty : next === 'cel' ? { $cel: '' } : { $file: '' });
  };
  const setFormat = (format: string) => onChange(format ? { $file: text, format } : { $file: text });

  return (
    <div className="flex min-w-0 flex-wrap items-center gap-2">
      <SegmentedControl aria-label={`${field.label} source`} size="sm" value={mode} onChange={setMode}
        options={valueModes(field.schema).map(id => ({ id, label: MODES[id].label, title: MODES[id].title, disabled: readOnly }))} />
      <input id={fieldId} className={`${CONTROL} min-w-32 flex-1 ${mode === 'text' ? '' : 'font-mono'}`} value={text} placeholder={MODES[mode].placeholder}
        disabled={readOnly} spellCheck={false} onChange={event => write(event.target.value)} />
      {mode === 'cel' && <CelTest value={text} onChange={write} title={field.label} before disabled={readOnly} />}
      {mode === 'file' && (
        <select aria-label="File format" className={CONTROL} value={source.format ?? ''} disabled={readOnly} onChange={event => setFormat(event.target.value)}>
          <option value="">Default format</option>
          {FORMATS.map(format => <option key={format}>{format}</option>)}
        </select>
      )}
    </div>
  );
}
