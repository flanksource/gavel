// The Projects tab of a hosted organization: its repositories, and on the selected one test or
// lint started as a sandbox job on a picked branch, with the repository's recent test and lint runs
// and the runs its GitHub Actions jobs uploaded.
import { useState } from 'react';
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { Button, Select } from '@flanksource/clicky-ui/components';
import { UiFolder, UiHistory } from '@flanksource/clicky-ui/icons';
import { fetchJSON, mutationJSON, queryKeys } from '../query';
import type { Project } from '../types';
import { RunRow, useSandboxRuns } from './RunsView';
import { EmptyPane } from './DashboardLayout';
import { ConnectGitHubButton } from './GitHubConnect';
import { CIRunView, CIRunsList } from './HostedCIRuns';
import { sandboxSummary, useStickySandboxes } from './StickySandboxes';

interface Branches {
  default: string;
  names: string[];
}

interface StartedAction {
  runId: string;
  /** Every job of an action that started one per test cell; runId is only the first. */
  runs?: { runId: string }[];
}

type Action = 'test' | 'lint';

const actions: { action: Action; label: string }[] = [{ action: 'test', label: 'Test' }, { action: 'lint', label: 'Lint' }];

// recentRunsShown is how many of the repository's test and lint runs the pane lists.
const recentRunsShown = 10;

export function HostedProjectsSidebar({ projects, selectedName, onSelect, noRepositories }: {
  noRepositories?: boolean;
  projects: Project[];
  selectedName: string;
  onSelect: (name: string) => void;
}) {
  return (
    <nav aria-label="Projects" className="flex h-full flex-col overflow-y-auto text-sm">
      <h1 className="flex min-h-14 items-center px-3 py-3">Projects</h1>
      {noRepositories ? (
        <div className="space-y-3 p-2"><p className="text-muted-foreground">Connect GitHub or push a repository to get started.</p><ConnectGitHubButton /></div>
      ) : projects.length === 0 && <p className="p-2 text-muted-foreground">No visible repositories.</p>}
      {projects.map(project => (
        <button
          key={project.name}
          type="button"
          aria-label={project.name}
          aria-current={project.name === selectedName}
          onClick={() => onSelect(project.name)}
          className="inbox-row flex items-center gap-2 text-left"
        >
          <UiFolder className="size-5 shrink-0 text-muted-foreground" />
          <span className="min-w-0 space-y-1" title={project.name}>
            <span className="block truncate font-medium">{project.name.split('/').at(-1)}</span>
            <span className="block truncate text-xs font-normal text-muted-foreground">{project.name.includes('/') ? project.name.slice(0, project.name.lastIndexOf('/')) : project.owner || 'Project'}</span>
          </span>
        </button>
      ))}
    </nav>
  );
}

export function HostedProjectPane({ project, onSelectRun }: { project: Project | undefined; onSelectRun: (id: string) => void }) {
  if (!project) {
    return <EmptyPane icon={UiFolder}>Select a repository to run its tests or linters</EmptyPane>;
  }
  return <ProjectPane key={project.name} project={project} onSelectRun={onSelectRun} />;
}

// ProjectPane shows the repository's actions and runs, or the CI run picked from them.
function ProjectPane({ project, onSelectRun }: { project: Project; onSelectRun: (id: string) => void }) {
  const [ciRun, setCIRun] = useState('');
  if (ciRun) return <CIRunView project={project} runId={ciRun} onBack={() => setCIRun('')} />;
  return <ProjectActions project={project} onSelectRun={onSelectRun} onSelectCIRun={setCIRun} />;
}

