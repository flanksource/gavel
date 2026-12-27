import type { DocumentFormProps } from '@flanksource/clicky-ui/monaco';

// structuredForm stands in for clicky-ui's DocumentForm in the editor's specs,
// whose module loads Monaco: it hands a JSON document's value to the host's Form.
export function structuredForm({ value, onChange, schema, Form }: DocumentFormProps) {
  if (!Form) throw new Error('the fixture editor renders its own Form');
  return <Form schema={schema} value={JSON.parse(value) as Record<string, unknown>} onChange={next => onChange(JSON.stringify(next))} />;
}
