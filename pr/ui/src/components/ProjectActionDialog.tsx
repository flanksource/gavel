import { useEffect, useMemo, useState } from 'react';
import { useQuery } from '@tanstack/react-query';
import {
  Button,
  JsonSchemaForm,
  Modal,
  type PreExtension,
} from '@flanksource/clicky-ui/components';
import {
  projectActionSchemaQuery,
  type ProjectActionName,
} from './oneShotQueries';
import { ErrorBoundary } from './ErrorBoundary';
import { RuntimeOptions } from './project-action/RuntimeOptions';
import { runtimeKeys, withoutRemovedAIOptions } from './project-action/runtime';
import { openPRTargetOptions } from './project-action/openPRTargets';
import { useProjectGit } from '../projectGitQueries';
import { fetchJSON } from '../query';
import { parseSnapshot } from '../useAppQueries';

export type ProjectAction = ProjectActionName;

interface Props {
  projectName: string;
  // The project's repos: Open PR offers their open pull requests as upstreams.
  repos: readonly string[];
  action: ProjectAction | null;
  stagedFiles: string[];
  onClose: () => void;
  onRun: (action: ProjectAction, options: Record<string, unknown>) => Promise<void>;
}

interface RememberedActionOptions {
  schemaVersion: number;
  value: Record<string, unknown>;
}

type RememberedOptions = Record<string, Partial<Record<ProjectAction, RememberedActionOptions>>>;

const storageKey = 'gavel.project-action-options.v2';

const inheritedBoolean: PreExtension = field => (
  field.kind === 'boolean' && field.value === undefined && typeof field.schema.default === 'boolean'
    ? { ...field, value: field.schema.default }
    : field
);
const formExtensions = [inheritedBoolean];
const commitControls: PreExtension = field => {
  if (runtimeKeys.some(key => key === field.key)) return null;
  if (field.schema['x-enum-display'] !== 'segmented') return field;
  return {
    ...field,
    options: field.options?.map(option => ({ ...option, label: field.schema['x-enum-labels']?.[option.value] ?? option.label })),
    value: field.value ?? '',
    onChange: next => field.onChange(next === '' ? undefined : next),
  };
};
const commitExtensions = [...formExtensions, commitControls];

export function ProjectActionDialog(props: Props) {
  const { action, projectName, onClose } = props;
  return (
    <ErrorBoundary
      key={`${projectName}/${action ?? ''}`}
      fallback={error => (
        <Modal
          open={action !== null}
          onClose={onClose}
          title={`Advanced ${action} options`}
          footer={<Button type="button" variant="ghost" onClick={onClose}>Close</Button>}
        >
          <div role="alert">
            <p className="text-sm font-medium">Could not render advanced {action} options.</p>
            <p className="text-sm text-muted-foreground">{error.message}</p>
          </div>
        </Modal>
      )}
    >
      <ProjectActionFormDialog {...props} />
    </ErrorBoundary>
  );
}

// The Target field picks its upstream from the branches and open pull requests,
// and still takes a typed [remote/]base[:topic].
function useOpenPRTargets({ projectName, repos, enabled }: { projectName: string; repos: readonly string[]; enabled: boolean }) {
  const git = useProjectGit(projectName, { enabled });
  const prs = useQuery({
    queryKey: ['prs', 'open-pr-targets'],
    queryFn: async ({ signal }) => parseSnapshot(await fetchJSON<unknown>({ url: '/api/prs', signal, context: 'Load pull requests' })).prs,
    enabled,
    retry: false,
  });
  const options = useMemo(
    () => git.data ? openPRTargetOptions({ git: git.data, prs: prs.data ?? [], repos }) : [],
    [git.data, prs.data, repos],
  );
  const extension = useMemo<PreExtension>(() => field => (
    field.key === 'target' ? { ...field, kind: 'enum', options, allowCustomValue: true } : field
  ), [options]);
  return { extension, error: git.error?.message ?? prs.error?.message ?? '' };
}

