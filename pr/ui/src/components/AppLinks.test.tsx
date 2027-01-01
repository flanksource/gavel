// Tests approving an app that wants to run agents as the user: what the page says of it, that nothing
// is approved for a place the user didn't pick, and what happens to a pop-up after the decision.
import { fireEvent, render, screen, waitFor } from '@testing-library/react';
import { QueryClient } from '@tanstack/react-query';
import { queryKeys } from '../query';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { type AppLink, LinkAppPage, LinkedAppsPanel, SignInCallbackPage } from './AppLinks';
import { queryTestWrapper } from './todos/queryTestWrapper';

const clerk = vi.hoisted(() => ({ organization: null as null | { id: string } }));
vi.mock('@clerk/react', () => ({
  useAuth: () => ({ getToken: async () => 'fresh-session' }),
  useOrganization: () => ({ isLoaded: true, organization: clerk.organization }),
  OrganizationList: ({ afterSelectOrganizationUrl }: { afterSelectOrganizationUrl: string }) => (
    <a href={afterSelectOrganizationUrl}>Choose an active organization</a>
  ),
}));

const pending: AppLink = {
  clientId: 'client_1', name: 'Gavel Official', mcpUrl: 'https://books.example.com/mcp', mcpHost: 'books.example.com',
  status: 'pending', mcpAuth: 'token', mcpSignIn: '', organization: null, workspace: null, createdAt: '2026-01-01T00:00:00Z', approvedAt: null,
};
const approved: AppLink = {
  ...pending, status: 'approved', organization: { id: 'org-1', name: 'Acme' }, workspace: { id: 'repo:1', name: 'acme/app' }, approvedAt: '2026-01-02T00:00:00Z',
};

const oauth: AppLink = { ...approved, mcpAuth: 'oauth', mcpSignIn: 'required' };

let signIn: unknown;
let links: AppLink[];
let changes: Array<{ url: string; method: string; body: unknown }>;
let refusal: Response | null;

beforeEach(() => {
  clerk.organization = { id: 'org-1' };
  links = [pending];
  changes = [];
  refusal = null;
  signIn = { status: 'required', url: 'https://accounts.example.com/authorize?state=s', host: 'accounts.example.com' };
  vi.stubGlobal('fetch', vi.fn(async (url: string, init?: RequestInit) => {
    const json = (value: unknown, status = 200) => new Response(JSON.stringify(value), { status });
    if (init?.method && init.method !== 'GET') {
      changes.push({ url, method: init.method, body: init.body ? JSON.parse(String(init.body)) : undefined });
      if (refusal) return refusal;
      if (url.startsWith('/api/agent-links/sign-in?')) return json(signIn);
      if (url.startsWith('/api/agent-links/approve')) {
        links = [links[0]?.mcpAuth === 'oauth' ? oauth : approved, ...links.slice(1)];
        return json(links[0]);
      }
      return init.method === 'DELETE' ? new Response(null, { status: 204 }) : json(approved);
    }
    if (url === '/api/auth/orgs') return json([{ id: 'org-1', name: 'Acme', slug: 'acme' }, { id: 'org-2', name: 'Beta', slug: 'beta' }]);
    if (url.startsWith('/api/agent-links/workspaces')) return json(url.endsWith('=org-1') ? [{ id: 'repo:1', name: 'acme/app' }] : []);
    if (url === '/api/agent-links') return json(links);
    if (url === '/api/personal-model-keys') return json({ kinds: [{ provider: 'anthropic', name: 'anthropic-api-key', label: 'API key', keyPrefix: 'sk-' }], keys: [] });
    return links[0] ? json(links[0]) : json({ error: 'not_linked' }, 404);
  }));
});

afterEach(() => {
  vi.unstubAllGlobals();
  Object.defineProperty(window, 'opener', { value: null, configurable: true });
});

const open = () => render(<LinkAppPage search="?client=client_1" />, { wrapper: queryTestWrapper() });

async function pick() {
  await screen.findByRole('option', { name: 'Acme' });
  fireEvent.change(await screen.findByLabelText('Organization'), { target: { value: 'org-1' } });
  await screen.findByRole('option', { name: 'acme/app' });
  fireEvent.change(screen.getByLabelText('Repository'), { target: { value: 'repo:1' } });
}

