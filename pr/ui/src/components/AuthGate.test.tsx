import { act, render, screen } from '@testing-library/react';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { useEffect, type ReactNode } from 'react';
import { useEventSourceFactory } from '@flanksource/clicky-ui/hooks';
import { AuthGate, SignedInGate } from './AuthGate';
import { queryKeys } from '../query';
import { QueryClient, QueryClientProvider, useQueryClient } from '@tanstack/react-query';

// Clerk's components are stand-ins: these tests cover which one AuthGate shows
// for each sign-in state, not Clerk's own behaviour.
const clerk = vi.hoisted(() => ({ signedIn: false, organization: null as null | { id: string }, user: { id: 'user-a' }, role: 'org:member' }));
vi.mock('@clerk/react', () => ({
  Show: ({ when, fallback, children }: { when: string; fallback?: ReactNode; children: ReactNode }) =>
    (when === 'signed-in') === clerk.signedIn ? <>{children}</> : <>{fallback}</>,
  SignIn: (props: { routing?: string; forceRedirectUrl?: string }) => <div data-testid="sign-in" data-routing={props.routing} data-after={props.forceRedirectUrl} />,
  OrganizationList: (props: { hidePersonal?: boolean; afterSelectOrganizationUrl?: string }) => (
    <div data-testid="organization-list" data-hide-personal={String(props.hidePersonal)} data-after={props.afterSelectOrganizationUrl} />
  ),
  useOrganization: () => ({ organization: clerk.organization, membership: { role: clerk.role }, isLoaded: true }),
  useUser: () => ({ user: clerk.user }),
}));

describe('AuthGate', () => {
  beforeEach(() => {
    clerk.signedIn = false;
    clerk.user = { id: 'user-a' };
    clerk.organization = null;
    clerk.role = 'org:member';
  });

  afterEach(() => { vi.useRealTimers(); vi.unstubAllGlobals(); });

  it('asks a signed-out visitor to sign in', () => {
    render(<QueryClientProvider client={new QueryClient()}><AuthGate><div>dashboard</div></AuthGate></QueryClientProvider>);
    expect(screen.getByTestId('sign-in').dataset.routing).toBe('hash');
    expect(screen.queryByText('dashboard')).toBeNull();
  });

  it('asks a signed-in user without an active organization to pick one', () => {
    clerk.signedIn = true;
    render(<QueryClientProvider client={new QueryClient()}><AuthGate><div>dashboard</div></AuthGate></QueryClientProvider>);
    const list = screen.getByTestId('organization-list');
    expect(list.dataset.hidePersonal).toBe('true');
    expect(list.dataset.after).toBe('/');
    expect(screen.queryByText('dashboard')).toBeNull();
  });

  it('brings a page that needs no organization back after the sign-in', () => {
    window.history.replaceState({}, '', '/link-app?client=client_1');
    const root = new QueryClient();
    const page = () => <QueryClientProvider client={root}><SignedInGate><div>link</div></SignedInGate></QueryClientProvider>;
    const view = render(page());
    expect(screen.getByTestId('sign-in').dataset.after).toBe('/link-app?client=client_1');
    clerk.signedIn = true;
    view.rerender(page());
    expect(screen.getByText('link')).toBeTruthy();
    window.history.replaceState({}, '', '/');
  });

  it('drops app links and organizations when the signed-in user changes in place', () => {
    clerk.signedIn = true;
    const root = new QueryClient();
    function Links() {
      const client = useQueryClient();
      if (clerk.user.id === 'user-a') {
        client.setQueryData(queryKeys.appLinks(), 'Books');
        client.setQueryData(queryKeys.memberOrgs(), 'Alpha');
      }
      return <div>{client.getQueryData<string>(queryKeys.appLinks())} {client.getQueryData<string>(queryKeys.memberOrgs())}</div>;
    }
    const page = () => <QueryClientProvider client={root}><SignedInGate><Links /></SignedInGate></QueryClientProvider>;
    const view = render(page());
    expect(screen.getByText('Books Alpha')).toBeTruthy();
    clerk.user = { id: 'user-b' };
    view.rerender(page());
    expect(screen.queryByText(/Books|Alpha/)).toBeNull();
  });

  it('shows the dashboard once an organization is active', () => {
    clerk.signedIn = true;
    clerk.organization = { id: 'org_a' };
    render(<QueryClientProvider client={new QueryClient()}><AuthGate><div>dashboard</div></AuthGate></QueryClientProvider>);
    expect(screen.getByText('dashboard')).toBeTruthy();
  });

  it('clears cached private data when the active organization changes', () => {
    clerk.signedIn = true;
    clerk.organization = { id: 'org_a' };
    const clients: QueryClient[] = [];
    function Probe() {
      const client = useQueryClient();
      clients.push(client);
      return <div>{String(client.getQueryData(['private']) ?? 'empty')}</div>;
    }
    const root = new QueryClient();
    const tree = <QueryClientProvider client={root}><AuthGate><Probe /></AuthGate></QueryClientProvider>;
    const view = render(tree);
    const first = clients.at(-1)!;
    first.setQueryData(['private'], 'confidential');
    clerk.organization = { id: 'org_b' };
    view.rerender(<QueryClientProvider client={root}><AuthGate><Probe /></AuthGate></QueryClientProvider>);
    expect(clients.at(-1)).not.toBe(first);
    expect(first.getQueryData(['private'])).toBeUndefined();
    expect(screen.getByText('empty')).toBeTruthy();
  });

  it('replaces the account cache and event hub when the active role changes', () => {
    vi.useFakeTimers();
    clerk.signedIn = true;
    clerk.organization = { id: 'org_a' };
    clerk.role = 'org:admin';
    const clients: QueryClient[] = [];
    const connections: FakeNativeSource[] = [];
    class FakeNativeSource extends EventTarget {
      readonly close = vi.fn();
      constructor() { super(); connections.push(this); }
    }
    vi.stubGlobal('EventSource', FakeNativeSource);
    function Probe() {
      const client = useQueryClient();
      const factory = useEventSourceFactory();
      clients.push(client);
      useEffect(() => {
        const stream = factory('/api/v1/sessions/changes');
        return () => stream.close();
      }, [factory]);
      return null;
    }
    const root = new QueryClient();
    const view = render(<QueryClientProvider client={root}><AuthGate><Probe /></AuthGate></QueryClientProvider>);
    const first = clients.at(-1)!;
    first.setQueryData(['private'], 'admin-only');
    clerk.role = 'org:member';
    view.rerender(<QueryClientProvider client={root}><AuthGate><Probe /></AuthGate></QueryClientProvider>);

    expect(clients.at(-1)).not.toBe(first);
    expect(first.getQueryData(['private'])).toBeUndefined();
    expect(connections).toHaveLength(2);
    act(() => { vi.advanceTimersByTime(1000); });
    expect(connections[0].close).toHaveBeenCalledTimes(1);
    expect(connections[1].close).not.toHaveBeenCalled();
  });
});
