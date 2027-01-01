// Apps that run agents as the signed-in user: the page where an app sends them to approve it, and the
// Linked apps page of Clerk's user profile. Anyone can register an app under any name, so the page
// leads with what the app can't make up: its client ID and the host its tools are at. An app whose
// tools ask for a sign-in also has the user sign in to them here, on a page that says where.
import { useEffect, useRef, useState, type ReactNode } from 'react';
import { OrganizationList, useAuth, useOrganization } from '@clerk/react';
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { Button } from '@flanksource/clicky-ui/components';
import { fetchJSON, HttpError, mutationJSON, queryKeys } from '../query';
import { PersonalModelKeysPanel } from './PersonalModelKeysPanel';

export const linkAppPath = '/link-app';
export const signInCallbackPath = `${linkAppPath}/callback`;

interface Place {
  id: string;
  name: string;
}

export interface AppLink {
  clientId: string;
  name: string;
  mcpUrl: string;
  mcpHost: string;
  status: 'pending' | 'approved';
  // How turns are let in to the app's tools: with a token of the app's, or the user's own sign-in.
  mcpAuth: 'token' | 'oauth';
  mcpSignIn: '' | 'required' | 'signed_in' | 'not_needed';
  organization: Place | null;
  workspace: Place | null;
  createdAt: string;
  approvedAt: string | null;
}

interface SignIn {
  status: 'required' | 'not_needed';
  url?: string;
  host?: string;
}

interface Target {
  organization: string;
  workspace: string;
}

const linkPage = (clientId: string) => `${linkAppPath}?client=${encodeURIComponent(clientId)}`;
const linkURL = (action: 'app' | 'approve' | 'sign-in', clientId: string) => `/api/agent-links/${action}?client=${encodeURIComponent(clientId)}`;
const selectClass = 'w-full rounded border border-border bg-background px-2 py-1 text-sm';

function useLinkChanges(link: AppLink, onDone: (outcome: 'approved' | 'removed') => void) {
  const queryClient = useQueryClient();
  const refresh = () => queryClient.invalidateQueries({ queryKey: queryKeys.appLinks() });
  const approve = useMutation({
    // The server refuses the approval when the app changed its name or URL since this page showed them.
    mutationFn: (target: Target) => mutationJSON<AppLink>({
      url: linkURL('approve', link.clientId), method: 'POST', body: { name: link.name, mcpUrl: link.mcpUrl, mcpAuth: link.mcpAuth, ...target }, context: 'approve the app',
    }),
    onSuccess: () => { onDone('approved'); return refresh(); },
    onError: refresh,
  });
  const remove = useMutation({
    mutationFn: () => mutationJSON<void>({ url: linkURL('app', link.clientId), method: 'DELETE', context: `unlink ${link.name}` }),
    onSuccess: () => { onDone('removed'); return refresh(); },
  });
  return { approve, remove, pending: approve.isPending || remove.isPending, error: approve.error ?? remove.error };
}

// TargetPicker asks where the app's agents run. It starts empty, so nothing is approved for a place
// the user didn't pick.
function TargetPicker({ action, disabled, onPick, children }: { action: string; disabled: boolean; onPick: (target: Target) => void; children?: ReactNode }) {
  const [organization, setOrganization] = useState('');
  const [workspace, setWorkspace] = useState('');
  const orgs = useQuery({
    queryKey: queryKeys.memberOrgs(),
    queryFn: ({ signal }) => fetchJSON<Array<{ id: string; name: string; slug: string }>>({ url: '/api/auth/orgs', signal, context: 'load your organizations' }),
  });
  const workspaces = useQuery({
    queryKey: queryKeys.appLinkWorkspaces(organization),
    enabled: organization !== '',
    queryFn: ({ signal }) => fetchJSON<Place[]>({ url: `/api/agent-links/workspaces?organization=${encodeURIComponent(organization)}`, signal, context: 'load the repositories' }),
  });
  const error = orgs.error ?? workspaces.error;
  return (
    <div className="flex flex-col gap-3">
      <label className="flex flex-col gap-1">
        <span>Organization</span>
        <select className={selectClass} value={organization} disabled={disabled} onChange={event => { setOrganization(event.target.value); setWorkspace(''); }}>
          <option value="">Choose an organization</option>
          {(orgs.data ?? []).map(org => <option key={org.id} value={org.id}>{org.name || org.slug}</option>)}
        </select>
      </label>
      <label className="flex flex-col gap-1">
        <span>Repository</span>
        <select className={selectClass} value={workspace} disabled={disabled || !workspaces.data} onChange={event => setWorkspace(event.target.value)}>
          <option value="">Choose a repository</option>
          {(workspaces.data ?? []).map(repo => <option key={repo.id} value={repo.id}>{repo.name}</option>)}
        </select>
      </label>
      {workspaces.data?.length === 0 && <p className="text-muted-foreground">This organization has no repositories in Gavel yet.</p>}
      {error && <p className="text-destructive">{error.message}</p>}
      <div className="flex gap-2">
        <Button type="button" disabled={disabled || !workspace} onClick={() => onPick({ organization, workspace })}>{action}</Button>
        {children}
      </div>
    </div>
  );
}

