// Tests the organization's LLM tokens: each provider's named keys with the one runs use, how
// many runs used each, adding, checking, editing, switching and removing them as an admin, what a
// member and a platform admin see, and how a run uses the key.
import { fireEvent, render, screen, waitFor, within } from '@testing-library/react';
import { afterEach, expect, it, vi } from 'vitest';
import { queryTestWrapper } from './todos/queryTestWrapper';
import { ModelKeysPage, ModelKeysPanel, type ModelKey } from './ModelKeys';

const kinds = [
  { name: 'anthropic-api-key', provider: 'anthropic', providerLabel: 'Anthropic', label: 'Anthropic API key', keyPrefix: 'sk-ant-', host: 'api.anthropic.com', header: 'x-api-key', env: 'ANTHROPIC_API_KEY' },
  { name: 'openai-api-key', provider: 'openai', providerLabel: 'OpenAI', label: 'OpenAI API key', keyPrefix: 'sk-', host: 'api.openai.com', header: 'Authorization', prefix: 'Bearer ', env: 'OPENAI_API_KEY' },
  { name: 'openrouter-api-key', provider: 'openrouter', providerLabel: 'OpenRouter', label: 'OpenRouter API key', keyPrefix: 'sk-or-v1-', host: 'openrouter.ai', header: 'Authorization', prefix: 'Bearer ', env: 'ANTHROPIC_AUTH_TOKEN' },
  { name: 'google-api-key', provider: 'google', providerLabel: 'Google', label: 'Gemini API key', keyPrefix: 'AIza', host: 'generativelanguage.googleapis.com', header: 'x-goog-api-key', env: 'GEMINI_API_KEY' },
  { name: 'deepseek-api-key', provider: 'deepseek', providerLabel: 'DeepSeek', label: 'DeepSeek API key', keyPrefix: 'sk-', host: 'api.deepseek.com', header: 'Authorization', prefix: 'Bearer ', env: 'DEEPSEEK_API_KEY' },
  { name: 'typesafe-api-key', provider: 'jev', providerLabel: 'TypeSafe (Jev)', label: 'TypeSafe API key', keyPrefix: '', host: 'api.typesafe.ai', header: 'Authorization', prefix: 'Bearer ', env: 'TYPESAFE_API_KEY' },
];

const minutesAgo = (m: number) => new Date(Date.now() - m * 60_000).toISOString();

function teamKey(): ModelKey {
  return {
    id: 'k1', name: 'Team key', provider: 'anthropic', kind: 'anthropic-api-key', hint: '7f3c', inUse: true,
    updatedAt: '2026-12-04T12:00:00Z', updatedBy: 'u1', updatedByName: 'Batman', runsThisMonth: 38, lastUsedAt: minutesAgo(4),
    models: [],
  };
}

function consoleKey(): ModelKey {
  return {
    id: 'k2', name: 'Console fallback', provider: 'anthropic', kind: 'anthropic-api-key', hint: '91ab', inUse: false,
    updatedAt: '2026-12-11T12:00:00Z', updatedBy: null, runsThisMonth: 0,
    models: [{ model: 'claude-opus-5-5', efforts: ['high'] }, { model: 'claude-haiku-5-5' }], defaultModel: 'claude-haiku-5-5', defaultEffort: 'medium',
  };
}

function routerKey(): ModelKey {
  return {
    id: 'k4', name: 'Router', provider: 'openrouter', kind: 'openrouter-api-key', hint: 'QRST', inUse: true,
    updatedAt: '2026-12-14T12:00:00Z', updatedBy: null, runsThisMonth: 0, models: [],
  };
}

// catalog is captain's catalog as /api/models serves it, with a model only the organization called.
const catalog = [
  { id: 'claude-opus-5-5', label: 'Claude Opus 5.5', provider: 'anthropic', efforts: ['low', 'medium', 'high', 'xhigh', 'max'] },
  { id: 'claude-haiku-5-5', label: 'Claude Haiku 5.5', provider: 'anthropic', efforts: ['low', 'medium', 'high', 'xhigh', 'max'] },
  { id: 'gpt-5.5', label: 'GPT-5.5', provider: 'openai', efforts: ['low', 'medium', 'high', 'xhigh'] },
  { id: 'acme/fine-tune', used: true },
];

type Request = { method: string; url: string; body?: unknown };

