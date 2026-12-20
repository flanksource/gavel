import { useCallback, useEffect, useMemo, useState, type ComponentType, type KeyboardEvent } from 'react';
import { Button, JsonSchemaForm } from '@flanksource/clicky-ui/components';
import { Icon, Tree } from '@flanksource/clicky-ui/data';
import { UiPlay, UiRefresh } from '@flanksource/clicky-ui/icons';
import { DocumentEditor, MonacoProvider, type DocumentSchemaFormProps } from '@flanksource/clicky-ui/monaco';
import EditorWorker from 'monaco-editor/esm/vs/editor/editor.worker?worker&inline';
import JSONWorker from 'monaco-editor/esm/vs/language/json/json.worker?worker&inline';
import {
  FixtureEditConflict,
  editorSchema,
  fetchFixtureSchema,
  fixtureTree,
  readFixture,
  saveFixture,
  type FixtureEditDocument,
  type FixtureEditFile,
  type FixtureEditListing,
  type FixtureSchemaBundle,
  type FixtureTreeNode,
} from './fixture-edit';
import { connectionLookupFetcher, connectionsBase } from './prompts';

type Scope = { baseUrl?: string; runId?: string };

export interface EditTabProps {
  listing: FixtureEditListing;
  /** The open file, as its root and root-relative path (`?dir=` and the route path). */
  selected: { root?: string; rel: string } | null;
  onSelect: (file: FixtureEditFile) => void;
  /** Runs the saved file; the run shows in the Tests tab. */
  onRun: (file: FixtureEditFile) => void;
  onReloadListing: () => void;
  runBusy: boolean;
  scope?: Scope;
}

const getWorker = (label: string) => (label === 'json' ? new JSONWorker() : new EditorWorker());

// EditTab is the fixture editor (`gavel fixtures --ui --edit`). App loads it with
// React.lazy so Monaco and its workers stay out of the entry bundle.
export default function EditTab(props: EditTabProps) {
  return (
    <MonacoProvider getWorker={getWorker}>
      <FixtureEditor {...props} />
    </MonacoProvider>
  );
}

// fixtureForm renders the Form view with the run server's connection catalog
// behind its `format: connection` pickers.
function fixtureForm(scope: Scope): ComponentType<DocumentSchemaFormProps> {
  const lookupFetcher = connectionLookupFetcher(scope);
  const connectionApiBase = connectionsBase(scope);
  return function FixtureForm(props: DocumentSchemaFormProps) {
    return <JsonSchemaForm {...props} lookupFetcher={lookupFetcher} connectionApiBase={connectionApiBase} />;
  };
}

