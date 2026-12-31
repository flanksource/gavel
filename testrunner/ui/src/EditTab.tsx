import { Suspense, createContext, useCallback, useContext, useDeferredValue, useEffect, useMemo, useRef, useState, type ReactNode } from 'react';
import { Button, ConfirmDialog, DropdownMenu, SplitButton, SplitPane, Tabs } from '@flanksource/clicky-ui/components';
import { CodeDiff } from '@flanksource/clicky-ui/data';
import { UiCopy, UiEdit, UiFolder, UiPlay, UiRefresh, UiSkipForward, UiTrash } from '@flanksource/clicky-ui/icons';
import { DocumentForm, DocumentRichEditor, MonacoProvider } from '@flanksource/clicky-ui/monaco';
import EditorWorker from 'monaco-editor/esm/vs/editor/editor.worker?worker&inline';
import JSONWorker from 'monaco-editor/esm/vs/language/json/json.worker?worker&inline';
import {
  copyName,
  createFixture,
  deleteFixture,
  discardMessage,
  documentStep,
  editorSchema,
  evaluateFixtureCel,
  fetchFixtureOptions,
  fetchFixturePrompts,
  fetchFixtureRuntimes,
  fetchFixtureSchema,
  findStep,
  newFixtureContent,
  renameFixture,
  stepKey,
  type FixtureEditDocument,
  type FixtureEditFile,
  type FixtureEditListing,
  type FixtureEditStep,
  type FixtureSchemaBundle,
  type FixtureTreeNode,
} from './fixture-edit';
import { FixtureFileDialog, type FixtureFileRequest } from './components/FixtureFileDialog';
import { FixtureSource, type Reveal } from './components/FixtureSource';
import { StepFocusContext, fixtureForm } from './components/FixtureStepForm';
import { FixtureTree } from './components/FixtureTree';
import { FixtureEditorContext, TabHostContext, shownTab, type HostedTab } from './components/fixtureContext';
import { tabItem } from './components/StepResults';
import type { StepResult } from './fixtureEditors';
import type { OptionsRequest } from './fixturePickers';
import { readStep, stepSpan, withinStep, writeStep, type StepSpan } from './stepSource';
import { useFixtureDocument, type FixtureDocumentState } from './hooks/use-fixture-document';
import { installMonacoStyles } from './monacoStyles';
import type { RecentRun, RecentRuns } from './stepHistory';

type Scope = { baseUrl?: string; runId?: string };

export type EditMode = 'source' | 'form' | 'rich';

export interface EditTabProps {
  listing: FixtureEditListing;
  /** The open file, as its root and root-relative path (`?dir=` and the route path), and its step (`?step=`). */
  selected: { root?: string; rel: string; step?: string } | null;
  /** Opens a file, at a step when one is named, or closes the open one. */
  onSelect: (file: Pick<FixtureEditFile, 'rel' | 'root'> | null, step?: string) => void;
  /** Runs the saved file, from a step when one is named; the run shows in the Tests tab. */
  onRun: (file: FixtureEditFile, fromStep?: string) => void;
  /** Whether the run on screen has results of this file, which running from a step reuses. */
  hasResults: (file: FixtureEditFile) => boolean;
  /** What the steps of this file gave in the run on screen, to try CEL on. */
  stepResults: (file: FixtureEditFile) => StepResult[];
  /** The runs of this file its steps show their results in, newest first. */
  recentRuns: (file: FixtureEditFile) => RecentRun[];
  /** Where the runs' files and long details are read from. */
  runsBase: string;
  onReloadListing: () => void;
  /** Reports unsaved edits, so the page asks before it leaves the editor. */
  onDirtyChange: (file: string | null) => void;
  /** What the file is edited as; unset, its form, or a Markdown file's text. */
  mode: EditMode | undefined;
  onModeChange: (mode: EditMode) => void;
  runBusy: boolean;
  scope?: Scope;
}

const getWorker = (label: string) => (label === 'json' ? new JSONWorker() : new EditorWorker());
const FORM_OPTIONS = { layout: { mode: 'inline', valueMaxWidth: '1200px' } } as const;
const EditorRunsContext = createContext<RecentRuns>({ runs: [] });
const useEditorRuns = () => useContext(EditorRunsContext);

