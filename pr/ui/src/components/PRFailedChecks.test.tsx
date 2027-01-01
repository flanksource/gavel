import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { fireEvent, render, screen } from '@testing-library/react';
import { afterEach, describe, expect, it, vi } from 'vitest';
import type { Job, PRItem, WorkflowRun } from '../types';
import { failedChecks, PRFailedChecks } from './PRFailedChecks';

const job = (name: string, conclusion: string, extra: Partial<Job> = {}): Job => ({ databaseId: name.length, name, status: 'COMPLETED', conclusion, ...extra });
const run = (databaseId: number, extra: Partial<WorkflowRun> = {}): WorkflowRun => ({ databaseId, name: `Run ${databaseId}`, status: 'COMPLETED', conclusion: 'FAILURE', ...extra });
const test = job('test', 'failure', { steps: [
  { name: 'Checkout', status: 'completed', conclusion: 'success', number: 1 }, { name: 'Run gavel', status: 'completed', conclusion: 'failure', number: 2 },
  { name: 'Upload', status: 'completed', conclusion: 'failure', number: 3 },
] });

afterEach(() => vi.unstubAllGlobals());

function show(canRerun: boolean, client = new QueryClient()) {
  const onRerun = vi.fn();
  render(<QueryClientProvider client={client}>
    <PRFailedChecks pr={{ repo: 'acme/widget', number: 7, url: 'https://github.com/acme/widget/pull/7' } as PRItem} failed={failedChecks({ 1: run(1, { jobs: [test] }) })} canRerun={canRerun} onRerun={onRerun} />
  </QueryClientProvider>);
  return onRerun;
}

describe('failedChecks', () => {
  it('lists failed and timed-out jobs with the step that broke, and a failed run without jobs, but no stale run', () => {
    const slow = job('slow', 'TIMED_OUT');
    const failed = failedChecks({
      1: run(1, { jobs: [test, job('lint', 'SUCCESS'), slow] }), 2: run(2), 3: run(3, { stale: 'GitHub unavailable' }), 4: run(4, { conclusion: 'SUCCESS' }),
    });
    expect(failed.map(check => [check.run.databaseId, check.job?.name, check.step?.name])).toEqual([[1, 'test', 'Run gavel'], [1, 'slow', undefined], [2, undefined, undefined]]);
    expect(failedChecks(undefined)).toEqual([]);
  });
});

describe('PRFailedChecks', () => {
  it('names the step that broke, re-runs the PR\'s failed jobs once and says what is still running', async () => {
    const fetchMock = vi.fn(async (_url: string, _init?: RequestInit) => Response.json({ started: [{ id: 1 }], running: [{ id: 2 }] }));
    vi.stubGlobal('fetch', fetchMock);
    const client = new QueryClient();
    const detail = ['prs', 'acme/widget', 7, 'detail'];
    client.setQueryData(detail, {});
    const onRerun = show(true, client);
    expect(screen.getByText('Failed at “Run gavel”')).toBeTruthy();
    fireEvent.click(screen.getByRole('button', { name: 'Re-run failed jobs' }));
    expect((await screen.findByRole('status')).textContent).toBe('1 workflow is still running and could not be re-run yet.');
    expect((screen.getByRole('button', { name: 'Re-run started' }) as HTMLButtonElement).disabled).toBe(true);
    expect(onRerun).toHaveBeenCalledOnce();
    expect(client.getQueryState(detail)?.isInvalidated).toBe(true);
    const [url, init] = fetchMock.mock.calls[0]!;
    expect([url, init?.method, JSON.parse(String(init?.body))]).toEqual(['/api/v1/pr/rerun', 'POST', { id: 'https://github.com/acme/widget/pull/7' }]);
  });

  it('shows why a re-run was refused and lets it be tried again', async () => {
    vi.stubGlobal('fetch', async () => Response.json({ error: 'CI of PR #7 is still running' }, { status: 400 }));
    const onRerun = show(true);
    fireEvent.click(screen.getByRole('button', { name: 'Re-run failed jobs' }));
    expect((await screen.findByRole('alert')).textContent).toContain('CI of PR #7 is still running');
    expect((screen.getByRole('button', { name: 'Re-run failed jobs' }) as HTMLButtonElement).disabled).toBe(false);
    expect(onRerun).not.toHaveBeenCalled();
  });

  it('offers no re-run where gavel cannot do one', () => {
    show(false);
    expect(screen.queryByRole('button', { name: /Re-run/ })).toBeNull();
  });
});