function FixtureEditor({ listing, selected, onSelect, onRun, onReloadListing, runBusy, scope }: EditTabProps) {
  const file = useMemo(
    () => listing.files.find(f => f.rel === selected?.rel && (!selected?.root || f.root === selected.root)) ?? null,
    [listing.files, selected?.rel, selected?.root],
  );
  const [bundle, setBundle] = useState<FixtureSchemaBundle | null>(null);
  const [schemaError, setSchemaError] = useState('');
  const [doc, setDoc] = useState<FixtureEditDocument | null>(null);
  const [draft, setDraft] = useState('');
  const [error, setError] = useState('');
  const [conflict, setConflict] = useState('');
  const [saving, setSaving] = useState(false);
  const [reveal, setReveal] = useState<{ line: number } | undefined>();
  // A step picked in another file reveals once that file has loaded.
  const [pendingReveal, setPendingReveal] = useState<{ path: string; line: number } | null>(null);
  const dirty = doc !== null && draft !== doc.content;
  const Form = useMemo(() => fixtureForm(scope ?? {}), [scope]);

  useEffect(() => {
    fetchFixtureSchema(scope).then(setBundle, (e: unknown) => setSchemaError(e instanceof Error ? e.message : String(e)));
  }, [scope]);

  const load = useCallback((target: FixtureEditFile) => {
    setError('');
    setConflict('');
    readFixture(target.path, scope).then(
      next => { setDoc(next); setDraft(next.content); },
      (e: unknown) => { setDoc(null); setError(e instanceof Error ? e.message : String(e)); },
    );
  }, [scope]);

  useEffect(() => {
    if (file) load(file);
    else setDoc(null);
  }, [file?.path, load]); // eslint-disable-line react-hooks/exhaustive-deps

  useEffect(() => {
    if (!pendingReveal || doc?.path !== pendingReveal.path) return;
    setReveal({ line: pendingReveal.line });
    setPendingReveal(null);
  }, [doc?.path, pendingReveal]);

  const save = useCallback(async (): Promise<boolean> => {
    if (!doc || saving) return false;
    setSaving(true);
    setError('');
    try {
      const next = await saveFixture({ path: doc.path, content: draft, base_mod_time: doc.mod_time }, scope);
      setDoc(next);
      setDraft(current => (current === draft ? next.content : current));
      return true;
    } catch (e: unknown) {
      if (e instanceof FixtureEditConflict) setConflict(e.message);
      else setError(e instanceof Error ? e.message : String(e));
      return false;
    } finally {
      setSaving(false);
    }
  }, [doc, draft, saving, scope]);

  const run = useCallback(async () => {
    if (!file || (dirty && !(await save()))) return;
    onRun(file);
  }, [file, dirty, save, onRun]);

  const open = useCallback((node: FixtureTreeNode) => {
    const target = node.file;
    if (!target) return;
    const line = node.step?.line;
    if (target.path === file?.path) {
      if (line) setReveal({ line });
      return;
    }
    if (dirty && !window.confirm(`Discard unsaved changes to ${file?.rel}?`)) return;
    if (line) setPendingReveal({ path: target.path, line });
    onSelect(target);
  }, [dirty, file, onSelect]);

  // The open file's steps are those it saved last; every other file's, the listing's.
  const files = useMemo(
    () => listing.files.map(f => (doc && f.path === doc.path ? doc : f)),
    [listing.files, doc],
  );

  const onKeyDown = (event: KeyboardEvent) => {
    if ((event.metaKey || event.ctrlKey) && event.key.toLowerCase() === 's') {
      event.preventDefault();
      void save();
    }
  };

  return (
    <div className="flex h-full min-h-0" onKeyDown={onKeyDown}>
      <FixtureTree files={files} roots={listing.roots.length} openPath={file?.path} onOpen={open} onReload={onReloadListing} />
      <div className="flex min-w-0 flex-1 flex-col gap-2 p-density-2">
        {file ? (
          <>
            <div className="flex shrink-0 flex-wrap items-center gap-2">
              <span className="min-w-0 truncate font-mono text-sm" title={file.path}>{file.rel}</span>
              {dirty && <span className="text-xs text-muted-foreground">unsaved</span>}
              <span className="flex-1" />
              <Button type="button" size="sm" variant="outline" onClick={() => load(file)} title="Reload the file from disk">
                <UiRefresh className="mr-1" />Reload
              </Button>
              <Button type="button" size="sm" variant="outline" disabled={!dirty || saving} onClick={() => void save()} title="Save (⌘S)">
                {saving ? 'Saving…' : 'Save'}
              </Button>
              <Button type="button" size="sm" disabled={runBusy || saving || !doc} onClick={() => void run()} title={dirty ? 'Save, then run this fixture file' : 'Run this fixture file'}>
                <UiPlay className="mr-1" />{runBusy ? 'Running…' : 'Run'}
              </Button>
            </div>
            {conflict && (
              <p role="alert" className="flex shrink-0 items-center gap-2 text-sm text-destructive">
                {conflict}
                <Button type="button" size="sm" variant="outline" onClick={() => load(file)}>Reload from disk</Button>
              </p>
            )}
            {error && <p role="alert" className="shrink-0 text-sm text-destructive">{error}</p>}
            {doc?.diagnostics?.length ? <Problems doc={doc} dirty={dirty} onReveal={line => setReveal({ line })} /> : null}
            <div className="min-h-0 flex-1">
              {doc && (
                <DocumentEditor
                  path={doc.path}
                  value={draft}
                  onChange={setDraft}
                  schema={editorSchema(bundle, doc.format)}
                  {...(schemaError ? { schemaError } : {})}
                  {...(reveal ? { reveal } : {})}
                  formOptions={{ layout: { mode: 'inline', valueMaxWidth: '1200px' } }}
                  Form={Form}
                />
              )}
            </div>
          </>
        ) : (
          <p className="p-density-4 text-sm text-muted-foreground">
            {listing.files.length === 0 ? 'No *.fixture.{md,yaml,yml,json} files under the editor’s roots.' : 'Select a fixture file or one of its steps to edit.'}
          </p>
        )}
      </div>
    </div>
  );
}

