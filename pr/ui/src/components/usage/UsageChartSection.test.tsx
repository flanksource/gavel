// Tests the usage chart's section: the window it draws, by default the budget's own, with the budget
// line only where the budget counts the window drawn, and the pace only for a window that resets.
import { fireEvent, render, screen, within } from '@testing-library/react';
import { afterEach, expect, it, vi } from 'vitest';
import { queryTestWrapper } from '../todos/queryTestWrapper';
import type { BudgetStatus } from './format';
import type { UsageSeriesResponse } from './series';
import { UsageChartSection } from './UsageChartSection';

const gib = 2 ** 30;

function seriesFor(url: URL): UsageSeriesResponse {
  const window = url.searchParams.get('window') ?? undefined;
  const from = url.searchParams.get('from') ?? '2026-12-01T00:00:00Z';
  return {
    window,
    series: {
      from,
      to: url.searchParams.get('to') ?? '2026-12-03T00:00:00Z',
      step: 'day',
      buckets: [
        { start: from, coreSeconds: 36000, gibSeconds: 3600, sandboxCoreSeconds: 7200, sandboxGibSeconds: 0, storageBytes: 3 * gib, models: [] },
      ],
    },
  };
}

function stubServer() {
  const urls: URL[] = [];
  vi.stubGlobal('fetch', vi.fn(async (input: RequestInfo | URL) => {
    const url = new URL(String(input), 'http://gavel.test');
    urls.push(url);
    return new Response(JSON.stringify(seriesFor(url)));
  }));
  return urls;
}

afterEach(() => {
  vi.unstubAllGlobals();
});

const cpuBudget: BudgetStatus = { resource: 'cpu', kind: 'cumulative', amount: 40, window: 'now/M', used: 10 };

// legend is the chart's legend once the window's series has loaded.
async function legend() {
  return within(await screen.findByRole('list', { name: 'Legend' })).getAllByRole('listitem').map(item => item.textContent);
}

it("draws the budget's own window by default, with the budget and the pace to where it resets", async () => {
  const urls = stubServer();
  render(<UsageChartSection url="/api/usage/series" resource="cpu" budget={cpuBudget} />, { wrapper: queryTestWrapper() });

  expect(await screen.findByRole('heading', { name: 'CPU this month' })).toBeTruthy();
  expect(urls[0].pathname).toBe('/api/usage/series');
  expect(urls[0].searchParams.get('window')).toBe('now/M');
  await screen.findByText('Used: 10 core-hours');
  expect((await legend())[1]).toMatch(/^On pace for .* core-hours by \d\d\/\d\d\/\d{4}$/);
  expect((await legend())[2]).toBe('Budget: 40 core-hours');
  expect(screen.getByText('Of which sticky sandboxes: 2 core-hours.')).toBeTruthy();
});

it("leaves the budget out of a window it doesn't count, and the pace out of a rolling one", async () => {
  const urls = stubServer();
  render(<UsageChartSection url="/api/usage/series" resource="cpu" budget={cpuBudget} />, { wrapper: queryTestWrapper() });
  await screen.findByText('Used: 10 core-hours');

  fireEvent.change(screen.getByLabelText('Window'), { target: { value: 'now-7d' } });
  expect(await screen.findByRole('heading', { name: 'CPU in the last 7 days' })).toBeTruthy();
  expect(urls.at(-1)?.searchParams.get('window')).toBe('now-7d');
  expect(await legend()).toEqual(['Used: 10 core-hours']);
  expect(screen.getByText("The budget counts this month, so it isn't drawn in the last 7 days. Pick \u201cThe budget's window\u201d to see it.")).toBeTruthy();

  fireEvent.change(screen.getByLabelText('Window'), { target: { value: 'custom' } });
  fireEvent.change(screen.getByLabelText('From'), { target: { value: '2026-11-01' } });
  fireEvent.change(screen.getByLabelText('To'), { target: { value: '2026-11-15' } });
  expect(await screen.findByText("The budget counts this month, so it isn't drawn over a custom range. Pick \u201cThe budget's window\u201d to see it.")).toBeTruthy();

  fireEvent.change(screen.getByLabelText('Window'), { target: { value: 'now/M' } });
  await screen.findByText('Budget: 40 core-hours');
  expect(screen.queryByText(/so it isn't drawn/)).toBeNull();
});

it('says nothing of a budget when none caps the resource', async () => {
  stubServer();
  render(<UsageChartSection url="/api/usage/series" resource="cpu" />, { wrapper: queryTestWrapper() });
  fireEvent.change(await screen.findByLabelText('Window'), { target: { value: 'now-7d' } });
  await screen.findByRole('heading', { name: 'CPU in the last 7 days' });
  await screen.findByText('Used: 10 core-hours');
  expect(screen.queryByText(/so it isn't drawn/)).toBeNull();
});

it('draws a custom range from one UTC day to another', async () => {
  const urls = stubServer();
  render(<UsageChartSection url="/api/usage/series" resource="memory" />, { wrapper: queryTestWrapper() });
  expect(await screen.findByRole('heading', { name: 'Memory this month' })).toBeTruthy();

  fireEvent.change(screen.getByLabelText('Window'), { target: { value: 'custom' } });
  fireEvent.change(screen.getByLabelText('From'), { target: { value: '2026-11-01' } });
  fireEvent.change(screen.getByLabelText('To'), { target: { value: '2026-11-15' } });
  expect(await screen.findByRole('heading', { name: 'Memory from 01/11/2026 to 15/11/2026' })).toBeTruthy();
  const last = urls.at(-1);
  expect(last?.searchParams.get('from')).toBe('2026-11-01T00:00:00Z');
  expect(last?.searchParams.get('to')).toBe('2026-11-16T00:00:00Z');
});

it('draws storage as held, against its budget whatever the window', async () => {
  stubServer();
  render(<UsageChartSection url="/api/usage/series" resource="storage" budget={{ resource: 'storage', kind: 'concurrent', amount: 20, used: 3 }} />,
    { wrapper: queryTestWrapper() });
  await screen.findByText('Held: 3 GiB');
  fireEvent.change(screen.getByLabelText('Window'), { target: { value: 'now-30d' } });
  await screen.findByRole('heading', { name: 'Storage in the last 30 days' });
  expect(await legend()).toEqual(['Held: 3 GiB', 'Budget: 20 GiB']);
});

it("says why the chart didn't load", async () => {
  vi.stubGlobal('fetch', vi.fn(async () => new Response(JSON.stringify({ error: 'a window spans at most 400 days' }), { status: 400 })));
  render(<UsageChartSection url="/api/usage/series" resource="cpu" />, { wrapper: queryTestWrapper() });
  expect((await screen.findByRole('alert')).textContent).toContain('a window spans at most 400 days');
});

it('says an at-once budget caps what runs hold, not their use over time', async () => {
  stubServer();
  const atOnce: BudgetStatus = { resource: 'cpu', kind: 'concurrent', amount: 8, used: 2 };
  render(<UsageChartSection url="/api/usage/series" resource="cpu" budget={atOnce} />, { wrapper: queryTestWrapper() });
  await screen.findByText('Used: 10 core-hours');
  expect(screen.getByText("The budget caps what runs hold at once, not what they use over time, so it isn't drawn.")).toBeTruthy();
});