// EditTab is the fixture editor (`gavel fixtures --ui --edit`). App loads it with
// React.lazy so Monaco and its workers stay out of the entry bundle.
export default function EditTab(props: EditTabProps) {
  installMonacoStyles();
  return (
    <MonacoProvider getWorker={getWorker}>
      <FixtureEditor {...props} />
    </MonacoProvider>
  );
}

function FixtureEditor(props: EditTabProps) {
  const { listing, selected, onSelect, onRun, onReloadListing, onDirtyChange, scope } = props;
  const file = useMemo(
    () => listing.files.find(f => f.rel === selected?.rel && (!selected?.root || f.root === selected.root)) ?? null,
    [listing.files, selected?.rel, selected?.root],
  );
  const state = useFixtureDocument(file?.path, scope);
  const [invalidStep, setInvalidStep] = useState(false);
  const invalidStepRef = useRef(false);
  const onInvalidStep = useCallback((invalid: boolean) => {
    invalidStepRef.current = invalid;
    setInvalidStep(invalid);
  }, []);
  const { doc, steps, checked, save } = state;
  const dirty = state.dirty || invalidStep;
  const confirmNavigation = useCallback(() => !dirty || window.confirm(discardMessage(file?.rel ?? '')), [dirty, file?.rel]);
  const focus = useFocusedStep({ path: doc?.path, step: selected?.step, steps, checked });
  // The tree's narrow-screen page, and whether a wide screen shows it beside the editor.
  const [listOpen, setListOpen] = useState(false);
  const [treeHidden, setTreeHidden] = useState(false);
  const [dialog, setDialog] = useState<FixtureFileRequest | null>(null);
  const [deleting, setDeleting] = useState(false);

  useEffect(() => {
    onDirtyChange(dirty && file ? file.rel : null);
    return () => onDirtyChange(null);
  }, [dirty, file, onDirtyChange]);

  useEffect(() => {
    if (!dirty) return;
    const onLeave = (event: BeforeUnloadEvent) => event.preventDefault();
    window.addEventListener('beforeunload', onLeave);
    return () => window.removeEventListener('beforeunload', onLeave);
  }, [dirty]);

  useEffect(() => {
    // On the document, so it saves wherever the focus is on the tab.
    const onKeyDown = (event: KeyboardEvent) => {
      if (!(event.metaKey || event.ctrlKey) || event.key.toLowerCase() !== 's') return;
      event.preventDefault();
      if (!invalidStep) void save();
    };
    document.addEventListener('keydown', onKeyDown);
    return () => document.removeEventListener('keydown', onKeyDown);
  }, [save, invalidStep]);

  const run = useCallback(async (fromStep?: string) => {
    if (!file || invalidStepRef.current || !await save()) return;
    if (!invalidStepRef.current) onRun(file, fromStep);
  }, [file, save, onRun]);

  const open = useCallback((node: FixtureTreeNode) => {
    const target = node.file;
    if (!target || (target.path !== file?.path && !confirmNavigation())) return;
    const index = node.step ? target.steps?.indexOf(node.step) ?? -1 : -1;
    setListOpen(false);
    if (target.path === file?.path) focus.again();
    onSelect(target, index >= 0 ? stepKey(target.steps!, index) : undefined);
  }, [file?.path, confirmNavigation, focus, onSelect]);

  // The open file's steps are its draft's; every other file's, the listing's.
  const files = useMemo(
    () => listing.files.map(f => (doc && f.path === doc.path ? { ...f, steps, parse_error: state.diagnostics[0]?.message } : f)),
    [listing.files, doc, steps, state.diagnostics],
  );

  const roots = useMemo(() => listing.roots.filter(root => root.dir).map(root => root.path), [listing.roots]);
  const ask = (request: Omit<FixtureFileRequest, 'submit'>, change: (target: { root: string; rel: string }) => Promise<FixtureEditDocument>) => {
    setDialog({
      ...request,
      submit: async target => {
        const next = await change(target);
        onReloadListing();
        onSelect(next);
      },
    });
  };
  const create = () => {
    if (!confirmNavigation()) return;
    const folder = file ? file.rel.slice(0, file.rel.lastIndexOf('/') + 1) : '';
    ask({ title: 'New fixture', submitLabel: 'Create', roots: file ? [file.root, ...roots.filter(r => r !== file.root)] : roots, rel: `${folder}new.fixture.yaml` },
      target => createFixture({ ...target, content: newFixtureContent(target.rel) }, scope));
  };
  const duplicate = () => {
    if (!doc || !file) return;
    ask({ title: `Duplicate ${file.rel}`, submitLabel: 'Duplicate', roots: [file.root], rel: copyName(file, listing.files) },
      target => createFixture({ ...target, content: doc.content }, scope));
  };
  const rename = () => {
    if (!doc || !file) return;
    ask({ title: `Rename ${file.rel}`, submitLabel: 'Rename', roots: [file.root], rel: file.rel },
      target => renameFixture({ path: doc.path, rel: target.rel, base_mod_time: doc.mod_time }, scope));
  };

  const listButton = (
    <>
      <Button type="button" size="sm" variant="outline" className="@3xl/split-pane:hidden" onClick={() => setListOpen(true)} title="Show the fixture files">
        <UiFolder className="mr-1" />Files
      </Button>
      <Button type="button" size="sm" variant="outline" className="@max-3xl/split-pane:hidden" onClick={() => setTreeHidden(hidden => !hidden)}
        aria-pressed={!treeHidden} aria-label="Fixture files" title={treeHidden ? 'Show the fixture files' : 'Hide the fixture files'}>
        <UiFolder />
      </Button>
    </>
  );

  return (
    <>
      <SplitPane
        stackOnMobile
        mobilePane={file && !listOpen ? 'right' : 'left'}
        defaultSplit={22}
        minLeft={12}
        leftClass={treeHidden ? '@3xl/split-pane:hidden!' : ''}
        rightClass="overflow-hidden!"
        left={(
          <FixtureTree files={files} roots={listing.roots.length} openPath={file?.path} openStep={focus.index}
            onOpen={open} onReload={onReloadListing} onCreate={roots.length > 0 ? create : undefined} />
        )}
        right={(
          <div className="flex h-full min-w-0 flex-col gap-2 p-density-2">
            {file ? (
              <OpenFixture {...props} key={file.path} file={file} state={state} focus={focus} listButton={listButton} onRunFile={run}
                invalidStep={invalidStep} onInvalidStep={onInvalidStep}
                onReload={() => { if (confirmNavigation()) state.reload(); }}
                fileActions={roots.includes(file.root) ? { duplicate, rename, remove: () => setDeleting(true) } : null} />
            ) : (
              <>
                <div className="flex">{listButton}</div>
                <p className="p-density-4 text-sm text-muted-foreground">
                  {listing.files.length === 0 ? 'No *.fixture.{md,yaml,yml,json} files under the editor’s roots.' : 'Select a fixture file or one of its steps to edit.'}
                </p>
              </>
            )}
          </div>
        )}
      />
      {dialog && <FixtureFileDialog request={dialog} onClose={() => setDialog(null)} />}
      {doc && file && (
        <DeleteFixture open={deleting} file={file} dirty={dirty} onClose={() => setDeleting(false)} onDelete={async () => {
          await deleteFixture({ path: doc.path, base_mod_time: doc.mod_time }, scope);
          onSelect(null);
          onReloadListing();
        }} />
      )}
    </>
  );
}

