import { useEffect, useRef, useState, type ClipboardEvent, type KeyboardEvent } from 'react';
import { Button, SegmentedControl, type FieldTypeProps } from '@flanksource/clicky-ui/components';
import { UiAdd, UiTrash } from '@flanksource/clicky-ui/icons';
import { pasteItems } from '../fixtureLists';
import { INPUT, useRows } from './FixtureEnv';

type ListProps = FieldTypeProps & { noun: string; placeholder: string; checklist?: boolean };

/** Lines of text, one to a row: Enter starts the next, Backspace removes an empty one, and a pasted list fills several. */
export function ListField({ field, value, onChange, fieldId, readOnly, noun, placeholder, checklist = false }: ListProps) {
  const read = (held: unknown) => (Array.isArray(held) ? held.map(String) : []);
  const write = (next: string[]) => { const kept = next.filter(item => item.trim() !== ''); return kept.length > 0 || field.required ? kept : undefined; };
  const [items, setItems] = useRows<string, unknown>({ value, read, write, onChange });
  const inputs = useRef<(HTMLInputElement | null)[]>([]);
  const [focus, setFocus] = useState(-1);
  useEffect(() => {
    if (focus < 0) return;
    inputs.current[focus]?.focus();
    setFocus(-1);
  }, [focus]);
  const insert = (at: number) => { setItems([...items.slice(0, at), '', ...items.slice(at)]); setFocus(at); };
  const remove = (at: number) => { setItems(items.filter((_, i) => i !== at)); setFocus(Math.max(0, at - 1)); };
  const onKeyDown = (event: KeyboardEvent<HTMLInputElement>, at: number) => {
    if (event.nativeEvent.isComposing) return;
    if (event.key === 'Enter') { event.preventDefault(); if (items[at]) insert(at + 1); }
    if (event.key === 'Backspace' && items[at] === '') { event.preventDefault(); remove(at); }
  };
  const onPaste = (event: ClipboardEvent<HTMLInputElement>, at: number) => {
    const { selectionStart, selectionEnd } = event.currentTarget;
    const next = pasteItems({ items, at, start: selectionStart ?? 0, end: selectionEnd ?? 0, text: event.clipboardData.getData('text') });
    if (!next) return;
    event.preventDefault();
    setItems(next);
    setFocus(at + next.length - items.length);
  };
  return (
    <div role="group" aria-label={field.label} className="flex min-w-0 flex-col gap-1.5">
      {items.map((item, i) => (
        <div key={i} className="flex min-w-0 items-center gap-2">
          {checklist && <span aria-hidden="true" className="size-4 shrink-0 rounded border border-input" />}
          <input ref={input => { inputs.current[i] = input; }} id={i === 0 ? fieldId : undefined} aria-label={`${noun} ${i + 1}`} className={`${INPUT} flex-1 ${checklist ? 'font-sans' : ''}`} value={item} placeholder={placeholder}
            spellCheck={checklist} disabled={readOnly} onChange={event => setItems(items.map((other, at) => (at === i ? event.target.value : other)))} onKeyDown={event => onKeyDown(event, i)} onPaste={event => onPaste(event, i)} />
          {!readOnly && <Button type="button" size="sm" variant="ghost" aria-label={`Remove ${noun} ${i + 1}`} title="Remove" onClick={() => remove(i)}><UiTrash /></Button>}
        </div>
      ))}
      {!readOnly && <div><Button type="button" size="sm" variant="outline" onClick={() => insert(items.length)}><UiAdd className="mr-1" />Add {noun}</Button></div>}
    </div>
  );
}

const VIEWS = [{ id: 'list', label: 'List' }, { id: 'script', label: 'Script' }] as const;

/** Commands run in order, as a row each or as one script of a command per line. */
export function CommandsField(props: FieldTypeProps) {
  const { field, value, onChange, fieldId, readOnly } = props;
  const [view, setView] = useState<'list' | 'script'>('list');
  const commands = Array.isArray(value) ? value.map(String) : [];
  const [script, setScript] = useState('');
  // A command that spans lines cannot be told from two.
  const spans = commands.some(command => command.includes('\n'));
  const pick = (next: 'list' | 'script') => { setScript(commands.join('\n')); setView(next); };
  return (
    <div className="flex min-w-0 flex-col gap-2">
      <div><SegmentedControl aria-label="Show commands as" size="sm" value={view} onChange={pick}
        options={VIEWS.map(option => ({ ...option, disabled: option.id === 'script' && spans, ...(option.id === 'script' && spans ? { title: 'A command here spans several lines' } : {}) }))} /></div>
      {view === 'list' ? <ListField {...props} noun="command" placeholder="open https://example.com" /> : (
        <textarea id={fieldId} aria-label={field.label} className={`${INPUT} h-auto py-2`} rows={Math.max(4, script.split('\n').length + 1)} value={script} placeholder={'open https://example.com\nsnapshot'} spellCheck={false} disabled={readOnly}
          onChange={event => { setScript(event.target.value); onChange(event.target.value.split('\n').map(line => line.trim()).filter(Boolean)); }} />
      )}
    </div>
  );
}

export const CriteriaField = (props: FieldTypeProps) => <ListField {...props} noun="criterion" placeholder="What must be true" checklist />;
