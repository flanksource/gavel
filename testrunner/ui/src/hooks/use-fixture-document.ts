import { useCallback, useEffect, useMemo, useRef, useState } from 'react';
import {
  FixtureEditConflict,
  checkFixture,
  readFixture,
  saveFixture,
  type FixtureEditCheck,
  type FixtureEditDiagnostic,
  type FixtureEditDocument,
  type FixtureEditStep,
} from '../fixture-edit';

type Scope = { baseUrl?: string; runId?: string };

const CHECK_DELAY_MS = 300;

export interface FixtureDocumentState {
  /** The open file as last read or saved; null until it has loaded. */
  doc: FixtureEditDocument | null;
  /** Changes when disk contents replace the editor, even if the text is identical. */
  loadVersion: number;
  draft: string;
  setDraft: (content: string) => void;
  dirty: boolean;
  saving: boolean;
  error: string;
  /** What is on disk, when a save was refused because the file changed there. */
  conflict: FixtureEditDocument | null;
  /** The draft's steps, or those it last parsed to while it does not parse. */
  steps: FixtureEditStep[];
  diagnostics: FixtureEditDiagnostic[];
  /** steps and diagnostics describe the draft as it is now. */
  checked: boolean;
  reload: () => void;
  save: () => Promise<boolean>;
  /** Settle a conflict by writing the draft over the file on disk. */
  keepDraft: () => Promise<boolean>;
  /** Settle a conflict by taking the file on disk, dropping the draft. */
  takeDisk: () => void;
}

const message = (e: unknown) => (e instanceof Error ? e.message : String(e));

/** One fixture file's text: loading, editing, checking and saving it. */
export function useFixtureDocument(path: string | undefined, scope?: Scope): FixtureDocumentState {
  const [loaded, setLoaded] = useState<FixtureEditDocument | null>(null);
  const [loadVersion, setLoadVersion] = useState(0);
  const [draft, setDraft] = useState('');
  const [error, setError] = useState('');
  const [conflict, setConflict] = useState<FixtureEditDocument | null>(null);
  const [saving, setSaving] = useState(false);
  const [check, setCheck] = useState<(FixtureEditCheck & { content: string }) | null>(null);
  const [parsedSteps, setParsedSteps] = useState<FixtureEditStep[]>([]);
  // Only the newest load, and only a save of the file still open, may change what is shown.
  const newestLoad = useRef(0);
  const openPath = useRef(path);

  const show = useCallback((next: FixtureEditDocument) => {
    setLoadVersion(version => version + 1);
    setLoaded(next);
    if (next.steps) setParsedSteps(next.steps);
    setDraft(next.content);
    setConflict(null);
    setError('');
  }, []);

  const load = useCallback((target: string) => {
    const id = ++newestLoad.current;
    readFixture(target, scope).then(
      next => { if (newestLoad.current === id) show(next); },
      (e: unknown) => { if (newestLoad.current === id) setError(message(e)); },
    );
  }, [scope, show]);

  useEffect(() => {
    newestLoad.current++;
    openPath.current = path;
    setParsedSteps([]);
    setLoaded(null);
    setDraft('');
    setCheck(null);
    setConflict(null);
    setError('');
    if (path) load(path);
  }, [path, load]);

  const doc = loaded?.path === path ? loaded : null;
  const dirty = doc !== null && draft !== doc.content;

  useEffect(() => {
    if (!doc || !dirty) return;
    let live = true;
    const timer = window.setTimeout(() => {
      checkFixture({ path: doc.path, content: draft }, scope).then(
        result => {
          if (!live) return;
          setCheck({ ...result, content: draft });
          if (result.steps) setParsedSteps(result.steps);
        },
        (e: unknown) => { if (live) setCheck({ content: draft, diagnostics: [{ message: message(e) }] }); },
      );
    }, CHECK_DELAY_MS);
    return () => { live = false; window.clearTimeout(timer); };
  }, [doc, dirty, draft, scope]);

  const write = useCallback(async (base: string): Promise<boolean> => {
    if (!doc || saving) return false;
    setSaving(true);
    setError('');
    try {
      const next = await saveFixture({ path: doc.path, content: draft, base_mod_time: base }, scope);
      if (openPath.current !== doc.path) return false;
      setLoaded(next);
      if (next.steps) setParsedSteps(next.steps);
      setConflict(null);
      return true;
    } catch (e: unknown) {
      if (openPath.current !== doc.path) return false;
      if (!(e instanceof FixtureEditConflict)) {
        setError(message(e));
        return false;
      }
      try {
        const disk = await readFixture(doc.path, scope);
        if (openPath.current === doc.path) setConflict(disk);
      } catch (readError: unknown) {
        setError(`${e.message}, and it can no longer be read: ${message(readError)}`);
      }
      return false;
    } finally {
      setSaving(false);
    }
  }, [doc, draft, saving, scope]);

  const save = useCallback(async () => (doc !== null && dirty ? write(doc.mod_time) : doc !== null), [doc, dirty, write]);
  const keepDraft = useCallback(async () => (conflict ? write(conflict.mod_time) : false), [conflict, write]);
  const takeDisk = useCallback(() => { if (conflict) show(conflict); }, [conflict, show]);
  const reload = useCallback(() => { if (path) load(path); }, [path, load]);

  const current = dirty ? check : doc;
  const checked = doc !== null && (!dirty || check?.content === draft);
  const steps = current?.steps ?? parsedSteps;
  const diagnostics = useMemo(() => current?.diagnostics ?? [], [current]);

  return { doc, loadVersion, draft, setDraft, dirty, saving, error, conflict, steps, diagnostics, checked, reload, save, keepDraft, takeDisk };
}
