// Tests the usage chart: the use so far, the budget as a line across it and the pace to the window's
// end, said in its legend and as a table, and drawn once recharts loads.
import { act, render, screen, within } from '@testing-library/react';
import { expect, it, vi } from 'vitest';
import { UsageChart } from './UsageChart';

const points = [
  { at: Date.parse('2026-12-01T00:00:00Z'), value: 0 },
  { at: Date.parse('2026-12-02T00:00:00Z'), value: 20 },
  { at: Date.parse('2026-12-03T00:00:00Z'), value: 30 },
];

it('says what was used, the budget and the pace in its legend', () => {
  render(<UsageChart title="CPU this month" resource="cpu" kind="cumulative" points={points} budget={100}
    pace={{ at: Date.parse('2027-01-01T00:00:00Z'), value: 465 }} />);
  const legend = screen.getByRole('list', { name: 'Legend' });
  expect(within(legend).getByText('Used: 30 core-hours')).toBeTruthy();
  expect(within(legend).getByText('Budget: 100 core-hours')).toBeTruthy();
  expect(within(legend).getByText('On pace for 465 core-hours by 01/01/2027')).toBeTruthy();
});

it('leaves the budget and pace out when there is none', () => {
  render(<UsageChart title="Tokens" resource="tokens" kind="cumulative" points={points} />);
  const legend = screen.getByRole('list', { name: 'Legend' });
  expect(within(legend).getAllByRole('listitem').map(item => item.textContent)).toEqual(['Used: 30 tokens']);
});

it('says storage is held, not used, and skips unmeasured buckets', () => {
  render(<UsageChart title="Storage" resource="storage" kind="concurrent"
    points={[{ at: points[0].at, value: 2 }, { at: points[1].at, value: null }, { at: points[2].at, value: 3 }]} budget={20} />);
  expect(screen.getByText('Held: 3 GiB')).toBeTruthy();
  const rows = within(screen.getByRole('table', { name: 'Storage' })).getAllByRole('row').slice(1);
  expect(rows.map(row => row.lastElementChild?.textContent)).toEqual(['2 GiB', 'not measured', '3 GiB']);
});

it('draws the chart once recharts has loaded on demand', async () => {
  // The chart suspends until recharts loads, so it is rendered in an act that waits for it.
  const { container } = await act(async () => render(<UsageChart title="CPU this month" resource="cpu" kind="cumulative" points={points} budget={100} />));
  await vi.waitFor(() => expect(container.querySelector('.recharts-wrapper')).not.toBeNull());
});
