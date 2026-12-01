import { afterEach, describe, expect, it, vi } from 'vitest';
import { cleanup, fireEvent, render, screen, waitFor, within } from '@testing-library/react';
import { TestRunner, emptyTestFilters, type Test as ClickyTest } from '@flanksource/clicky-ui/data';
import { gavelRegistry, type NodeActionsConfig } from '.';
import { aiPromptCopyItems } from './NodeActions';
import { recordsSurfaceKey } from './RecordsPanel';
import { parseRoute } from '../routes';
import type { ProcessTraceNode, Test, TracesStatus } from '../types';

afterEach(() => {
  cleanup();
  vi.unstubAllGlobals();
});

const idleActions: NodeActionsConfig = {
  nodeRouteState: () => undefined,
  failingOnlyRouteState: () => undefined,
  testEditSupported: false,
  onTestEdit: async () => {},
  testEditBusy: false,
  onRetryFromStep: () => {},
  onCopyRerunCommand: () => {},
  rerunBusy: false,
  runInProgress: false,
};

interface HarnessOptions {
  processes?: ProcessTraceNode[];
  onOpenProcess?: (key: string) => void;
  actions?: Partial<NodeActionsConfig>;
  traces?: TracesStatus;
  base?: string;
}

// renderNode shows one node selected in the real test runner, with gavel's
// adapters in front of clicky's verification adapters, as the host wires them.
function renderNode(node: Test, options: HarnessOptions = {}) {
  const registry = gavelRegistry({
    traces: options.traces,
    processes: options.processes ?? [],
    onOpenProcess: options.onOpenProcess ?? (() => {}),
    actions: { ...idleActions, ...options.actions },
    base: options.base ?? '',
  });
  return render(
    <TestRunner
      tests={[node as ClickyTest]}
      selected={node as ClickyTest}
      filters={emptyTestFilters()}
      expandAll={null}
      done
      hideHeader
      adapters={registry}
      onSelect={() => {}}
      onFiltersChange={() => {}}
      onExpandAllChange={() => {}}
    />,
  );
}

const vitestNode: Test = { name: 'works', framework: 'vitest', file: 'sum.test.ts', line: 3, failed: true };

describe('gavel detail body', () => {
  it('shows cached status, inherited labels, retry count, and Ginkgo report entries', () => {
    renderNode({
      name: 'reports metadata',
      framework: 'ginkgo',
      passed: true,
      cached: true,
      context: {
        labels: ['inherited', 'leaf'],
        num_attempts: 2,
        report_entries: [{ name: 'resource', value: { kind: 'Deployment' } }],
      },
    });

    expect(screen.getByText('cached')).toBeTruthy();
    expect(screen.getByText('inherited')).toBeTruthy();
    expect(screen.getByText('leaf')).toBeTruthy();
    expect(screen.getByText('Ginkgo attempts')).toBeTruthy();
    expect(screen.getByText('resource')).toBeTruthy();
    expect(screen.getByText(/Deployment/)).toBeTruthy();
  });

  it('shows the Go subtest parent and import path, the package and the command', () => {
    renderNode({
      name: 'TestRegistry/DetectsGoTest',
      framework: 'go test',
      failed: true,
      package_path: './testrunner',
      command: 'go test ./testrunner -run TestRegistry',
      message: 'runner not found for framework: gotest',
      context: { parent_test: 'TestRegistry', import_path: 'github.com/flanksource/gavel/testrunner' },
    });

    expect(screen.getByText('Parent Test')).toBeTruthy();
    expect(screen.getByText('TestRegistry')).toBeTruthy();
    expect(screen.getByText('github.com/flanksource/gavel/testrunner')).toBeTruthy();
    expect(screen.getByText('./testrunner')).toBeTruthy();
    expect(screen.getByText(/go test \.\/testrunner -run TestRegistry/)).toBeTruthy();
    expect(screen.getAllByText('runner not found for framework: gotest').length).toBeGreaterThan(0);
  });

  it('hides the Ginkgo failure location the structured failure already shows', () => {
    renderNode({
      name: 'handles malformed input',
      framework: 'ginkgo',
      failed: true,
      suite: ['Parser', 'Parse'],
      failure_detail: { kind: 'gomega', summary: 'Expected nil', location: 'parser_test.go:78' },
      context: { suite_description: 'Parsers Suite', suite_path: './testrunner/parsers', failure_location: 'parser_test.go:78' },
    });

    expect(screen.getByText('Parser > Parse')).toBeTruthy();
    expect(screen.getByText('Parsers Suite')).toBeTruthy();
    expect(screen.queryByText('Failure Location')).toBeNull();
  });
});