// stubServer answers the /api/model-keys routes from keys, and /api/preset-model-keys from
// presetKeys, as gavel serve does, recording each request. respond, when set, answers a request in
// place of the stub.
function stubServer(keys: ModelKey[], canEdit: boolean, respond?: (request: Request) => Response | undefined, presetKeys: Record<string, Record<string, string>> = {}) {
  const requests: Request[] = [];
  vi.stubGlobal('fetch', vi.fn(async (input: RequestInfo | URL, init?: RequestInit) => {
    const url = String(input);
    const method = init?.method ?? 'GET';
    const body = init?.body ? JSON.parse(String(init.body)) : undefined;
    requests.push({ method, url, body });
    const answer = respond?.({ method, url, body });
    if (answer) return answer;
    const path = new URL(url, 'http://gavel').pathname;
    const id = path.split('/')[3];
    if (method === 'GET' && path === '/api/models') return new Response(JSON.stringify({ models: catalog, matches: null }));
    if (method === 'GET' && path === '/api/preset-model-keys') return new Response(JSON.stringify(presetKeys));
    if (method === 'GET') return new Response(JSON.stringify({ kinds, keys, canEdit }));
    if (method === 'PUT' && path.endsWith('/session-limits')) {
      const key = keys.find(k => k.id === id)!;
      key.sessionLimits = Object.fromEntries(Object.entries(body as Record<string, number | string>).filter(([, v]) => v));
      return new Response(JSON.stringify(key));
    }
    if (path.endsWith('/budget')) {
      const key = keys.find(k => k.id === id)!;
      if (method === 'DELETE') {
        delete key.budget;
        delete key.budgetUse;
      } else {
        Object.assign(key, { budget: body, budgetUse: { used: 0, since: '2026-12-01T00:00:00Z' } });
      }
      return new Response(JSON.stringify(key));
    }
    if (method === 'PUT' && path.endsWith('/models')) {
      const key = keys.find(k => k.id === id)!;
      Object.assign(key, { defaultModel: undefined, defaultEffort: undefined }, body);
      return new Response(JSON.stringify(key));
    }
    if (method === 'POST' && path === '/api/model-keys/check') {
      return new Response(JSON.stringify({ accepted: true, message: 'Anthropic accepted the key.' }));
    }
    if (method === 'POST' && path === '/api/model-keys') {
      const added: ModelKey = {
        id: `k${keys.length + 1}`, name: body.name, provider: kinds.find(kind => kind.name === body.kind)!.provider, kind: body.kind,
        hint: body.key.slice(-4), updatedAt: '2026-12-13T12:00:00Z', updatedBy: 'u1', runsThisMonth: 0, inUse: false, models: [],
      };
      added.inUse = body.inUse || !keys.some(key => key.provider === added.provider);
      if (added.inUse) keys.forEach(key => { if (key.provider === added.provider) key.inUse = false; });
      keys.push(added);
      return new Response(JSON.stringify(added), { status: 201 });
    }
    if (method === 'POST' && path.endsWith('/use')) {
      keys.forEach(key => { key.inUse = key.id === id; });
      return new Response(null, { status: 204 });
    }
    if (method === 'PATCH') {
      const key = keys.find(k => k.id === id)!;
      Object.assign(key, { name: body.name }, body.key ? { kind: body.kind, hint: body.key.slice(-4) } : {});
      return new Response(JSON.stringify(key));
    }
    if (method === 'DELETE') {
      const takeOver = new URL(url, 'http://gavel').searchParams.get('takeOver');
      keys.splice(keys.findIndex(k => k.id === id), 1);
      keys.forEach(key => { if (key.id === takeOver) key.inUse = true; });
      return new Response(null, { status: 204 });
    }
    throw new Error(`unexpected ${method} ${url}`);
  }));
  return requests;
}

afterEach(() => {
  vi.unstubAllGlobals();
});

it('heads the page and lists each provider\'s keys without their values', async () => {
  stubServer([teamKey(), consoleKey()], true);
  render(<ModelKeysPage />, { wrapper: queryTestWrapper() });

  expect(screen.getByRole('heading', { level: 2, name: 'LLM tokens' })).toBeTruthy();
  expect(screen.getByText('Each step uses the active key for its model’s provider. The provider bills the organization.')).toBeTruthy();
  const team = within(await screen.findByRole('article', { name: 'Team key' }));
  expect(team.getByText('Used by runs')).toBeTruthy();
  expect(team.getByText('sk-ant- •••• 7f3c')).toBeTruthy();
  expect(team.getByText('Anthropic API key · set 04/12/2026 by Batman')).toBeTruthy();
  expect(team.getByText('Used by 38 runs this month · last used 4m ago')).toBeTruthy();
  expect(team.queryByRole('button', { name: 'Use Team key for runs' })).toBeNull();
  const spare = within(screen.getByRole('article', { name: 'Console fallback' }));
  expect(spare.queryByText('Used by runs')).toBeNull();
  expect(spare.getByText('Anthropic API key · set 11/12/2026')).toBeTruthy();
  expect(spare.getByText('No run has used it yet')).toBeTruthy();
  expect(screen.getByRole('heading', { level: 3, name: 'Anthropic' })).toBeTruthy();
  expect(screen.queryByRole('status')).toBeNull();
});

it('says when a key\'s runs this month are none, or one', async () => {
  stubServer([{ ...teamKey(), runsThisMonth: 0 }, { ...consoleKey(), runsThisMonth: 1, lastUsedAt: minutesAgo(90) }], true);
  render(<ModelKeysPanel />, { wrapper: queryTestWrapper() });
  expect(await screen.findByText('No runs this month · last used 4m ago')).toBeTruthy();
  expect(screen.getByText('Used by 1 run this month · last used 1h ago')).toBeTruthy();
});

it('warns that agent runs are refused while the organization has no key', async () => {
  stubServer([], true);
  render(<ModelKeysPanel />, { wrapper: queryTestWrapper() });
  const banner = await screen.findByRole('status');
  expect(within(banner).getByText('No LLM token: agent runs are refused')).toBeTruthy();
  expect(within(banner).getByText('Add a key, and agent runs use it.')).toBeTruthy();
  expect(screen.queryByRole('heading', { level: 3 })).toBeNull();
});

it('lists only the providers the organization has a key of', async () => {
  stubServer([teamKey(), routerKey()], true);
  render(<ModelKeysPanel />, { wrapper: queryTestWrapper() });
  expect(await screen.findByRole('heading', { level: 3, name: 'Anthropic' })).toBeTruthy();
  expect(screen.getAllByRole('heading', { level: 3 }).map(h => h.textContent)).toEqual(['Anthropic', 'OpenRouter']);
  expect(screen.queryByText(/^No OpenAI key/)).toBeNull();
  expect(screen.queryByRole('status')).toBeNull();
});

