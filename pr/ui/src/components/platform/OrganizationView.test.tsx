// Tests one organization's view of the platform dashboard: its summary, the panels showing only its
// rows, its usage and budgets and measured use, the way back, and an organization gavel doesn't know.
import { fireEvent, render, screen, within } from '@testing-library/react';
import { afterEach, beforeEach, expect, it, vi } from 'vitest';
import { queryTestWrapper } from '../todos/queryTestWrapper';
import { OrganizationView } from './OrganizationView';
import { formatDateTime } from './dates';

const bodies: Record<string, unknown> = {
  '/api/platform/tenants?days=30': {
    tenants: [
      { id: 'o-alpha', clerkOrgId: 'org_alpha', slug: 'alpha', name: 'Alpha', createdAt: '2026-10-01T00:00:00Z', members: 2, repos: 3, pushedRepos: 1,
        githubInstallations: 1, sandboxRuns: 12, lastRunAt: '2026-11-09T10:00:00Z', inGavel: true, clerkMembers: 4 },
    ],
  },
  '/api/platform/sandbox-runs?days=30': {
    days: [
      { day: '2026-11-10', org: 'o-alpha', orgName: 'Alpha', kind: 'test', backend: 'substrate', status: 'succeeded', runs: 2, runSeconds: 0, queueSeconds: 0 },
      { day: '2026-11-10', org: 'o-beta', orgName: 'Beta', kind: 'test', backend: 'substrate', status: 'succeeded', runs: 9, runSeconds: 0, queueSeconds: 0 },
    ],
    active: [],
  },
  '/api/platform/model-usage?days=30': { days: [] },
  '/api/platform/captain-history?days=30': { days: [], failures: [], live: [] },
  '/api/platform/substrate/inventory': { workers: [], actors: [] },
  '/api/platform/github': { app: { id: 1, slug: 'gavel-dev' }, installations: [] },
  '/api/platform/orgs/o-alpha/sandbox-size': { size: null, default: { cpuMillicores: 2000, memoryBytes: 4 * 2 ** 30 } },
  '/api/platform/orgs/o-alpha/model-keys': {
    kinds: [{ name: 'anthropic-api-key', provider: 'anthropic', providerLabel: 'Anthropic', label: 'Anthropic API key', keyPrefix: 'sk-ant-api', host: 'api.anthropic.com', header: 'x-api-key', env: 'ANTHROPIC_API_KEY' }],
    keys: [{ id: 'k1', name: 'Team key', provider: 'anthropic', kind: 'anthropic-api-key', hint: '7f3c', inUse: true, updatedAt: '2026-12-04T12:00:00Z', updatedBy: null, runsThisMonth: 0, models: [] }],
    comingSoon: [],
    canEdit: false,
  },
  '/api/platform/orgs/o-alpha/budgets': { budgets: [{ resource: 'cpu', kind: 'cumulative', amount: 40, window: 'now/M', used: 10 }], canEdit: false },
  '/api/platform/orgs/o-alpha/usage?window=now%2FM': {
    window: 'now/M',
    usage: {
      since: '2026-11-01T00:00:00Z',
      compute: { coreSeconds: 36000, gibSeconds: 0, runs: 2, running: { runs: 0, cpuMillicores: 0, memoryBytes: 0 } },
      tokens: { input: 0, output: 0, reasoning: 0, cacheRead: 0, cacheWrite: 0, counted: 0 },
      costUSD: 0, calls: 0, otherCurrencyCalls: 0, storageBytes: 0,
    },
  },
  '/api/platform/orgs/o-alpha/usage/series?window=now%2FM': {
    window: 'now/M',
    series: { from: '2026-11-01T00:00:00Z', to: '2026-11-02T00:00:00Z', step: 'day', buckets: [
      { start: '2026-11-01T00:00:00Z', coreSeconds: 36000, gibSeconds: 0, sandboxCoreSeconds: 0, sandboxGibSeconds: 0, models: [] },
    ] },
  },
  '/api/platform/orgs/o-alpha/measured-usage': {
    missionControl: 'https://mc.example.com/api', title: 'Measured use', lastRefreshedAt: '2026-11-19T10:05:00Z',
    panels: [{ name: 'Peak memory, last 24h (GiB)', type: 'number', value: 1.5 }],
  },
};

beforeEach(() => {
  vi.stubGlobal('fetch', vi.fn((input: RequestInfo | URL) => {
    const url = String(input);
    if (!(url in bodies)) throw new Error(`unexpected fetch ${url}`);
    return Promise.resolve(new Response(JSON.stringify(bodies[url]), { status: 200 }));
  }));
});

afterEach(() => {
  vi.unstubAllGlobals();
});

it('shows the organization\'s summary and only its rows in each panel', async () => {
  render(<OrganizationView org="o-alpha" onBack={() => {}} />, { wrapper: queryTestWrapper() });

  expect(await screen.findByRole('heading', { name: 'Alpha alpha' })).toBeTruthy();
  expect(screen.getByText('2 of 4 members')).toBeTruthy();
  expect(screen.getByText('3 repositories (1 pushed)')).toBeTruthy();
  expect(screen.getByText(`Last run ${formatDateTime('2026-11-09T10:00:00Z')}`)).toBeTruthy();
  expect(await screen.findByText('2 runs'), 'Beta\'s 9 runs are left out').toBeTruthy();
  expect(await screen.findByText('2 CPU · 4 GiB per environment, the default')).toBeTruthy();
  expect(await screen.findByText('1.50'), 'its measured memory').toBeTruthy();
  expect(await screen.findByRole('heading', { name: 'CPU this month' }), 'its usage against its budgets, as its members see it').toBeTruthy();
  expect(await screen.findByText('Budget: 40 core-hours')).toBeTruthy();
  expect(within(screen.getByRole('navigation', { name: 'Platform sections' })).getByRole('button', { name: 'LLM tokens' })).toBeTruthy();
  expect(await screen.findByRole('article', { name: 'Team key' }), 'its LLM tokens, read-only').toBeTruthy();
  expect(screen.queryByRole('button', { name: 'Remove Team key' })).toBeNull();
});

it('goes back to every organization', async () => {
  const onBack = vi.fn();
  render(<OrganizationView org="o-alpha" onBack={onBack} />, { wrapper: queryTestWrapper() });

  fireEvent.click(await screen.findByRole('button', { name: 'All organizations' }));
  expect(onBack).toHaveBeenCalled();
});

it('says when gavel has no such organization', async () => {
  render(<OrganizationView org="o-missing" onBack={() => {}} />, { wrapper: queryTestWrapper() });

  expect((await screen.findByRole('alert')).textContent).toBe('gavel has no organization o-missing in this Clerk instance.');
});
