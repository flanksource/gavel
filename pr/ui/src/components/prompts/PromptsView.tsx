import { useMemo } from 'react';
import { useQuery, useQueryClient } from '@tanstack/react-query';
import { familiesFromRuntimeCatalog, PromptCatalogTable, PromptPage } from '@flanksource/clicky-ui/ai';
import { Combobox, Tabs } from '@flanksource/clicky-ui/components';
import type { Project } from '../../types';
import { promptModelCatalog } from '../settings/models';
import { settingsPromptsQuery, settingsRunContextQuery } from '../settings/queries';
import { promptCatalogQuery, promptPageAdapter, scopeQueryFor, withDefaults } from './promptCatalog';
import { RuntimePresetsView } from './RuntimePresetsView';
import { LifecyclesView } from './LifecyclesView';
import { LifecycleList } from './LifecycleList';
import { isLifecycleKind, LIFECYCLE_KINDS } from './lifecycleQueries';

interface Props {
  projects: Project[];
  // scopeProject is the project whose config chain the catalog resolves against;
  // empty is the global scope (~/.gavel.yaml only).
  scopeProject: string;
  selectedId: string;
  onNavigate: (id: string, scopeProject: string) => void;
}

const GLOBAL_SCOPE = '__global__';
const noTools: [] = [];
const LIBRARY_TABS = [
  { id: 'prompts', label: 'Prompts' },
  { id: 'presets', label: 'Presets' },
  { id: 'lifecycles', label: 'Lifecycles' },
];

// PromptsView is the Prompts tab: every prompt gavel runs for a scope as a
// table, and a dedicated page per prompt for reviewing and tweaking it.
export function PromptsView({ projects, scopeProject, selectedId, onNavigate }: Props) {
  const client = useQueryClient();
  const scopeQuery = scopeQueryFor(scopeProject);
  const scopeProjectRecord = projects.find(project => project.name === scopeProject);
  const presetRoute = selectedId === 'presets' || selectedId.startsWith('presets/');
  const lifecycleRoute = selectedId === 'lifecycles' || selectedId.startsWith('lifecycles/');
  const selectedPresetId = selectedId.startsWith('presets/') ? selectedId.slice('presets/'.length) : undefined;
  const selectedLifecycle = selectedId.startsWith('lifecycles/') ? selectedId.slice('lifecycles/'.length) : '';
  const selectedPromptId = presetRoute || lifecycleRoute ? '' : selectedId;
  const catalog = useQuery(promptCatalogQuery(scopeQuery));
  const descriptors = useQuery(settingsPromptsQuery());
  const runContext = useQuery(settingsRunContextQuery(scopeProjectRecord?.dir));

  const entries = useMemo(() => withDefaults(catalog.data ?? [], descriptors.data), [catalog.data, descriptors.data]);
  const models = useMemo(() => (runContext.data ? promptModelCatalog(runContext.data) : undefined), [runContext.data]);
  const families = useMemo(
    () => (runContext.data?.runtimes ? familiesFromRuntimeCatalog(runContext.data.runtimes) : undefined),
    [runContext.data],
  );
  const adapter = useMemo(() => promptPageAdapter(client, scopeQuery), [client, scopeQuery]);

  const scopeOptions = useMemo(
    () => [
      { value: GLOBAL_SCOPE, label: 'Global (~/.gavel.yaml)' },
      ...projects.map(project => ({ value: project.name, label: project.name, description: project.dir })),
    ],
    [projects],
  );

  const selected = selectedPromptId ? entries.find(entry => entry.id === selectedPromptId) : undefined;
  if (selectedPromptId && selected) {
    return (
      <div className="h-full min-h-0 overflow-y-auto">
        <PromptPage
          key={`${selected.id}:${scopeQuery}`}
          entry={selected}
          adapter={adapter}
          models={models}
          families={families}
          onBack={() => onNavigate('', scopeProject)}
        />
      </div>
    );
  }

  return (
    <div className="flex h-full min-h-0 flex-col">
      <div className="flex shrink-0 flex-wrap items-center gap-3 border-b border-border px-4 py-2">
        <span className="text-xs font-medium uppercase tracking-wide text-muted-foreground">Scope</span>
        <Combobox
          value={scopeProject || GLOBAL_SCOPE}
          onChange={value => onNavigate(lifecycleRoute ? selectedId : presetRoute ? 'presets' : '', value === GLOBAL_SCOPE ? '' : value)}
          options={scopeOptions}
          className="w-72 max-w-full"
          placeholder="Choose a scope"
        />
        <span className="hidden text-xs text-muted-foreground sm:inline">
          Prompts and runtime presets resolve for the selected workspace.
        </span>
      </div>
      <Tabs
        tabs={LIBRARY_TABS}
        value={lifecycleRoute ? 'lifecycles' : presetRoute ? 'presets' : 'prompts'}
        onChange={next => onNavigate(next === 'prompts' ? '' : next, scopeProject)}
        className="shrink-0 px-4"
      />
      {selectedPromptId && !selected && !catalog.isLoading && (
        <div role="alert" className="shrink-0 border-b border-amber-200 bg-amber-50 px-4 py-2 text-xs text-amber-800 dark:border-amber-900 dark:bg-amber-950/30 dark:text-amber-200">
          No prompt {selectedPromptId} in this scope.
        </div>
      )}
      {lifecycleRoute ? (
        selectedLifecycle === ''
          ? <LifecycleList scopeQuery={scopeQuery} onOpen={kind => onNavigate(`lifecycles/${kind}`, scopeProject)} />
          : isLifecycleKind(selectedLifecycle)
            ? <LifecyclesView key={`${scopeQuery}:${selectedId}`} scopeQuery={scopeQuery} kind={selectedLifecycle} onBack={() => onNavigate('lifecycles', scopeProject)} models={models ?? []} families={families ?? []} />
            : <p role="alert" className="p-4 text-sm text-destructive">No lifecycle {selectedLifecycle}; lifecycles are {LIFECYCLE_KINDS.join(' and ')}.</p>
      ) : !presetRoute ? (
        <div className="min-h-0 flex-1 p-4">
          <PromptCatalogTable
            className="min-h-0 flex-1"
            entries={entries}
            loading={catalog.isLoading}
            error={catalog.error ? catalog.error.message : null}
            selectedId={selectedPromptId || undefined}
            onSelect={entry => onNavigate(entry.id, scopeProject)}
            emptyMessage="No prompts resolve for this scope."
          />
        </div>
      ) : (
        <div className="min-h-0 flex-1 overflow-y-auto p-4">
          <div className="mx-auto w-full max-w-[50rem]">
            <RuntimePresetsView
              scopeQuery={scopeQuery}
              families={families ?? []}
              tools={runContext.data?.tools ?? noTools}
              runtimeError={runContext.error?.message}
              selectedId={selectedPresetId}
              onSelect={id => onNavigate(id ? `presets/${id}` : 'presets', scopeProject)}
            />
          </div>
        </div>
      )}
    </div>
  );
}
