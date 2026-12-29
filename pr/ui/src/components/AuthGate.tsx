// Gates the dashboard in clerk mode: signed-out visitors sign in, and signed-in
// users pick an organization before any org-scoped request is made.
import { useEffect, useState, type ReactNode } from 'react';
import { OrganizationList, Show, SignIn, useOrganization, useUser } from '@clerk/react';
import { QueryClient, QueryClientProvider, useQueryClient } from '@tanstack/react-query';
import { EventSourceProvider } from '@flanksource/clicky-ui/hooks';
import { PRDialogProvider } from './PRDialogProvider';
import { createDashboardEventHub } from '../eventHub';

// AuthGate wraps the whole app, outside App, so pages App returns early for
// (processes, new todo) are gated too. Pending sessions count as signed out,
// so Clerk's sign-in finishes their tasks, such as choosing an organization.
export function AuthGate({ children }: { children: ReactNode }) {
  return (
    <Show when="signed-in" fallback={<Centered><SignIn routing="hash" /></Centered>}>
      <ActiveOrganization>{children}</ActiveOrganization>
    </Show>
  );
}

// SignedInGate asks for a sign-in only, for a page of the user's own that needs no active
// organization, and comes back to that page.
export function SignedInGate({ children }: { children: ReactNode }) {
  const { user } = useUser();
  const here = window.location.pathname + window.location.search;
  return (
    <Show when="signed-in" fallback={<Centered><SignIn routing="hash" forceRedirectUrl={here} signUpForceRedirectUrl={here} /></Centered>}>
      {user && <AccountQueryScope key={user.id}>{children}</AccountQueryScope>}
    </Show>
  );
}

function ActiveOrganization({ children }: { children: ReactNode }) {
  const { organization, membership } = useOrganization();
  const { user } = useUser();
  if (!organization) {
    return (
      <Centered>
        <OrganizationList hidePersonal afterSelectOrganizationUrl="/" />
      </Centered>
    );
  }
  if (!user) return null;
  const scope = `hosted:${organization.id}:${user.id}:${membership?.role ?? ''}`;
  return <AccountQueryScope key={scope}><PRDialogProvider scope={scope}>{children}</PRDialogProvider></AccountQueryScope>;
}

function AccountQueryScope({ children }: { children: ReactNode }) {
  const parent = useQueryClient();
  const [client] = useState(() => new QueryClient({ defaultOptions: parent.getDefaultOptions() }));
  const [openStream] = useState(createDashboardEventHub);
  useEffect(() => () => { void client.cancelQueries(); client.clear(); }, [client]);
  return <QueryClientProvider client={client}><EventSourceProvider value={openStream}>{children}</EventSourceProvider></QueryClientProvider>;
}

function Centered({ children }: { children: ReactNode }) {
  return <div className="flex min-h-screen items-center justify-center p-4">{children}</div>;
}
