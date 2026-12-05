// Tests where Clerk's navigation goes in the dashboard: to and within the organization settings page in
// place, so the page doesn't reload, and anywhere else by loading the page.
import { afterEach, expect, it, vi } from 'vitest';
import { clerkPush, clerkReplace } from './clerkNavigation';

afterEach(() => {
  window.history.replaceState({}, '', '/');
});

function watch() {
  const windowNavigate = vi.fn();
  const popstate = vi.fn();
  window.addEventListener('popstate', popstate);
  return { windowNavigate, popstate, stop: () => window.removeEventListener('popstate', popstate) };
}

it('moves to and within the organization settings in place, telling the app the route changed', async () => {
  window.history.replaceState({}, '', '/prs');
  const { windowNavigate, popstate, stop } = watch();
  const length = window.history.length;

  await clerkPush('/settings', { windowNavigate });
  expect(window.location.pathname).toBe('/settings');
  await clerkPush('/settings/usage', { windowNavigate });
  expect(window.location.pathname).toBe('/settings/usage');
  expect(window.history.length, 'each section is a step back can return from').toBe(length + 2);
  await clerkReplace('/settings/sticky-sandboxes?tab=1', { windowNavigate });
  expect(`${window.location.pathname}${window.location.search}`).toBe('/settings/sticky-sandboxes?tab=1');
  expect(window.history.length, 'a replace adds no step').toBe(length + 2);

  expect(windowNavigate, 'the page is never reloaded').not.toHaveBeenCalled();
  expect(popstate).toHaveBeenCalledTimes(3);
  stop();
});

it('loads the page for anywhere else, as switching organization and signing out need a fresh page', async () => {
  window.history.replaceState({}, '', '/settings/usage');
  const { windowNavigate, popstate, stop } = watch();

  await clerkPush('/', { windowNavigate });
  await clerkReplace('/settings-elsewhere', { windowNavigate });

  expect(windowNavigate.mock.calls).toEqual([['/'], ['/settings-elsewhere']]);
  expect(window.location.pathname).toBe('/settings/usage');
  expect(popstate).not.toHaveBeenCalled();
  stop();
});