function AppFacts({ link }: { link: AppLink }) {
  return (
    <dl className="flex flex-col gap-3 rounded border border-border p-3">
      <div>
        <dt className="text-xs text-muted-foreground">Its tools are at</dt>
        <dd className="break-all font-mono text-lg font-semibold">{link.mcpHost}</dd>
      </div>
      <div>
        <dt className="text-xs text-muted-foreground">It calls itself (not verified)</dt>
        <dd className="break-words">{link.name}</dd>
      </div>
      <div>
        <dt className="text-xs text-muted-foreground">Client ID</dt>
        <dd className="break-all font-mono text-xs">{link.clientId}</dd>
      </div>
    </dl>
  );
}

function ReviewLink({ link, onDecline }: { link: AppLink; onDecline: () => void }) {
  const { approve, remove, pending, error } = useLinkChanges(link, outcome => {
    if (outcome === 'removed') onDecline();
  });
  return (
    <>
      <h1 className="text-lg font-semibold">An app wants to run agents as you</h1>
      <AppFacts link={link} />
      <p>Gavel hasn't checked this app: anyone can register one under any name. Approve it only if you started this from the app and know the address above.</p>
      <ul className="list-disc space-y-1 pl-5">
        <li>The app can run agents in the repository you pick, whenever it wants, with your own model key. You pay for their model calls.</li>
        <li>The agents can read the repository and use the app's tools, so the app can learn what is in it.</li>
        <li>They can't push, commit or change anything in Gavel.</li>
        {link.mcpAuth === 'oauth' && <li>After you approve, you sign in to the app's tools. Gavel keeps that sign-in for the app's agents until you unlink it.</li>}
      </ul>
      <TargetPicker action="Approve" disabled={pending} onPick={target => approve.mutate(target)}>
        <Button type="button" variant="outline" disabled={pending} onClick={() => remove.mutate()}>Decline</Button>
      </TargetPicker>
      {error && <p className="text-destructive">{error.message}</p>}
    </>
  );
}

// SignInStep signs the user in to the app's tools: it finds where, names the host, and goes there only
// when the user says so.
function SignInStep({ link }: { link: AppLink }) {
  const queryClient = useQueryClient();
  const find = useMutation({
    mutationFn: () => mutationJSON<SignIn>({ url: linkURL('sign-in', link.clientId), method: 'POST', context: 'find where to sign in' }),
    onSuccess: found => (found.status === 'not_needed' ? queryClient.invalidateQueries({ queryKey: queryKeys.appLinks() }) : undefined),
  });
  const page = find.data?.url;
  return (
    <section aria-label="Sign in to the app's tools" className="flex flex-col gap-3 rounded border border-border p-3">
      <p>{link.mcpSignIn === 'signed_in' ? "You are signed in to the app's tools." : "The app's tools need you to sign in before its agents can use them."}</p>
      {page ? (
        <>
          <p className="text-muted-foreground">The app chose this page. Sign in only if you know the address.</p>
          <Button type="button" className="h-auto whitespace-normal break-all" onClick={() => window.location.assign(page)}>Sign in at {find.data?.host}</Button>
        </>
      ) : (
        <Button type="button" variant={link.mcpSignIn === 'signed_in' ? 'outline' : 'default'} disabled={find.isPending} onClick={() => find.mutate()}>
          {link.mcpSignIn === 'signed_in' ? 'Sign in again' : 'Continue to sign in'}
        </Button>
      )}
      {find.error && <p className="text-destructive">{find.error.message}</p>}
    </section>
  );
}

