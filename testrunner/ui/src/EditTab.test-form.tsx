import type { DocumentFormProps } from '@flanksource/clicky-ui/monaco';

// structuredForm stands in for clicky-ui's DocumentForm in the editor's specs,
// whose module loads Monaco: it hands a JSON document's value to the host's Form.
export function structuredForm({ value, onChange, schema, Form }: DocumentFormProps) {
  if (!Form) throw new Error('the fixture editor renders its own Form');
  let parsed: Record<string, unknown>;
  try { parsed = JSON.parse(value) as Record<string, unknown>; } catch { return <p>The text does not parse</p>; }
  return <Form schema={schema} value={parsed} onChange={next => onChange(JSON.stringify(next))} />;
}