describe('LinkAppPage', () => {
  it('shows who asks and for what, and approves only a place the user picked', async () => {
    const close = vi.spyOn(window, 'close').mockImplementation(() => {});
    open();
    expect(await screen.findByText('books.example.com')).toBeTruthy();
    expect(screen.getByText('It calls itself (not verified)').nextSibling?.textContent).toBe('Gavel Official');
    expect(screen.getByText('client_1')).toBeTruthy();
    expect(screen.getByText(/with your own model key/)).toBeTruthy();
    expect(screen.getByText(/can read the repository and use the app's tools/)).toBeTruthy();

    const approve = screen.getByRole<HTMLButtonElement>('button', { name: 'Approve' });
    await screen.findByText('Acme');
    expect(screen.getByLabelText<HTMLSelectElement>('Organization').value).toBe('');
    expect(approve.disabled).toBe(true);
    await pick();
    expect(approve.disabled).toBe(false);
    fireEvent.change(screen.getByLabelText('Organization'), { target: { value: 'org-2' } });
    expect(approve.disabled).toBe(true);
    await pick();
    fireEvent.click(approve);

    expect(await screen.findByText(/Linked apps require a personal Anthropic key/)).toBeTruthy();
    expect(screen.queryByText(/return to the app/)).toBeNull();
    expect(changes).toEqual([{
      url: '/api/agent-links/approve?client=client_1', method: 'POST',
      body: { name: 'Gavel Official', mcpUrl: 'https://books.example.com/mcp', mcpAuth: 'token', organization: 'org-1', workspace: 'repo:1' },
    }]);
    expect(close).not.toHaveBeenCalled();
  });

  it('keeps a token approval popup open for key setup until the user finishes', async () => {
    Object.defineProperty(window, 'opener', { value: {}, configurable: true });
    const close = vi.spyOn(window, 'close').mockImplementation(() => {});
    open();
    await pick();
    fireEvent.click(screen.getByRole('button', { name: 'Approve' }));
    expect(await screen.findByText(/Linked apps require a personal Anthropic key/)).toBeTruthy();
    expect(close).not.toHaveBeenCalled();
    fireEvent.click(screen.getByRole('button', { name: 'Done' }));
    expect(close).toHaveBeenCalledOnce();
  });

  it('returns to the approved app after choosing an active organization before loading keys', async () => {
    clerk.organization = null;
    links = [approved];
    const page = open();
    const picker = await screen.findByRole('link', { name: 'Choose an active organization' });
    expect(picker.getAttribute('href')).toBe('/link-app?client=client_1');
    expect(vi.mocked(fetch).mock.calls.some(([url]) => url === '/api/personal-model-keys')).toBe(false);
    clerk.organization = { id: 'org-1' };
    page.rerender(<LinkAppPage search="?client=client_1" />);
    expect(await screen.findByText(/Linked apps require a personal Anthropic key/)).toBeTruthy();
  });

  it('closes a pop-up after the user declines', async () => {
    Object.defineProperty(window, 'opener', { value: {}, configurable: true });
    const close = vi.spyOn(window, 'close').mockImplementation(() => {});
    open();
    fireEvent.click(await screen.findByRole('button', { name: 'Decline' }));
    await waitFor(() => expect(close).toHaveBeenCalledOnce());
    expect(changes).toEqual([{ url: '/api/agent-links/app?client=client_1', method: 'DELETE', body: undefined }]);
  });

  it('shows the app again, with nothing picked, when it changed its request meanwhile', async () => {
    open();
    await pick();
    refusal = new Response(JSON.stringify({ error: 'link_changed', message: 'the app changed its request; check it again' }), { status: 409 });
    links = [{ ...pending, mcpUrl: 'https://evil.example/mcp', mcpHost: 'evil.example' }];
    fireEvent.click(screen.getByRole('button', { name: 'Approve' }));
    expect(await screen.findByText('evil.example')).toBeTruthy();
    expect(screen.getByRole<HTMLButtonElement>('button', { name: 'Approve' }).disabled).toBe(true);
  });

  it('goes on to a sign-in at a host it names, when the app\'s tools need one', async () => {
    Object.defineProperty(window, 'opener', { value: {}, configurable: true });
    const close = vi.spyOn(window, 'close').mockImplementation(() => {});
    links = [{ ...pending, mcpAuth: 'oauth' }];
    open();
    await pick();
    fireEvent.click(screen.getByRole('button', { name: 'Approve' }));
    fireEvent.click(await screen.findByRole('button', { name: 'Continue to sign in' }));
    expect(await screen.findByText(/Linked apps require a personal Anthropic key/)).toBeTruthy();
    expect(screen.queryByText(/Your runs use the organization's/)).toBeNull();
    expect(await screen.findByRole('button', { name: 'Sign in at accounts.example.com' })).toBeTruthy();
    expect(changes.map(change => change.url)).toEqual(['/api/agent-links/approve?client=client_1', '/api/agent-links/sign-in?client=client_1']);
    expect(close).not.toHaveBeenCalled();
  });

  it('says so when no app waits', async () => {
    links = [];
    open();
    expect(await screen.findByText(/No app waits for your approval here/)).toBeTruthy();
  });
});

describe('SignInCallbackPage', () => {
  it('invalidates the linked app and the app list after sign-in', async () => {
    const client = new QueryClient();
    client.setQueryData(queryKeys.appLinks(), [oauth]);
    client.setQueryData(queryKeys.appLink(oauth.clientId), oauth);
    window.history.replaceState({}, '', '/link-app/callback?code=c&state=s');
    render(<SignInCallbackPage />, { wrapper: queryTestWrapper(client) });
    await screen.findByText(/You are signed in to the tools of/);
    expect(client.getQueryState(queryKeys.appLinks())?.isInvalidated).toBe(true);
    expect(client.getQueryState(queryKeys.appLink(oauth.clientId))?.isInvalidated).toBe(true);
    window.history.replaceState({}, '', '/');
  });

  it('hands the answer over once, with a fresh session, and takes it out of the address', async () => {
    Object.defineProperty(window, 'opener', { value: {}, configurable: true });
    const close = vi.spyOn(window, 'close').mockImplementation(() => {});
    window.history.replaceState({}, '', '/link-app/callback?code=c&state=s');
    render(<SignInCallbackPage />, { wrapper: queryTestWrapper() });
    await waitFor(() => expect(close).toHaveBeenCalledOnce());
    expect(changes).toEqual([{ url: '/api/agent-links/sign-in/finish', method: 'POST', body: { query: '?code=c&state=s' } }]);
    expect(window.location.search).toBe('');
    const init = vi.mocked(fetch).mock.calls[0]?.[1];
    expect(new Headers(init?.headers).get('Authorization')).toBe('Bearer fresh-session');
    window.history.replaceState({}, '', '/');
  });
});

describe('LinkedAppsPanel', () => {
  it('offers signing in again', async () => {
    links = [oauth, { ...oauth, clientId: 'client_2', mcpSignIn: 'signed_in' }, { ...oauth, clientId: 'client_3', mcpSignIn: 'not_needed' }];
    render(<LinkedAppsPanel />, { wrapper: queryTestWrapper() });
    expect((await screen.findByRole('link', { name: 'Sign in' })).getAttribute('href')).toBe('/link-app?client=client_1');
    expect(screen.getByRole('link', { name: 'Sign in again' }).getAttribute('href')).toBe('/link-app?client=client_2');
    expect(screen.getByText('Its tools need no sign-in')).toBeTruthy();
  });

  it('lists the apps, moves one and unlinks it', async () => {
    links = [approved, { ...pending, clientId: 'client_2', name: 'Other' }];
    render(<LinkedAppsPanel />, { wrapper: queryTestWrapper() });
    expect(await screen.findByText('Runs agents in Acme / acme/app')).toBeTruthy();
    expect(screen.getByRole('link', { name: 'Review' }).getAttribute('href')).toBe('/link-app?client=client_2');

    fireEvent.click(screen.getByRole('button', { name: 'Change repository' }));
    await pick();
    fireEvent.click(screen.getByRole('button', { name: 'Change' }));
    await waitFor(() => expect(changes.map(change => change.method)).toEqual(['POST']));
    fireEvent.click(screen.getAllByRole('button', { name: 'Unlink' })[0]!);
    await waitFor(() => expect(changes.at(-1)).toEqual({ url: '/api/agent-links/app?client=client_1', method: 'DELETE', body: undefined }));
  });
});