const signInStates = { required: "Not signed in to its tools", signed_in: 'Signed in to its tools', not_needed: 'Its tools need no sign-in' };

function LinkedApp({ link }: { link: AppLink }) {
  const [moving, setMoving] = useState(false);
  const { approve, remove, pending, error } = useLinkChanges(link, () => setMoving(false));
  const place = link.organization ? `${link.organization.name} / ${link.workspace?.name ?? 'a repository that is gone'}` : 'an organization you left';
  return (
    <section aria-label={link.name} className="flex flex-col gap-3 rounded border border-border p-3">
      <div className="min-w-0">
        <div className="break-words font-medium">{link.name}</div>
        <div className="break-all font-mono text-xs text-muted-foreground">{link.mcpHost}</div>
        <div className="break-all font-mono text-xs text-muted-foreground">{link.clientId}</div>
        <div className="text-xs text-muted-foreground">{link.status === 'approved' ? `Runs agents in ${place}` : 'Waits for your approval'}</div>
        {link.mcpSignIn && <div className="text-xs text-muted-foreground">{signInStates[link.mcpSignIn]}</div>}
      </div>
      <div className="flex gap-2">
        {link.status === 'approved' ? (
          <Button type="button" variant="outline" disabled={pending} onClick={() => setMoving(!moving)}>Change repository</Button>
        ) : (
          <a className="self-center text-primary underline" href={linkPage(link.clientId)}>Review</a>
        )}
        {(link.mcpSignIn === 'required' || link.mcpSignIn === 'signed_in') && window.location.pathname !== linkAppPath && (
          <a className="self-center text-primary underline" href={linkPage(link.clientId)}>{link.mcpSignIn === 'required' ? 'Sign in' : 'Sign in again'}</a>
        )}
        <Button type="button" variant="outline" disabled={pending} onClick={() => remove.mutate()}>Unlink</Button>
      </div>
      {moving && (
        <>
          <p className="text-muted-foreground">Changing the repository stops the agents the app runs now, and it can't continue its earlier sessions.</p>
          <TargetPicker action="Change" disabled={pending} onPick={target => approve.mutate(target)} />
        </>
      )}
      {error && <p className="text-destructive">{error.message}</p>}
    </section>
  );
}

// LinkedAppsPanel lists the user's apps, in the user profile.
export function LinkedAppsPanel() {
  const links = useQuery({
    queryKey: queryKeys.appLinks(),
    queryFn: ({ signal }) => fetchJSON<AppLink[]>({ url: '/api/agent-links', signal, context: 'load your linked apps' }),
  });
  if (links.error instanceof HttpError && links.error.status === 404) {
    return <p className="text-sm text-muted-foreground">This Gavel server runs no agents for other apps.</p>;
  }
  return (
    <div className="flex flex-col gap-4 text-sm">
      <p className="text-muted-foreground">These apps can run agents in a repository of yours, with your own model key. Unlinking one stops the agents it runs now.</p>
      {links.error && <p className="text-destructive">{links.error.message}</p>}
      {links.data?.length === 0 && <p>No apps are linked.</p>}
      {(links.data ?? []).map(link => <LinkedApp key={link.clientId} link={link} />)}
    </div>
  );
}

function closePopup() {
  if (window.opener) window.close();
}

function CenteredPage({ children }: { children: ReactNode }) {
  return (
    <main className="flex min-h-screen items-center justify-center p-4">
      <div className="flex w-full max-w-md flex-col gap-4 text-sm">{children}</div>
    </main>
  );
}

