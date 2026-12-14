import { fireEvent, render, screen, waitFor } from '@testing-library/react';
import { afterEach, describe, expect, it, vi } from 'vitest';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import type { WorkflowRun } from '../types';
import { formatDuration, WorkflowRunView } from './WorkflowView';

vi.mock('@flanksource/clicky-ui/icons', async importOriginal => ({
  ...await importOriginal<typeof import('@flanksource/clicky-ui/icons')>(),
  UiChevronDown: () => <span>down</span>,
  UiChevronRight: () => <span>right</span>,
  UiLinkExternal: () => <span>external</span>,
}));

vi.mock('../icons/Spinner', () => ({ Spinner: () => <span>loading</span> }));

afterEach(() => {
  vi.unstubAllGlobals();
});

describe('formatDuration', () => {
  const start = '2026-01-01T00:00:10Z';
  it.each([
    ['completedAt before startedAt (skipped job)', '2026-01-01T00:00:09Z', '<1s'],
    ['same instant', start, '<1s'],
    ['under a minute', '2026-01-01T00:00:55Z', '45s'],
    ['minutes and seconds', '2026-01-01T00:20:47Z', '20m 37s'],
  ])('renders %s as %s', (_label, end, expected) => {
    expect(formatDuration(start, end)).toBe(expected);
  });
});

describe('WorkflowRunView job order', () => {
  it('lists failing jobs before passing ones, keeping GitHub order within each group', () => {
    const job = (databaseId: number, name: string, conclusion: string) => ({ databaseId, name, status: 'completed', conclusion });
    const run: WorkflowRun = {
      databaseId: 11, name: 'CI', status: 'completed', conclusion: 'failure',
      jobs: [job(1, 'image', 'success'), job(2, 'test', 'failure'), job(3, 'release', 'success'), job(4, 'lint', 'failure')],
    };
    render(
      <QueryClientProvider client={new QueryClient()}>
        <WorkflowRunView run={run} repo="acme/widget" />
      </QueryClientProvider>,
    );
    const names = ['image', 'test', 'release', 'lint'];
    const order = screen.getAllByText(new RegExp(`^(${names.join('|')})$`)).map(el => el.textContent);
    expect(order).toEqual(['test', 'lint', 'image', 'release']);
  });
});

describe('WorkflowRunView stale run', () => {
  it.each([['GitHub returned status 502', true], [undefined, false]])('when stale is %s shows the warning: %s', (stale, shown) => {
    render(<WorkflowRunView run={{ databaseId: 11, name: 'CI', status: 'completed', conclusion: 'success', stale }} repo="acme/widget" />);
    expect(!!screen.queryByText('not current: GitHub unavailable')).toBe(shown);
  });
});

describe('WorkflowRunView job log fallback', () => {
  it('requests the 100-line tail and renders ANSI in a neutral shell while preserving failure status', async () => {
    const fetchMock = vi.fn().mockResolvedValue({
      ok: true,
      json: async () => ({
        jobId: 22,
        logs: '\x1b[31mtail failure\x1b[0m\nplain detail',
      }),
    });
    vi.stubGlobal('fetch', fetchMock);
    const run: WorkflowRun = {
      databaseId: 11,
      name: 'CI',
      status: 'completed',
      conclusion: 'failure',
      jobs: [{
        databaseId: 22,
        name: 'failed build',
        status: 'completed',
        conclusion: 'failure',
      }],
    };

    const queryClient = new QueryClient({ defaultOptions: { queries: { retry: false } } });
    const { container } = render(
      <QueryClientProvider client={queryClient}>
        <WorkflowRunView run={run} repo="acme/widget" />
      </QueryClientProvider>,
    );
    expect(screen.getByRole('button', { name: /CI/ }).textContent).toContain('1 job, 1 failing');
    fireEvent.click(screen.getByText('failed build'));
    await waitFor(() => expect(container.querySelector('pre')).not.toBeNull());

    expect(fetchMock).toHaveBeenCalledWith(
      '/api/prs/job-logs?repo=acme%2Fwidget&runId=11&jobId=22&tail=100',
      { signal: expect.any(AbortSignal) },
    );
    const pre = container.querySelector('pre');
    expect(pre).not.toBeNull();
    expect(pre!.className).toContain('bg-muted');
    expect(pre!.className).toContain('border-border');
    expect(pre!.className).not.toMatch(/bg-red-|border-red-/);
    expect(Array.from(pre!.querySelectorAll('span')).some(span => (span as HTMLElement).style.color !== '')).toBe(true);
    expect(screen.getByText('failed build').className).toContain('text-red-700');
    expect(screen.getAllByText('✗').some(icon => icon.className.includes('text-red-600'))).toBe(true);
  });
});