it('adds an OpenAI key, the first of its provider, refusing another provider\'s key as one', async () => {
  const requests = stubServer([teamKey()], true);
  render(<ModelKeysPage />, { wrapper: queryTestWrapper() });
  fireEvent.click(await screen.findByRole('button', { name: 'Add LLM token' }));
  const dialog = within(screen.getByRole('dialog', { name: 'Add an LLM token' }));

  fireEvent.change(dialog.getByLabelText('Name'), { target: { value: 'Platform' } });
  fireEvent.click(dialog.getByRole('button', { name: /^OpenAI API key/ }));
  expect(dialog.getByText('Bills the organization’s OpenAI Platform account.')).toBeTruthy();
  expect(dialog.getByText('The organization\'s first OpenAI key, so runs use it.')).toBeTruthy();
  expect(dialog.getByText('Check it with OpenAI')).toBeTruthy();
  const save = dialog.getByRole('button', { name: 'Save key' }) as HTMLButtonElement;
  fireEvent.change(dialog.getByLabelText('Key'), { target: { value: 'sk-ant-api03-pasted-here-ABCD' } });
  expect(dialog.getByRole('button', { name: /^Anthropic API key/ }).getAttribute('aria-pressed')).toBe('true');
  fireEvent.click(dialog.getByRole('button', { name: /^OpenAI API key/ }));
  expect(dialog.getByText('It is an Anthropic API key, not an OpenAI API key.')).toBeTruthy();
  expect(save.disabled).toBe(true);
  fireEvent.change(dialog.getByLabelText('Key'), { target: { value: 'sk-proj-new-key-LMNO' } });
  expect(dialog.getByRole('button', { name: /^OpenAI API key/ }).getAttribute('aria-pressed')).toBe('true');
  expect(save.disabled).toBe(false);
  fireEvent.click(save);

  const added = within(await screen.findByRole('article', { name: 'Platform' }));
  expect(added.getByText('Used by runs')).toBeTruthy();
  expect(within(screen.getByRole('article', { name: 'Team key' })).getByText('Used by runs')).toBeTruthy();
  expect(requests).toContainEqual({
    method: 'POST', url: '/api/model-keys', body: { name: 'Platform', kind: 'openai-api-key', key: 'sk-proj-new-key-LMNO', inUse: false },
  });
});

it('takes a pasted key as the kind whose prefix it starts with, the longest, never one less specific than the chosen kind', async () => {
  stubServer([teamKey()], true);
  render(<ModelKeysPage />, { wrapper: queryTestWrapper() });
  fireEvent.click(await screen.findByRole('button', { name: 'Add LLM token' }));
  const dialog = within(screen.getByRole('dialog', { name: 'Add an LLM token' }));

  fireEvent.change(dialog.getByLabelText('Key'), { target: { value: 'sk-or-v1-pasted-here-QRST' } });
  expect(dialog.getByRole('button', { name: /^OpenRouter API key/ }).getAttribute('aria-pressed')).toBe('true');
  fireEvent.change(dialog.getByLabelText('Key'), { target: { value: 'sk-ant-api03-pasted-here-ABCD' } });
  expect(dialog.getByRole('button', { name: /^Anthropic API key/ }).getAttribute('aria-pressed')).toBe('true');
  fireEvent.change(dialog.getByLabelText('Key'), { target: { value: 'sk-proj-pasted-here-WXYZ' } });
  expect(dialog.getByRole('button', { name: /^Anthropic API key/ }).getAttribute('aria-pressed')).toBe('true');
  expect(dialog.getByText('An Anthropic API key starts with sk-ant-.')).toBeTruthy();
});

it('tells how a hosted run picks an OpenRouter model', async () => {
  stubServer([routerKey()], true);
  render(<ModelKeysPanel />, { wrapper: queryTestWrapper() });
  const router = within(await screen.findByRole('region', { name: 'OpenRouter' }));
  expect(router.getByText('Pick an OpenRouter model in the model menu when you run a TODO or send a comment. It lists the models that support tool calls.')).toBeTruthy();
  expect(screen.queryByText(/\.gavel\.yaml/)).toBeNull();
});

it('marks each provider with its logo', async () => {
  stubServer(kinds.map((kind, i) => ({ ...teamKey(), id: `k${i}`, name: kind.label, provider: kind.provider, kind: kind.name })), true);
  render(<ModelKeysPanel />, { wrapper: queryTestWrapper() });

  expect(await screen.findByRole('heading', { level: 3, name: 'Anthropic' })).toBeTruthy();
  for (const name of ['Anthropic', 'OpenAI', 'OpenRouter', 'Google', 'DeepSeek', 'TypeSafe (Jev)']) {
    expect(within(screen.getByRole('region', { name })).getByRole('img', { name: `${name} logo` })).toBeTruthy();
  }
  expect(screen.queryByText('Coming soon')).toBeNull();
});

it('adds a key of a provider whose models run in API mode alone, telling keys whose prefix more than one provider\'s share', async () => {
  const requests = stubServer([teamKey()], true);
  render(<ModelKeysPage />, { wrapper: queryTestWrapper() });
  fireEvent.click(await screen.findByRole('button', { name: 'Add LLM token' }));
  const dialog = within(screen.getByRole('dialog', { name: 'Add an LLM token' }));

  fireEvent.change(dialog.getByLabelText('Name'), { target: { value: 'Jev' } });
  const typeSafe = dialog.getByRole('button', { name: /^TypeSafe API key/ });
  expect(within(typeSafe).getByText('Bills the organization’s TypeSafe account. Its models run API-mode steps only.')).toBeTruthy();
  expect(within(typeSafe).queryByText(/^Starts/)).toBeNull();
  expect(within(dialog.getByRole('button', { name: /^Gemini API key/ })).getByText('Starts AIza')).toBeTruthy();
  expect(within(dialog.getByRole('button', { name: /^Gemini API key/ })).getByText('A Google AI Studio key, billing its Google Cloud project. Its models run API-mode steps, and CLI-mode steps on the Gemini CLI.')).toBeTruthy();
  fireEvent.click(typeSafe);
  fireEvent.change(dialog.getByLabelText('Key'), { target: { value: 'AIzaSy-pasted-here-ABCD' } });
  expect(dialog.getByRole('button', { name: /^Gemini API key/ }).getAttribute('aria-pressed')).toBe('true');
  fireEvent.click(typeSafe);
  expect(dialog.getByText('It is a Gemini API key, not a TypeSafe API key.')).toBeTruthy();
  fireEvent.change(dialog.getByLabelText('Key'), { target: { value: 'sk-typesafe-key-WXYZ' } });
  expect(typeSafe.getAttribute('aria-pressed')).toBe('true');
  expect(dialog.getByText('Paste it whole; gavel trims spaces around it.')).toBeTruthy();
  fireEvent.click(dialog.getByRole('button', { name: 'Save key' }));

  expect(within(await screen.findByRole('article', { name: 'Jev' })).getByText('•••• WXYZ', { normalizer: text => text })).toBeTruthy();
  expect(requests).toContainEqual({
    method: 'POST', url: '/api/model-keys', body: { name: 'Jev', kind: 'typesafe-api-key', key: 'sk-typesafe-key-WXYZ', inUse: false },
  });
});

