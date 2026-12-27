import { useEffect, useMemo, useRef, useState } from 'react';
import { MonacoEditor, type Monaco, type MonacoEditorProps } from '@flanksource/clicky-ui/monaco';
import type { FixtureEditDiagnostic, FixtureFormat } from '../fixture-edit';

type CodeEditor = Parameters<NonNullable<MonacoEditorProps['onMount']>>[0];

/** A line to bring into view; a new object asks again for the same line. */
export type Reveal = { line: number; column?: number };

const MARKERS = 'gavel-fixture';

/** The file's text, with each problem marked where it is and written after its line. */
export function FixtureSource({ path, format, value, onChange, diagnostics, reveal, firstLine = 1 }: {
  path: string;
  format: FixtureFormat;
  value: string;
  onChange: (value: string) => void;
  diagnostics: readonly FixtureEditDiagnostic[];
  reveal: Reveal | null;
  /** The file's line the text starts on, which its line numbers count from. */
  firstLine?: number;
}) {
  const options = useMemo(() => ({ lineNumbers: (line: number) => String(line + firstLine - 1) }), [firstLine]);
  const [mounted, setMounted] = useState<{ editor: CodeEditor; monaco: Monaco } | null>(null);
  const revealed = useRef<{ reveal: Reveal; editor: CodeEditor } | null>(null);

  useEffect(() => {
    const model = mounted?.editor.getModel();
    if (!mounted || !model) return;
    const { monaco } = mounted;
    monaco.editor.setModelMarkers(model, MARKERS, diagnostics.filter(d => d.line).map(d => {
      const line = Math.min(d.line!, model.getLineCount());
      const end = model.getLineMaxColumn(line);
      return {
        severity: monaco.MarkerSeverity.Error, message: d.message,
        startLineNumber: line, startColumn: Math.min(d.column ?? 1, end), endLineNumber: line, endColumn: end,
      };
    }));
    return () => { if (!model.isDisposed()) monaco.editor.setModelMarkers(model, MARKERS, []); };
  }, [mounted, diagnostics, path]);

  useEffect(() => {
    const model = mounted?.editor.getModel();
    if (!mounted || !model) return;
    const messages = mounted.editor.createDecorationsCollection(diagnostics.filter(d => d.line).map(d => {
      const line = Math.min(d.line!, model.getLineCount());
      const end = model.getLineMaxColumn(line);
      return { range: new mounted.monaco.Range(line, end, line, end), options: { showIfCollapsed: true, after: { content: `   ${d.message}`, inlineClassName: 'gavel-source-problem' } } };
    }));
    return () => messages.clear();
  }, [mounted, diagnostics, path]);

  useEffect(() => {
    if (!mounted || !reveal || (revealed.current?.reveal === reveal && revealed.current.editor === mounted.editor)) return;
    revealed.current = { reveal, editor: mounted.editor };
    mounted.editor.revealLineInCenter(reveal.line);
    mounted.editor.setPosition({ lineNumber: reveal.line, column: reveal.column ?? 1 });
  }, [mounted, reveal]);

  return (
    <MonacoEditor
      path={path}
      language={format}
      value={value}
      onChange={onChange}
      height="100%"
      options={options}
      onMount={(editor, monaco) => setMounted({ editor, monaco })}
    />
  );
}