describe('source actions', () => {
  it('offers no source edits when the server cannot edit sources', () => {
    renderNode(vitestNode);
    expect(screen.queryByText('Source')).toBeNull();
  });

  it('does not edit when the confirmation is cancelled', async () => {
    const onTestEdit = vi.fn(async () => {});
    renderNode(vitestNode, { actions: { testEditSupported: true, onTestEdit } });

    fireEvent.click(screen.getByText('Source'));
    fireEvent.click(await screen.findByText('Skip Test'));
    expect(await screen.findByText('Skip test works?')).toBeTruthy();
    fireEvent.click(screen.getByText('Cancel'));

    expect(onTestEdit).not.toHaveBeenCalled();
  });

  it('edits with the confirmed action and scope', async () => {
    const onTestEdit = vi.fn(async () => {});
    renderNode(vitestNode, { actions: { testEditSupported: true, onTestEdit } });

    fireEvent.click(screen.getByText('Source'));
    fireEvent.click(await screen.findByText('Delete File'));
    expect(await screen.findByText('Delete file sum.test.ts?')).toBeTruthy();
    fireEvent.click(within(screen.getByRole('dialog')).getByText('Delete'));

    expect(onTestEdit).toHaveBeenCalledWith(vitestNode, 'delete', 'file');
  });

  it('offers no source edits for a framework the server cannot edit', () => {
    renderNode({ name: 'fixture step', framework: 'fixture', file: 'a.fixture.md', failed: true }, { actions: { testEditSupported: true } });
    expect(screen.queryByText('Source')).toBeNull();
  });
});

describe('retry from here', () => {
  const stepNode: Test = {
    name: 'stage', framework: 'fixture', file: '/repo/purge.fixture.yaml', work_dir: '/repo', failed: true,
    detail: { step: { id: 'stageApproval', kind: 'form' } },
  };

  it('retries from a fixture step with the step and its file', () => {
    const onRetryFromStep = vi.fn();
    renderNode(stepNode, { actions: { onRetryFromStep } });

    fireEvent.click(screen.getByRole('button', { name: /Retry from here/ }));

    expect(onRetryFromStep).toHaveBeenCalledWith(stepNode, 'stageApproval');
  });

  it.each([
    ['a node that is not a fixture step', { ...stepNode, framework: 'vitest' }],
    ['a fixture node without a step id', { ...stepNode, detail: { step: { kind: 'form' } } }],
    ['a fixture node without step detail', { ...stepNode, detail: undefined }],
  ])('offers no retry on %s', (_name, node) => {
    renderNode(node as Test);
    expect(screen.queryByRole('button', { name: /Retry from here/ })).toBeNull();
  });

  it('disables the retry while another rerun is running', () => {
    const onRetryFromStep = vi.fn();
    renderNode(stepNode, { actions: { onRetryFromStep, rerunBusy: true } });

    const button = screen.getByRole('button', { name: /Retry from here/ }) as HTMLButtonElement;
    expect(button.disabled).toBe(true);
  });

  const openMenu = () => fireEvent.click(screen.getByRole('button', { name: /More ways to rerun/ }));

  it('copies the rerun command of the step from its menu, even while another rerun is running', () => {
    const onCopyRerunCommand = vi.fn();
    renderNode(stepNode, { actions: { onCopyRerunCommand, rerunBusy: true } });
    openMenu();

    fireEvent.click(screen.getByText('Copy rerun command'));

    expect(onCopyRerunCommand).toHaveBeenCalledWith(stepNode, 'stageApproval');
  });

  it('offers no command while the run is in progress', () => {
    const onCopyRerunCommand = vi.fn();
    renderNode(stepNode, { actions: { onCopyRerunCommand, runInProgress: true } });
    openMenu();

    fireEvent.click(screen.getByText('Copy rerun command'));

    expect(onCopyRerunCommand).not.toHaveBeenCalled();
  });
});