it('keeps DeepSeek as the kind of a pasted key that starts as OpenAI\'s do too', async () => {
  stubServer([teamKey()], true);
  render(<ModelKeysPage />, { wrapper: queryTestWrapper() });
  fireEvent.click(await screen.findByRole('button', { name: 'Add LLM token' }));
  const dialog = within(screen.getByRole('dialog', { name: 'Add an LLM token' }));

  fireEvent.click(dialog.getByRole('button', { name: /^DeepSeek API key/ }));
  fireEvent.change(dialog.getByLabelText('Key'), { target: { value: 'sk-pasted-here-WXYZ' } });
  expect(dialog.getByRole('button', { name: /^DeepSeek API key/ }).getAttribute('aria-pressed')).toBe('true');
  expect(dialog.getByText('Paste it whole; gavel trims spaces around it.')).toBeTruthy();
});

it('says which models each key enables', async () => {
  stubServer([teamKey(), consoleKey()], true);
  render(<ModelKeysPanel />, { wrapper: queryTestWrapper() });

  expect(within(await screen.findByRole('article', { name: 'Team key' })).getByText('Every model')).toBeTruthy();
  expect(within(screen.getByRole('article', { name: 'Console fallback' })).getByText('2 models · default claude-haiku-5-5, medium effort')).toBeTruthy();
});

it('sets each key\'s budget against how much of it its runs used', async () => {
  const team = { ...teamKey(), budget: { resource: 'usd' as const, amount: 50, window: 'now/M' }, budgetUse: { used: 12.5, since: '2026-12-01T00:00:00Z' } };
  const spent = { ...consoleKey(), budget: { resource: 'tokens' as const, amount: 1000, window: 'now/w' }, budgetUse: { used: 1200, since: '2026-12-14T00:00:00Z' } };
  stubServer([team, spent, routerKey()], true);
  render(<ModelKeysPanel />, { wrapper: queryTestWrapper() });

  expect(within(await screen.findByRole('article', { name: 'Team key' })).getByText('$12.50 of a $50.00 budget this month')).toBeTruthy();
  const usedUp = within(screen.getByRole('article', { name: 'Console fallback' }));
  expect(usedUp.getByText('1,200 of a 1,000 tokens budget this week')).toBeTruthy();
  expect(usedUp.getByText('Used up: agent runs on it are refused, and those running stop')).toBeTruthy();
  expect(within(screen.getByRole('article', { name: 'Router' })).getByText('No budget')).toBeTruthy();
});

it('gives a key a budget, and takes it away', async () => {
  const requests = stubServer([teamKey()], true);
  render(<ModelKeysPanel />, { wrapper: queryTestWrapper() });
  fireEvent.click(await screen.findByRole('button', { name: 'Budget for Team key' }));
  const dialog = within(screen.getByRole('dialog', { name: 'Budget for Team key' }));

  expect(dialog.queryByRole('button', { name: 'Remove budget' }), 'it has none to remove').toBeNull();
  fireEvent.click(dialog.getByRole('button', { name: 'Tokens' }));
  fireEvent.change(dialog.getByLabelText('Amount (tokens)'), { target: { value: '1000000' } });
  fireEvent.change(dialog.getByLabelText('Budget window'), { target: { value: 'now/w' } });
  expect(dialog.getByText('Counts the calls of the runs that started with it. Once used up, agent runs on it are refused and those running stop, saying why.')).toBeTruthy();
  fireEvent.click(dialog.getByRole('button', { name: 'Save budget' }));

  expect(await within(await screen.findByRole('article', { name: 'Team key' })).findByText('0 of a 1,000,000 tokens budget this week')).toBeTruthy();
  expect(screen.queryByRole('dialog')).toBeNull();
  expect(requests).toContainEqual({ method: 'PUT', url: '/api/model-keys/k1/budget', body: { resource: 'tokens', amount: 1000000, window: 'now/w' } });

  fireEvent.click(screen.getByRole('button', { name: 'Budget for Team key' }));
  const editing = within(screen.getByRole('dialog', { name: 'Budget for Team key' }));
  expect((editing.getByLabelText('Amount (tokens)') as HTMLInputElement).value).toBe('1000000');
  fireEvent.click(editing.getByRole('button', { name: 'Remove budget' }));
  expect(await within(screen.getByRole('article', { name: 'Team key' })).findByText('No budget')).toBeTruthy();
  expect(requests).toContainEqual({ method: 'DELETE', url: '/api/model-keys/k1/budget', body: undefined });
});

it('says how each key limits each run', async () => {
  stubServer([{ ...teamKey(), sessionLimits: { cost: 5, maxTurns: 40, maxTokens: 8000, requestTimeout: '2m' } }, { ...consoleKey(), sessionLimits: { maxTurns: 1 } }, routerKey()], true);
  render(<ModelKeysPanel />, { wrapper: queryTestWrapper() });

  expect(within(await screen.findByRole('article', { name: 'Team key' })).getByText('Each run: up to $5.00, 40 turns, 8,000 tokens a call, 2m a request')).toBeTruthy();
  expect(within(screen.getByRole('article', { name: 'Console fallback' })).getByText('Each run: up to 1 turn')).toBeTruthy();
  expect(within(screen.getByRole('article', { name: 'Router' })).getByText('No limit on each run')).toBeTruthy();
});

