import { useState } from 'react';
import { useMutation, useQuery } from '@tanstack/react-query';
import { Button, Modal, SegmentedControl } from '@flanksource/clicky-ui/components';
import { ActionError } from '@flanksource/clicky-ui/data';
import { UiCheck, UiChevronDown, UiWarningTriangle } from '@flanksource/clicky-ui/icons';
import { MonacoEditor, MonacoProvider } from '@flanksource/clicky-ui/monaco';
import { useIsMobile } from '../useIsMobile';
import { projectEditorWorker } from './projectEditorWorker';
import { fetchJSON, mutationJSON } from '../query';
import type { ConflictFile, RebaseOperation } from '../types/branchRebase';
import { conflictMarkerLine, parseConflictBlocks, resolveConflictBlocks, type ConflictChoice } from './conflictMarkers';

type View = 'result' | 'ours' | 'theirs' | 'base';

interface Props {
  initialPath: string;
  projectName: string;
  operation: RebaseOperation;
  busy: boolean;
  onClose: () => void;
  // Called after a path is staged, so the operation's conflict list refreshes.
  onResolved: () => Promise<unknown>;
  onContinue: () => void;
  // Why the last continue failed, e.g. the next replayed commit conflicting too.
  continueError: Error | null;
}

const LANGUAGES: Record<string, string> = {
  go: 'go', ts: 'typescript', tsx: 'typescript', js: 'javascript', jsx: 'javascript', mjs: 'javascript', json: 'json',
  yaml: 'yaml', yml: 'yaml', md: 'markdown', mdx: 'markdown', py: 'python', sql: 'sql', sh: 'shell', css: 'css',
  html: 'html', xml: 'xml', toml: 'ini', mod: 'go', rs: 'rust', java: 'java',
};
const languageOf = (path: string) => LANGUAGES[path.split('.').pop()?.toLowerCase() ?? ''] ?? 'plaintext';

/**
 * Resolves the conflicts a paused rebase or merge stopped on: each conflicted
 * path is edited in place (or resolved block by block from either side), saved
 * and staged; once none remain the operation continues.
 */
