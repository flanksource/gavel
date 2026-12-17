import type { ReactNode } from 'react';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { render, screen, fireEvent } from '@testing-library/react';
import { afterEach, describe, expect, it, vi } from 'vitest';
import { PRDetailPanel } from './PRDetail';
import * as sizing from '../useContainerWidth';
import type { GavelResultsSummary, PRItem } from '../types';

// Isolate the modal provider while rendering the real buttons and menus.
const openModal = vi.hoisted(() => vi.fn());
vi.mock('@flanksource/clicky-ui/components', async importOriginal => ({
  ...await importOriginal<typeof import('@flanksource/clicky-ui/components')>(),
  useModal: () => ({ openModal }),
  Modal: ({ children }: { children: ReactNode }) => <div>{children}</div>,
  useListMenuSelection: () => ({ selectedKeys: [], toggle: () => {}, selectAll: () => {}, clear: () => {} }),
}));

function makePR(overrides: Partial<PRItem> = {}): PRItem {
  return {
    number: 7,
    title: 'Test PR',
    author: 'octocat',
    repo: 'acme/widget',
    source: 'feature',
    target: 'main',
    state: 'OPEN',
    isDraft: false,
    url: 'https://github.com/acme/widget/pull/7',
    updatedAt: '2026-01-01T00:00:00Z',
    ...overrides,
  };
}

function renderPRDetail(children: ReactNode) {
  return render(
    <QueryClientProvider client={new QueryClient({ defaultOptions: { queries: { retry: false } } })}>
      {children}
    </QueryClientProvider>,
  );
}