it('limits each run on a key, and lifts the limits', async () => {
  const requests = stubServer([teamKey()], true);
  render(<ModelKeysPanel />, { wrapper: queryTestWrapper() });
  fireEvent.click(await screen.findByRole('button', { name: 'Limits for Team key' }));
  const dialog = within(screen.getByRole('dialog', { name: 'Limits on each run on Team key' }));
  fireEvent.change(dialog.getByLabelText('Cost (USD)'), { target: { value: '5' } });
  fireEvent.change(dialog.getByLabelText('Turns'), { target: { value: '40' } });
  fireEvent.change(dialog.getByLabelText('Tokens a model call writes'), { target: { value: '8000' } });
  fireEvent.change(dialog.getByLabelText('Request timeout'), { target: { value: ' 2m ' } });
  expect(dialog.getByText('How long one request to the provider may take before the run gives it up and retries it, such as 2m or 90s. Codex runs don\'t apply it.')).toBeTruthy();
  expect(dialog.getByText('A step asking for less keeps its own; one asking for more, or none, is held to these. Empty leaves it to the step.')).toBeTruthy();
  fireEvent.click(dialog.getByRole('button', { name: 'Save limits' }));

  expect(await within(await screen.findByRole('article', { name: 'Team key' })).findByText('Each run: up to $5.00, 40 turns, 8,000 tokens a call, 2m a request')).toBeTruthy();
  expect(screen.queryByRole('dialog')).toBeNull();
  expect(requests).toContainEqual({ method: 'PUT', url: '/api/model-keys/k1/session-limits', body: { cost: 5, maxTurns: 40, maxTokens: 8000, requestTimeout: '2m' } });

  fireEvent.click(screen.getByRole('button', { name: 'Limits for Team key' }));
  const editing = within(screen.getByRole('dialog', { name: 'Limits on each run on Team key' }));
  expect((editing.getByLabelText('Turns') as HTMLInputElement).value).toBe('40');
  expect((editing.getByLabelText('Request timeout') as HTMLInputElement).value).toBe('2m');
  for (const label of ['Cost (USD)', 'Turns', 'Tokens a model call writes', 'Request timeout']) fireEvent.change(editing.getByLabelText(label), { target: { value: '' } });
  fireEvent.click(editing.getByRole('button', { name: 'Save limits' }));
  expect(await within(screen.getByRole('article', { name: 'Team key' })).findByText('No limit on each run')).toBeTruthy();
  expect(requests).toContainEqual({ method: 'PUT', url: '/api/model-keys/k1/session-limits', body: { cost: 0, maxTurns: 0, maxTokens: 0, requestTimeout: '' } });
});

it('shows why the server refused a key\'s budget', async () => {
  stubServer([teamKey()], true, ({ method, url }) => method === 'PUT' && url.endsWith('/budget')
    ? new Response(JSON.stringify({ error: 'invalid budget: amount must be more than 0, got 0' }), { status: 400 }) : undefined);
  render(<ModelKeysPanel />, { wrapper: queryTestWrapper() });
  fireEvent.click(await screen.findByRole('button', { name: 'Budget for Team key' }));
  const dialog = within(screen.getByRole('dialog', { name: 'Budget for Team key' }));
  fireEvent.change(dialog.getByLabelText('Amount (USD)'), { target: { value: '0' } });
  fireEvent.click(dialog.getByRole('button', { name: 'Save budget' }));

  expect((await dialog.findByRole('alert')).textContent).toContain('invalid budget: amount must be more than 0, got 0');
});

it('narrows a key to its provider\'s models and the efforts it enables, with a default', async () => {
  const requests = stubServer([teamKey()], true);
  render(<ModelKeysPanel />, { wrapper: queryTestWrapper() });
  fireEvent.click(await screen.findByRole('button', { name: 'Models for Team key' }));
  const dialog = within(screen.getByRole('dialog', { name: 'Models for Team key' }));

  expect((dialog.getByLabelText('Every Anthropic model') as HTMLInputElement).checked).toBe(true);
  fireEvent.click(dialog.getByLabelText('Only these models'));
  fireEvent.click(await dialog.findByRole('checkbox', { name: 'Claude Opus 5.5' }));
  expect(dialog.queryByRole('checkbox', { name: 'GPT-5.5' }), 'another provider\'s').toBeNull();
  expect(dialog.queryByRole('checkbox', { name: 'acme/fine-tune' }), 'one captain doesn\'t know').toBeNull();
  fireEvent.click(dialog.getByRole('button', { name: 'high effort on Claude Opus 5.5' }));
  expect(dialog.getByRole('button', { name: 'high effort on Claude Opus 5.5' }).getAttribute('aria-pressed')).toBe('true');
  fireEvent.click(dialog.getByRole('checkbox', { name: 'Claude Haiku 5.5' }));
  const save = dialog.getByRole('button', { name: 'Save models' }) as HTMLButtonElement;
  expect(save.disabled, 'a key enabling models names a default').toBe(true);
  const defaultModel = dialog.getByLabelText('Default model') as HTMLSelectElement;
  expect([...defaultModel.options].map(option => option.value)).toEqual(['', 'claude-opus-5-5', 'claude-haiku-5-5']);
  fireEvent.change(defaultModel, { target: { value: 'claude-haiku-5-5' } });
  fireEvent.change(dialog.getByLabelText('Default effort'), { target: { value: 'medium' } });
  fireEvent.click(save);

  expect(await within(await screen.findByRole('article', { name: 'Team key' })).findByText('2 models · default claude-haiku-5-5, medium effort')).toBeTruthy();
  expect(screen.queryByRole('dialog')).toBeNull();
  expect(requests).toContainEqual({
    method: 'PUT', url: '/api/model-keys/k1/models', body: {
      models: [{ model: 'claude-opus-5-5', efforts: ['high'] }, { model: 'claude-haiku-5-5' }], defaultModel: 'claude-haiku-5-5', defaultEffort: 'medium',
    },
  });
});

it('enables OpenRouter models by their vendor and name', async () => {
  const requests = stubServer([routerKey()], true);
  render(<ModelKeysPanel />, { wrapper: queryTestWrapper() });
  fireEvent.click(await screen.findByRole('button', { name: 'Models for Router' }));
  const dialog = within(screen.getByRole('dialog', { name: 'Models for Router' }));

  fireEvent.click(dialog.getByLabelText('Only these models'));
  fireEvent.change(dialog.getByLabelText('OpenRouter model'), { target: { value: ' qwen/qwen3-coder ' } });
  fireEvent.click(dialog.getByRole('button', { name: 'Add model' }));
  expect(dialog.getByRole('checkbox', { name: 'qwen/qwen3-coder' })).toBeTruthy();
  fireEvent.change(dialog.getByLabelText('Default model'), { target: { value: 'qwen/qwen3-coder' } });
  fireEvent.click(dialog.getByRole('button', { name: 'Save models' }));

  await waitFor(() => expect(requests).toContainEqual({
    method: 'PUT', url: '/api/model-keys/k4/models', body: { models: [{ model: 'qwen/qwen3-coder' }], defaultModel: 'qwen/qwen3-coder' },
  }));
});

