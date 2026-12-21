// Connects a hosted organization to the gavel GitHub App: a dialog that links installations
// the user's GitHub account reaches or starts a new install, and the page GitHub returns to.
import { useEffect, useRef, useState } from 'react';
import { useAuth, useClerk } from '@clerk/react';
import { useQuery, useQueryClient } from '@tanstack/react-query';
import { Button, Modal } from '@flanksource/clicky-ui/components';
import { UiGitPr } from '@flanksource/clicky-ui/icons';
import { fetchJSON, HttpError, mutationJSON, queryKeys } from '../query';
import { Avatar } from './Avatar';

// Both requests carry a token fetched just before they're sent: the session cookie
// expires within a minute, and a visit to GitHub's install page can outlast it.

interface Installation {
  id: number;
  account: string;
  accountType: string;
  avatarUrl?: string;
  status: 'linked' | 'linked_elsewhere' | 'available';
}

function errorText(cause: unknown): string {
  return cause instanceof Error ? cause.message : String(cause);
}

const noAppText = 'This gavel has no GitHub App configured; ask its operator to set one up.';

// notConnectedText is serve's explanation when the user's account has no GitHub connection
// in Clerk, which the user fixes in their account settings; otherwise empty.
function notConnectedText(cause: unknown): string {
  if (!(cause instanceof HttpError)) return '';
  const body = cause.body as { code?: unknown; error?: unknown } | undefined;
  return body?.code === 'github_not_connected' && typeof body.error === 'string' ? body.error : '';
}

export function ConnectGitHubButton({ navigate = url => window.location.assign(url) }: { navigate?: (url: string) => void }) {
  const [open, setOpen] = useState(false);
  const app = useQuery({
    queryKey: queryKeys.githubApp(),
    queryFn: ({ signal }) => fetchJSON<{ configured: boolean; connected: boolean }>({ url: '/api/github/app', signal, context: 'Read the GitHub App' }),
  });
  const noApp = app.data?.configured === false;
  // Once the organization has an installation linked, the same dialog shows which.
  const label = app.data?.connected ? 'GitHub Status' : 'Connect GitHub';
  return (
    <>
      {/* A disabled button shows no tooltip, so the reason sits on its wrapper. */}
      <span title={noApp ? noAppText : undefined}>
        <Button
          type="button"
          variant="outline"
          size="sm"
          disabled={noApp}
          onClick={() => setOpen(true)}
          title={noApp ? undefined : 'Link a gavel GitHub App installation to this organization, to see its pull requests'}
        >
          <UiGitPr className="shrink-0 text-sm" />
          {label}
        </Button>
      </span>
      {open && <ConnectGitHubDialog title={label} navigate={navigate} onClose={() => setOpen(false)} />}
    </>
  );
}

function ConnectGitHubDialog({ title, navigate, onClose }: { title: string; navigate: (url: string) => void; onClose: () => void }) {
  const { getToken } = useAuth();
  const { openUserProfile } = useClerk();
  const queryClient = useQueryClient();
  const [error, setError] = useState('');
  const [busy, setBusy] = useState(false);
  const installations = useQuery({
    queryKey: queryKeys.githubInstallations(),
    queryFn: ({ signal }) => fetchJSON<Installation[]>({ url: '/api/github/installations', signal, context: 'List GitHub installations' }),
  });
  const notConnected = notConnectedText(installations.error);

  const run = async (action: (token: string | undefined) => Promise<void>) => {
    setBusy(true);
    setError('');
    try {
      await action((await getToken()) ?? undefined);
    } catch (cause) {
      setError(errorText(cause));
    } finally {
      setBusy(false);
    }
  };
  const link = (installation: Installation) => run(async token => {
    await mutationJSON({ url: `/api/github/installations/${installation.id}/link`, method: 'POST', token, context: `Link ${installation.account}` });
    await queryClient.invalidateQueries({ queryKey: queryKeys.githubInstallations() });
    // The org's PR poller reads the linked repositories on its next search.
    await mutationJSON({ url: '/api/prs/refresh', method: 'POST', token, context: 'Refresh pull requests' });
  });
  const install = () => run(async token => {
    const { url } = await mutationJSON<{ url: string }>({ url: '/api/github/install', method: 'POST', token, context: 'Install the GitHub App' });
    navigate(url);
  });

  return (
    <Modal
      open
      onClose={onClose}
      title={title}
      size="md"
      footer={(
        <Button type="button" variant="outline" size="sm" disabled={busy} onClick={() => void install()}>
          Install on another GitHub account
        </Button>
      )}
    >
      <div className="space-y-3 text-sm">
        {installations.isPending && <p className="text-muted-foreground">Reading your GitHub installations…</p>}
        {notConnected && (
          <div className="space-y-2">
            <p>{notConnected}</p>
            <Button type="button" variant="outline" size="sm" onClick={() => openUserProfile()}>
              Open account settings
            </Button>
          </div>
        )}
        {installations.error && !notConnected && <p className="text-destructive">{errorText(installations.error)}</p>}
        {installations.data?.length === 0 && (
          <p className="text-muted-foreground">
            Your GitHub account can't reach any installation of the gavel App. Install it on a GitHub organization or account.
          </p>
        )}
        {installations.data && installations.data.length > 0 && (
          <ul className="divide-y divide-border rounded border border-border">
            {installations.data.map(installation => (
              <li key={installation.id} className="flex items-center justify-between gap-2 px-3 py-2">
                <span className="flex items-center gap-2">
                  <Avatar src={installation.avatarUrl} alt={installation.account} size={20} rounded={installation.accountType === 'User' ? 'full' : 'md'} />
                  <span>
                    {installation.account}
                    <span className="ml-1 text-xs text-muted-foreground">{installation.accountType === 'User' ? 'user' : 'organization'}</span>
                  </span>
                </span>
                {installation.status === 'available' ? (
                  <Button type="button" variant="outline" size="sm" disabled={busy} aria-label={`Link ${installation.account}`} onClick={() => void link(installation)}>
                    Link
                  </Button>
                ) : (
                  <span className="text-xs text-muted-foreground">
                    {installation.status === 'linked' ? 'Linked to this organization' : 'Linked to another gavel organization'}
                  </span>
                )}
              </li>
            ))}
          </ul>
        )}
        {error && <p className="text-destructive">{error}</p>}
      </div>
    </Modal>
  );
}