describe('Narrow PR detail', () => {
  afterEach(() => { vi.restoreAllMocks(); });

  const pr = makePR();
  const info = {
    ...pr, author: { login: pr.author }, headRefName: pr.source, baseRefName: pr.target,
    reviewDecision: '', mergeable: 'MERGEABLE', body: 'Implementation details. '.repeat(30),
  };

  it('keeps a single description section when the pane widens', () => {
    const width = vi.spyOn(sizing, 'useContainerWidth').mockReturnValue([{ current: null }, 288]);
    const client = new QueryClient();
    const panel = () => (
      <QueryClientProvider client={client}>
        <PRDetailPanel pr={pr} detail={{ pr: info }} loading={false} />
      </QueryClientProvider>
    );
    const { rerender } = render(panel());
    expect(screen.getAllByText('Description').map(el => el.tagName)).toEqual(['H3']);
    width.mockReturnValue([{ current: null }, 650]);
    rerender(panel());
    expect(screen.getAllByText('Description').map(el => el.tagName)).toEqual(['H3']);
  });

  it('previews a long description on Overview and expands it with Show more', () => {
    vi.spyOn(sizing, 'useContainerWidth').mockReturnValue([{ current: null }, 358]);
    renderPRDetail(<PRDetailPanel pr={pr} detail={{ pr: info }} loading={false} />);

    const preview = screen.getByText(/Implementation details/).closest('.relative');
    expect(preview?.className).toContain('max-h-14');
    fireEvent.click(screen.getByText('Show more'));
    expect(preview?.className).not.toContain('max-h-14');
    fireEvent.click(screen.getByText('Commits'));
    expect(screen.queryByText('Description')).toBeNull();
  });

  it('counts current failing checks against all checks and excludes stale runs', () => {
    vi.spyOn(sizing, 'useContainerWidth').mockReturnValue([{ current: null }, 288]);
    const failed = { databaseId: 1, name: 'Build', status: 'completed', conclusion: 'failure' };
    const runs = {
      build: failed,
      test: { ...failed, databaseId: 2, name: 'Test', conclusion: 'TIMED_OUT' },
      lint: { ...failed, databaseId: 3, name: 'Lint', stale: 'unavailable' },
      docs: { ...failed, databaseId: 4, name: 'Docs', conclusion: 'success' },
    };
    renderPRDetail(<PRDetailPanel pr={makePR({ mergeable: 'MERGEABLE' })} detail={{ runs }} loading={false} />);

    expect(screen.getByText('No conflicts')).toBeTruthy();
    expect(screen.getByText('2 of 3 checks failing')).toBeTruthy();
  });

  it.each([
    ['pending', { status: 'IN_PROGRESS', conclusion: '' }, '1 of 2 checks pending'],
    ['failing', { status: 'COMPLETED', conclusion: 'FAILURE' }, '1 of 2 checks failing'],
  ])('shows a %s check that is not a GitHub Actions workflow and names it', (_, state, chip) => {
    vi.spyOn(sizing, 'useContainerWidth').mockReturnValue([{ current: null }, 650]);
    const statusCheckRollup = [{ name: 'CI', status: 'COMPLETED', conclusion: 'SUCCESS' }, { name: 'Reviewer', ...state }];
    const runs = { ci: { databaseId: 1, name: 'CI', status: 'completed', conclusion: 'success' } };
    renderPRDetail(<PRDetailPanel pr={pr} detail={{ pr: { ...info, statusCheckRollup }, runs }} loading={false} />);

    expect(screen.getByText(chip).getAttribute('title')).toBe('Reviewer');
  });

  it('lists each failed job with its failing step under Needs attention', () => {
    vi.spyOn(sizing, 'useContainerWidth').mockReturnValue([{ current: null }, 358]);
    const job = (databaseId: number, name: string, conclusion: string, step?: string) => ({
      databaseId, name, status: 'completed', conclusion,
      startedAt: '2026-01-01T00:00:00Z', completedAt: '2026-01-01T00:02:16Z',
      steps: step ? [{ number: 1, name: step, status: 'completed', conclusion }] : undefined,
    });
    const runs = {
      ci: {
        databaseId: 9, name: 'CI', status: 'completed', conclusion: 'failure',
        jobs: [job(1, 'Gavel test', 'failure', 'Test with Gavel'), job(2, 'Build image', 'success'), job(3, 'Gavel lint', 'failure', 'Lint with Gavel')],
      },
    };
    renderPRDetail(<PRDetailPanel pr={makePR()} detail={{ runs }} loading={false} />);

    const card = screen.getByRole('region', { name: 'Needs attention' });
    expect(Array.from(card.querySelectorAll('li'), li => li.textContent)).toEqual([
      'Gavel testStep “Test with Gavel” failed2m 16s',
      'Gavel lintStep “Lint with Gavel” failed2m 16s',
    ]);
    expect(screen.getByText('2 of 3 checks failing')).toBeTruthy();
  });

  describe('Re-run failed', () => {
    afterEach(() => { vi.unstubAllGlobals(); });
    const failedRun = (databaseId: number) => ({ databaseId, name: `Run ${databaseId}`, status: 'completed', conclusion: 'failure' });
    const runs = { a: failedRun(4), b: failedRun(5) };

    it.each([
      ['queues the re-run and refreshes the PR', { ok: true, status: 200, json: async () => ({ status: 'ok' }) }, 'Re-run queued', null, 1],
      ['shows GitHub\'s refusal and keeps the button', { ok: false, status: 502, json: async () => ({ error: 're-run failed jobs of run 4: HTTP 403' }) }, 'Re-run failed', 're-run failed jobs of run 4: HTTP 403', 0],
    ])('%s', async (_label, response, buttonText, alert, refreshes) => {
      vi.spyOn(sizing, 'useContainerWidth').mockReturnValue([{ current: null }, 358]);
      const fetchMock = vi.fn().mockResolvedValue(response);
      vi.stubGlobal('fetch', fetchMock);
      const onActionDone = vi.fn();
      renderPRDetail(<PRDetailPanel pr={makePR()} detail={{ runs }} loading={false} onActionDone={onActionDone} />);

      fireEvent.click(screen.getByRole('button', { name: /Re-run failed/ }));

      expect(await screen.findByRole('button', { name: new RegExp(buttonText) })).toBeTruthy();
      expect(fetchMock).toHaveBeenCalledWith('/api/prs/rerun-failed', expect.objectContaining({
        method: 'POST', body: JSON.stringify({ repo: 'acme/widget', number: 7, runIds: [4, 5] }),
      }));
      expect(screen.queryByRole('alert')?.textContent ?? null).toBe(alert);
      expect(onActionDone).toHaveBeenCalledTimes(refreshes);
    });
  });
});