function ProjectActionFormDialog({ projectName, repos, action, stagedFiles, onClose, onRun }: Props) {
  const [value, setValue] = useState<Record<string, unknown>>({});
  const [running, setRunning] = useState(false);
  const [runError, setRunError] = useState('');
  const definitionResult = useQuery({
    ...projectActionSchemaQuery(projectName, action),
    enabled: action !== null,
  });
  const targets = useOpenPRTargets({ projectName, repos, enabled: action === 'open-pr' });
  const definition = definitionResult.data ?? null;
  const loading = action !== null && definitionResult.isPending;
  const error = runError || (definitionResult.error instanceof Error ? definitionResult.error.message : '') || targets.error;

  useEffect(() => {
    setRunError('');
  }, [action, projectName]);

  useEffect(() => {
    if (!action || !definition) return;
    const remembered = readRememberedOptions(projectName, action);
    let initial = remembered?.schemaVersion === definition.schemaVersion
      ? { ...remembered.value }
      : {};
    if (action === 'commit') initial = withoutRemovedAIOptions(initial);
    if (takesStagedFiles(action)) delete initial.files;
    setValue(initial);
    setRunError('');
  }, [action, definition, projectName]);

  // The staged files are derived from props on every render rather than stored in
  // the form state, so a whole-value form write can never drop them. Only a file
  // list the user edited away from the staged set is kept in state.
  const stagedSorted = useMemo(() => [...stagedFiles].sort(), [stagedFiles]);
  const formValue = useMemo(() => {
    if (!action || !takesStagedFiles(action) || stagedSorted.length === 0 || value.files !== undefined) return value;
    return { ...value, files: stagedSorted };
  }, [action, value, stagedSorted]);
  const updateValue = (next: Record<string, unknown>) => {
    const files = next.files;
    const unedited = Array.isArray(files) && files.length === stagedSorted.length && files.every((file, i) => file === stagedSorted[i]);
    if (!unedited) return setValue(next);
    const { files: _files, ...rest } = next;
    setValue(rest);
  };

  const run = async () => {
    if (!action || !definition) return;
    setRunning(true);
    setRunError('');
    try {
      const sparse = Object.fromEntries(Object.entries(formValue).filter(([, entry]) => entry !== undefined));
      const options = action === 'commit' ? withoutRemovedAIOptions(sparse) : sparse;
      await onRun(action, options);
      const remembered = { ...options };
      if (takesStagedFiles(action)) delete remembered.files;
      rememberOptions(projectName, action, definition.schemaVersion, remembered);
      onClose();
    } catch (cause) {
      setRunError(cause instanceof Error ? cause.message : `Failed to start ${action}`);
    } finally {
      setRunning(false);
    }
  };

  return (
    <Modal
      open={action !== null}
      onClose={onClose}
      title={action ? `Advanced ${actionTitle(action)} options` : 'Advanced options'}
      size="lg"
      footer={
        <div className="flex items-center justify-end gap-2">
          {error && <span role="alert" className="mr-auto text-sm text-red-600 dark:text-red-400">{error}</span>}
          <Button type="button" variant="ghost" disabled={running} onClick={onClose}>Cancel</Button>
          <Button type="button" loading={running} disabled={loading || !definition} onClick={() => void run()}>
            {actionButtonLabel(action)}
          </Button>
        </div>
      }
    >
      {loading && <div className="py-8 text-center text-sm text-muted-foreground">Loading options…</div>}
      {!loading && definition && (
        <fieldset disabled={running} className="min-w-0 space-y-4">
          {action === 'commit' && <RuntimeOptions value={formValue} onChange={updateValue} />}
          <JsonSchemaForm
            schema={definition.schema}
            value={formValue}
            onChange={updateValue}
            applyDefaults={false}
            pre={action === 'open-pr' ? [...commitExtensions, targets.extension] : action === 'commit' ? commitExtensions : formExtensions}
            size="sm"
            layout={{ mode: 'stacked' }}
            idPrefix={`project-${projectName}-${action}`}
            showPreferencesMenu={false}
            persistPreferences={false}
          />
        </fieldset>
      )}
    </Modal>
  );
}

// The staged files ride in the options of the actions whose schema lists them;
// open-pr commits the staged files beside its push options, test takes paths.
function takesStagedFiles(action: ProjectAction) {
  return action === 'commit' || action === 'lint';
}

function actionTitle(action: ProjectAction) {
  return action === 'open-pr' ? 'Open PR' : action;
}

function actionButtonLabel(action: ProjectAction | null) {
  if (action === 'commit') return 'Commit staged';
  if (action === 'open-pr') return 'Open PR';
  if (action === 'test') return 'Run tests';
  return 'Run lint';
}

function readRememberedOptions(project: string, action: ProjectAction): RememberedActionOptions | undefined {
  const raw = localStorage.getItem(storageKey);
  if (!raw) return undefined;
  const parsed = JSON.parse(raw) as RememberedOptions;
  return parsed[project]?.[action];
}

function rememberOptions(project: string, action: ProjectAction, schemaVersion: number, value: Record<string, unknown>) {
  const raw = localStorage.getItem(storageKey);
  const remembered = raw ? JSON.parse(raw) as RememberedOptions : {};
  remembered[project] = {
    ...remembered[project],
    [action]: { schemaVersion, value },
  };
  localStorage.setItem(storageKey, JSON.stringify(remembered));
}