function FixtureTree({ files, roots, openPath, onOpen, onReload }: {
  files: FixtureEditFile[];
  roots: number;
  openPath: string | undefined;
  onOpen: (node: FixtureTreeNode) => void;
  onReload: () => void;
}) {
  const nodes = useMemo(() => fixtureTree(files, roots), [files, roots]);
  const selected = useMemo(() => findNode(nodes, node => node.type === 'file' && node.file?.path === openPath), [nodes, openPath]);
  return (
    <nav aria-label="Fixture files" className="flex w-72 shrink-0 flex-col border-r border-border">
      <Tree<FixtureTreeNode>
        roots={nodes}
        getChildren={node => node.children}
        getKey={node => node.key}
        selected={selected}
        onSelect={onOpen}
        defaultOpen={node => node.type === 'folder' || node.file?.path === openPath}
        ariaLabel="Fixtures"
        searchLabel="Filter fixtures and steps"
        className="min-h-0 flex-1 overflow-auto"
        actions={(
          <button type="button" className="rounded p-1 hover:bg-muted" onClick={onReload} title="Refresh the file list" aria-label="Refresh the file list">
            <UiRefresh />
          </button>
        )}
        renderRow={({ node }) => (
          <span className="flex min-w-0 flex-1 items-center gap-1.5" title={node.file?.parse_error ?? node.step?.kind ?? node.file?.path ?? node.label}>
            <Icon name={node.icon} className={node.file?.parse_error && node.type === 'file' ? 'shrink-0 text-destructive' : 'shrink-0 text-muted-foreground'} />
            <span className={`min-w-0 flex-1 truncate ${node.type === 'file' ? 'font-medium' : ''}`}>{node.label}</span>
            {node.step?.kind && <span className="shrink-0 text-xs text-muted-foreground">{node.step.kind}</span>}
          </span>
        )}
      />
    </nav>
  );
}

function findNode(nodes: FixtureTreeNode[], match: (node: FixtureTreeNode) => boolean): FixtureTreeNode | null {
  for (const node of nodes) {
    if (match(node)) return node;
    const found = findNode(node.children, match);
    if (found) return found;
  }
  return null;
}

function Problems({ doc, dirty, onReveal }: { doc: FixtureEditDocument; dirty: boolean; onReveal: (line: number) => void }) {
  return (
    <ul role="alert" aria-label="Problems" className="max-h-32 shrink-0 space-y-1 overflow-auto rounded border border-destructive/40 px-2 py-1 text-sm text-destructive">
      {dirty && <li className="text-xs text-muted-foreground">As last saved:</li>}
      {doc.diagnostics!.map((d, i) => (
        <li key={i}>
          {d.line ? (
            <button type="button" className="text-left hover:underline" onClick={() => onReveal(d.line!)}>
              {`${d.line}${d.column ? `:${d.column}` : ''} ${d.message}`}
            </button>
          ) : d.message}
        </li>
      ))}
    </ul>
  );
}