describe('PRDetailPanel', () => {
  it('renders inline and block Markdown in an expanded PR comment', () => {
    const guideUrl = 'https://example.com/guide';
    const comment = {
      id: 1,
      author: 'reviewer',
      url: `${makePR().url}#issuecomment-1`,
      createdAt: '2026-01-01T00:00:00Z',
      body: [
        'One plain-mode edge case this test misses: `prettyPlainDelta` can skip `GetLogs()` entries.',
        '',
        `3. Open the [**guide**](${guideUrl}).`,
        '',
        '```html', '<span>sample</span>', '```',
      ].join('\n'),
    };
    renderPRDetail(<PRDetailPanel pr={makePR()} detail={{ comments: [comment] }} loading={false} />);
    fireEvent.click(screen.getByRole('button', { name: /One plain-mode edge case/ }));

    const list = screen.getByRole('list');
    const guide = screen.getByRole('link', { name: 'guide' });
    expect([
      ...Array.from(document.querySelectorAll('p > code, pre > code'), el => el.textContent?.trim()),
      list.getAttribute('start'), guide.querySelector('strong')?.textContent, guide.getAttribute('href'), guide.getAttribute('target'),
    ]).toEqual(['prettyPlainDelta', 'GetLogs()', '<span>sample</span>', '3', 'guide', guideUrl, '_blank']);
  });

  it.each([
    ['absent', undefined],
    ['empty', []],
  ])('renders New todo when projects are %s', (_label, projects) => {
    renderPRDetail(<PRDetailPanel pr={makePR()} detail={null} loading={false} projects={projects} />);

    expect(screen.getByRole('button', { name: 'New todo' })).toBeTruthy();
  });

  it('links the source branch to its project branch view and the default target to the main checkout', () => {
    const projects = [{ name: 'widget', dir: '/src/widget', repos: ['acme/widget'] }];
    renderPRDetail(<PRDetailPanel pr={makePR({ source: 'fix/x', repoDefaultBranch: 'main' })} detail={null} loading={false} projects={projects} />);

    expect(['fix/x', 'main'].map(name => screen.getByRole('link', { name }).getAttribute('href')))
      .toEqual(['/projects/widget?ref=br%3Afix%2Fx', '/projects/widget']);
  });

  it('shows branches as plain text when no local project tracks the repo', () => {
    renderPRDetail(<PRDetailPanel pr={makePR()} detail={null} loading={false} projects={[{ name: 'other', dir: '/src/other', repos: ['acme/other'] }]} />);

    expect(screen.queryByRole('link', { name: 'feature' })).toBeNull();
  });

  it('renders a close button and fires onClose when clicked', () => {
    const onClose = vi.fn();
    renderPRDetail(<PRDetailPanel pr={makePR()} detail={null} loading={false} onClose={onClose} />);

    const closeButton = screen.getByLabelText('Close pull request details');
    fireEvent.click(closeButton);

    expect(onClose).toHaveBeenCalledOnce();
  });

  it('omits the close button when onClose is not provided', () => {
    renderPRDetail(<PRDetailPanel pr={makePR()} detail={null} loading={false} />);

    expect(screen.queryByLabelText('Close pull request details')).toBeNull();
  });

  it('opens the matching project prompt catalog for a merged PR without starting a run', async () => {
    const fetchMock = vi.fn(async () => Response.json([]));
    vi.stubGlobal('fetch', fetchMock);
    try {
      renderPRDetail(<PRDetailPanel pr={makePR({ state: 'MERGED' })} detail={null} loading={false} projects={[
        { name: 'other', dir: '/other', repos: ['acme/other'] },
        { name: 'widget', dir: '/widget', repos: ['acme/widget'] },
      ]} />);
      fireEvent.click(screen.getByLabelText('Pull request actions'));
      fireEvent.click(screen.getByRole('menuitem', { name: 'Run prompt' }));
      expect(await screen.findByLabelText('Prompt')).toBeTruthy();
      expect(fetchMock).toHaveBeenCalledWith('/api/settings/prompts/catalog?project=widget', expect.anything());
      expect(fetchMock).not.toHaveBeenCalledWith(expect.stringContaining('/prompt/run'), expect.anything());
    } finally {
      vi.unstubAllGlobals();
    }
  });

  it('keeps exports and refresh in the actions menu and disables refresh while loading', () => {
    const onRefresh = vi.fn();
    const exportItems = [{ label: 'Download JSON', onSelect: vi.fn() }];
    const { rerender } = renderPRDetail(<PRDetailPanel pr={makePR()} detail={null} loading={false} onRefresh={onRefresh} exportItems={exportItems} />);

    expect(screen.queryByText('Download JSON')).toBeNull();
    fireEvent.click(screen.getByLabelText('Pull request actions'));
    fireEvent.click(screen.getByRole('menuitem', { name: 'Download JSON' }));
    expect(exportItems[0].onSelect).toHaveBeenCalledOnce();
    fireEvent.click(screen.getByLabelText('Pull request actions'));
    fireEvent.click(screen.getByRole('menuitem', { name: 'Refresh pull request status' }));
    expect(onRefresh).toHaveBeenCalledOnce();

    rerender(
      <QueryClientProvider client={new QueryClient()}>
        <PRDetailPanel pr={makePR()} detail={null} loading onRefresh={onRefresh} />
      </QueryClientProvider>,
    );
    fireEvent.click(screen.getByLabelText('Pull request actions'));
    expect(screen.getByRole<HTMLButtonElement>('menuitem', { name: 'Refresh pull request status' }).disabled).toBe(true);
  });

  it('omits the refresh button when onRefresh is not provided', () => {
    renderPRDetail(<PRDetailPanel pr={makePR()} detail={null} loading={false} />);

    fireEvent.click(screen.getByLabelText('Pull request actions'));
    expect(screen.queryByRole('menuitem', { name: 'Refresh pull request status' })).toBeNull();
    expect(screen.getByRole<HTMLButtonElement>('menuitem', { name: 'Run prompt' }).disabled).toBe(true);
  });
});