function ProjectActions({ project, onSelectRun, onSelectCIRun }: {
  project: Project;
  onSelectRun: (id: string) => void;
  onSelectCIRun: (runId: string) => void;
}) {
  const queryClient = useQueryClient();
  const name = encodeURIComponent(project.name);
  const branches = useQuery({
    queryKey: queryKeys.projectBranches(project.name),
    queryFn: ({ signal }) => fetchJSON<Branches>({ url: `/api/projects/${name}/branches`, signal, context: `load the branches of ${project.name}` }),
  });
  const [picked, setPicked] = useState('');
  const branch = picked || branches.data?.default || '';
  const sandboxes = useStickySandboxes();
  // The sticky sandbox last picked for this project, remembered here; empty is an environment of the run's own.
  const sandboxKey = `gavel.sticky-sandbox.${project.name}`;
  const [pickedSandbox, setPickedSandbox] = useState(() => globalThis.localStorage?.getItem(sandboxKey) ?? '');
  const sandbox = sandboxes.data?.sandboxes.some(s => s.id === pickedSandbox) ? pickedSandbox : '';
  const pickSandbox = (id: string) => {
    setPickedSandbox(id);
    globalThis.localStorage?.setItem(sandboxKey, id);
  };
  const start = useMutation({
    mutationFn: (action: Action) => mutationJSON<StartedAction>({
      url: `/api/projects/${name}/actions`, method: 'POST', body: sandbox ? { action, branch, sandbox } : { action, branch }, context: `start ${action} on ${branch}`,
    }),
    onSettled: () => queryClient.invalidateQueries({ queryKey: queryKeys.stickySandboxes() }),
    onSuccess: started => {
      void queryClient.invalidateQueries({ queryKey: queryKeys.sandboxRuns() });
      // One of several jobs would pass for them all; the recent runs show each.
      if (!started.runs || started.runs.length < 2) onSelectRun(started.runId);
    },
  });
  const runs = useSandboxRuns();
  const recent = (runs.data ?? []).filter(run => run.repo === project.name && (run.kind === 'test' || run.kind === 'lint')).slice(0, recentRunsShown);

  return (
    <div className="mx-auto flex h-full min-h-0 w-full max-w-[54rem] flex-col gap-4 overflow-y-auto p-4 text-sm md:gap-6 md:p-8">
      <h2 className="break-words text-xl font-semibold tracking-tight">{project.name}</h2>
      <div className="flex flex-wrap items-end gap-3">
        <div className="flex min-w-0 flex-[1_1_14rem] flex-col gap-2">
          <label htmlFor="project-branch" className="font-medium">Branch</label>
          <Select
            id="project-branch"
            value={branch}
            disabled={!branches.data}
            onChange={event => setPicked(event.target.value)}
            className="min-w-0 border-transparent bg-muted font-mono text-[13px]"
          >
            {(branches.data?.names ?? []).map(name => <option key={name} value={name}>{name}</option>)}
          </Select>
        </div>
        {sandboxes.data && sandboxes.data.sandboxes.length > 0 && (
          <div className="flex min-w-0 flex-[1_1_14rem] flex-col gap-2">
            <label htmlFor="project-sandbox" className="font-medium">Sandbox</label>
            <Select
              id="project-sandbox"
              value={sandbox}
              onChange={event => pickSandbox(event.target.value)}
              className="min-w-0 border-transparent bg-muted"
            >
              <option value="">A fresh one for the run</option>
              {sandboxes.data.sandboxes.map(s => <option key={s.id} value={s.id}>{`${s.name} (${sandboxSummary(s)})`}</option>)}
            </Select>
          </div>
        )}
        <div className="flex gap-2">
          {actions.map(({ action, label }) => (
            <Button key={action} type="button" variant={action === 'lint' ? 'outline' : 'default'} className="px-5" disabled={!branch || start.isPending} onClick={() => start.mutate(action)}>
              {label}
            </Button>
          ))}
        </div>
      </div>
      {branches.error && <p role="alert" className="text-red-600">{branches.error.message}</p>}
      {start.data?.runs && start.data.runs.length > 1 && <p role="status">Started {start.data.runs.length} jobs, one for each test cell.</p>}
      {start.error && <p role="alert" className="text-red-600">{start.error.message}</p>}
      <section className="flex flex-col gap-3">
        <h3 className="flex items-center gap-2 font-medium"><UiHistory aria-hidden className="size-4 text-muted-foreground" />Recent runs</h3>
        {runs.error && <p className="text-muted-foreground">{runs.error.message}</p>}
        {runs.data && recent.length === 0 && <p className="text-muted-foreground">No test or lint runs yet.</p>}
        <ul aria-label="Recent runs" className="divide-y divide-border border-t border-border empty:hidden">
          {recent.map(run => (
            <li key={run.id}>
              <RunRow run={run} inProject onClick={() => onSelectRun(run.id)} />
            </li>
          ))}
        </ul>
      </section>
      <CIRunsList project={project} onSelect={onSelectCIRun} />
    </div>
  );
}