it('shows why the server refused a key\'s models, and enables every model again', async () => {
  const requests = stubServer([consoleKey()], true, ({ method }) => (method === 'PUT'
    ? new Response(JSON.stringify({ error: 'invalid model settings: claude-opus-5-5 is enabled twice' }), { status: 400 })
    : undefined));
  render(<ModelKeysPanel />, { wrapper: queryTestWrapper() });
  fireEvent.click(await screen.findByRole('button', { name: 'Models for Console fallback' }));
  const dialog = within(screen.getByRole('dialog', { name: 'Models for Console fallback' }));

  expect((dialog.getByLabelText('Only these models') as HTMLInputElement).checked).toBe(true);
  expect((await dialog.findByRole('checkbox', { name: 'Claude Opus 5.5' }) as HTMLInputElement).checked).toBe(true);
  fireEvent.click(dialog.getByRole('button', { name: 'Save models' }));
  expect(await dialog.findByText(/claude-opus-5-5 is enabled twice/)).toBeTruthy();

  fireEvent.click(dialog.getByLabelText('Every Anthropic model'));
  fireEvent.change(dialog.getByLabelText('Default model'), { target: { value: '' } });
  fireEvent.click(dialog.getByRole('button', { name: 'Save models' }));
  await waitFor(() => expect(requests).toContainEqual({
    method: 'PUT', url: '/api/model-keys/k2/models', body: { models: [], defaultEffort: 'medium' },
  }));
});

it('shows members the keys, and that only an admin changes them', async () => {
  stubServer([teamKey(), consoleKey()], false);
  render(<ModelKeysPage />, { wrapper: queryTestWrapper() });
  expect(await screen.findByRole('article', { name: 'Team key' })).toBeTruthy();
  expect(screen.getByText('Only an organization admin can change LLM tokens.')).toBeTruthy();
  expect(screen.queryByRole('button', { name: 'Add LLM token' })).toBeNull();
  expect(screen.queryByRole('button', { name: 'Edit Team key' })).toBeNull();
  expect(screen.queryByRole('button', { name: 'Use Console fallback for runs' })).toBeNull();
  expect(screen.queryByRole('button', { name: 'Models for Team key' })).toBeNull();
});

it('tells a member without a key to ask an admin', async () => {
  stubServer([], false);
  render(<ModelKeysPanel />, { wrapper: queryTestWrapper() });
  expect(within(await screen.findByRole('status')).getByText('Ask an organization admin to add one.')).toBeTruthy();
});

it('reads a platform organization\'s keys from the platform API, read-only', async () => {
  const requests = stubServer([teamKey()], false);
  render(<ModelKeysPanel api="/api/platform/orgs/o1" />, { wrapper: queryTestWrapper() });
  expect(await screen.findByRole('article', { name: 'Team key' })).toBeTruthy();
  expect(requests).toEqual([{ method: 'GET', url: '/api/platform/orgs/o1/model-keys', body: undefined }]);
  expect(screen.queryByRole('button', { name: 'Remove Team key' })).toBeNull();
});

it('makes a spare the key runs use', async () => {
  const requests = stubServer([teamKey(), consoleKey()], true);
  render(<ModelKeysPanel />, { wrapper: queryTestWrapper() });
  fireEvent.click(await screen.findByRole('button', { name: 'Use Console fallback for runs' }));
  await waitFor(() => expect(within(screen.getByRole('article', { name: 'Console fallback' })).queryByText('Used by runs')).toBeTruthy());
  expect(within(screen.getByRole('article', { name: 'Team key' })).queryByText('Used by runs')).toBeNull();
  expect(requests).toContainEqual({ method: 'POST', url: '/api/model-keys/k2/use', body: undefined });
});

it('adds a named key of the chosen kind, checking its prefix as it is typed', async () => {
  const requests = stubServer([teamKey()], true);
  render(<ModelKeysPage />, { wrapper: queryTestWrapper() });
  fireEvent.click(await screen.findByRole('button', { name: 'Add LLM token' }));
  const dialog = within(screen.getByRole('dialog', { name: 'Add an LLM token' }));

  const save = dialog.getByRole('button', { name: 'Save key' }) as HTMLButtonElement;
  expect(save.disabled).toBe(true);
  fireEvent.change(dialog.getByLabelText('Name'), { target: { value: 'Console' } });
  fireEvent.click(dialog.getByRole('button', { name: /^Anthropic API key/ }));
  expect(dialog.getByRole('button', { name: /^Anthropic API key/ }).getAttribute('aria-pressed')).toBe('true');
  expect(dialog.getByText('Paste it whole; gavel trims spaces around it.')).toBeTruthy();
  const key = dialog.getByLabelText('Key') as HTMLInputElement;
  expect(key.type).toBe('password');
  fireEvent.click(dialog.getByRole('button', { name: 'Show the key' }));
  expect(key.type).toBe('text');
  fireEvent.change(key, { target: { value: 'pk-wrong' } });
  expect(dialog.getByText('An Anthropic API key starts with sk-ant-.')).toBeTruthy();
  expect(save.disabled).toBe(true);
  fireEvent.change(key, { target: { value: 'sk-ant-api03-new-key-ABCD' } });
  expect(dialog.getByText('Runs then use this key instead of Team key, which stays as a spare. Runs already going keep theirs.')).toBeTruthy();
  fireEvent.click(dialog.getByLabelText('Use for runs'));
  fireEvent.click(save);

  expect(await screen.findByRole('article', { name: 'Console' })).toBeTruthy();
  expect(screen.queryByRole('dialog')).toBeNull();
  expect(requests).toContainEqual({
    method: 'POST', url: '/api/model-keys', body: { name: 'Console', kind: 'anthropic-api-key', key: 'sk-ant-api03-new-key-ABCD', inUse: true },
  });
});

