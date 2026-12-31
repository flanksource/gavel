import { MonacoEditor, MonacoProvider } from '@flanksource/clicky-ui/monaco';
import { projectEditorWorker } from './projectEditorWorker';

export function ProjectFileEditor({ path, modelPath, value, onChange, readOnly }: {
  path: string;
  modelPath: string;
  value: string;
  onChange: (value: string) => void;
  readOnly: boolean;
}) {
  const name = path.split('/').at(-1)?.toLowerCase() ?? '';

  return <div className="min-h-0 flex-1 overflow-hidden [&_[data-slot=monaco-editor]]:h-full">
    <MonacoProvider getWorker={projectEditorWorker}>
      <MonacoEditor key={modelPath} value={value} onChange={onChange} readOnly={readOnly} language="plaintext" path={modelPath}
        height="100%" onMount={(editor, monaco) => {
          const model = editor.getModel();
          const language = monaco.languages.getLanguages().find(({ filenames, extensions }) => (
            filenames?.includes(name) || extensions?.some(extension => name.endsWith(extension))
          ));
          if (model) monaco.editor.setModelLanguage(model, language?.id ?? 'plaintext');
          editor.focus();
        }} />
    </MonacoProvider>
  </div>;
}
