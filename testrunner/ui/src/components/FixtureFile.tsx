import { InputField, type FieldTypeProps, type ValueSource } from '@flanksource/clicky-ui/components';
import { UiFile } from '@flanksource/clicky-ui/icons';

const FORMATS = ['text', 'json', 'yaml'];

function FileValue({ field, value, onChange, fieldId, readOnly }: FieldTypeProps) {
  const { $file, format } = value as { $file: string; format?: string };
  const write = (path: string, as: string | undefined) => onChange({ $file: path, ...(as ? { format: as } : {}) });
  return (
    <InputField id={fieldId} prefix={field.prefix} value={$file} placeholder="testdata/input.json" disabled={readOnly} spellCheck={false} inputClassName="font-mono"
      onChange={(path: string) => write(path, format)}
      suffix={(
        <select aria-label="File format" className="max-w-32 bg-transparent text-xs text-muted-foreground outline-none" value={format ?? ''} disabled={readOnly} onChange={event => write($file, event.target.value)}>
          <option value="">Default format</option>
          {FORMATS.map(name => <option key={name}>{name}</option>)}
        </select>
      )} />
  );
}

/** A value read from a file, as text or parsed. */
export const FILE_SOURCE: ValueSource = {
  id: 'file',
  label: 'File',
  icon: UiFile,
  owns: branch => branch.properties?.$file !== undefined,
  matches: value => value !== null && typeof value === 'object' && '$file' in value,
  seed: () => ({ $file: '' }),
  render: props => <FileValue {...props} />,
};