function makeGavelShard(overrides: Partial<GavelResultsSummary> = {}): GavelResultsSummary {
  return {
    artifactId: 4242,
    artifactUrl: 'https://github.com/acme/widget/actions/runs/1/artifacts/4242',
    testsPassed: 0,
    testsFailed: 0,
    testsSkipped: 0,
    testsTotal: 0,
    lintViolations: 0,
    lintLinters: 0,
    hasBench: false,
    ...overrides,
  };
}

// A crashed run produces an artifact with no tests, no lint and no bench. The
// reason it produced nothing is the only useful thing to show; falling back to
// "No test, lint, or bench data" reads as if the artifact was never found.
describe('Gavel Results section', () => {
  it('names each outdated shard in a banner with a link to its run and how long ago it ran', () => {
    vi.useFakeTimers({ now: new Date('2026-12-08T12:00:00Z'), toFake: ['Date'] });
    const runUrl = 'https://github.com/acme/widget/actions/runs/77';
    renderPRDetail(
      <PRDetailPanel
        pr={makePR()}
        detail={{ gavelResults: [
          makeGavelShard({ stickyId: 'gavel-unit' }),
          makeGavelShard({ stickyId: 'gavel-e2e', artifactId: 2, outdated: true, runUrl, finishedAt: '2026-12-08T09:00:00Z' }),
          makeGavelShard({ stickyId: 'gavel-lint', artifactId: 3, outdated: true }),
        ] }}
        loading={false}
      />,
    );

    const banner = screen.getByRole('status');
    expect(banner.textContent).toContain('Some results are from an earlier run, not the head commit.');
    expect(Array.from(banner.querySelectorAll('li')).map(row => row.textContent)).toEqual(['gavel-e2eran 3h ago', 'gavel-lintrun time unknown']);
    expect(screen.getByRole('link', { name: 'gavel-e2e' }).getAttribute('href')).toBe(runUrl);
    vi.useRealTimers();
  });

  it('shows the total test time in the overview and on every shard row', () => {
    const SECOND = 1_000_000_000;
    renderPRDetail(
      <PRDetailPanel
        pr={makePR()}
        detail={{ gavelResults: [
          makeGavelShard({ stickyId: 'gavel-unit', testsTotal: 3, testsPassed: 3, duration: 42 * SECOND }),
          makeGavelShard({ stickyId: 'gavel-playwright', artifactId: 2, testsTotal: 1, testsSkipped: 1, duration: 0.25 * SECOND }),
        ] }}
        loading={false}
      />,
    );

    expect(screen.getByText('Duration').parentElement?.textContent).toContain('42.3s');
    fireEvent.click(screen.getByRole('button', { name: /Per-shard breakdown/ }));
    expect(['gavel-unit', 'gavel-playwright'].map(name => screen.getByRole('button', { name: new RegExp(name) }).querySelector('[title^="Total test time"]')?.textContent))
      .toEqual(['42.0s', '250ms']);
  });

  it('shows the lint time on a lint shard row and its Lint card', () => {
    const SECOND = 1_000_000_000;
    renderPRDetail(
      <PRDetailPanel
        pr={makePR()}
        detail={{ gavelResults: [
          makeGavelShard({ stickyId: 'gavel-lint', lintLinters: 3, lintViolations: 743, lintDuration: 94 * SECOND }),
          makeGavelShard({ stickyId: 'gavel-unit', artifactId: 2, testsTotal: 3, testsPassed: 3, duration: 42 * SECOND }),
        ] }}
        loading={false}
      />,
    );

    fireEvent.click(screen.getByRole('button', { name: /Per-shard breakdown/ }));
    const clock = screen.getByRole('button', { name: /gavel-lint/ }).querySelector('[title^="Total lint time"]');
    expect([clock?.getAttribute('title'), clock?.textContent]).toEqual(['Total lint time 1m 34s', '1m 34s']);
    fireEvent.click(screen.getByRole('button', { name: /gavel-lint/ }));
    // The overview's merged Lint card and the opened shard's Lint card.
    expect(screen.getAllByText('from 3 linters · 1m 34s')).toHaveLength(2);
  });

  it('reports workflow runs that could not be loaded', () => {
    renderPRDetail(<PRDetailPanel pr={makePR()} detail={{ runs: {}, runsError: 'load workflow run 42: status 403' }} loading={false} />);

    expect(screen.getByRole('alert').textContent).toContain('load workflow run 42: status 403');
  });

  const crashMessage = 'pre-build: compiling Go test binaries failed (exit 1)';

  it('shows the crash reason, exit code and log tail instead of the no-data text', () => {
    renderPRDetail(
      <PRDetailPanel
        pr={makePR()}
        detail={{
          gavelResults: [makeGavelShard({
            error: crashMessage,
            exitCode: 1,
            logTail: 'go: updates to go.mod needed; to update it:\n\tgo mod tidy\n',
          })],
        }}
        loading={false}
      />,
    );

    expect(screen.getByText(crashMessage)).toBeTruthy();
    expect(screen.getByText('1')).toBeTruthy();
    expect(screen.getByText(/go mod tidy/)).toBeTruthy();
    expect(screen.queryByText(/No test, lint, or bench data/)).toBeNull();
  });

  it('still reports no data when an empty artifact carries no error', () => {
    renderPRDetail(
      <PRDetailPanel
        pr={makePR()}
        detail={{ gavelResults: [makeGavelShard()] }}
        loading={false}
      />,
    );

    expect(screen.getByText(/No test, lint, or bench data/)).toBeTruthy();
  });

  // The shard detail must render through clicky-ui's TestRunner /
  // LintResults, so a failing shard reads the same as the results page it links
  // to. Asserting on the rendered findings is what catches a regression back to
  // a parallel set of row components.
  it('renders failing tests and lint findings from the artifact shapes', () => {
    renderPRDetail(
      <PRDetailPanel
        pr={makePR()}
        detail={{
          gavelResults: [makeGavelShard({
            testsTotal: 12,
            testsPassed: 10,
            testsFailed: 2,
            lintLinters: 1,
            lintViolations: 3,
            failures: [{
              name: 'saves records',
              suite: ['storage'],
              file: 'pkg/store/save_test.go',
              line: 41,
              failed: true,
              message: 'expected record to persist',
            }],
            lint: [{
              linter: 'golangci-lint',
              success: false,
              duration: 0,
              violations: [{
                rule: { method: 'errcheck' },
                file: 'pkg/store/save.go',
                line: 23,
                message: 'return value is not checked',
              }],
            }],
          })],
        }}
        loading={false}
      />,
    );

    // The failing test opens as a clicky-ui test runner list row carrying its
    // message, and the violation as a `gavel lint`-style line under its linter and file.
    expect(screen.getAllByText('saves records').length).toBeGreaterThan(0);
    expect(screen.getAllByText(/expected record to persist/).length).toBeGreaterThan(0);
    const file = document.querySelector('[data-lint-list-linter="golangci-lint"] [data-lint-list-file="pkg/store/save.go"]');
    const line = file?.querySelector('[data-lint-line]');
    expect([line?.querySelector('[data-lint-location]')?.textContent, line?.querySelector('[data-lint-message]')?.textContent])
      .toEqual(['pkg/store/save.go:23 (errcheck)', 'return value is not checked']);
    // Counts stay exact even though the payload carries only a sample.
    expect(screen.getByText('showing 1 of 2')).toBeTruthy();
    expect(screen.getByText('showing 1 of 3')).toBeTruthy();
  });

  it('previews the first five failures across all shards in the overview, linking the rest to the merged results', () => {
    const failing = (prefix: string, count: number) =>
      Array.from({ length: count }, (_, i) => ({ name: `${prefix}${i + 1}`, failed: true, message: `${prefix} ${i + 1} broke` }));
    renderPRDetail(
      <PRDetailPanel
        pr={makePR()}
        detail={{
          gavelResults: [
            makeGavelShard({ artifactId: 1, stickyId: 'gavel-pg15', testsTotal: 3, testsFailed: 3, failures: failing('Pg15Case', 3) }),
            makeGavelShard({ artifactId: 2, stickyId: 'gavel-pg16', testsTotal: 4, testsFailed: 4, failures: failing('Pg16Case', 4) }),
          ],
        }}
        loading={false}
      />,
    );

    const rows = Array.from(document.querySelectorAll('[data-test-list-row]')).map(row => row.querySelector('[title]')?.getAttribute('title'));
    const showAll = new URL(screen.getByRole('link', { name: /Show all 7/ }).getAttribute('href')!, 'http://dashboard');
    expect({
      rows,
      path: showAll.pathname,
      filter: showAll.searchParams.get('filter'),
      shards: showAll.searchParams.getAll('shard'),
    }).toEqual({
      rows: ['Pg15Case1', 'Pg15Case2', 'Pg15Case3', 'Pg16Case1', 'Pg16Case2'],
      path: `/results/${makePR().repo}/1,2/tests`,
      filter: 'failed',
      shards: ['1:gavel-pg15', '2:gavel-pg16'],
    });
  });

  it('previews the first five failures as a bare list, without a view toolbar, and links the rest to the full results view', () => {
    const failures = Array.from({ length: 7 }, (_, i) => ({ name: `TestCase${i + 1}`, failed: true, message: `case ${i + 1} broke` }));
    renderPRDetail(
      <PRDetailPanel
        pr={makePR()}
        detail={{ gavelResults: [makeGavelShard({ artifactId: 4242, testsTotal: 9, testsPassed: 2, testsFailed: 7, failures })] }}
        loading={false}
      />,
    );

    const rows = Array.from(document.querySelectorAll('[data-test-list-row]')).map(row => row.querySelector('[title]')?.getAttribute('title'));
    const showAll = screen.getByRole('link', { name: /Show all 7/ });
    expect({
      rows,
      showing: screen.getByText('showing 5 of 7') !== null,
      href: new URL(showAll.getAttribute('href')!, 'http://dashboard').pathname + new URL(showAll.getAttribute('href')!, 'http://dashboard').searchParams.get('filter'),
      toolbar: document.querySelector('[data-test-list-toolbar]'),
    }).toEqual({
      rows: ['TestCase1', 'TestCase2', 'TestCase3', 'TestCase4', 'TestCase5'],
      showing: true,
      href: `/results/${makePR().repo}/4242/testsfailed`,
      toolbar: null,
    });
  });

  // A linter that could not run reports zero violations, so it never reaches
  // the lint tree. Dropping it would let a broken lint shard read as clean.
  it('surfaces a linter that failed to run rather than reporting a clean shard', () => {
    renderPRDetail(
      <PRDetailPanel
        pr={makePR()}
        detail={{
          gavelResults: [makeGavelShard({
            lintLinters: 1,
            lint: [{
              linter: 'golangci-lint',
              success: false,
              duration: 0,
              violations: [],
              error: 'golangci-lint execution failed: exit status 3',
            }],
          })],
        }}
        loading={false}
      />,
    );

    expect(screen.getByText('Linters that failed to run')).toBeTruthy();
    expect(screen.getByText('golangci-lint')).toBeTruthy();
    expect(screen.getByText(/exit status 3/)).toBeTruthy();
  });

  // The commands are the whole point of the section for someone triaging a red
  // PR: they turn "these two tests failed in CI" into something runnable.
  it('shows the gavel commands that re-run the PR failures', () => {
    renderPRDetail(
      <PRDetailPanel
        pr={makePR()}
        detail={{
          gavelResults: [makeGavelShard({
            testsTotal: 12,
            testsFailed: 2,
            commands: ['gavel test --pr 57', 'gavel lint --pr 57'],
          })],
        }}
        loading={false}
      />,
    );

    expect(screen.getByText('Reproduce locally')).toBeTruthy();
    expect(screen.getByText('gavel test --pr 57')).toBeTruthy();
    expect(screen.getByText('gavel lint --pr 57')).toBeTruthy();
  });

  // Timed-out tests are already inside the failed count, so they annotate the
  // failed figure rather than adding a separate total.
  it('annotates the failed count with timed-out tests only when there are some', () => {
    const { unmount } = renderPRDetail(
      <PRDetailPanel
        pr={makePR()}
        detail={{ gavelResults: [makeGavelShard({ testsTotal: 12, testsPassed: 9, testsFailed: 3, testsTimedOut: 1 })] }}
        loading={false}
      />,
    );

    expect(screen.getByText('need triage (1 timed out)')).toBeTruthy();
    unmount();

    renderPRDetail(
      <PRDetailPanel
        pr={makePR()}
        detail={{ gavelResults: [makeGavelShard({ testsTotal: 12, testsPassed: 9, testsFailed: 3 })] }}
        loading={false}
      />,
    );

    expect(screen.getByText('need triage')).toBeTruthy();
    expect(screen.queryByText(/timed out/)).toBeNull();
  });

  it('sums timed-out tests across shards and annotates each shard badge', () => {
    renderPRDetail(
      <PRDetailPanel
        pr={makePR()}
        detail={{
          gavelResults: [
            makeGavelShard({ artifactId: 1, stickyId: 'gavel-test-pg15', testsTotal: 6, testsFailed: 3, testsTimedOut: 1 }),
            makeGavelShard({ artifactId: 2, stickyId: 'gavel-test-pg16', testsTotal: 6, testsFailed: 2 }),
          ],
        }}
        loading={false}
      />,
    );

    expect(screen.getByText('need triage (1 timed out)')).toBeTruthy();

    fireEvent.click(screen.getByText('Per-shard breakdown'));

    expect(screen.getByTitle('3 failed (1 timed out)')).toBeTruthy();
    expect(screen.getByTitle('2 failed')).toBeTruthy();
  });

  it('links the multi-shard lint card to every mergeable shard merged into one filterable results page', () => {
    renderPRDetail(
      <PRDetailPanel
        pr={makePR()}
        detail={{
          gavelResults: [
            makeGavelShard({ artifactId: 11, stickyId: 'gavel-lint', lintLinters: 7, lintViolations: 1300 }),
            makeGavelShard({ artifactId: 12, stickyId: 'gavel-test', lintLinters: 1, lintViolations: 12 }),
            makeGavelShard({ artifactId: 13, stickyId: 'gavel-crashed', error: 'exit status 2' }),
          ],
        }}
        loading={false}
      />,
    );

    const href = screen.getByText('Lint').closest('a')!.getAttribute('href')!;
    const url = new URL(href, 'http://dashboard');
    expect({ path: url.pathname, shards: url.searchParams.getAll('shard') }).toEqual({
      path: `/results/${makePR().repo}/11,12/lint`,
      shards: ['11:gavel-lint', '12:gavel-test'],
    });
  });

  it('omits the reproduce block for a shard with nothing to re-run', () => {
    renderPRDetail(
      <PRDetailPanel
        pr={makePR()}
        detail={{ gavelResults: [makeGavelShard({ testsTotal: 4, testsPassed: 4 })] }}
        loading={false}
      />,
    );

    expect(screen.queryByText('Reproduce locally')).toBeNull();
  });
});

describe('PRDetailPanel linked todos', () => {
  afterEach(() => { vi.unstubAllGlobals(); });

  it('lists the todos linked to the PR on the overview tab, looked up by the PR url', async () => {
    const fetchMock = vi.fn(async (_input: RequestInfo | URL) => ({
      ok: true,
      json: async () => [{ id: 'full-1', shortId: 'ab12', title: 'Fix ledger rounding', status: 'pending', priority: 'medium', relation: 'implements', source: 'manual' }],
    }) as unknown as Response);
    vi.stubGlobal('fetch', fetchMock);

    renderPRDetail(<PRDetailPanel pr={makePR()} detail={null} loading={false} />);

    expect(await screen.findByRole('heading', { name: 'Linked TODOs' })).toBeTruthy();
    expect(screen.getByRole('link', { name: 'Fix ledger rounding' }).getAttribute('href')).toBe('/todos/ab12');
    expect(String(fetchMock.mock.calls[0]![0])).toBe(`/api/prs/todos?url=${encodeURIComponent(makePR().url)}`);
  });
});
