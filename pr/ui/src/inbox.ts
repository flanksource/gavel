// Entry for the hosted, unselected PR list. Keep React and Clerk out of this
// graph: the server already authenticates each read against the session cookie.
import prIcon from '@iconify-icons/ph/git-pull-request';
import folder from '@iconify-icons/ph/folder';
import check from '@iconify-icons/ph/check';
import chats from '@iconify-icons/ph/chats';
import play from '@iconify-icons/ph/play-circle';
import buildings from '@iconify-icons/ph/buildings';
import gear from '@iconify-icons/ph/gear-six';
import search from '@iconify-icons/ph/magnifying-glass';
import plus from '@iconify-icons/ph/plus-circle';
import funnel from '@iconify-icons/ph/funnel';
import failed from '@iconify-icons/ph/x-circle-fill';
import passed from '@iconify-icons/ph/check-circle-fill';
import running from '@iconify-icons/ph/circle-fill';
import warning from '@iconify-icons/ph/warning';
import merged from '@iconify-icons/ph/git-merge';
import regression from '@iconify-icons/ph/chart-line-down';
import styles from './inbox.css?inline';
import { openEventStream } from './eventHub';
import { inboxSession } from './inboxSession';
import { filterPRs, groupByOrg, ageShort, computeCounts, prKey, prStatus, prsAwaitingFirstFetch } from './utils';
import { defaultPRFilters, parsePRFilters, prFilterKeys, setPRFilters } from './prFilters';
import { loadUIState, filtersFromStored, saveUIState } from './storage';
import type { PRItem, Snapshot } from './types';
import type { MeResponse } from './components/oneShotQueries';
import type { BillingResponse } from './components/billing/billing';

const root = document.getElementById('root')!;
const stored = loadUIState();
const params = new URLSearchParams(location.search);
const filters = prFilterKeys.some(key => params.has(key))
  ? parsePRFilters(params) : filtersFromStored(stored.filters) ?? { ...defaultPRFilters };
const lifetime = new AbortController();
const { signal } = lifetime;
const icons = { failed, passed, running, warning, merged, regression, pr: prIcon };

// Only bundled Phosphor paths go through the HTML parser. All user and
// repository data below is assigned via textContent or DOM properties.
function icon(data: typeof prIcon) {
  return `<svg aria-hidden="true" viewBox="0 0 256 256">${data.body}</svg>`;
}

function dashboard(action = '') {
  if (signal.aborted) return;
  lifetime.abort();
  root.dataset.action = action;
  root.setAttribute('aria-busy', 'true');
  if (!action) root.textContent = 'Loading dashboard…';
  else {
    root.querySelector('form')?.hidePopover?.();
    root.querySelector('main')!.textContent = 'Loading dashboard…';
    root.querySelector('h1')!.textContent = 'Loading…';
  }
  const template = document.querySelector<HTMLTemplateElement>('#dashboard-styles')!;
  document.head.append(template.content);
  const url = `/_assets/prui.js${new URL(import.meta.url).search}`;
  import(/* @vite-ignore */ url).catch(() => {
    root.removeAttribute('aria-busy');
    const retry = document.createElement('button');
    retry.textContent = 'Dashboard failed to load. Reload';
    retry.onclick = () => location.reload();
    root.replaceChildren(retry);
  });
}

