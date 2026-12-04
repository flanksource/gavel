// Tests the organization's own sandbox size panel: every member sees the size and the most its
// admins may set; an admin sets it within that, warned of what a new size does.
import { act, fireEvent, render, screen } from '@testing-library/react';
import { afterEach, expect, it, vi } from 'vitest';
import { queryTestWrapper } from './todos/queryTestWrapper';
import { OrgSandboxSizePanel, type OrgSandboxSize } from './OrgSandboxSize';
import { OrgSandboxTemplatePanel } from './OrgSandboxTemplate';
import type { BudgetStatus } from './OrgBudgets';

const gib = 2 ** 30;
const defaults = { cpuMillicores: 2000, memoryBytes: 4 * gib };
const max = { cpuMillicores: 4000, memoryBytes: 8 * gib };

// stubServer answers the sandbox size route from state, and the budgets route with budgets,
// recording each sandbox size request, or with refusal for a PUT when it is set.
function stubServer(state: OrgSandboxSize, budgets: BudgetStatus[] = [], refusal?: { status: number; error: string }) {
  const requests: { method: string; body?: unknown }[] = [];
  vi.stubGlobal('fetch', vi.fn(async (input: RequestInfo | URL, init?: RequestInit) => {
    if (String(input) === '/api/budgets') return new Response(JSON.stringify({ budgets, canEdit: state.canEdit }));
    if (String(input) === '/api/sandbox-template') {
      const size = state.size ?? state.default!;
      return new Response(JSON.stringify({ name: `gavel-beta-org-${size.cpuMillicores}`, size, base: 'gavel-runner', egress: [] }));
    }
    if (String(input) !== '/api/sandbox-size') throw new Error(`unexpected fetch ${String(input)}`);
    const method = init?.method ?? 'GET';
    const body = init?.body ? JSON.parse(String(init.body)) : undefined;
    requests.push({ method, body });
    if (method === 'PUT' && refusal) return new Response(JSON.stringify({ error: refusal.error }), { status: refusal.status });
    if (method === 'PUT') state.size = body;
    if (method === 'DELETE') state.size = null;
    return new Response(JSON.stringify(state));
  }));
  return requests;
}

afterEach(() => {
  vi.unstubAllGlobals();
});

it('shows a member the size and the most an admin can set, without a form', async () => {
  stubServer({ size: null, default: defaults, max, canEdit: false });
  render(<OrgSandboxSizePanel />, { wrapper: queryTestWrapper() });

  expect(await screen.findByText('2 CPU · 4 GiB per environment, the default')).toBeTruthy();
  expect(screen.getByText('An organization admin can set up to 4 CPU · 8 GiB.')).toBeTruthy();
  expect(screen.getByText('Only an organization admin can change the sandbox size.')).toBeTruthy();
  expect(screen.queryByRole('button', { name: 'Save size' })).toBeNull();
});

it('lets an admin set the size and says a new one rebuilds the sticky sandboxes', async () => {
  const requests = stubServer({ size: null, default: defaults, max, canEdit: true });
  render(<OrgSandboxSizePanel />, { wrapper: queryTestWrapper() });
  await screen.findByText('2 CPU · 4 GiB per environment, the default');
  expect(screen.getByText(/A new size rebuilds the organization's sticky sandboxes, so their caches start empty/)).toBeTruthy();

  fireEvent.change(screen.getByLabelText('CPU (cores)'), { target: { value: '3' } });
  fireEvent.change(screen.getByLabelText('Memory (GiB)'), { target: { value: '6' } });
  fireEvent.click(screen.getByRole('button', { name: 'Save size' }));

  expect(await screen.findByText('3 CPU · 6 GiB per environment, set for this organization')).toBeTruthy();
  expect(requests).toContainEqual({ method: 'PUT', body: { cpuMillicores: 3000, memoryBytes: 6 * gib } });
});

it('shows the template a saved size makes', async () => {
  stubServer({ size: null, default: defaults, max, canEdit: true });
  render(<><OrgSandboxSizePanel /><OrgSandboxTemplatePanel /></>, { wrapper: queryTestWrapper() });
  expect(await screen.findByText('gavel-beta-org-2000')).toBeTruthy();

  fireEvent.change(screen.getByLabelText('CPU (cores)'), { target: { value: '3' } });
  fireEvent.change(screen.getByLabelText('Memory (GiB)'), { target: { value: '6' } });
  fireEvent.click(screen.getByRole('button', { name: 'Save size' }));

  expect(await screen.findByText('gavel-beta-org-3000')).toBeTruthy();
});

it('shows why a size above the max was refused', async () => {
  stubServer({ size: null, default: defaults, max, canEdit: true }, [], {
    status: 400, error: 'above the largest size an organization admin can set, 4 CPU and 8 GiB; a platform admin can set more',
  });
  render(<OrgSandboxSizePanel />, { wrapper: queryTestWrapper() });
  await screen.findByText('2 CPU · 4 GiB per environment, the default');

  fireEvent.change(screen.getByLabelText('CPU (cores)'), { target: { value: '8' } });
  fireEvent.change(screen.getByLabelText('Memory (GiB)'), { target: { value: '8' } });
  fireEvent.click(screen.getByRole('button', { name: 'Save size' }));

  expect((await screen.findByRole('alert')).textContent).toContain('above the largest size an organization admin can set');
});

it('warns when the size is more than a concurrent budget lets one run hold', async () => {
  stubServer({ size: null, default: defaults, max, canEdit: true }, [
    { resource: 'cpu', kind: 'concurrent', amount: 2, used: 0 },
    { resource: 'memory', kind: 'concurrent', amount: 16, used: 0 },
  ]);
  render(<OrgSandboxSizePanel />, { wrapper: queryTestWrapper() });
  await screen.findByText('2 CPU · 4 GiB per environment, the default');

  fireEvent.change(screen.getByLabelText('CPU (cores)'), { target: { value: '3' } });
  fireEvent.change(screen.getByLabelText('Memory (GiB)'), { target: { value: '6' } });

  expect(await screen.findByText('3 CPU is more than the concurrent CPU budget of 2 cores, so every run would be refused until the budget is raised.')).toBeTruthy();
  expect(screen.queryByText(/concurrent memory budget/), 'memory fits its budget').toBeNull();
});

it('shows nothing on a dashboard without substrate', async () => {
  vi.stubGlobal('fetch', vi.fn(async () => new Response(JSON.stringify({ error: 'serve runs without --sandbox substrate' }), { status: 404 })));
  const { container } = render(<OrgSandboxSizePanel />, { wrapper: queryTestWrapper() });

  await act(() => new Promise(resolve => setTimeout(resolve, 50)));
  expect(screen.queryByRole('alert')).toBeNull();
  expect(container.textContent, 'not even its heading').toBe('');
});
