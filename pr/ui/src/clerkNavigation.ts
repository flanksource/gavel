// Where Clerk's navigation goes in the dashboard: to and within the organization settings page in place,
// as the app's own tabs change, and anywhere else by loading the page.
import { settingsPath } from './components/OrganizationSettings';

interface ClerkNavigation {
  windowNavigate: (to: URL | string) => void;
}

// inSettings is whether to is the organization settings page or one of its sections.
function inSettings(to: string): boolean {
  const { pathname } = new URL(to, window.location.origin);
  return pathname === settingsPath || pathname.startsWith(`${settingsPath}/`);
}

// move goes to settings in place and tells the app, which reads its route on popstate. Anywhere else
// loads the page: switching organization and signing out need a fresh page, which clears the
// previous organization's cached queries and reopens the event streams.
function move(to: string, navigation: ClerkNavigation | undefined, history: 'push' | 'replace') {
  if (!inSettings(to)) {
    (navigation?.windowNavigate ?? (url => window.location.assign(url)))(to);
    return;
  }
  if (history === 'push') window.history.pushState({}, '', to);
  else window.history.replaceState({}, '', to);
  window.dispatchEvent(new PopStateEvent('popstate'));
}

export function clerkPush(to: string, navigation?: ClerkNavigation) {
  move(to, navigation, 'push');
}

export function clerkReplace(to: string, navigation?: ClerkNavigation) {
  move(to, navigation, 'replace');
}