interface FocusedStep {
  /** The step's place in the outline, or -1 for the whole file. */
  index: number;
  reveal: Reveal | null;
  /** Shows the selected step again, for a second click on it. */
  again: () => void;
}

// useFocusedStep finds the step the URL names once the text on screen has been
// checked, so its line is the draft's. It then keeps the step's place, so
// editing the step's own id does not lose it.
function useFocusedStep({ path, step, steps, checked }: { path: string | undefined; step: string | undefined; steps: FixtureEditStep[]; checked: boolean }): FocusedStep {
  const [request, setRequest] = useState(0);
  const [found, setFound] = useState<{ index: number; reveal: Reveal | null }>({ index: -1, reveal: null });
  const wanted = JSON.stringify([path, step, request]);
  const settled = useRef('');
  useEffect(() => {
    if (!path || !checked || settled.current === wanted) return;
    settled.current = wanted;
    const index = step ? findStep(steps, step) : -1;
    const line = steps[index]?.line;
    setFound({ index, reveal: line ? { line } : null });
  }, [path, step, steps, checked, wanted]);
  const again = useCallback(() => setRequest(n => n + 1), []);
  return useMemo(() => ({ ...found, again }), [found, again]);
}

// useFormTabs holds the tabs the form reports. They stay on screen while the
// text does not parse and there is no form to report them.
function useFormTabs() {
  const [formTabs, setFormTabs] = useState<HostedTab[]>([]);
  const [showing, setShowing] = useState(false);
  const [picked, setPicked] = useState('');
  const [crumbs, setCrumbs] = useState<HTMLElement | null>(null);
  const report = useCallback((tabs: HostedTab[] | null) => {
    setShowing(tabs !== null);
    if (tabs) setFormTabs(tabs);
  }, []);
  const host = useMemo(() => ({ report, picked, pick: setPicked, crumbs }), [report, picked, crumbs]);
  return { host, formTabs, showing, setPicked, setCrumbs };
}