it('checks an API key with Anthropic before saving it', async () => {
  const requests = stubServer([], true);
  render(<ModelKeysPage />, { wrapper: queryTestWrapper() });
  fireEvent.click(await screen.findByRole('button', { name: 'Add LLM token' }));
  const dialog = within(screen.getByRole('dialog', { name: 'Add an LLM token' }));

  fireEvent.click(dialog.getByRole('button', { name: /^Anthropic API key/ }));
  expect(dialog.getByRole('button', { name: 'Check key' })).toBeTruthy();
  expect(dialog.queryByLabelText('Use for runs')).toBeNull();
  expect(dialog.getByText('The organization\'s first Anthropic key, so runs use it.')).toBeTruthy();

  fireEvent.click(dialog.getByRole('button', { name: /^Anthropic API key/ }));
  const check = dialog.getByRole('button', { name: 'Check key' }) as HTMLButtonElement;
  expect(check.disabled).toBe(true);
  fireEvent.change(dialog.getByLabelText('Key'), { target: { value: ' sk-ant-api03-new-key-ABCD ' } });
  fireEvent.click(check);
  expect(await dialog.findByText('Anthropic accepted the key.')).toBeTruthy();
  expect(requests).toContainEqual({ method: 'POST', url: '/api/model-keys/check', body: { kind: 'anthropic-api-key', key: 'sk-ant-api03-new-key-ABCD' } });
  fireEvent.change(dialog.getByLabelText('Key'), { target: { value: 'sk-ant-api03-other-key-WXYZ' } });
  expect(dialog.queryByText('Anthropic accepted the key.')).toBeNull();
});

it('shows a refused key, and why a check or a save failed', async () => {
  let refuse = true;
  stubServer([], true, ({ method, url }) => {
    if (url === '/api/model-keys/check' && refuse) {
      refuse = false;
      return new Response(JSON.stringify({ accepted: false, message: 'Anthropic refused the key: it isn\'t a key Anthropic knows, or it was revoked.' }));
    }
    if (url === '/api/model-keys/check') return new Response(JSON.stringify({ error: 'couldn\'t check the key: Anthropic answered HTTP 503; try again later' }), { status: 502 });
    if (method === 'POST' && url === '/api/model-keys') return new Response(JSON.stringify({ error: 'invalid model key: the organization has a key named "Console"' }), { status: 400 });
    return undefined;
  });
  render(<ModelKeysPage />, { wrapper: queryTestWrapper() });
  fireEvent.click(await screen.findByRole('button', { name: 'Add LLM token' }));
  const dialog = within(screen.getByRole('dialog', { name: 'Add an LLM token' }));
  fireEvent.change(dialog.getByLabelText('Name'), { target: { value: 'Console' } });
  fireEvent.click(dialog.getByRole('button', { name: /^Anthropic API key/ }));
  fireEvent.change(dialog.getByLabelText('Key'), { target: { value: 'sk-ant-api03-new-key-ABCD' } });

  fireEvent.click(dialog.getByRole('button', { name: 'Check key' }));
  expect(await dialog.findByText('Anthropic refused the key: it isn\'t a key Anthropic knows, or it was revoked.')).toBeTruthy();
  fireEvent.click(dialog.getByRole('button', { name: 'Check key' }));
  expect(await dialog.findByText(/Anthropic answered HTTP 503; try again later/)).toBeTruthy();
  fireEvent.click(dialog.getByRole('button', { name: 'Save key' }));
  expect(await dialog.findByText(/the organization has a key named "Console"/)).toBeTruthy();
});

it('renames a key, keeping its value unless another is pasted', async () => {
  const requests = stubServer([teamKey(), consoleKey()], true);
  render(<ModelKeysPanel />, { wrapper: queryTestWrapper() });
  fireEvent.click(await screen.findByRole('button', { name: 'Edit Team key' }));
  const dialog = within(screen.getByRole('dialog', { name: 'Edit Team key' }));

  expect((dialog.getByLabelText('Name') as HTMLInputElement).value).toBe('Team key');
  expect(dialog.getByText('Holds an Anthropic API key ending in 7f3c. Leave the key empty to keep it, or paste one to replace it; gavel then forgets the old one.')).toBeTruthy();
  expect(dialog.getByText('Empty keeps the key ending in 7f3c.')).toBeTruthy();
  expect(dialog.queryByLabelText('Use for runs')).toBeNull();
  expect(dialog.queryByRole('button', { name: /^OpenAI API key/ }), 'a key keeps its provider').toBeNull();
  fireEvent.change(dialog.getByLabelText('Name'), { target: { value: 'Team' } });
  fireEvent.click(dialog.getByRole('button', { name: 'Save key' }));
  expect(await screen.findByRole('article', { name: 'Team' })).toBeTruthy();
  expect(requests).toContainEqual({ method: 'PATCH', url: '/api/model-keys/k1', body: { name: 'Team' } });

  fireEvent.click(screen.getByRole('button', { name: 'Edit Team' }));
  const again = within(screen.getByRole('dialog', { name: 'Edit Team' }));
  fireEvent.change(again.getByLabelText('Key'), { target: { value: 'sk-ant-svc01-replaced-9999' } });
  fireEvent.click(again.getByRole('button', { name: 'Save key' }));
  await waitFor(() => expect(screen.queryByRole('dialog')).toBeNull());
  expect(requests).toContainEqual({
    method: 'PATCH', url: '/api/model-keys/k1', body: { name: 'Team', kind: 'anthropic-api-key', key: 'sk-ant-svc01-replaced-9999' },
  });
});

