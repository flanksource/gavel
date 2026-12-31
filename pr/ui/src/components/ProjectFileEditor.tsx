import { MonacoEditor, MonacoProvider } from '@flanksource/clicky-ui/monaco';
import { languages } from 'monaco-editor';
import { projectEditorWorker } from './projectEditorWorker';

export function ProjectFileEditor({ path, modelPath, value, onChange, readOnly }: {
  path: string;
  modelPath: string;
  value: string;
  onChange: (value: string) => void;
  readOnly: boolean;
}) {
  const name = path.split('/').at(-1)?.toLowerCase() ?? '';
  const language = languages.getLanguages().find(({ filenames, extensions }) => (
    filenames?.includes(name) || extensions?.some(extension => name.endsWith(extension))
  ))?.id ?? 'plaintext';

  return <div className="min-h-0 flex-1 overflow-hidden [&_[data-slot=monaco-editor]]:h-full">
    <MonacoProvider getWorker={projectEditorWorker}>
      <MonacoEditor value={value} onChange={onChange} readOnly={readOnly} language={language} path={modelPath}
        height="100%" onMount={editor => editor.focus()} />
    </MonacoProvider>
  </div>;
}
