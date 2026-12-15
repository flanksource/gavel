// Tests the plan panel on the usage and budgets settings page: the compute minutes, storage and
// sticky sandboxes the organization's plan includes against what it uses, and nothing without billing.
import { render, screen, within } from '@testing-library/react';
import { afterEach, beforeEach, expect, it, vi } from 'vitest';
import { queryTestWrapper } from '../todos/queryTestWrapper';
import { formatDate } from '../platform/dates';
import type { BillingResponse } from './billing';
import { PlanBudgets } from './PlanBudgets';

let response: { status: number; body: unknown };

beforeEach(() => {
  vi.stubGlobal('fetch', vi.fn((input: RequestInfo | URL) => {
    const url = String(input);
    if (url !== '/api/billing') throw new Error(`unexpected fetch ${url}`);
    return Promise.resolve(new Response(JSON.stringify(response.body), { status: response.status }));
  }));
});

afterEach(() => {
  vi.unstubAllGlobals();
});

// billed is the budgets of a plan named name, its minutes resetting at resets, or never without it.
function billed(name: string, minutesUsed: number, { resets, pastDue }: { resets?: string; pastDue?: boolean } = {}): BillingResponse {
  const plan = { name, ...(resets ? { resets } : {}), ...(pastDue ? { pastDue } : {}) };
  return {
    budgets: [
      { resource: 'minutes', kind: 'cumulative', amount: 200, used: minutesUsed, ...(resets ? { since: '2026-12-01T00:00:00Z' } : {}), plan },
      { resource: 'storage', kind: 'concurrent', amount: 20, used: 3.25, plan },
      { resource: 'stickySandboxes', kind: 'concurrent', amount: 1, used: 1, plan },
    ],
  };
}

it("shows the plan's compute minutes, storage and sticky sandboxes against what the organization uses", async () => {
  response = { status: 200, body: billed('Hobby', 12.34, { resets: '2027-01-01T00:00:00Z' }) };
  render(<PlanBudgets />, { wrapper: queryTestWrapper() });

  expect(await screen.findByRole('heading', { name: 'Hobby plan' })).toBeTruthy();
  const minutes = screen.getByRole('group', { name: 'Compute minutes' });
  expect(within(minutes).getByText('12.3 of 200')).toBeTruthy();
  expect(within(minutes).getByText(`reset ${formatDate('2027-01-01T00:00:00Z')}`)).toBeTruthy();
  expect(within(screen.getByRole('group', { name: 'Storage' })).getByText('3.3 of 20 GiB')).toBeTruthy();
  const sticky = screen.getByRole('group', { name: 'Sticky sandboxes' });
  expect(within(sticky).getByText('1 of 1')).toBeTruthy();
  expect(within(sticky).getByText('Used up'), 'no room for another').toBeTruthy();
  expect(screen.getByText(/under Billing/).textContent).toContain('An organization admin changes the plan');
  expect(screen.queryByRole('alert')).toBeNull();
});

it('says when the minutes of a plan never reset', async () => {
  response = { status: 200, body: billed('Free', 15) };
  render(<PlanBudgets />, { wrapper: queryTestWrapper() });

  const minutes = await screen.findByRole('group', { name: 'Compute minutes' });
  expect(within(minutes).getByText('never reset')).toBeTruthy();
});

it('says a past-due payment stops the organization starting anything', async () => {
  response = { status: 200, body: billed('Hobby', 1, { resets: '2027-01-01T00:00:00Z', pastDue: true }) };
  render(<PlanBudgets />, { wrapper: queryTestWrapper() });

  expect((await screen.findByRole('alert')).textContent).toBe(
    "The payment for this organization's Hobby plan is past due, so it can't start runs or sticky sandboxes until an organization admin pays it under Billing.");
});

it('shows nothing when gavel bills no organization', async () => {
  response = { status: 404, body: { error: 'gavel serve bills no organization: it runs without --billing' } };
  const { container } = render(<PlanBudgets />, { wrapper: queryTestWrapper() });

  await vi.waitFor(() => expect(fetch).toHaveBeenCalled());
  await new Promise(resolve => setTimeout(resolve, 0));
  expect(container.textContent).toBe('');
});

it('says why the plan could not be read', async () => {
  response = { status: 500, body: { error: 'organization o1 subscribes to a plan gavel can\'t hold it to' } };
  render(<PlanBudgets />, { wrapper: queryTestWrapper() });

  expect((await screen.findByRole('alert')).textContent).toContain("subscribes to a plan gavel can't hold it to");
});
