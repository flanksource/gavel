import { useContext, useMemo, useRef, useState } from 'react';
import { Combobox, JsonSchemaForm, SegmentedControl, type FieldTypeProps, type JsonSchemaObject, type LookupFetcher } from '@flanksource/clicky-ui/components';
import { promptArgsSchema, replyFields } from '../fixtureEditors';
import { FixtureEditorContext, useLoaded } from './fixtureContext';

type Values = Record<string, unknown>;
type Named = { name: string; args?: Values };

const SOURCES = [
  { id: 'text', label: 'Write', title: 'Instructions written in the fixture' },
  { id: 'named', label: 'Library', title: 'A prompt of the repository’s .captain/prompts, your own, or gavel’s library' },
];

/** An ai step's prompt: written here, or picked from the library with the inputs its schema asks for. */
export function PromptField({ field, value, onChange, fieldId, readOnly, lookupFetcher }: FieldTypeProps & { lookupFetcher?: LookupFetcher }) {
  const { loadPrompts } = useContext(FixtureEditorContext);
  // Until a prompt is picked, the file keeps what it has.
  const [choosing, setChoosing] = useState(false);
  const named = value !== null && typeof value === 'object' ? value as Named : null;
  const { data: prompts, error } = useLoaded(named || choosing ? loadPrompts : undefined);
  const drafts = useRef(new Map<string, unknown>());
  const source = named || choosing ? 'named' : 'text';
  const setSource = (next: string) => {
    if (next === source) return;
    drafts.current.set(source, value);
    setChoosing(next === 'named');
    if (drafts.current.has(next)) onChange(drafts.current.get(next));
    else if (next === 'text' && named) onChange(undefined);
  };
  const picked = prompts?.find(prompt => prompt.name === named?.name);
  return (
    <div className="flex min-w-0 flex-col gap-2">
      <div className="flex min-w-0 flex-wrap items-center gap-2">
        <SegmentedControl aria-label="Prompt source" size="sm" value={source} options={SOURCES.map(item => ({ ...item, disabled: readOnly }))} onChange={setSource} />
        {source === 'named' && (
          <Combobox ariaLabel="Library prompt" className="min-w-48 flex-1" value={named?.name ?? ''} allowCustomValue disabled={readOnly} placeholder="Pick a prompt"
            options={(prompts ?? []).map(prompt => ({ value: prompt.name, label: prompt.title || prompt.name, ...(prompt.description ? { description: prompt.description } : {}) }))}
            onChange={name => { if (name) onChange({ name }); }} />
        )}
      </div>
      {source === 'text' && (
        <textarea id={fieldId} aria-label={field.label} rows={Math.min(16, Math.max(3, String(value ?? '').split('\n').length))} value={String(value ?? '')} disabled={readOnly}
          className="w-full resize-y rounded-md border border-input bg-background px-3 py-2 text-sm disabled:opacity-50" onChange={event => onChange(event.target.value || undefined)} />
      )}
      {error && <p role="alert" className="text-xs text-destructive">{error}</p>}
      {named?.name && prompts && !picked && <p role="alert" className="text-xs text-destructive">No prompt is called {named.name}.</p>}
      {named && picked && <PromptInputs key={picked.name} id={fieldId} input={picked.input_schema} output={picked.output_schema} args={named.args ?? {}} lookupFetcher={lookupFetcher}
        onChange={args => onChange(Object.keys(args).length > 0 ? { name: named.name, args } : { name: named.name })} />}
    </div>
  );
}

function PromptInputs({ id, input, output, args, onChange, lookupFetcher }: {
  id: string; input?: JsonSchemaObject; output?: JsonSchemaObject; args: Values; onChange: (args: Values) => void; lookupFetcher?: LookupFetcher | undefined;
}) {
  const schema = useMemo(() => (input ? promptArgsSchema(input) : null), [input]);
  const fields = replyFields(output);
  return (
    <div className="flex min-w-0 flex-col gap-2 border-l-2 border-border pl-3">
      {schema && Object.keys(schema.properties ?? {}).length > 0
        ? <JsonSchemaForm idPrefix={`${id}-args`} schema={schema} value={args} onChange={onChange} layout={{ mode: 'inline', help: 'hover' }} {...(lookupFetcher ? { lookupFetcher } : {})} />
        : <p className="text-xs text-muted-foreground">Takes no inputs.</p>}
      {fields.length > 0 && <p className="text-xs text-muted-foreground">CEL can read its reply as {fields.map((name, i) => <span key={name}>{i > 0 && ', '}<code>output.data.{name}</code></span>)}.</p>}
    </div>
  );
}
