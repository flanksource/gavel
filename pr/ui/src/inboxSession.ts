import { loadAuthConfig, type AuthConfig } from './authConfig';

let config: AuthConfig | undefined;

function cookie(name: string) {
  return document.cookie.split('; ').find(part => part.startsWith(`${name}=`))?.slice(name.length + 1);
}

// These are hints for scheduling and detecting account changes, never proof of
// identity. Gavel verifies the signed cookie on every read and SSE connection.
function claims(token?: string) {
  const payload = token?.split('.')[1];
  if (!payload) return;
  try {
    return JSON.parse(atob(payload.replaceAll('-', '+').replaceAll('_', '/'))) as {
      exp: number; sid: string; iss: string; sub: string; azp: string; o?: { id: string }; org_id?: string;
    };
  } catch { return; }
}

// Clerk's browser API authenticates the client with its own cookie. Leave
// sign-in, org changes and callbacks to the SDK in the full dashboard.
export async function inboxSession(signal: AbortSignal): Promise<number | null> {
  const token = cookie('__session');
  const session = claims(token);
  if (!session?.sid || !session.exp) return null;
  const renewAt = session.exp * 1000 - 10_000;
  if (renewAt > Date.now()) return renewAt;

  config ??= await loadAuthConfig();
  signal.throwIfAborted();
  if (config.mode !== 'clerk' || !config.issuer || config.issuer !== session.iss) return null;
  const url = new URL(`/v1/client/sessions/${encodeURIComponent(session.sid)}/tokens`, config.issuer);
  if (url.protocol !== 'https:') return null;
  url.searchParams.set('__clerk_api_version', '2026-05-12');
  // Development instances use a cross-site dev browser token instead.
  const dev = cookie('__clerk_db_jwt');
  if (dev && config.publishableKey?.startsWith('pk_test_') && url.hostname.endsWith('.clerk.accounts.dev')) {
    url.searchParams.set('__clerk_db_jwt', dev);
  }
  const response = await fetch(url, {
    method: 'POST', credentials: 'include', body: new URLSearchParams(),
    cache: 'no-store', redirect: 'error', signal,
  });
  if (!response.ok) throw response;
  const { jwt } = await response.json() as { jwt: string };
  const next = claims(jwt);
  if (!next || next.sid !== session.sid || next.sub !== session.sub || next.iss !== config.issuer ||
      next.azp !== location.origin || (next.o?.id ?? next.org_id) !== (session.o?.id ?? session.org_id) ||
      !(next.exp * 1000 > Date.now() + 10_000)) return null;
  signal.throwIfAborted();
  // Never undo a sign-out, switch or newer renewal in another tab.
  if (cookie('__session') !== token) return inboxSession(signal);
  // Clerk's browser SDK owns this JS-readable cookie. Keep its attributes;
  // the JWT inside still expires in a minute. Never copy the client cookie.
  document.cookie = `__session=${jwt}; Path=/; Max-Age=31536000; Secure; SameSite=Lax`;
  return cookie('__session') === jwt ? next.exp * 1000 - 10_000 : null;
}
