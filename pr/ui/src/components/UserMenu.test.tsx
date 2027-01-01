import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { fireEvent, render, screen, waitFor, within } from '@testing-library/react';
import { afterEach, describe, expect, it, vi } from 'vitest';
import type { ReactNode } from 'react';
import { setAuthMode } from '../query';
import { GRABBER_HELP_TITLE } from './GrabberExtensionHelp';
import { UserMenu } from './UserMenu';

// Clerk's components are stand-ins: these tests cover what UserMenu renders in
// each auth mode, not Clerk's own behaviour.
vi.mock('@clerk/react', () => {
  const UserButton = ({ children }: { children?: ReactNode }) => <div data-testid="user-button">{children}</div>;
  UserButton.UserProfilePage = ({ label, url }: { label: string; url: string }) => (
    <div data-testid="profile-page" data-label={label} data-url={url} />
  );
  UserButton.MenuItems = ({ children }: { children?: ReactNode }) => <div data-testid="user-menu-items">{children}</div>;
  UserButton.Action = ({ label, onClick }: { label: string; onClick?: () => void }) => (
    <button type="button" onClick={onClick}>{label}</button>
  );
  const OrganizationSwitcher = (props: {
    hidePersonal?: boolean;
    afterSelectOrganizationUrl?: string;
    organizationProfileMode?: string;
    organizationProfileUrl?: string;
    children?: ReactNode;
  }) => (
    <div
      data-testid="organization-switcher"
      data-hide-personal={String(props.hidePersonal)}
      data-after={props.afterSelectOrganizationUrl}
      data-profile-mode={props.organizationProfileMode}
      data-profile-url={props.organizationProfileUrl}
    >
      {props.children}
    </div>
  );
  return {
    OrganizationSwitcher,
    UserButton,
    useAuth: () => ({ getToken: async () => 'fresh-token' }),
  };
});

function renderMenu() {
  const queryClient = new QueryClient({ defaultOptions: { queries: { retry: false } } });
  return render(
    <QueryClientProvider client={queryClient}>
      <UserMenu />
    </QueryClientProvider>,
  );
}

function stubMe(user: { name: string } | null) {
  const fetchMock = vi.fn(async () => new Response(JSON.stringify({ user, org: { slug: 'local' }, orgs: [] })));
  vi.stubGlobal('fetch', fetchMock);
  return fetchMock;
}

afterEach(() => {
  setAuthMode('none');
  vi.unstubAllGlobals();
});

describe('UserMenu', () => {
  it('shows the local login in none mode, without an org switcher', async () => {
    const fetchMock = stubMe({ name: 'Ada Lovelace' });
    renderMenu();
    expect(await screen.findByText('Ada Lovelace')).toBeTruthy();
    expect(fetchMock).toHaveBeenCalledWith('/api/me', { signal: expect.any(AbortSignal) });
    expect(screen.queryByTestId('organization-switcher')).toBeNull();
    expect(screen.queryByRole('button', { name: 'Connect GitHub' })).toBeNull();
  });

  it('opens the Grabber help from the local identity menu', async () => {
    stubMe({ name: 'Ada Lovelace' });
    renderMenu();
    fireEvent.click(await screen.findByRole('button', { name: 'User menu: Ada Lovelace' }));
    fireEvent.click(await screen.findByRole('menuitem', { name: /Grabber/ }));
    expect(await screen.findByText(GRABBER_HELP_TITLE)).toBeTruthy();
  });

  it('shows "local" in none mode when nobody is logged in', async () => {
    stubMe(null);
    renderMenu();
    expect(await screen.findByText('local')).toBeTruthy();
  });

  it('shows the Clerk org switcher and user button in clerk mode', async () => {
    const fetchMock = stubMe(null);
    setAuthMode('clerk', vi.fn());
    renderMenu();
    const switcher = screen.getByTestId('organization-switcher');
    expect(switcher.dataset.hidePersonal).toBe('true');
    expect(switcher.dataset.after).toBe('/');
    expect(screen.getByTestId('user-button')).toBeTruthy();
    expect(screen.getByRole('button', { name: 'Connect GitHub' })).toBeTruthy();
    const pages = screen.getAllByTestId('profile-page');
    expect(pages.map(page => [page.dataset.label, page.dataset.url])).toEqual([['SSH keys', 'ssh-keys'], ['Commit identity', 'commit-identity'], ['Model keys', 'model-keys'], ['Linked apps', 'linked-apps']]);
    // Managing the organization opens the settings page rather than a dialog.
    expect(switcher.dataset.profileMode).toBe('navigation');
    expect(switcher.dataset.profileUrl).toBe('/settings');
    expect(switcher.children).toHaveLength(0);
    // The local identity isn't read; Connect GitHub asks only whether this gavel has a GitHub App.
    await waitFor(() => expect(fetchMock).toHaveBeenCalled());
    expect(fetchMock.mock.calls.map(call => (call as unknown[])[0])).toEqual(['/api/github/app']);
  });

  it('adds a Grabber action to the Clerk user button that opens the Grabber help', async () => {
    stubMe(null);
    setAuthMode('clerk', vi.fn());
    renderMenu();
    const items = screen.getByTestId('user-menu-items');
    fireEvent.click(within(items).getByRole('button', { name: 'Grabber' }));
    expect(await screen.findByText(GRABBER_HELP_TITLE)).toBeTruthy();
  });
});