type SetupState =
  | { status: 'linking' }
  | { status: 'linked'; repositories: string[] }
  | { status: 'failed'; error: string };

// GitHubSetupPage is where GitHub sends the user after they install the App; search is
// the query GitHub added (installation_id, setup_action, state).
export function GitHubSetupPage({ search = window.location.search }: { search?: string }) {
  const { getToken } = useAuth();
  // Read through a ref: getToken's identity can change between renders, and the link
  // must be requested once per visit.
  const getTokenRef = useRef(getToken);
  // Declared before the link effect, so the ref is current when that effect runs.
  useEffect(() => {
    getTokenRef.current = getToken;
  });
  const [state, setState] = useState<SetupState>({ status: 'linking' });

  const params = new URLSearchParams(search);
  const fromGitHub = params.has('installation_id') || params.has('state');

  useEffect(() => {
    if (!fromGitHub) return;
    let current = true;
    const params = new URLSearchParams(search);
    const link = async () => {
      const token = (await getTokenRef.current()) ?? undefined;
      return mutationJSON<{ repositories: string[] }>({
        url: '/api/github/setup',
        method: 'POST',
        token,
        body: { installation_id: params.get('installation_id') ?? '', state: params.get('state') ?? '' },
        context: 'Connect GitHub',
      });
    };
    link().then(
      ({ repositories }) => current && setState({ status: 'linked', repositories: repositories ?? [] }),
      (cause: unknown) => current && setState({ status: 'failed', error: errorText(cause) }),
    );
    return () => { current = false; };
  }, [fromGitHub, search]);

  if (!fromGitHub) {
    return (
      <div className="flex min-h-screen items-center justify-center p-4">
        <div className="w-full max-w-md space-y-3 text-sm">
          <p>GitHub returns here after the gavel App is installed. To connect GitHub, use Connect GitHub on the dashboard.</p>
          <a href="/" className="text-primary underline">Open the dashboard</a>
        </div>
      </div>
    );
  }

  return (
    <div className="flex min-h-screen items-center justify-center p-4">
      <div className="w-full max-w-md space-y-3 text-sm">
        {state.status === 'linking' && <p className="text-muted-foreground">Connecting GitHub…</p>}
        {state.status === 'linked' && (
          <>
            <h1 className="text-base font-semibold">GitHub connected</h1>
            {state.repositories.length === 0 ? (
              <p className="text-muted-foreground">
                The installation shares no repositories with gavel yet. Choose repositories in the App's settings on GitHub.
              </p>
            ) : (
              <ul className="list-inside list-disc">
                {state.repositories.map(repo => <li key={repo}>{repo}</li>)}
              </ul>
            )}
            <a href="/" className="text-primary underline">Open the dashboard</a>
          </>
        )}
        {state.status === 'failed' && (
          <>
            <h1 className="text-base font-semibold">GitHub wasn't connected</h1>
            <p className="text-destructive">{state.error}</p>
            <a href="/" className="text-primary underline">Back to the dashboard</a>
          </>
        )}
      </div>
    </div>
  );
}
