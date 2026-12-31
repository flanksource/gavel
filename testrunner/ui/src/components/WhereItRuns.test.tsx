import { afterEach, describe, expect, it, vi } from 'vitest';
import { cleanup, fireEvent, render, screen, within } from '@testing-library/react';
import { WhereItRuns } from './WhereItRuns';
import { at, BUSY_MESSAGE, doneSnapshot, routedSnapshot, waitingSnapshot } from '../remoteWork.fixtures';

afterEach(cleanup);

const now = (seconds: number) => Date.parse(at(seconds));
const strip = () => screen.getByRole('region', { name: 'Where this runs' });
const row = (name: RegExp) => within(strip()).getByRole('button', { name });

describe('WhereItRuns', () => {
  it('renders nothing for a run without remote work or routes', () => {
    const { container } = render(<WhereItRuns snapshot={{ status: {} }} now={now(0)} />);

    expect(container.innerHTML).toBe('');
  });

  it('shows one collapsed line per runner: name, state, sentence, time in that state and place', () => {
    render(<WhereItRuns snapshot={waitingSnapshot} now={now(120)} />);

    const line = row(/builder/);
    expect(line.getAttribute('aria-expanded')).toBe('false');
    for (const text of ['builder', 'Queued', BUSY_MESSAGE, '1m 40s', '3 ahead']) {
      expect(within(line).getByText(text)).toBeTruthy();
    }
    expect(strip().textContent).not.toContain('job-7f3a');
  });

  it('shows the work of a whole job when expanded', () => {
    render(<WhereItRuns snapshot={waitingSnapshot} now={now(120)} />);
    fireEvent.click(row(/builder/));

    const detail = within(strip()).getByRole('region', { name: /builder/ });
    expect(detail.textContent).toContain(BUSY_MESSAGE);
    expect(detail.textContent).toContain('job-7f3a');
  });

  it('lists a route with its reason in full and its packages on demand', () => {
    render(<WhereItRuns snapshot={routedSnapshot} now={now(120)} />);
    fireEvent.click(row(/builder/));

    const detail = within(strip()).getByRole('region', { name: /builder/ });
    expect(within(detail).getByText('Test · 18 packages')).toBeTruthy();
    expect(within(detail).getByText('3m20s sooner than here, warm, 4 free slots')).toBeTruthy();
    expect(within(detail).getByText('1m 50s')).toBeTruthy();
    expect(within(detail).queryByText('./pkg/p17 (go test)')).toBeNull();

    fireEvent.click(within(detail).getByRole('button', { name: 'Show packages' }));

    expect(within(detail).getByText('./pkg/p17 (go test)')).toBeTruthy();
    expect(within(detail).getByRole('button', { name: 'Hide packages' }).getAttribute('aria-expanded')).toBe('true');
  });

  it('reads busy and lost routes as placed again, not as failures, without escape codes', () => {
    render(<WhereItRuns snapshot={routedSnapshot} now={now(120)} />);
    fireEvent.click(row(/beta/));

    const detail = within(strip()).getByRole('region', { name: /beta/ });
    expect(detail.textContent).toContain('Placed again');
    expect(detail.textContent).toContain('builder is busy: 2 of 2 slots');
    expect(detail.textContent).toContain('connect to beta: connection refused');
    expect(detail.textContent).not.toContain('[31m');
    expect(strip().textContent).not.toContain('Failed');
  });

  it('keeps a summary of a finished run', () => {
    render(<WhereItRuns snapshot={doneSnapshot} now={now(500)} />);

    const line = row(/builder/);
    for (const text of ['builder', 'Done', '18 packages', '1m 40s']) {
      expect(within(line).getByText(text)).toBeTruthy();
    }
    expect(row(/This machine/).textContent).toContain('2 packages');
  });

  it('says what the work uses, with a link to its trace beside the line', () => {
    const [work] = routedSnapshot.status.remote_work!;
    const trace = 'http://builder.lan:58817/PRIVATE/?storage.view=jobs&jobs.id=job-7f3a';
    const snapshot = {
      ...routedSnapshot,
      status: { running: true, remote_work: [{
        ...work,
        usage: { cpuPercent: 340, cpuSeconds: 754, memoryBytes: 2.1 * 1024 ** 3 },
        ai: [{ model: 'claude-sonnet-5', inputTokens: 120_000, outputTokens: 0, costUsd: 0.42 }],
      }] },
      remote_traces: { [work.id]: trace },
    };
    render(<WhereItRuns snapshot={snapshot} now={now(120)} />);

    for (const text of ['340% CPU', '2.1 GiB', '120k tokens', '$0.42', 'claude-sonnet-5']) {
      expect(within(row(/builder/)).getByText(text)).toBeTruthy();
    }
    const link = within(strip()).getByRole('link', { name: "Trace of builder, on the builder's dashboard" });
    expect([link.getAttribute('href'), link.getAttribute('target'), link.getAttribute('rel')]).toEqual([trace, '_blank', 'noopener noreferrer']);
    expect(row(/builder/).contains(link)).toBe(false);
  });

  it('shows no use and no link that nobody told, as in a saved run', () => {
    render(<WhereItRuns snapshot={routedSnapshot} now={now(120)} />);

    expect(strip().textContent).not.toMatch(/CPU|token|\$|Trace|Processes/);
    expect(within(strip()).queryByRole('link')).toBeNull();
  });

  it('opens the Processes tab for the work on this machine', () => {
    const onOpenProcesses = vi.fn();
    render(<WhereItRuns snapshot={routedSnapshot} now={now(120)} onOpenProcesses={onOpenProcesses} />);

    fireEvent.click(within(strip()).getByRole('button', { name: 'Processes' }));

    expect(onOpenProcesses).toHaveBeenCalledOnce();
  });

  it('announces state changes politely, and not the passing of time', () => {
    const { rerender } = render(<WhereItRuns snapshot={waitingSnapshot} now={now(120)} />);
    const live = screen.getByRole('status');
    expect(live.getAttribute('aria-live')).toBe('polite');
    expect(live.textContent).toBe('builder: queued, 3 ahead');

    rerender(<WhereItRuns snapshot={waitingSnapshot} now={now(121)} />);
    expect(live.textContent).toBe('builder: queued, 3 ahead');

    rerender(<WhereItRuns snapshot={routedSnapshot} now={now(122)} />);
    expect(live.textContent).toBe('builder: running; This machine: running; beta: placed again');
  });
});