it('removing the key runs use asks which key they use instead', async () => {
  const third: ModelKey = { ...consoleKey(), id: 'k3', name: 'Ops sandbox', hint: '0c2e' };
  const requests = stubServer([teamKey(), consoleKey(), third], true);
  render(<ModelKeysPanel />, { wrapper: queryTestWrapper() });
  fireEvent.click(await screen.findByRole('button', { name: 'Remove Team key' }));
  const dialog = within(screen.getByRole('dialog', { name: 'Remove Team key?' }));

  expect(dialog.getByText('Runs use this key. Pick the key they use instead, which runs that started with this one are given too.')).toBeTruthy();
  expect(dialog.getByText('Gavel deletes its copy of the Anthropic API key ending in 7f3c. It stays valid at Anthropic until you revoke it there.')).toBeTruthy();
  const takeOver = dialog.getByLabelText('Runs then use') as HTMLSelectElement;
  expect([...takeOver.options].map(option => option.text)).toEqual([
    'Console fallback (Anthropic API key ending 91ab)', 'Ops sandbox (Anthropic API key ending 0c2e)',
  ]);
  fireEvent.change(takeOver, { target: { value: 'k3' } });
  fireEvent.click(dialog.getByRole('button', { name: 'Remove key' }));

  await waitFor(() => expect(screen.queryByRole('article', { name: 'Team key' })).toBeNull());
  expect(requests).toContainEqual({ method: 'DELETE', url: '/api/model-keys/k1?takeOver=k3', body: undefined });
  expect(within(screen.getByRole('article', { name: 'Ops sandbox' })).getByText('Used by runs')).toBeTruthy();
});

it('removing a spare a preset names asks which key the preset uses instead', async () => {
  const third: ModelKey = { ...consoleKey(), id: 'k3', name: 'Ops sandbox', hint: '0c2e' };
  const requests = stubServer([teamKey(), consoleKey(), third], true, undefined, { p1: { anthropic: 'k2' } });
  render(<ModelKeysPanel />, { wrapper: queryTestWrapper() });
  fireEvent.click(await screen.findByRole('button', { name: 'Remove Console fallback' }));
  const dialog = within(screen.getByRole('dialog', { name: 'Remove Console fallback?' }));

  expect(await dialog.findByText('A runtime preset names this key. Pick the key it uses instead.')).toBeTruthy();
  expect(dialog.queryByText(/It is a spare/), 'a preset\'s runs use it').toBeNull();
  const takeOver = dialog.getByLabelText('The preset then uses') as HTMLSelectElement;
  expect([...takeOver.options].map(option => option.text)).toEqual([
    'Team key (Anthropic API key ending 7f3c)', 'Ops sandbox (Anthropic API key ending 0c2e)',
  ]);
  fireEvent.change(takeOver, { target: { value: 'k3' } });
  fireEvent.click(dialog.getByRole('button', { name: 'Remove key' }));

  await waitFor(() => expect(screen.queryByRole('article', { name: 'Console fallback' })).toBeNull());
  expect(requests).toContainEqual({ method: 'DELETE', url: '/api/model-keys/k2?takeOver=k3', body: undefined });
});

it('removing the key runs use that presets name too asks which key they all use instead', async () => {
  stubServer([teamKey(), consoleKey()], true, undefined, { p1: { anthropic: 'k1' }, p2: { anthropic: 'k1', openai: 'k9' } });
  render(<ModelKeysPanel />, { wrapper: queryTestWrapper() });
  fireEvent.click(await screen.findByRole('button', { name: 'Remove Team key' }));
  const dialog = within(screen.getByRole('dialog', { name: 'Remove Team key?' }));

  expect(await dialog.findByText('Runs use this key, and 2 runtime presets name it. Pick the key they use instead, which runs that started with this one are given too.')).toBeTruthy();
  expect(dialog.getByLabelText('Runs then use')).toBeTruthy();
});

it('removing the only key says agent runs are then refused', async () => {
  const requests = stubServer([teamKey()], true);
  render(<ModelKeysPanel />, { wrapper: queryTestWrapper() });
  fireEvent.click(await screen.findByRole('button', { name: 'Remove Team key' }));
  const dialog = within(screen.getByRole('dialog', { name: 'Remove Team key?' }));
  expect(dialog.getByText('It is this organization\'s only Anthropic key, so runs that use Anthropic are refused until an admin adds one.')).toBeTruthy();
  expect(dialog.queryByLabelText('Runs then use')).toBeNull();
  fireEvent.click(dialog.getByRole('button', { name: 'Remove key' }));
  expect(await screen.findByRole('status')).toBeTruthy();
  expect(requests).toContainEqual({ method: 'DELETE', url: '/api/model-keys/k1', body: undefined });
});

it('removing a spare says its runs are given the key runs use', async () => {
  stubServer([teamKey(), consoleKey()], true, ({ method }) => method === 'DELETE'
    ? new Response(JSON.stringify({ error: 'model key not found: organization o1 has no model key k2' }), { status: 404 })
    : undefined);
  render(<ModelKeysPanel />, { wrapper: queryTestWrapper() });
  fireEvent.click(await screen.findByRole('button', { name: 'Remove Console fallback' }));
  const dialog = within(screen.getByRole('dialog', { name: 'Remove Console fallback?' }));
  expect(dialog.getByText('It is a spare: no new run uses it. Runs that started with it are given Team key instead.')).toBeTruthy();
  fireEvent.click(dialog.getByRole('button', { name: 'Remove key' }));
  expect(await dialog.findByText(/has no model key k2/)).toBeTruthy();
});

it('shows how a run uses the key runs use', async () => {
  stubServer([teamKey(), consoleKey()], true);
  render(<ModelKeysPage />, { wrapper: queryTestWrapper() });
  const how = within(await screen.findByRole('region', { name: 'How a run uses the key' }));
  expect(how.getByText('The key never enters a run\'s sandbox. Substrate\'s egress gateway adds it to the run\'s requests to the provider, and to no other host.')).toBeTruthy();
  expect(await how.findByText('ANTHROPIC_API_KEY=injected-by-the-substrate-egress-gateway')).toBeTruthy();
  expect(how.getByText('x-api-key: sk-ant-…')).toBeTruthy();
  expect(how.getByText('api.anthropic.com')).toBeTruthy();
});