describe('download menu', () => {
  const nodeRouteState = () => parseRoute({ pathname: '/tests/report-fixture-yaml/report', search: '' });
  const html = { path: '/w/.tmp/report/Recon.html', name: 'Recon.html', mime: 'text/html', title: 'report html' };
  const pdf = { path: '/w/.tmp/report/Recon.pdf', name: 'Recon.pdf', mime: 'application/pdf' };
  const reportStep: Test = { name: 'report', framework: 'fixture', passed: true, detail: { step: { id: 'report', kind: 'facet' }, files: [html, pdf] } };

  const menuItems = async () => {
    fireEvent.click(screen.getByRole('button', { name: /Download/ }));
    return (await screen.findAllByRole('menuitem')).map(item => item.textContent?.trim());
  };

  it("lists the step's attached HTML and PDF after the JSON and Markdown exports, and saves the chosen one from the page's file route", async () => {
    const clicked: Array<{ href: string; download: string }> = [];
    vi.spyOn(HTMLAnchorElement.prototype, 'click').mockImplementation(function (this: HTMLAnchorElement) {
      clicked.push({ href: this.getAttribute('href') ?? '', download: this.download });
    });
    renderNode(reportStep, { actions: { nodeRouteState }, base: '/runs/r1' });

    expect(await menuItems()).toEqual(['JSON', 'Markdown', 'report html', 'Recon.pdf']);
    fireEvent.click(screen.getByRole('menuitem', { name: /Recon\.pdf/ }));

    expect(clicked).toEqual([{ href: `/runs/r1/api/step-files?path=${encodeURIComponent(pdf.path)}`, download: 'Recon.pdf' }]);
    vi.restoreAllMocks();
  });

  it('offers only the JSON and Markdown exports for a node without attached files', async () => {
    renderNode(vitestNode, { actions: { nodeRouteState } });
    expect(await menuItems()).toEqual(['JSON', 'Markdown']);
  });
});

describe('AI prompt copy item', () => {
  const routeState = () => parseRoute({ pathname: '/tests/report-fixture-yaml/report', search: '' });
  const config: NodeActionsConfig = { ...idleActions, nodeRouteState: routeState, failingOnlyRouteState: routeState, runFile: '/repo/.gavel/run-1.json' };

  it('has no separate AI prompt button in the node header, not even a disabled one for a node without failures', () => {
    renderNode({ ...vitestNode, failed: false, passed: true }, { actions: config });
    expect([...document.querySelectorAll('button')].some(b => /AI prompt/i.test(b.textContent ?? ''))).toBe(false);
  });

  it("makes a failing node's copy button default to the AI prompt, which loads the failing export framed with the run file", async () => {
    vi.stubGlobal('fetch', vi.fn(async () => new Response('# works\nfailed', { status: 200 })));
    const [item] = aiPromptCopyItems(vitestNode, config);

    expect(item).toMatchObject({ label: 'Copy AI prompt', primary: true });
    if (!item || !('value' in item) || typeof item.value !== 'function') throw new Error(`expected a loaded copy item, got ${JSON.stringify(item)}`);
    const prompt = await item.value();
    expect(prompt).toContain('Use this gavel test report as context');
    expect(prompt).toContain('- Full results: /repo/.gavel/run-1.json');
    expect(prompt).toContain('```md\n# works\nfailed\n```');
  });

  it('lists it disabled, not as the default, for a node without failures', () => {
    expect(aiPromptCopyItems({ ...vitestNode, failed: false, passed: true }, config)).toEqual([
      expect.objectContaining({ label: 'Copy AI prompt', reason: 'No failures to copy' }),
    ]);
  });

  it('offers none for a node that cannot be exported', () => {
    expect(aiPromptCopyItems(vitestNode, idleActions)).toEqual([]);
  });
});

