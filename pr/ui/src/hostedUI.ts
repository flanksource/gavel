// Decides which parts of the dashboard a hosted (clerk mode) organization sees. The
// server serves only org-scoped routes there, so host-only views and controls are hidden.
import type { AuthMode } from './query';
import type { Tab } from './routes';

// hostedTabs are the tabs whose routes the hosted allowlist serves.
const hostedTabs: readonly Tab[] = ['prs', 'projects', 'todos', 'comments', 'runs'];

// hostedOnlyTabs exist only in hosted mode: a local dashboard runs nothing in a sandbox,
// and has no platform of organizations.
const hostedOnlyTabs: readonly Tab[] = ['runs', 'platform'];

function tabShown(mode: AuthMode, tab: Tab, platformAdmin: boolean): boolean {
  if (tab === 'platform') return mode === 'clerk' && platformAdmin;
  if (tab === 'settings') return mode === 'clerk';
  return mode === 'clerk' ? hostedTabs.includes(tab) : !hostedOnlyTabs.includes(tab);
}

// visibleTabs are the tabs the bar shows; the platform tab only to a platform admin. The
// organization settings page is opened from the organization menu, never the bar.
export function visibleTabs<T extends Tab>(mode: AuthMode, tabs: readonly T[], platformAdmin = false): T[] {
  return tabs.filter(tab => tab !== 'settings' && tabShown(mode, tab, platformAdmin));
}

// tabFor maps a requested tab to one the mode can show, so a link to a tab the mode
// doesn't have opens the PR tab instead of a page of errors. A hosted link to the
// platform tab opens it for anyone: it says why a non-admin can't read it.
export function tabFor(mode: AuthMode, tab: Tab): Tab {
  return tabShown(mode, tab, true) ? tab : 'prs';
}

// githubScopeVisible reports whether the GitHub org/project scope chooser is shown. A
// hosted org's repositories come from its GitHub App installations instead.
export function githubScopeVisible(mode: AuthMode): boolean {
  return mode !== 'clerk';
}

// hostControlsVisible reports whether controls that act on the host itself (the
// assistant, task and process managers, ~/.gavel.yaml settings) are shown.
export function hostControlsVisible(mode: AuthMode): boolean {
  return mode !== 'clerk';
}

// todoVisibilityVisible reports whether a todo's visibility (private to its creator, or
// public to the org) is shown and chosen. A local dashboard shows every todo.
export function todoVisibilityVisible(mode: AuthMode): boolean {
  return mode === 'clerk';
}

// Hosted runs allow a model override, not the full local runtime and preset editor.
export function runtimeChoiceVisible(mode: AuthMode): boolean {
  return mode !== 'clerk';
}

// promptRunsAvailable reports whether the dashboard can run library prompts: a hosted
// server doesn't serve POST /api/v1/prompt/run.
export function promptRunsAvailable(mode: AuthMode): boolean {
  return mode !== 'clerk';
}

// sandboxRunsVisible reports whether a todo's sandbox runs are shown. Only a hosted org's runs
// execute in sandboxes.
export function sandboxRunsVisible(mode: AuthMode): boolean {
  return mode === 'clerk';
}