function OpenFixture({ file, state, focus, listButton, fileActions, onRunFile, onReload, onSelect, hasResults, stepResults, recentRuns, runsBase, mode: wantedMode, onModeChange, runBusy, scope, invalidStep, onInvalidStep }: EditTabProps & {
  invalidStep: boolean;
  onInvalidStep: (invalid: boolean) => void;
  file: FixtureEditFile;
  state: FixtureDocumentState;
  focus: FocusedStep;
  listButton: ReactNode;
  fileActions: { duplicate: () => void; rename: () => void; remove: () => void } | null;
  onRunFile: (fromStep?: string) => Promise<void>;
  onReload: () => void;
}) {
  const { doc, draft, setDraft, saving, steps, diagnostics } = state;
  const dirty = state.dirty || invalidStep;
  const { bundle, error: schemaError } = useFixtureSchema(scope);
  const Form = useMemo(() => fixtureForm(scope ?? {}, useEditorRuns), [scope]);
  const runs = useMemo(() => ({ runs: recentRuns(file), base: runsBase }), [recentRuns, runsBase, file]);
  const [problem, setProblem] = useState<Reveal | null>(null);
  const stepSource = useStepSource({ state, line: steps[focus.index]?.line, id: `${file.path}.step${focus.index}` });
  useEffect(() => setProblem(null), [focus.reveal]);
  const { host: tabHost, formTabs, showing, setPicked, setCrumbs } = useFormTabs();
  // The form behind Source keeps its tabs and breadcrumbs right, but need not follow every key.
  const settled = useDeferredValue(draft);

  const schema = editorSchema(bundle, file.format);
  const markdown = file.format === 'markdown';
  const wanted = wantedMode ?? (markdown ? 'source' : 'form');
  const mode = (wanted === 'form' && !schema && bundle) || (wanted === 'form' && schemaError) || (wanted === 'rich' && !markdown) ? 'source' : wanted;
  const first = diagnostics.find(d => d.line);
  const tabs = [
    ...(schema ? formTabs.map(tab => ({ ...tabItem(tab), disabled: !showing })) : []),
    ...(markdown ? [{ id: 'rich', label: 'Rich text' }] : []),
    { id: 'source', label: 'Source', disabled: invalidStep, count: diagnostics.length, countColor: 'bg-destructive' },
  ];
  const active = mode === 'form' ? shownTab(formTabs, tabHost.picked)?.id ?? '' : mode;
  const pick = (id: string) => {
    if (id === 'source' || id === 'rich') onModeChange(id);
    else { setPicked(id); onModeChange('form'); }
    if (id === 'source' && first) setProblem({ line: first.line!, ...(first.column ? { column: first.column } : {}) });
  };

  const stepFocus = useMemo(() => ({
    index: markdown ? -1 : documentStep(steps, focus.index),
    onChange: (position: number) => {
      const index = steps.findIndex((_, i) => documentStep(steps, i) === position);
      onSelect(file, position >= 0 && index >= 0 ? stepKey(steps, index) : undefined);
    },
  }), [markdown, steps, focus.index, onSelect, file]);

  const services = useMemo(() => ({
    evaluateCel: (cel: string, rows: unknown[]) => evaluateFixtureCel({ cel, rows }, scope),
    loadPrompts: () => fetchFixturePrompts(file.path, scope),
    loadOptions: (request: OptionsRequest) => fetchFixtureOptions({ ...request, path: file.path }, scope),
    loadRuntimes: once(() => fetchFixtureRuntimes(scope)),
  }), [file.path, scope]);
  const host = useMemo(() => ({ ...services, results: stepResults(file), onInvalidStep }), [services, stepResults, file, onInvalidStep]);

  const step = steps[focus.index];
  const blocked = !step ? 'Select a step to run from it'
    : !step.id ? 'Give the step an id to run from it'
      : !hasResults(file) ? 'Run the whole file first: running from a step reuses the earlier steps’ results'
        : diagnostics.length > 0 ? 'Fix the problems first' : '';
  const cannotRun = runBusy || saving || !doc || invalidStep;

  return (
    <>
      <div className="flex shrink-0 flex-wrap items-center gap-2" data-fixture-toolbar="">
        {listButton}
        <span className="min-w-0 truncate font-mono text-sm" title={file.path}>{file.rel}</span>
        {dirty && <span className="text-xs text-muted-foreground">unsaved</span>}
        <span className="flex-1" />
        {fileActions && (
          <DropdownMenu
            align="right"
            menuLabel="File actions"
            trigger={<Button type="button" size="sm" variant="outline" disabled={!doc}>File</Button>}
            items={[
              { label: 'Duplicate', icon: UiCopy, disabled: dirty, onSelect: fileActions.duplicate, ...(dirty ? { title: 'Save or reload first' } : {}) },
              { label: 'Rename', icon: UiEdit, disabled: dirty, onSelect: fileActions.rename, ...(dirty ? { title: 'Save or reload first' } : {}) },
              { label: 'Delete', icon: UiTrash, onSelect: fileActions.remove },
            ]}
          />
        )}
        <Button type="button" size="sm" variant="outline" onClick={onReload} title="Reload the file from disk">
          <UiRefresh className="mr-1" />Reload
        </Button>
        <Button type="button" size="sm" variant="outline" disabled={!dirty || saving || invalidStep} onClick={() => void state.save()} title="Save (⌘S)">
          {saving ? 'Saving…' : 'Save'}
        </Button>
        <SplitButton
          size="sm"
          align="right"
          icon={UiPlay}
          label={runBusy ? 'Running…' : 'Run'}
          title="More ways to run"
          primaryDisabled={cannotRun}
          onClick={() => void onRunFile()}
          items={[{
            label: step ? `Run from ${step.name}` : 'Run from a step',
            icon: UiSkipForward,
            disabled: cannotRun || blocked !== '',
            title: blocked || 'Save, then run from this step, reusing the earlier steps’ results',
            onSelect: () => void onRunFile(step?.id),
          }]}
        />
      </div>
      {invalidStep && <p role="alert" className="text-sm text-destructive">Correct the invalid step YAML before saving or running.</p>}
      {state.conflict && !invalidStep && <Conflict state={state} disk={state.conflict} file={file} />}
      {state.error && <p role="alert" className="shrink-0 text-sm text-destructive">{state.error}</p>}
      {schemaError && <p role="alert" className="shrink-0 text-sm text-destructive">The form is unavailable: {schemaError}</p>}
      {diagnostics.filter(d => !d.line).map(d => <p key={d.message} role="alert" className="shrink-0 text-sm text-destructive">{d.message}</p>)}
      <div ref={setCrumbs} className="shrink-0 empty:hidden" />
      {doc && <Tabs aria-label="Fixture views" className="shrink-0" value={active} onChange={pick} tabs={tabs} />}
      <div className="min-h-0 flex-1 overflow-auto [&>[data-slot=monaco-editor]]:h-full">
        {!doc ? !state.error && <p className="text-sm text-muted-foreground">Loading {file.rel}…</p>
          : mode === 'source' ? (
            stepSource === 'waiting' ? null : stepSource ? (
              <div className="flex h-full flex-col gap-2">
                {stepSource.elsewhere > 0 && (
                  <p role="alert" className="flex shrink-0 items-center gap-2 text-sm text-destructive">
                    {stepSource.elsewhere === 1 ? 'There is a problem' : `There are ${stepSource.elsewhere} problems`} outside this step.
                    <Button type="button" size="sm" variant="outline" onClick={() => onSelect(file, undefined)}>Show the whole file</Button>
                  </p>
                )}
                <div className="min-h-0 flex-1"><FixtureSource {...stepSource.editor} format={doc.format} /></div>
              </div>
            ) : <FixtureSource path={doc.path} format={doc.format} value={draft} onChange={setDraft} diagnostics={diagnostics} reveal={problem ?? focus.reveal} />
          ) : mode === 'rich' ? (
            <Suspense fallback={null}>
              <DocumentRichEditor path={doc.path} value={draft} onChange={setDraft} frontmatterSchema={schema} formOptions={FORM_OPTIONS} Form={Form} />
            </Suspense>
          ) : null}
        {doc && schema && (
          <div hidden={mode !== 'form'}>
            <TabHostContext.Provider value={tabHost}>
              <StepFocusContext.Provider value={stepFocus}>
                <FixtureEditorContext.Provider value={host}>
                  <EditorRunsContext.Provider value={runs}>
                    <DocumentForm key={state.loadVersion} path={doc.path} value={mode === 'form' ? draft : settled} onChange={setDraft} schema={schema} formOptions={FORM_OPTIONS} Form={Form} />
                  </EditorRunsContext.Provider>
                </FixtureEditorContext.Provider>
              </StepFocusContext.Provider>
            </TabHostContext.Provider>
          </div>
        )}
      </div>
    </>
  );
}