export function RebaseConflictResolver({ initialPath, projectName, operation, busy, onClose, onResolved, onContinue, continueError }: Props) {
  const [resolved, setResolved] = useState<string[]>([]);
  const mobile = useIsMobile();
  const [choosing, setChoosing] = useState(false);
  const paths = [...operation.conflicts, ...resolved.filter(path => !operation.conflicts.includes(path))];
  const [chosen, setChosen] = useState(initialPath);
  // A staged path has nothing left to edit, so the view moves on to the next conflict.
  const selected = operation.conflicts.includes(chosen) ? chosen : operation.conflicts[0] ?? chosen;
  const [drafts, setDrafts] = useState<Record<string, string>>({});
  const remaining = operation.conflicts.length;
  const noun = operation.strategy === 'merge' ? 'merge' : 'rebase';

  const onSaved = async (path: string) => {
    setResolved(list => list.includes(path) ? list : [...list, path]);
    setDrafts(({ [path]: _saved, ...rest }) => rest);
    await onResolved();
  };

  return (
    <Modal open onClose={onClose} title={`Resolve ${noun} conflicts`} size="full" scrollBody={false} className="h-[min(56rem,90dvh)] max-md:[&_button]:min-h-11" error={continueError?.message.split('\n')[0]}
      confirmClose={Object.keys(drafts).length > 0 && { message: 'Unsaved resolutions will be lost.' }}
      footer={<>
        <span className="mr-auto text-xs text-muted-foreground" role="status">
          {mobile ? `${remaining} left` : remaining > 0 ? `${remaining} conflicted ${remaining === 1 ? 'path' : 'paths'} left` : `All conflicts staged; continue to finish the ${noun}.`}
        </span>
        <Button variant="ghost" onClick={onClose}>Close</Button>
        <Button disabled={busy || remaining > 0} loading={busy} onClick={onContinue}>Continue {noun}</Button>
      </>}>
      <MonacoProvider getWorker={projectEditorWorker}>
        <div className="flex h-full min-h-0 flex-col gap-2 max-md:overflow-auto md:flex-row">
          {mobile && <Button variant="outline" aria-expanded={choosing} aria-label={`Change file, ${selected}`}
            className="h-auto w-full shrink-0 justify-between whitespace-normal break-all px-2 text-left font-mono text-xs"
            onClick={() => setChoosing(open => !open)}>{selected}<UiChevronDown /></Button>}
          {(!mobile || choosing) && <ul aria-label="Conflicted paths" className="flex shrink-0 flex-col gap-0.5 overflow-auto max-md:max-h-48 md:w-64">
            {paths.map(path => {
              const done = !operation.conflicts.includes(path);
              return (
                <li key={path}>
                  <Button type="button" variant="ghost" aria-current={path === selected} onClick={() => { setChosen(path); setChoosing(false); }} title={path}
                    className={`h-auto w-full min-w-0 justify-start gap-1.5 whitespace-normal rounded px-2 py-1 text-left font-mono text-xs font-normal ${path === selected ? 'bg-accent text-accent-foreground' : 'hover:bg-muted'}`}>
                    {done ? <UiCheck className="shrink-0 text-green-600" aria-label="staged" /> : <UiWarningTriangle className="shrink-0 text-amber-600" aria-label="conflicted" />}
                    <span className="break-all md:truncate">{path}</span>
                  </Button>
                </li>
              );
            })}
          </ul>}
          <div className="flex min-h-0 min-w-0 flex-1 flex-col max-md:flex-auto">
            {!selected ? <p className="text-sm text-muted-foreground">No conflicted paths.</p>
              : !operation.conflicts.includes(selected) ? <p role="status" className="text-sm text-muted-foreground">{selected} is resolved and staged.</p>
                : <ConflictEditor key={selected} projectName={projectName} operation={operation} path={selected} draft={drafts[selected]}
                  onDraft={content => setDrafts(({ [selected]: _previous, ...rest }) => content === undefined ? rest : { ...rest, [selected]: content })}
                  onSaved={() => onSaved(selected)} />}
          </div>
        </div>
      </MonacoProvider>
    </Modal>
  );
}

const SIDE_LABEL_MAX = 32;

// A side's label can be a whole commit subject; the tab shows its start and
// the full label is the tooltip.
export function shortSideLabel(label: string): string {
  return label.length > SIDE_LABEL_MAX ? `${label.slice(0, SIDE_LABEL_MAX - 1).trimEnd()}…` : label;
}