function row(pr: PRItem, search: string, snapshot?: Snapshot) {
  const key = prKey(pr);
  const status = prStatus(pr, snapshot?.gavelResults?.[key]);
  const link = document.createElement('a');
  link.href = `/prs/${pr.repo.split('/').map(encodeURIComponent).join('/')}/${pr.number}${search}`;
  link.title = `${pr.repo} #${pr.number} · ${status.title}`;
  link.className = 'inbox-row';
  link.innerHTML = `<span class="${status.color}">${icon(icons[status.icon])}</span>
    <span><span></span><small></small></span>`;
  link.firstElementChild!.setAttribute('aria-label', status.title);
  const content = link.lastElementChild!;
  content.firstElementChild!.textContent = pr.title;
  const author = pr.author.toLowerCase() === snapshot?.viewer?.toLowerCase() ? '' : pr.author;
  content.lastElementChild!.textContent = [`#${pr.number}`, pr.isDraft && 'Draft', author].filter(Boolean).join(' · ');
  if (pr.linkedTodosError) {
    link.insertAdjacentHTML('beforeend', `<span class="text-yellow-600" title="Linked todos unavailable">${icon(warning)}</span>`);
  } else if (pr.linkedTodos?.length) {
    const todos = document.createElement('small');
    todos.title = pr.linkedTodos.map(t => `${t.shortId || t.id} ${t.title}: ${t.status}`).join('\n');
    todos.textContent = `${pr.linkedTodos.length} todo${pr.linkedTodos.length === 1 ? '' : 's'}`;
    link.append(todos);
  }
  if (!pr.isDraft && pr.mergeable === 'CONFLICTING') link.insertAdjacentHTML('beforeend', `<span class="text-red-600" title="Merge conflicts">${icon(merged)}</span>`);
  if (snapshot?.unread?.[key]) link.insertAdjacentHTML('beforeend', '<i aria-label="Unread"></i>');
  const age = document.createElement('time');
  age.dateTime = age.title = pr.updatedAt;
  age.textContent = ageShort(pr.updatedAt);
  link.append(age);
  return link;
}

async function read(url: string) {
  const response = await fetch(url, { signal, cache: 'no-store', headers: { Prefer: 'count=exact' } });
  if (!response.ok) throw response;
  return response;
}