// useStepSource is the open step's own text, null when the whole file is shown. After an edit made elsewhere it waits
// until the server has said where the steps are now; after one made here it knows.
function useStepSource({ state, line, id }: { state: FixtureDocumentState; line: number | undefined; id: string }) {
  const { doc, draft, setDraft, diagnostics, checked } = state;
  const [own, setOwn] = useState<{ id: string; draft: string; span: StepSpan } | null>(null);
  const kept = own?.id === id && own.draft === draft ? own.span : undefined;
  const span = useMemo(
    () => kept ?? (doc && line && checked && diagnostics.length === 0 ? stepSpan(draft, doc.format, line) : undefined),
    [kept, doc, line, checked, diagnostics, draft],
  );
  const marks = useMemo(() => (span ? withinStep(diagnostics, span) : []), [diagnostics, span]);
  if (!span) return line && !checked && doc?.format !== 'markdown' ? 'waiting' : null;
  return {
    elsewhere: diagnostics.filter(d => d.line).length - marks.length,
    editor: {
      path: id, value: readStep(draft, span), diagnostics: marks, reveal: null, firstLine: span.from,
      onChange: (next: string) => {
        const written = writeStep(draft, span, next);
        setOwn({ id, draft: written.text, span: written.span });
        setDraft(written.text);
      },
    },
  };
}

