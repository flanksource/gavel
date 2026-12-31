import { lazy, Suspense, useMemo, useState, type ReactNode } from 'react';
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { Button } from '@flanksource/clicky-ui/components';
import { GitDiffPanel, ImagePreview, type DiffLineSelection, type GitDiffPayload } from '@flanksource/clicky-ui/data';
import { isImagePath } from '@flanksource/clicky-ui/file-findings';
import { UiDiff, UiEdit } from '@flanksource/clicky-ui/icons';
import { fetchJSON, mutationJSON, queryKeys } from '../query';
import { projectApiUrl } from './projectApiUrl';
import { invalidateProjectData } from './projectMutations';
import { ProjectGitLockPrompt, useProjectGitLockRequest } from './ProjectGitLockPrompt';

interface Props {
  projectName: string;
  path: string;
  refreshKey?: number;
  // Absolute path of a linked worktree whose working tree is diffed; omitted
  // for the main checkout.
  worktree?: string;
  // actions render in the header beside the path.
  actions?: ReactNode;
}

// ProjectDiffPayload is the diff endpoint's answer: the combined diff, plus the
// HEAD→index (staged) and index→worktree (unstaged) halves of a single file.
// Both halves are empty for a folder target.
interface ProjectDiffPayload extends GitDiffPayload {
  staged: string;
  unstaged: string;
  editable: boolean;
}

interface ProjectFileSource {
  source: string;
  revision: string;
}

const ProjectFileEditor = lazy(() => import('./ProjectFileEditor').then(module => ({ default: module.ProjectFileEditor })));

type LineTarget = { side: 'old' | 'new'; line: number };

export function ProjectDiffView({ projectName, path, refreshKey = 0, worktree, actions }: Props) {
  const queryClient = useQueryClient();
  const gitLock = useProjectGitLockRequest();
  const [editing, setEditing] = useState(false);
  const diff = useQuery({
    queryKey: queryKeys.projectDiff(projectName, path, refreshKey, worktree),
    queryFn: ({ signal }) => fetchJSON<ProjectDiffPayload>({
      url: projectApiUrl({ projectName, resource: 'diff', query: [['path', path]], worktree }),
      signal,
      context: `Failed to load diff for ${path}`,
    }),
    enabled: path !== '',
    staleTime: Infinity,
  });
  const stageLines = useMutation({
    mutationFn: ({ targets, unstage }: { targets: LineTarget[]; unstage: boolean }) => mutationJSON({
      ...gitLock.request(),
      url: projectApiUrl({ projectName, resource: 'stage/lines', worktree }),
      method: 'POST',
      body: { path, ...(unstage ? { unstage: true } : {}), lines: targets.map(({ side, line }) => ({ side, line })) },
      context: `Failed to ${unstage ? 'unstage' : 'stage'} lines of ${path}`,
    }),
    onSuccess: () => invalidateProjectData(queryClient, projectName),
  });
  const mutate = stageLines.mutate;
  const stagedSelection = useMemo(() => lineSelection({ staged: true, disabled: stageLines.isPending, onChange: (targets, unstage) => mutate({ targets, unstage }) }), [mutate, stageLines.isPending]);
  const unstagedSelection = useMemo(() => lineSelection({ staged: false, disabled: stageLines.isPending, onChange: (targets, unstage) => mutate({ targets, unstage }) }), [mutate, stageLines.isPending]);

  if (!path) {
    return (
      <div className="flex h-full items-center justify-center p-6 text-sm text-muted-foreground">
        <div className="text-center"><UiDiff className="mx-auto mb-2 text-3xl" />Select a file or folder to view its diff</div>
      </div>
    );
  }

  if (editing) {
    return <ProjectFileEdit projectName={projectName} path={path} worktree={worktree} actions={actions} onClose={() => setEditing(false)} />;
  }

  const data = diff.data;
  const error = diff.error instanceof Error ? diff.error.message : '';
  const gutter = data !== undefined && (data.staged !== '' || data.unstaged !== '');
  const preview = (layer: 'index' | 'worktree', patch: string) => {
    if (!data?.binary || !isImagePath(path) || /^deleted file mode /m.test(patch)) return null;
    const src = projectApiUrl({ projectName, resource: 'diff', worktree, query: [
      ['path', path], ['image', layer], ['v', String(diff.dataUpdatedAt)],
    ] });
    return <ImagePreview src={src} alt={path} className="h-[50vh]" />;
  };
  return (
    <div className="flex h-full min-h-0 flex-col">
      <DiffHeader path={path}>
        {actions}
        {data?.editable && <Button type="button" variant="ghost" size="icon" title="Edit file" aria-label="Edit file" disabled={stageLines.isPending} onClick={() => setEditing(true)}>
          <UiEdit />
        </Button>}
      </DiffHeader>
      {stageLines.error && <div role="alert" className="shrink-0 border-b border-border px-4 py-2 text-xs text-red-600 dark:text-red-400">{stageLines.error.message}</div>}
      <ProjectGitLockPrompt owner={gitLock.owner} enabled={stageLines.isPending} />
      {gutter ? (
        <div className="min-h-0 flex-1 overflow-auto">
          {data.unstaged !== '' && <DiffSection title="Unstaged changes" payload={{ ...data, diff: data.unstaged }} selection={unstagedSelection} preview={preview('worktree', data.unstaged)} />}
          {data.staged !== '' && <DiffSection title="Staged changes" payload={{ ...data, diff: data.staged }} selection={stagedSelection} preview={preview('index', data.staged)} />}
        </div>
      ) : (
        <GitDiffPanel
          loading={diff.isPending}
          payload={data ?? null}
          error={error}
          className="min-h-0 flex-1 overflow-auto border-t-0"
          maxHeightClassName="max-h-none"
        />
      )}
    </div>
  );
}