function inbox() {
  // Clerk owns organization selection and callback routes.
  // Project scopes need the dashboard's complete project catalog.
  if (location.hash || stored.config?.project || [...params.keys()].some(key => !prFilterKeys.some(k => k === key))) return dashboard();
  root.innerHTML = `<style>${styles}</style><div class="pr-inbox">
    <nav aria-label="Gavel navigation">
      <img src="/favicon.svg" alt="Gavel">
      <a href="/prs" title="PRs" aria-label="PRs" aria-current="page">${icon(prIcon)}</a>
      <a href="/projects" title="Projects" aria-label="Projects">${icon(folder)}</a>
      <a href="/todos" title="Todos" aria-label="Todos">${icon(check)}</a>
      <a href="/comments" title="Comments" aria-label="Comments">${icon(chats)}</a>
      <a href="/runs" title="Runs" aria-label="Runs">${icon(play)}</a>
      <a href="/platform" title="Platform" aria-label="Platform" hidden>${icon(buildings)}</a>
      <a href="/settings" title="Organization settings" aria-label="Organization settings">${icon(gear)}</a>
    </nav>
    <header>
      <button data-action="repos">${icon(folder)} Repositories</button>
      <button data-action="search" title="Search (Ctrl+K)" aria-label="Search">${icon(search)}</button>
      <button data-action="new" title="New todo" aria-label="New todo">${icon(plus)}</button>
      <button data-action="tools" title="Open dashboard tools and account menus">Dashboard</button>
    </header>
    <section aria-label="Pull requests">
      <div><h1>Pull requests</h1><button popovertarget="quick-filters">${icon(funnel)} Filters</button></div>
      <form popover id="quick-filters">
        <label>State<select name="state"><option value="">Any</option><option value="open">Open</option><option value="draft">Draft</option></select></label>
        <label>Checks<select name="checks"><option value="">Any</option><option value="failing">Failing</option><option value="passing">Passing</option><option value="running">Running</option></select></label>
        <button type="button" data-action="filters">All dashboard filters</button>
      </form>
      <input type="search" aria-label="Find a pull request" placeholder="Find by title, repository, author or number">
      <small role="status" hidden>Connection lost. Retrying…</small>
      <article role="status">Loading pull requests…</article>
    </section>
    <main>${icon(prIcon)} Select a PR to view details</main>
  </div>`;
  const list = root.querySelector('article')!;
  const input = root.querySelector('input')!;
  const form = root.querySelector('form')!;
  function filterQuery() {
    const query = new URLSearchParams();
    setPRFilters(query, filters);
    return query.size ? `?${query}` : '';
  }
  for (const name of ['state', 'checks'] as const) {
    const select = form.querySelector<HTMLSelectElement>(`[name=${name}]`)!;
    const keys = Object.keys(filters[name]);
    if (keys.length) {
      select.value = keys.length === 1 && filters[name][keys[0]] === 'include' ? keys[0] : 'custom';
      if (select.selectedIndex < 0) select.add(new Option('Custom', 'custom', true, true));
    }
    select.addEventListener('change', () => {
      select.querySelector('[value=custom]')?.remove();
      filters[name] = select.value ? { [select.value]: 'include' } : {};
      saveUIState(loadUIState().config, filters);
      history.replaceState({}, '', `/prs${filterQuery()}`);
      render();
    }, { signal });
  }
  let rows: PRItem[] | undefined;
  let snapshot: Snapshot | undefined;
  function render() {
    if (!rows || signal.aborted) return;
    const needle = input.value.trim().toLowerCase();
    const visible = rows.filter(pr => (snapshot?.showClosed || (pr.state !== 'CLOSED' && pr.state !== 'MERGED')) &&
      `${pr.repo}#${pr.number} ${pr.title} ${pr.author}`.toLowerCase().includes(needle));
    const prs = filterPRs(visible, { filters, viewer: snapshot?.viewer ?? '' });
    const search = filterQuery();
    const collapsed = new Set(Array.from(list.querySelectorAll('details:not([open])'), d => d.getAttribute('data-repo')));
    const focus = document.activeElement;
    const focusedRepo = focus?.matches('summary') ? focus.closest('details')?.dataset.repo : undefined;
    const groups = groupByOrg(prs).flatMap(org => org.repos.map(group => {
      const section = document.createElement('details');
      section.dataset.repo = group.repo;
      section.open = !collapsed.has(group.repo);
      const summary = document.createElement('summary');
      const counts = computeCounts(group.items);
      summary.innerHTML = `<a target="_blank" rel="noopener"></a><small class="text-red-600"></small><small class="text-green-600"></small><small></small>`;
      const repo = summary.querySelector('a')!;
      repo.textContent = group.repoShort;
      repo.title = group.repo;
      if (/^https?:\/\//i.test(group.webUrl)) repo.href = group.webUrl;
      const [fail, open, total] = summary.querySelectorAll('small');
      if (counts.failing) fail.innerHTML = `${icon(failed)}${counts.failing}`;
      if (counts.open) open.innerHTML = `${icon(prIcon)}${counts.open}`;
      total.textContent = String(group.items.length);
      section.append(summary, ...group.items.map(pr => row(pr, search, snapshot)));
      return section;
    }));
    root.querySelector('h1')!.textContent = `${prs.length} pull request${prs.length === 1 ? '' : 's'}`;
    list.replaceChildren(...groups);
    if (!groups.length) list.textContent = !rows.length && (!snapshot || prsAwaitingFirstFetch(snapshot)) ? 'Loading pull requests…' : 'No pull requests found';
    if (focusedRepo) groups.find(group => group.dataset.repo === focusedRepo)?.querySelector('summary')?.focus({ preventScroll: true });
    if (focus instanceof HTMLAnchorElement) list.querySelectorAll('a').forEach(a => { if (a.href === focus.href) a.focus({ preventScroll: true }); });
  }

  input.addEventListener('input', render, { signal });
  // Keep normal links for new tabs, but reuse this document and its shared
  // modules on a plain click instead of fetching the dashboard HTML again.
  list.addEventListener('click', event => {
    const link = event.target instanceof Element && event.target.closest<HTMLAnchorElement>('a.inbox-row');
    if (!link || event.button || event.ctrlKey || event.metaKey || event.altKey || event.shiftKey) return;
    event.preventDefault();
    history.replaceState({}, '', `/prs${filterQuery()}`);
    history.pushState({}, '', link.href);
    dashboard('detail');
  }, { signal });
  for (const button of root.querySelectorAll<HTMLButtonElement>('button[data-action]')) button.onclick = () => dashboard(button.dataset.action);
  window.addEventListener('keydown', event => {
    if ((event.metaKey || event.ctrlKey) && !event.altKey && event.key.toLowerCase() === 'k') {
      event.preventDefault();
      dashboard('search');
    }
  }, { signal });

  const notice = root.querySelector<HTMLElement>('section > small')!;
  const listing = '/api/cache-data/prs?limit=1000&offset=0&order=updatedAt.desc';
  let me: MeResponse | undefined;
  let session: Promise<number | null> | undefined;
  let disconnect: (() => void) | undefined;
  let timer: number;
  let renewal: number;
  let revision = 0;
  let backoff = 1000;
  function refresh() {
    schedule(100);
  }
  function schedule(delay: number) {
    ++revision;
    clearTimeout(timer);
    clearTimeout(renewal);
    timer = window.setTimeout(load, delay);
  }
  function retry() {
    if (signal.aborted) return;
    disconnect?.();
    disconnect = undefined;
    notice.hidden = false;
    schedule(backoff);
    backoff = Math.min(backoff * 2, 30_000);
  }
  function subscribe(cursor: string | null) {
    const status = openEventStream('/api/prs/stream?rows=false');
    const changes = openEventStream('/api/cache-data/prs/changes' + (cursor ? `?after=${encodeURIComponent(cursor)}` : ''));
    disconnect = () => { status.close(); changes.close(); };
    let receivedStatus = false;
    function connected() {
      if (!receivedStatus || changes.readyState !== EventSource.OPEN) return;
      backoff = 1000;
      notice.hidden = true;
    }
    changes.onopen = connected;
    status.onmessage = event => {
      // The hub forwards same-origin SSE frames as synthetic events (empty origin).
      if (event.origin && event.origin !== location.origin) return;
      const next = JSON.parse(event.data) as Snapshot;
      if (next.error) return retry();
      const closed = filters.state.closed === 'include' || filters.state.merged === 'include';
      if (!!next.showClosed !== closed || !!next.includeBots !== (filters.authors['@bots'] !== 'exclude')) return dashboard();
      snapshot = next;
      receivedStatus = true;
      connected();
      render();
    };
    for (const event of ['added', 'removed', 'updated', 'dropped']) changes.addEventListener(event, refresh);
    changes.addEventListener('reset', retry);
    changes.onerror = status.onerror = retry;
  }
  async function load(renewOnly = false) {
    const current = revision;
    try {
      session ??= inboxSession(signal).finally(() => { session = undefined; });
      const renewAt = await session;
      if (signal.aborted || current !== revision) return;
      if (!renewAt) return dashboard();
      // Renew and check membership without downloading every row each minute.
      // A hidden tab refreshes on return instead of keeping the session alive.
      renewal = window.setTimeout(() => { if (!document.hidden) void load(true); }, renewAt - Date.now());
      const [page, account, billing] = await Promise.all([
        renewOnly ? null : read(listing).then(async r => ({ headers: r.headers, rows: await r.json() as PRItem[] })),
        read('/api/me').then(r => r.json() as Promise<MeResponse>),
        me ? null : fetch('/api/billing', { signal }).then(r => {
          if (r.status === 404) return null;
          if (!r.ok) throw r;
          return r.json() as Promise<BillingResponse>;
        }),
      ]);
      // A newer read can finish while the old response body is still arriving.
      if (signal.aborted || current !== revision) return;
      if (!account.user || !account.org || billing?.budgets[0]?.plan.pastDue) return dashboard();
      if (me && (account.user.id !== me.user?.id || account.org.id !== me.org.id || account.org.role !== me.org.role)) return dashboard();
      if (!page) return;
      // The full dashboard handles pagination. Never present a truncated list.
      if (Number(page.headers.get('Content-Range')?.split('/')[1]) > page.rows.length) return dashboard();
      me = account;
      root.querySelector<HTMLAnchorElement>('[href="/platform"]')!.hidden = !account.user.platformAdmin;
      root.querySelector('[data-action="tools"]')!.textContent = `${account.org.name} · Dashboard`;
      rows = page.rows;
      render();
      if (!disconnect) subscribe(page.headers.get('X-Change-Cursor'));
    } catch (error) {
      if (signal.aborted || current !== revision) return;
      if (error instanceof Response && error.status < 500 && ![408, 429].includes(error.status)) return dashboard();
      retry();
    }
  }
  window.addEventListener('online', refresh, { signal });
  document.addEventListener('visibilitychange', () => { if (!document.hidden) refresh(); }, { signal });
  const clock = window.setInterval(() => {
    for (const age of list.querySelectorAll('time')) age.textContent = ageShort(age.dateTime);
  }, 30_000);
  signal.addEventListener('abort', () => {
    clearTimeout(timer);
    clearTimeout(renewal);
    clearInterval(clock);
    disconnect?.();
  });
  void load();
}

inbox();
