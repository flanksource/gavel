// Tests the notice every member of an organization whose payment is past due sees on every page,
// and that it opens Clerk's billing section, where an admin pays.
import { fireEvent, render, renderHook, screen } from '@testing-library/react';
import { afterEach, beforeEach, expect, it, vi } from 'vitest';
import { queryTestWrapper } from '../todos/queryTestWrapper';
import { PastDueBanner, usePastDuePlan } from './PastDueBanner';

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
  window.history.replaceState({}, '', '/');
});

const minutes = (plan: object) => ({ budgets: [{ resource: 'minutes', kind: 'cumulative', amount: 200, used: 3, plan }] });

it("says the organization's payment is past due and opens Billing in place", () => {
  const moved = vi.fn();
  window.addEventListener('popstate', moved);
  render(<PastDueBanner plan={{ name: 'Hobby', pastDue: true }} />);

  expect(screen.getByRole('alert').textContent).toContain(
    "The payment for this organization's Hobby plan is past due, so it can't start runs or sticky sandboxes until an organization admin pays it under Billing.");
  fireEvent.click(screen.getByRole('button', { name: 'Open Billing' }));
  expect(window.location.pathname).toBe('/settings/organization-billing');
  expect(moved, 'the app reads its route again').toHaveBeenCalledOnce();
  window.removeEventListener('popstate', moved);
});

it('finds the plan whose payment is past due', async () => {
  response = { status: 200, body: minutes({ name: 'Hobby', pastDue: true }) };
  const { result } = renderHook(() => usePastDuePlan(true), { wrapper: queryTestWrapper() });

  await vi.waitFor(() => expect(result.current).toEqual({ name: 'Hobby', pastDue: true }));
});

it('finds none for a plan paid up, or when gavel bills no organization', async () => {
  for (const answer of [{ status: 200, body: minutes({ name: 'Hobby' }) }, { status: 404, body: { error: 'gavel serve bills no organization' } }]) {
    response = answer;
    vi.mocked(fetch).mockClear();
    const { result } = renderHook(() => usePastDuePlan(true), { wrapper: queryTestWrapper() });
    await vi.waitFor(() => expect(fetch).toHaveBeenCalledOnce());
    await new Promise(resolve => setTimeout(resolve, 0));
    expect(result.current, String(answer.status)).toBeUndefined();
  }
});

it('reads nothing where gavel runs without organizations', () => {
  const { result } = renderHook(() => usePastDuePlan(false), { wrapper: queryTestWrapper() });

  expect(result.current).toBeUndefined();
  expect(fetch).not.toHaveBeenCalled();
});
