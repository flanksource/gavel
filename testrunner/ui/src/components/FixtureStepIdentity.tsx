import { useEffect, useRef, useState } from 'react';
import { Combobox, type JsonSchemaObject } from '@flanksource/clicky-ui/components';
import { Icon } from '@flanksource/clicky-ui/data';

/** The kinds a step can be, as a searchable list. */
export function KindPicker({ kinds, kind, onChange, className = 'max-w-sm' }: { kinds: Map<string, JsonSchemaObject>; kind: string; onChange: (kind: string) => void; className?: string }) {
  return (
    <Combobox ariaLabel="Step kind" value={kind} required allowCustomValue={false} className={className}
      options={[...kinds].map(([value, item]) => ({
        value, label: value,
        ...(typeof item['x-icon'] === 'string' ? { icon: item['x-icon'] } : {}),
        ...(item.description ? { description: item.description } : {}),
      }))}
      onChange={next => next && onChange(next)} />
  );
}

const CRUMB = 'inline-flex h-8 min-w-0 items-center gap-1 rounded-md px-2 text-sm hover:bg-muted focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring';

/** A step's kind, id and name as breadcrumbs, each edited in place when clicked. */
export function StepCrumbs({ kinds, kind, step, onKind, onField }: {
  kinds: Map<string, JsonSchemaObject>;
  kind: string;
  step: Record<string, unknown>;
  onKind: (kind: string) => void;
  onField: (key: 'id' | 'name', value: string) => void;
}) {
  const slash = <span aria-hidden className="text-muted-foreground">/</span>;
  return (
    <div className="flex min-w-0 flex-wrap items-center gap-1">
      <KindCrumb kinds={kinds} kind={kind} onChange={onKind} />
      {slash}
      <TextCrumb label="id" value={String(step.id ?? '')} mono onChange={value => onField('id', value)} />
      {slash}
      <TextCrumb label="name" value={String(step.name ?? '')} onChange={value => onField('name', value)} />
    </div>
  );
}

function KindCrumb({ kinds, kind, onChange }: { kinds: Map<string, JsonSchemaObject>; kind: string; onChange: (kind: string) => void }) {
  const [editing, setEditing] = useState(false);
  const box = useRef<HTMLDivElement>(null);
  useEffect(() => { if (editing) box.current?.querySelector('input')?.focus(); }, [editing]);
  const icon = kinds.get(kind)?.['x-icon'];
  if (!editing) {
    return (
      <button type="button" className={CRUMB} aria-label={`Step kind: ${kind}`} title="Change the kind" onClick={() => setEditing(true)}>
        {typeof icon === 'string' && <Icon name={icon} />}{kind}
      </button>
    );
  }
  return (
    <div ref={box} className="w-52" onKeyDown={event => { if (event.key === 'Escape') setEditing(false); }}
      onBlur={event => { if (!event.currentTarget.contains(event.relatedTarget)) setEditing(false); }}>
      <KindPicker kinds={kinds} kind={kind} className="w-full" onChange={next => { setEditing(false); onChange(next); }} />
    </div>
  );
}

function TextCrumb({ label, value, onChange, mono = false }: { label: string; value: string; onChange: (value: string) => void; mono?: boolean }) {
  const [draft, setDraft] = useState<string | null>(null);
  const font = mono ? 'font-mono' : 'font-semibold';
  if (draft === null) {
    return (
      <button type="button" className={`${CRUMB} ${value ? font : 'text-muted-foreground'}`} aria-label={`Step ${label}: ${value || 'none'}`} title={`Edit the ${label}`} onClick={() => setDraft(value)}>
        <span className="truncate">{value || `Add ${label}`}</span>
      </button>
    );
  }
  const commit = () => {
    setDraft(null);
    if (draft.trim() !== value) onChange(draft.trim());
  };
  return (
    <input autoFocus aria-label={`Step ${label}`} className={`h-8 min-w-24 rounded-md border border-input bg-background px-2 text-sm ${font}`} size={Math.max(12, draft.length + 1)}
      value={draft} spellCheck={false} onFocus={event => event.target.select()} onChange={event => setDraft(event.target.value)} onBlur={commit}
      onKeyDown={event => { if (event.key === 'Enter') commit(); else if (event.key === 'Escape') setDraft(null); }} />
  );
}
