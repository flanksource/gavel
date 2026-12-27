import { useContext, useMemo, useState } from 'react';
import { Combobox, JsonSchemaForm, type ComboboxOption, type FieldTypeProps, type FormExtension } from '@flanksource/clicky-ui/components';
import { promptArgsSchema } from '../fixtureEditors';
import { PICKERS, needsOf, type PickerOption } from '../fixturePickers';
import { INPUT } from './FixtureEnv';
import { JsonText } from './FixtureJson';
import { DocumentContext, FixtureEditorContext, StepContext, useLoaded } from './fixtureContext';

const EMPTY: Record<string, string> = {
  packages: 'no tests were found in this repository',
  tests: 'no tests were found under these paths',
  agents: 'no agent is connected',
  'build-tags': 'the tests under these paths need no build tag',
  steps: 'no step of this file has an id',
  'hook-names': 'this file declares no hook',
};

/** A field's options, asked for once it is first used and again when what they depend on changes. */
function useOptions(source: string, wanted: boolean, local?: (document: Record<string, unknown>) => PickerOption[]): { options: PickerOption[]; loading: boolean; error?: string | undefined } {
  const { loadOptions } = useContext(FixtureEditorContext);
  const { step, kind } = useContext(StepContext);
  const document = useContext(DocumentContext);
  const needs = JSON.stringify(needsOf({ source, step, kind, document }));
  const load = useMemo(() => (wanted && loadOptions && !local ? () => loadOptions({ field: source, ...JSON.parse(needs) as { step: Record<string, unknown>; env: Record<string, string> } }) : undefined), [wanted, loadOptions, local, source, needs]);
  const { data: loaded, error } = useLoaded(load);
  const data = local ? local(document) : loaded;
  return { options: data ?? [], loading: load !== undefined && !data && !error, error: error ?? (data?.length === 0 ? EMPTY[source] ?? 'none found' : undefined) };
}

const shown = (option: PickerOption): ComboboxOption => ({
  value: option.value, label: option.label,
  ...(option.description ? { description: option.description } : {}),
  ...(option.tree ? { treePath: option.tree } : {}),
});

/** A field whose values the server can list: picked, or typed. */
export function PickerField({ field, value, onChange, fieldId, readOnly }: FieldTypeProps) {
  const { source, hint, options: local } = PICKERS[String(field.schema['x-picker'])]!;
  const [used, setUsed] = useState(false);
  const { options, loading, error } = useOptions(source, used, local);
  const base = { id: fieldId, ariaLabel: field.label, options: options.map(shown), loading, disabled: readOnly, placeholder: hint, ...(error ? { footer: <span className="block px-3 py-2 text-xs text-muted-foreground">Nothing to pick from: {error}</span> } : {}) };
  const write = (next: string) => onChange(next === '' && !field.required ? undefined : next);
  return (
    <div className="flex min-w-0 flex-col gap-1" onFocusCapture={() => setUsed(true)}>
      {source === 'tests' ? (
        <div className="flex min-w-0 flex-wrap gap-2">
          <input id={fieldId} aria-label={field.label} className={`${INPUT} min-w-48 flex-1`} value={String(value ?? '')} placeholder="^TestName$" spellCheck={false} disabled={readOnly} onChange={event => write(event.target.value)} />
          <Combobox {...base} id={`${fieldId}-pick`} ariaLabel="Add a test" className="w-72" value="" allowCustomValue={false} onChange={test => test && write(value ? `${String(value)}|${test}` : test)} />
        </div>
      ) : field.schema.type === 'array' ? (
        <Combobox {...base} multiple variant="tags" inputPlaceholder={hint} value={Array.isArray(value) ? value.map(String) : []} onChange={next => onChange(next.length > 0 ? next : undefined)} />
      ) : <Combobox {...base} value={String(value ?? '')} onChange={write} />}
    </div>
  );
}

/** The params of a Telltale operation, as the form its agent describes, or as JSON without one. */
export function OperationParams({ field, value, onChange, fieldId, readOnly, extensions }: FieldTypeProps & { extensions: FormExtension[] }) {
  const { step } = useContext(StepContext);
  const { options } = useOptions('operations', typeof step.operation === 'string');
  const described = options.find(option => option.value === step.operation)?.schema;
  const schema = useMemo(() => described && promptArgsSchema(described), [described]);
  if (!schema) return <JsonText id={fieldId} label={field.label} value={value} readOnly={readOnly} onChange={onChange} />;
  if (Object.keys(schema.properties ?? {}).length === 0 && value === undefined) return <p className="flex min-h-9 items-center text-xs text-muted-foreground">This operation takes none.</p>;
  return (
    <JsonSchemaForm idPrefix={`${fieldId}-params`} schema={schema} value={(value ?? {}) as Record<string, unknown>} readOnly={readOnly} extensions={extensions} layout={{ mode: 'inline', help: 'hover' }}
      onChange={next => onChange(Object.keys(next).length > 0 || field.required ? next : undefined)} />
  );
}
