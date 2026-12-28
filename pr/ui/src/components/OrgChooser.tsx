import { useEffect, useRef, useState } from 'react';
import { useQuery } from '@tanstack/react-query';
import type { MouseEvent as ReactMouseEvent } from 'react';
import { Button } from '@flanksource/clicky-ui/components';
import type { Org, Project, SearchConfig } from '../types';
import { UiCheck, UiChevronDown, UiChevronRight, UiEye, UiEyeClosed, UiFolder, UiGlobe, UiOrganization, UiUser } from '@flanksource/clicky-ui/icons';
import { HIDDEN_GITHUB_ORGS_FILTER, orgsQuery, userFilterQuery } from './oneShotQueries';

interface Props {
  config: SearchConfig;
  // Every configured project, hidden ones included: the picker is the one place
  // a hidden project can be shown again.
  projects: Project[];
  onChange: (partial: Partial<SearchConfig>) => void;
  onSetProjectHidden: (name: string, hidden: boolean) => void;
  onSetOrgHidden: (login: string, hidden: boolean) => void;
}

// OrgChooser is the dashboard-wide scope switcher. Projects bind their repos
// to PR results and their workspace to local views such as Todos; GitHub scopes
// retain the existing org-wide and personal browsing modes.
//
// Orgs are fetched lazily on first open via /api/orgs plus
// the hidden-github-orgs filter (GET /api/filters/hidden-github-orgs) —
// the server caches the underlying list for 5 minutes, so the dropdown
// stays snappy. Requesting the un-filtered list here lets the chooser
// render an inline "Manage hidden" section so users can unhide without
// juggling a second endpoint.

