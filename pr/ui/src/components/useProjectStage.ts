import { useCallback, useEffect, useMemo, useState } from 'react';
import type { ProjectFileStatus, ProjectStatusResponse } from './ProjectStatusView';

export interface LineTarget {
  side: 'old' | 'new';
  line: number;
}

export type LocalSelection = true | { revision: string; lines: LineTarget[] };
type Selections = Map<string, LocalSelection>;

function loadStage(key: string): Selections {
  const value = localStorage.getItem(key);
  if (!value) return new Map();
  const entries: unknown = JSON.parse(value);
  if (!Array.isArray(entries) || !entries.every(entry => {
    if (!Array.isArray(entry) || typeof entry[0] !== 'string') return false;
    const selection = entry[1];
    return selection === true || (typeof selection?.revision === 'string' && Array.isArray(selection.lines)
      && selection.lines.length > 0 && selection.lines.every((target: LineTarget) =>
        (target.side === 'old' || target.side === 'new') && Number.isInteger(target.line) && target.line > 0));
  })) throw new Error('Invalid saved staging selection');
  return new Map(entries);
}

function localFile(file: ProjectFileStatus, selection?: LocalSelection): ProjectFileStatus {
  if (file.state === 'conflict') return file;
  if (selection && !file.linkedDependencies?.length) return { ...file, state: selection === true ? 'staged' : 'both' };
  return file.state === 'untracked' ? file : { ...file, state: 'unstaged' };
}

export function useProjectStage(key: string, status: ProjectStatusResponse | null) {
  const [{ selected, error }, setStage] = useState(() => {
    try {
      return { selected: loadStage(key), error: '' };
    } catch (cause) {
      return { selected: new Map<string, LocalSelection>(), error: `Failed to load staging: ${String(cause)}` };
    }
  });
  const [queued, setQueued] = useState(new Map<string, string>());
  const [finished, setFinished] = useState(new Map<string, string>());
  const [locked, setLocked] = useState(new Map<string, number>());

  const save = useCallback((next: Selections) => {
    try {
      if (next.size) localStorage.setItem(key, JSON.stringify([...next]));
      else localStorage.removeItem(key);
      setStage({ selected: next, error: '' });
    } catch (cause) {
      setStage(current => ({ ...current, error: `Failed to save staging: ${String(cause)}` }));
    }
  }, [key]);

  const stage = useCallback((paths: string[], value?: LocalSelection) => {
    const next = new Map(selected);
    for (const path of paths) {
      if (value) next.set(path, value);
      else next.delete(path);
    }
    save(next);
  }, [save, selected]);

  useEffect(() => {
    if (!status) return;
    const current = new Set(status.files
      .filter(file => file.state !== 'conflict' && !file.linkedDependencies?.length)
      .map(file => file.path));
    const next = new Map(selected);
    for (const path of selected.keys()) {
      if (!current.has(path) || finished.get(queued.get(path) ?? '') === 'success') next.delete(path);
    }
    if (next.size !== selected.size) save(next);
    if ([...queued.values()].some(id => finished.has(id))) {
      setQueued(new Map([...queued].filter(([, id]) => !finished.has(id))));
    }
  }, [status, selected, queued, finished, save]);

  const files = useMemo(() => (status?.files ?? [])
    .filter(file => !locked.has(file.path) && !queued.has(file.path))
    .map(file => localFile(file, selected.get(file.path))), [status, selected, queued, locked]);

  return { files, selected, stage, locked, setLocked, setFinished, error,
    queue: (paths: string[], id: string) => setQueued(current => {
      const next = new Map(current);
      for (const path of paths) {
        if (id) next.set(path, id);
        else next.delete(path);
      }
      return next;
    }),
  };
}