function DiffHeader({ path, children }: { path: string; children: ReactNode }) {
  return <div className="flex shrink-0 flex-wrap items-center gap-2 border-b border-border px-4 py-3">
    <div className="flex min-w-0 flex-1 basis-36 items-center gap-2">
      <UiDiff className="shrink-0 text-muted-foreground" />
      <h3 className="truncate font-mono text-sm font-semibold" title={path}>{path}</h3>
    </div>
    <div className="ml-auto flex flex-wrap items-center justify-end gap-1">{children}</div>
  </div>;
}

function ProjectFileEdit({ projectName, path, worktree, actions, onClose }: Pick<Props, 'projectName' | 'path' | 'worktree' | 'actions'> & { onClose: () => void }) {
  const queryClient = useQueryClient();
  const [draft, setDraft] = useState<string>();
  const url = projectApiUrl({ projectName, resource: 'file', query: [['path', path]], worktree });
  const file = useQuery({
    queryKey: ['projects', projectName, 'file', path, worktree],
    queryFn: ({ signal }) => fetchJSON<ProjectFileSource>({ url, signal, context: `Failed to load ${path}` }),
    staleTime: Infinity,
    gcTime: 0,
    retry: false,
  });
  const source = file.data?.source;
  const bom = source?.startsWith('\uFEFF') ? '\uFEFF' : '';
  const initial = source?.slice(bom.length);
  const save = useMutation({
    mutationFn: (body: ProjectFileSource) => mutationJSON({ url, method: 'PUT', body, context: `Failed to save ${path}` }),
    onSuccess: async () => {
      await invalidateProjectData(queryClient, projectName);
      onClose();
    },
  });
  const error = file.error ?? save.error;
  const loading = <div role="status" className="p-4 text-sm text-muted-foreground">Loading editor…</div>;
  return <div className="flex h-full min-h-0 flex-col">
    <DiffHeader path={path}>
      {actions}
      <Button type="button" size="sm" disabled={!file.data || draft === undefined || draft === initial || save.isPending} loading={save.isPending}
        onClick={() => { if (file.data && draft !== undefined) save.mutate({ source: bom + draft, revision: file.data.revision }); }}>
        Save
      </Button>
      <Button type="button" variant="ghost" size="sm" disabled={save.isPending} onClick={onClose}>Discard</Button>
    </DiffHeader>
    {error && <div role="alert" className="shrink-0 border-b border-border px-4 py-2 text-xs text-destructive">{error.message}</div>}
    {file.isPending ? loading : initial !== undefined && (
      <Suspense fallback={loading}>
        <ProjectFileEditor path={path} modelPath={`gavel://project${url}`} value={draft ?? initial} onChange={setDraft} readOnly={save.isPending} />
      </Suspense>
    )}
  </div>;
}

function DiffSection({ title, payload, selection, preview }: { title: string; payload: GitDiffPayload; selection: DiffLineSelection; preview: ReactNode }) {
  return (
    <section aria-label={title} className="border-b border-border last:border-b-0">
      <h4 className="sticky top-0 z-10 border-b border-border bg-muted px-4 py-1.5 text-xs font-semibold text-muted-foreground">{title}</h4>
      {preview ?? <GitDiffPanel payload={payload} lineSelection={selection} className="border-t-0" maxHeightClassName="max-h-none" />}
    </section>
  );
}

// lineSelection is the gutter of one section: every box is on in the staged
// section and off in the unstaged one, so a click always moves lines across the
// index. onChange receives whether the lines should end up unstaged.
function lineSelection({ staged, disabled, onChange }: { staged: boolean; disabled: boolean; onChange: (targets: LineTarget[], unstage: boolean) => void }): DiffLineSelection {
  const verb = (selected: boolean) => selected ? 'Unstage' : 'Stage';
  return {
    isSelected: () => staged,
    onChange: (targets, selected) => onChange(targets, !selected),
    disabled,
    label: (target, selected) => `${verb(selected)} ${target.side === 'new' ? 'added' : 'removed'} line ${target.line}`,
    hunkLabel: (hunk, selected) => `${verb(selected)} hunk ${hunk}`,
  };
}