export function OrgChooser({ config, projects: allProjects, onChange, onSetProjectHidden, onSetOrgHidden }: Props) {
  const [open, setOpen] = useState(false);
  const [showHidden, setShowHidden] = useState(false);
  const [showHiddenProjects, setShowHiddenProjects] = useState(false);
  const rootRef = useRef<HTMLDivElement>(null);
  const orgsResult = useQuery({ ...orgsQuery(), enabled: open });
  const hiddenOrgsResult = useQuery({ ...userFilterQuery(HIDDEN_GITHUB_ORGS_FILTER), enabled: open });
  const orgs: Org[] = orgsResult.data ?? [];
  const loading = (orgsResult.isPending || hiddenOrgsResult.isPending) && open;
  const queryError = orgsResult.error ?? hiddenOrgsResult.error;
  const err = queryError instanceof Error ? queryError.message : null;

  // Close on outside click — the dropdown is anchored to the button so a
  // stray click should dismiss rather than trap the user.
  useEffect(() => {
    if (!open) return;
    const onDown = (e: MouseEvent) => {
      if (rootRef.current && !rootRef.current.contains(e.target as Node)) {
        setOpen(false);
      }
    };
    document.addEventListener('mousedown', onDown);
    return () => document.removeEventListener('mousedown', onDown);
  }, [open]);

  // Hidden orgs are the server-side hidden-github-orgs filter, not config.
  const hiddenSet = new Set(hiddenOrgsResult.data?.values);
  const visibleOrgs = orgs.filter(o => !hiddenSet.has(o.login));
  const hiddenOrgs = orgs.filter(o => hiddenSet.has(o.login));

  const projects = allProjects.filter(project => !project.hidden);
  const hiddenProjects = allProjects.filter(project => project.hidden);
  const activeProject = config.project || '';
  const projectRepos = Array.from(new Set(projects.flatMap(project => project.repos)));
  // Like scopePRSearch, explicit repositories take precedence over the startup --all flag.
  const repos = new Set(config.repos);
  const repoScope = !activeProject && repos.size > 0;
  const allProjectsSelected = repoScope && repos.size === projectRepos.length
    && projectRepos.every(repo => repos.has(repo));
  const githubScope = !activeProject && !repoScope;
  const personal = githubScope && !config.all;
  const activeOrg = githubScope && config.all ? config.org : undefined;
  const allOrgs = githubScope && !personal && !activeOrg;
  let label: string;
  if (activeProject) {
    label = activeProject;
  } else if (allProjectsSelected) {
    label = 'All projects';
  } else if (repoScope) {
    label = repos.size === 1 ? config.repos[0] : `${repos.size} repositories`;
  } else if (personal) {
    label = '@me';
  } else if (activeOrg) {
    label = activeOrg;
  } else {
    label = 'All orgs';
  }
  const activeOrgMeta = activeOrg ? orgs.find(o => o.login === activeOrg) : undefined;

  function chooseProject(project: Project) {
    onChange({ project: project.name, repos: project.repos, org: '', all: false });
    setOpen(false);
  }

  function chooseAllProjects() {
    onChange({ project: '', repos: projectRepos, org: '', all: false });
    setOpen(false);
  }

  function chooseOrg(login: string) {
    // Selecting an org implies org-wide mode. Clear the repo list because
    // old repo filters are almost always from a different org.
    onChange({ project: '', org: login, all: true, repos: [] });
    setOpen(false);
  }

  function chooseMe() {
    onChange({ project: '', org: '', all: false, repos: [] });
    setOpen(false);
  }

  // Org-wide browsing without pinning a specific org — daemon's
  // ResolveDefaultOrg picks one (skipping ignored orgs) each search.
  function chooseAllOrgs() {
    onChange({ project: '', org: '', all: true, repos: [] });
    setOpen(false);
  }

  function hideOrg(login: string, e: ReactMouseEvent) {
    e.stopPropagation(); // don't also select it
    onSetOrgHidden(login, true);
    // If the user just hid the currently-selected org, drop back to @me so the
    // next poll doesn't keep fetching PRs from a hidden org.
    if (activeOrg === login) onChange({ org: '', all: false, repos: [] });
  }

  function unhideOrg(login: string, e: ReactMouseEvent) {
    e.stopPropagation();
    onSetOrgHidden(login, false);
  }

  function setProjectHidden(name: string, hidden: boolean, e: ReactMouseEvent) {
    e.stopPropagation(); // don't also select it
    onSetProjectHidden(name, hidden);
  }

  const HiddenChevron = showHidden ? UiChevronDown : UiChevronRight;
  const HiddenProjectsChevron = showHiddenProjects ? UiChevronDown : UiChevronRight;

  return (
    <div className="relative min-w-0" ref={rootRef}>
      <Button
        variant="ghost"
        className="inline-flex max-w-full items-center justify-start gap-1.5 text-xs h-auto px-2 py-1 rounded border border-border text-muted-foreground hover:bg-muted transition-colors"
        onClick={() => setOpen(!open)}
        title="Switch project / GitHub scope"
      >
        {activeProject || repoScope ? (
          <UiFolder className="shrink-0 text-sm" />
        ) : activeOrgMeta?.avatarUrl ? (
          <img src={activeOrgMeta.avatarUrl} alt={activeOrg} className="w-4 h-4 rounded-sm" />
        ) : (
          <UiOrganization className="shrink-0 text-sm" />
        )}
        <span className="truncate font-medium">{label}</span>
        <UiChevronDown className="shrink-0 text-[10px]" />
      </Button>

      {open && (
        <div className="absolute top-full right-0 mt-1 max-h-[min(32rem,calc(100vh-4rem))] w-72 overflow-y-auto bg-popover rounded-lg shadow-lg border border-border z-50 py-1 text-sm">
          {repoScope && !allProjectsSelected && (
            <details className="border-b border-border px-3 py-2 text-xs">
              <summary className="cursor-pointer text-primary">Searching {repos.size} {repos.size === 1 ? 'repository' : 'repositories'}</summary>
              <ul className="mt-1 break-all text-muted-foreground">
                {Array.from(repos, repo => <li key={repo}>{repo}</li>)}
              </ul>
            </details>
          )}
          {allProjects.length > 0 && (
            <>
              <div className="px-3 pb-1 pt-1.5 text-[10px] font-semibold uppercase tracking-wide text-muted-foreground">
                Projects
              </div>
              {projects.length > 0 && (
                <Button
                  variant="ghost"
                  className={`w-full flex items-center justify-start gap-2 h-auto px-3 py-1.5 text-left transition-colors ${
                    allProjectsSelected ? 'bg-primary/10 text-primary' : 'hover:bg-muted text-foreground'
                  }`}
                  aria-label="Filter by all projects"
                  aria-pressed={allProjectsSelected}
                  onClick={chooseAllProjects}
                >
                  <UiFolder className="shrink-0 text-base" />
                  <span className="min-w-0 flex-1 truncate">All projects</span>
                  {allProjectsSelected && <UiCheck className="text-xs" />}
                </Button>
              )}
              {projects.map(project => {
                const selected = activeProject === project.name;
                return (
                  <div
                    key={project.name}
                    className={`group flex items-center gap-2 pr-3 transition-colors ${
                      selected ? 'bg-primary/10 text-primary' : 'hover:bg-muted text-foreground'
                    }`}
                  >
                    <Button
                      variant="ghost"
                      className="flex-1 min-w-0 flex items-center justify-start gap-2 h-auto pl-3 pr-0 py-1.5 text-left"
                      aria-label={`Filter by ${project.name} project`}
                      onClick={() => chooseProject(project)}
                    >
                      <UiFolder className="shrink-0 text-base" />
                      <span className="min-w-0 flex-1 truncate">{project.name}</span>
                      {selected && <UiCheck className="text-xs" />}
                    </Button>
                    <Button
                      variant="ghost"
                      className="h-auto p-0 opacity-0 group-hover:opacity-100 text-muted-foreground hover:text-red-500 transition-opacity"
                      title={`Hide ${project.name} from project lists`}
                      aria-label={`Hide ${project.name} project`}
                      onClick={(e: ReactMouseEvent) => setProjectHidden(project.name, true, e)}
                    >
                      <UiEyeClosed className="text-xs" />
                    </Button>
                  </div>
                );
              })}
              {hiddenProjects.length > 0 && (
                <>
                  <Button
                    variant="ghost"
                    className="w-full flex items-center justify-start gap-2 h-auto px-3 py-1.5 text-xs text-muted-foreground hover:bg-muted"
                    onClick={() => setShowHiddenProjects(v => !v)}
                  >
                    <HiddenProjectsChevron className="text-[10px]" />
                    <span className="flex-1 text-left">Manage hidden ({hiddenProjects.length})</span>
                  </Button>
                  {showHiddenProjects && hiddenProjects.map(project => (
                    <div
                      key={project.name}
                      className="group flex items-center gap-2 px-3 py-1.5 text-xs text-muted-foreground hover:bg-muted"
                    >
                      <UiFolder className="shrink-0 text-base opacity-60" />
                      <span className="flex-1 truncate">{project.name}</span>
                      <Button
                        variant="ghost"
                        className="h-auto p-0 text-muted-foreground hover:text-primary transition-colors"
                        title={`Unhide ${project.name}`}
                        aria-label={`Unhide ${project.name} project`}
                        onClick={(e: ReactMouseEvent) => setProjectHidden(project.name, false, e)}
                      >
                        <UiEye className="text-xs" />
                      </Button>
                    </div>
                  ))}
                </>
              )}
              <div className="border-t border-border my-1" />
            </>
          )}

          <div className="px-3 pb-1 pt-1.5 text-[10px] font-semibold uppercase tracking-wide text-muted-foreground">
            GitHub scope
          </div>
          <Button
            variant="ghost"
            className={`w-full flex items-center justify-start gap-2 h-auto px-3 py-1.5 text-left transition-colors ${
              personal
                ? 'bg-primary/10 text-primary'
                : 'hover:bg-muted text-foreground'
            }`}
            aria-pressed={personal}
            onClick={chooseMe}
          >
            <UiUser className="text-base" />
            <span className="flex-1">@me (my PRs)</span>
            {personal && <UiCheck className="text-xs" />}
          </Button>

          <Button
            variant="ghost"
            className={`w-full flex items-center justify-start gap-2 h-auto px-3 py-1.5 text-left transition-colors ${
              allOrgs ? 'bg-primary/10 text-primary' : 'hover:bg-muted text-foreground'
            }`}
            aria-pressed={allOrgs}
            onClick={chooseAllOrgs}
          >
            <UiGlobe className="text-base" />
            <span className="flex-1">All orgs (default)</span>
            {allOrgs && <UiCheck className="text-xs" />}
          </Button>

          <div className="border-t border-border my-1" />

          {loading && <div className="px-3 py-2 text-xs text-muted-foreground">Loading orgs…</div>}
          {err && <div className="px-3 py-2 text-xs text-red-500">{err}</div>}
          {!loading && !err && visibleOrgs.length === 0 && hiddenOrgs.length === 0 && (
            <div className="px-3 py-2 text-xs text-muted-foreground">No orgs — token has no org memberships</div>
          )}
          {visibleOrgs.map(o => {
            const selected = activeOrg === o.login;
            return (
              <div
                key={o.login}
                className={`group flex items-center gap-2 px-3 py-1.5 transition-colors ${
                  selected ? 'bg-primary/10 text-primary' : 'hover:bg-muted text-foreground'
                }`}
              >
                <Button
                  variant="ghost"
                  className="flex-1 flex items-center justify-start gap-2 h-auto p-0 text-left"
                  aria-label={`Select ${o.login} organization`}
                  onClick={() => chooseOrg(o.login)}
                >
                  {o.avatarUrl
                    ? <img src={o.avatarUrl} alt={o.login} className="w-4 h-4 rounded-sm shrink-0" />
                    : <UiOrganization className="text-base" />}
                  <span className="flex-1 truncate">{o.login}</span>
                  {selected && <UiCheck className="text-xs" />}
                </Button>
                <Button
                  variant="ghost"
                  className="h-auto p-0 opacity-0 group-hover:opacity-100 text-muted-foreground hover:text-red-500 transition-opacity"
                  title={`Hide ${o.login} from this list`}
                  onClick={(e: ReactMouseEvent) => hideOrg(o.login, e)}
                >
                  <UiEyeClosed className="text-xs" />
                </Button>
              </div>
            );
          })}

          {hiddenOrgs.length > 0 && (
            <>
              <div className="border-t border-border my-1" />
              <Button
                variant="ghost"
                className="w-full flex items-center justify-start gap-2 h-auto px-3 py-1.5 text-xs text-muted-foreground hover:bg-muted"
                onClick={() => setShowHidden(v => !v)}
              >
                <HiddenChevron className="text-[10px]" />
                <span className="flex-1 text-left">Manage hidden ({hiddenOrgs.length})</span>
              </Button>
              {showHidden && hiddenOrgs.map(o => (
                <div
                  key={o.login}
                  className="group flex items-center gap-2 px-3 py-1.5 text-xs text-muted-foreground hover:bg-muted"
                >
                  {o.avatarUrl
                    ? <img src={o.avatarUrl} alt={o.login} className="w-4 h-4 rounded-sm shrink-0 opacity-60" />
                    : <UiOrganization className="text-base" />}
                  <span className="flex-1 truncate">{o.login}</span>
                  <Button
                    variant="ghost"
                    className="h-auto p-0 text-muted-foreground hover:text-primary transition-colors"
                    title={`Unhide ${o.login}`}
                    onClick={(e: ReactMouseEvent) => unhideOrg(o.login, e)}
                  >
                    <UiEye className="text-xs" />
                  </Button>
                </div>
              ))}
            </>
          )}
        </div>
      )}
    </div>
  );
}