// once keeps the first answer; a failure is asked again.
function once<T>(load: () => Promise<T>): () => Promise<T> {
  let loaded: Promise<T> | undefined;
  return () => (loaded ??= load().catch((cause: unknown) => { loaded = undefined; throw cause; }));
}

function useFixtureSchema(scope?: Scope) {
  const [bundle, setBundle] = useState<FixtureSchemaBundle | null>(null);
  const [error, setError] = useState('');
  useEffect(() => {
    fetchFixtureSchema(scope).then(setBundle, (e: unknown) => setError(e instanceof Error ? e.message : String(e)));
  }, [scope]);
  return { bundle, error };
}

function Conflict({ state, disk, file }: { state: FixtureDocumentState; disk: FixtureEditDocument; file: FixtureEditFile }) {
  return (
    <section role="alert" aria-label="Save conflict" className="flex max-h-[50%] shrink-0 flex-col gap-2 rounded border border-destructive/40 p-2 text-sm">
      <div className="flex flex-wrap items-center gap-2">
        <p className="min-w-0 flex-1">{file.rel} changed on disk since you opened it, so your changes were not saved.</p>
        <Button type="button" size="sm" variant="outline" disabled={state.saving} onClick={state.takeDisk} title="Discard your changes and load the file on disk">Use disk version</Button>
        <Button type="button" size="sm" disabled={state.saving} onClick={() => void state.keepDraft()} title="Overwrite the file on disk with your changes">Keep mine</Button>
      </div>
      <div className="min-h-0 overflow-auto">
        <CodeDiff original={disk.content} modified={state.draft} originalLabel="On disk" modifiedLabel="Yours" language={file.format} />
      </div>
    </section>
  );
}

function DeleteFixture({ open, file, dirty, onClose, onDelete }: { open: boolean; file: FixtureEditFile; dirty: boolean; onClose: () => void; onDelete: () => Promise<void> }) {
  const [error, setError] = useState('');
  const [pending, setPending] = useState(false);
  const close = () => { setError(''); onClose(); };
  return (
    <ConfirmDialog
      open={open}
      title={`Delete ${file.rel}?`}
      message={dirty ? 'This deletes the file from disk, with your unsaved changes.' : 'This deletes the file from disk.'}
      confirmLabel="Delete"
      variant="destructive"
      pending={pending}
      error={error}
      onCancel={close}
      onConfirm={() => {
        setPending(true);
        onDelete().then(close, (e: unknown) => setError(e instanceof Error ? e.message : String(e))).finally(() => setPending(false));
      }}
    />
  );
}
