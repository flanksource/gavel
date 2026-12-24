import { useState } from 'react';
import { JsonSchemaForm, type JsonSchemaObject } from '@flanksource/clicky-ui/components';
import { DocumentEditor, MonacoProvider, type DocumentSchemaFormProps } from '@flanksource/clicky-ui/monaco';
import EditorWorker from 'monaco-editor/esm/vs/editor/editor.worker?worker&inline';
import JSONWorker from 'monaco-editor/esm/vs/language/json/json.worker?worker&inline';
import { verificationStepRows } from './verificationSteps';

const getWorker = (label: string) => (label === 'json' ? new JSONWorker() : new EditorWorker());

const STEP_ROWS = [verificationStepRows];

function VerificationFixtureForm(props: DocumentSchemaFormProps) {
  return <JsonSchemaForm {...props} pre={STEP_ROWS} />;
}

// VerificationYamlEditor edits a todo's `kind: Fixture` verification document:
// the Form view by default, its steps an accordion of kind-aware rows, with the
// YAML source a toggle away. TodoVerification loads it lazily so Monaco stays
// out of the dashboard's entry bundle.
export default function VerificationYamlEditor({ todoRef, value, onChange, schema, schemaError }: {
  todoRef: string;
  value: string;
  onChange: (value: string) => void;
  schema: JsonSchemaObject | null;
  schemaError?: string;
}) {
  const [mode, setMode] = useState<'source' | 'rich' | 'form'>('form');
  return (
    <MonacoProvider getWorker={getWorker}>
      <div className="h-[32rem] min-h-0">
        <DocumentEditor
          path={`todo-verification/${encodeURIComponent(todoRef)}.fixture.yaml`}
          value={value}
          onChange={onChange}
          schema={schema}
          {...(schemaError ? { schemaError } : {})}
          mode={mode}
          onModeChange={setMode}
          formOptions={{ layout: { mode: 'inline', valueMaxWidth: '1200px' } }}
          Form={VerificationFixtureForm}
        />
      </div>
    </MonacoProvider>
  );
}
