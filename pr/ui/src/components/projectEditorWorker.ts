import EditorWorker from 'monaco-editor/esm/vs/editor/editor.worker?worker&inline';
import JSONWorker from 'monaco-editor/esm/vs/language/json/json.worker?worker&inline';

export const projectEditorWorker = (label: string) => label === 'json' ? new JSONWorker() : new EditorWorker();