function ConflictEditor({ projectName, operation, path, draft, onDraft, onSaved }: {
  projectName: string;
  operation: RebaseOperation;
  path: string;
  // The user's edit of the file; undefined until they change it.
  draft: string | undefined;
  onDraft: (content: string | undefined) => void;
  onSaved: () => Promise<void>;
}) {
  const [view, setView] = useState<View>('result');
  const mobile = useIsMobile();
  const base = `/api/projects/${encodeURIComponent(projectName)}/branch/rebase`;
  const file = useQuery<ConflictFile>({
    queryKey: ['projects', projectName, 'rebase-conflict', operation.id, path],
    queryFn: ({ signal }) => fetchJSON({
      url: `${base}/conflict?${new URLSearchParams({ worktree: operation.worktree, operation: operation.id, path })}`,
      signal, context: `Load conflict in ${path}`,
    }),
    retry: false,
    staleTime: Infinity,
    // A path can conflict again on the next replayed commit; never reuse an earlier read.
    gcTime: 0,
  });
  const save = useMutation({
    mutationFn: (body: { content?: string; delete?: boolean }) => mutationJSON<RebaseOperation>({
      url: `${base}/resolve`, method: 'POST', context: body.delete ? `Delete ${path}` : `Save ${path}`,
      body: { worktree: operation.worktree, operation: operation.id, path, ...body },
    }),
    onSuccess: onSaved,
  });

  if (file.error) return <ActionError error={file.error} title={`Could not load ${path}`} />;
  if (!file.data) return <p role="status" className="text-sm text-muted-foreground">Loading {path}…</p>;
  const { ours, theirs } = file.data;
  const content = draft ?? file.data.content;
  const blocks = parseConflictBlocks(content);
  const marker = conflictMarkerLine(content);
  const choices: { choice: ConflictChoice; label: string }[] = [
    { choice: 'ours', label: `Use ${ours.label}` },
    { choice: 'theirs', label: `Use ${theirs.label}` },
    { choice: 'both', label: 'Use both' },
  ];
  const sides = { ours, theirs, base: file.data.base };

  return (
    <div className="flex min-h-0 min-w-0 flex-1 flex-col gap-2">
      <div className="flex flex-wrap items-center gap-2">
        <SegmentedControl<View> aria-label="Conflict version" size="sm" wrap value={view} onChange={setView} options={[
          { id: 'result', label: mobile ? 'Result' : 'Result (editable)' },
          { id: 'ours', label: mobile ? 'Ours' : `Ours · ${shortSideLabel(ours.label)}`, title: `Ours · ${ours.label}`, disabled: !ours.present },
          { id: 'theirs', label: mobile ? 'Theirs' : `Theirs · ${shortSideLabel(theirs.label)}`, title: `Theirs · ${theirs.label}`, disabled: !theirs.present },
          { id: 'base', label: 'Base', disabled: !file.data.base.present },
        ]} />
        {mobile && view !== 'result' && <span className="w-full break-all text-xs">{sides[view].label}</span>}
        <span className="ml-auto flex flex-wrap items-center gap-2">
          <Button variant="ghost" size="sm" disabled={draft === undefined} onClick={() => onDraft(undefined)}>Reset</Button>
          {(!ours.present || !theirs.present) && <Button variant="outline" size="sm" disabled={save.isPending} onClick={() => save.mutate({ delete: true })}>Delete file</Button>}
          <Button size="sm" disabled={marker > 0} loading={save.isPending} title={marker > 0 ? `Conflict markers remain at line ${marker}` : undefined} onClick={() => save.mutate({ content })}>Save and stage</Button>
        </span>
      </div>
      {save.error && <ActionError error={save.error} title={`Could not resolve ${path}`} />}
      {view === 'result' && blocks.length > 0 && (
        <div className="flex flex-col gap-1 rounded-md border border-border p-2 text-xs max-md:[&_button]:h-auto max-md:[&_button]:whitespace-normal max-md:[&_button]:break-all">
          {(!mobile || blocks.length > 1) && <div className="flex flex-wrap items-center gap-1.5">
            <span className="font-medium">{blocks.length} conflict {blocks.length === 1 ? 'block' : 'blocks'} · all:</span>
            {choices.map(({ choice, label }) => <Button key={choice} variant="outline" size="sm" className="h-6 px-1.5 text-xs" onClick={() => onDraft(resolveConflictBlocks(content, choice))}>{label}</Button>)}
          </div>}
          <ol aria-label="Conflict blocks" className="flex max-h-28 flex-col gap-1 overflow-auto">
            {blocks.map((block, index) => (
              <li key={`${block.start}-${block.end}`} className="flex flex-wrap items-center gap-1.5">
                <span className="tabular-nums text-muted-foreground">Lines {block.start + 1}–{block.end + 1}</span>
                {choices.map(({ choice, label }) => (
                  <Button key={choice} variant="ghost" size="sm" className="h-6 px-1.5 text-xs" aria-label={`${label} for lines ${block.start + 1}–${block.end + 1}`}
                    onClick={() => onDraft(resolveConflictBlocks(content, choice, index))}>{label}</Button>
                ))}
              </li>
            ))}
          </ol>
        </div>
      )}
      <div className="min-h-0 min-w-0 flex-1 max-md:min-h-56">
        {view === 'result'
          ? <MonacoEditor value={content} onChange={onDraft} language={languageOf(path)} path={`conflict://${operation.id}/result/${path}`} height="100%" />
          : <MonacoEditor value={sides[view].content} readOnly language={languageOf(path)} path={`conflict://${operation.id}/${view}/${path}`} height="100%" />}
      </div>
    </div>
  );
}