describe('fixture step tabs', () => {
  const traceNode = (key: string, pid: number, command: string): ProcessTraceNode => ({
    key, pid, ppid: 1, name: command.split(' ')[0]!, command, status: 'exited',
    startedAt: '2026-01-01T00:00:00Z', exitedAt: '2026-01-01T00:00:03Z', lastSeenAt: '2026-01-01T00:00:03Z',
    cpuPercent: 0, rssBytes: 0, peakCpuPercent: 12.5, peakRssBytes: 2 * 1024 * 1024,
  });
  const step: Test = { name: 'go test', framework: 'fixture', passed: true, fixture: { key: 'k', kind: 'exec', state: 'passed', pids: [4243, 9999] } };

  it('lists the trace nodes for the step pids and opens one on the Processes tab, skipping pids without a node', async () => {
    const onOpenProcess = vi.fn();
    renderNode(step, { processes: [traceNode('4243@2', 4243, 'go test ./pkg'), traceNode('1@1', 1, 'init')], onOpenProcess });

    fireEvent.click(screen.getByRole('tab', { name: /Processes/ }));
    const row = await screen.findByText('go test ./pkg', { selector: '[data-process-command]' });
    expect(screen.queryByText('init')).toBeNull();
    fireEvent.click(row);

    expect(onOpenProcess).toHaveBeenCalledWith('4243@2');
  });

  it('has no Processes tab when the trace has no node for the step pids', () => {
    renderNode(step, { processes: [traceNode('1@1', 1, 'init')] });
    expect(screen.queryByRole('tab', { name: /Processes/ })).toBeNull();
  });

  it('shows resource peaks on the Resources tab, with no Go profile downloads there', () => {
    renderNode({
      name: 'profiled fixture', framework: 'fixture', passed: true,
      fixture_profile: { scope: 'process_tree', pid: 11232, sample_count: 4, peak_cpu_percent: 104.4, peak_memory_percent: 0.3, peak_rss_bytes: 119914496,
        disk_io: { disk_read_bytes: 1024, disk_write_bytes: 2048, sample_count: 4 } },
    });

    fireEvent.click(screen.getByRole('tab', { name: /Resources/ }));

    expect(screen.getByText('104.4%')).toBeTruthy();
    expect(screen.getByText('114 MB')).toBeTruthy();
    expect(screen.getByText('Observed disk read')).toBeTruthy();
    expect(screen.getByText(/4 samples/)).toBeTruthy();
    expect(screen.getByText(/PID 11232/)).toBeTruthy();
    expect(screen.queryByText('Go profiles')).toBeNull();
  });

  it('shows the goprof window of a fixture step on its Traces tab', async () => {
    vi.stubGlobal('fetch', vi.fn(async () => new Response(JSON.stringify([
      { name: 'goprof', title: 'Go profiles', exportFormats: [{ name: 'pprof', ext: 'pb.gz', mime: 'application/gzip' }] },
    ]))));
    renderNode({
      name: 'profiled fixture', framework: 'fixture', passed: true,
      context: { traces: [{ run_id: 'run-1', kind: 'goprof', stream: 'g1', count: 3, summary: { count: 3, profiles: 'cpu' } }] },
    }, { traces: { runs: { 'run-1': { mount: '/query/run-1' } } } });

    fireEvent.click(screen.getByRole('tab', { name: /Traces/ }));

    expect(screen.getByText('goprof')).toBeTruthy();
    expect(screen.getByText('3 records')).toBeTruthy();
    expect(screen.getByText('Open in query').getAttribute('href')).toBe('/query/run-1/traces/goprof?stream=g1');
    await waitFor(() => expect(screen.getByText('PPROF').getAttribute('href')).toBe('/query/run-1/api/v1/traces/goprof/export?stream=g1&format=pprof'));
  });

  const recordedStep: Test = {
    name: 'sent', framework: 'fixture', passed: true,
    detail: { step: { id: 'send-1', kind: 'query' }, outputs: { rowCount: 10042, records: { store: 'run-x', path: '/w/.gavel/records/run-x', kind: 'send_1', stream: 'run-x:send_1', rowCount: 10042 } } },
  };

  it('pages a recorded step from its record store mount, scoped to its stream', async () => {
    const fetched = vi.fn(async (_url: RequestInfo | URL) => new Response(JSON.stringify({ openapi: '3.0.0', info: { title: 'q', version: '1' }, paths: {} })));
    vi.stubGlobal('fetch', fetched);
    renderNode(recordedStep, { base: '/runs/r1' });

    fireEvent.click(screen.getByRole('tab', { name: /Records \(10042\)/ }));

    await waitFor(() => expect(fetched.mock.calls.map(([url]) => String(url))).toContain('/runs/r1/records/run-x/api/openapi.json'));
  });

  it('has no Records tab for a step that kept its rows', () => {
    renderNode({ ...recordedStep, detail: { step: { id: 'small', kind: 'query' }, outputs: { rowCount: 3, rows: [{ a: 1 }] } } });
    expect(screen.queryByRole('tab', { name: /Records/ })).toBeNull();
  });

  it('names a recorded kind by the surface commons-db publishes its profile under', () => {
    expect(recordsSurfaceKey('send_1')).toBe('profile-records-send-1');
    expect(recordsSurfaceKey('Callbacks')).toBe('profile-records-callbacks');
  });

  it('shows SQL text and bound parameters for a fixture test', async () => {
    renderNode({
      name: 'SQL fixture', framework: 'fixture', passed: true,
      sql_profile: { path: 'sqlprofile.jsonl', query_count: 1, slow_query_count: 0, total_duration_ms: 10, max_query_ms: 10,
        statements: [{ sql: 'SELECT * FROM users WHERE id = ?', params: ['42'], duration_ms: 10, rows: 1, slow: false, error: false }] },
    });

    fireEvent.click(screen.getByRole('tab', { name: /Resources/ }));
    fireEvent.click(screen.getByText('1 query'));

    expect(await screen.findByText('SELECT * FROM users WHERE id = ?')).toBeTruthy();
    expect(screen.getByText('42')).toBeTruthy();
    await waitFor(() => expect(screen.getByText('10.0 ms · 1 row')).toBeTruthy());
  });
});