// SignInCallbackPage is where a sign-in service sends the user back. The answer goes to the server
// with a fresh session token, as the session cookie may have lapsed meanwhile, and out of the address
// bar and the history, as it holds a code.
export function SignInCallbackPage() {
  const { getToken } = useAuth();
  const queryClient = useQueryClient();
  const sent = useRef(false);
  const finish = useMutation({
    mutationFn: async (query: string) => mutationJSON<AppLink>({
      url: '/api/agent-links/sign-in/finish', method: 'POST', token: (await getToken()) ?? undefined, body: { query }, context: 'finish the sign-in',
    }),
    onSuccess: async () => {
      await queryClient.invalidateQueries({ queryKey: queryKeys.appLinks() });
      closePopup();
    },
  });
  useEffect(() => {
    if (sent.current) return;
    sent.current = true;
    const query = window.location.search;
    window.history.replaceState({}, '', signInCallbackPath);
    finish.mutate(query);
  });
  if (finish.error) {
    return (
      <CenteredPage>
        <p className="text-destructive">{finish.error.message}</p>
        <p>Start again from the app, or from Linked apps in your Gavel profile.</p>
      </CenteredPage>
    );
  }
  if (!finish.data) return <CenteredPage><p className="text-muted-foreground">Finishing the sign-in…</p></CenteredPage>;
  return (
    <CenteredPage>
      <h1 className="text-lg font-semibold">You are signed in to the tools of {finish.data.name}</h1>
      <p>You can close this window and return to the app.</p>
    </CenteredPage>
  );
}

function LinkedAppKeys({ link, onDone }: { link: AppLink; onDone: () => void }) {
  const { isLoaded, organization } = useOrganization();
  if (!isLoaded) return <p>Loading your organization…</p>;
  if (!organization) {
    return (
      <>
        <p>Choose an active organization to set up your personal model key. This won’t change the linked repository.</p>
        <OrganizationList hidePersonal afterSelectOrganizationUrl={linkPage(link.clientId)} />
      </>
    );
  }
  return (
    <>
      <PersonalModelKeysPanel linkedApp />
      {link.mcpAuth === 'token' && <Button type="button" onClick={onDone}>Done</Button>}
    </>
  );
}

// LinkAppPage is where an app sends its user, usually in a pop-up, to approve it. It never goes back
// to an address the app gave: it closes itself, or asks the user to return.
export function LinkAppPage({ search = window.location.search }: { search?: string }) {
  const client = new URLSearchParams(search).get('client') ?? '';
  const [outcome, setOutcome] = useState<'approved' | 'removed' | null>(null);
  const link = useQuery({
    queryKey: queryKeys.appLink(client),
    enabled: client !== '' && outcome === null,
    queryFn: ({ signal }) => fetchJSON<AppLink>({ url: linkURL('app', client), signal, context: 'load the app' }),
  });
  const done = (next: 'approved' | 'removed') => {
    setOutcome(next);
    closePopup();
  };

  let content: ReactNode;
  if (outcome) {
    content = (
      <>
        <h1 className="text-lg font-semibold">{outcome === 'approved' ? 'The app is linked' : 'The app is not linked'}</h1>
        <p>You can close this window and return to the app.</p>
      </>
    );
  } else if (client === '' || (link.error instanceof HttpError && link.error.status === 404)) {
    content = <p>No app waits for your approval here. Start again from the app.</p>;
  } else if (link.error) {
    content = <p className="text-destructive">{link.error.message}</p>;
  } else if (!link.data) {
    content = <p className="text-muted-foreground">Loading the app…</p>;
  } else if (link.data.status === 'pending') {
    // A request the app changed is a new one, to be read and picked for from the start.
    content = <ReviewLink key={`${link.data.name}\n${link.data.mcpUrl}\n${link.data.mcpAuth}`} link={link.data} onDecline={() => done('removed')} />;
  } else {
    content = (
      <>
        <h1 className="text-lg font-semibold">This app is linked</h1>
        <LinkedApp link={link.data} />
        {(link.data.mcpSignIn === 'required' || link.data.mcpSignIn === 'signed_in') && <SignInStep key={link.data.mcpSignIn} link={link.data} />}
        <h2 className="font-semibold">Your model keys</h2>
        <LinkedAppKeys link={link.data} onDone={() => done('approved')} />
      </>
    );
  }
  return <CenteredPage>{content}</CenteredPage>;
}
