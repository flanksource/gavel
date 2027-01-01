import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { act, fireEvent, render, screen, within } from '@testing-library/react';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import type { Runner, RunnersReport } from './report';
import { RunnersView } from './RunnersView';

vi.mock('../../eventHub', () => ({
  openEventStream: (url: string) => new FakeEventSource(url),
}));

class FakeEventSource {
  static instances: FakeEventSource[] = [];
  readyState = 1;
  // As the event hub does, errors reach addEventListener subscribers; only those hear a
  // server's named "error" frame.
  onError: EventListener = () => {};
  onMessage: EventListener = () => {};
  readonly close = vi.fn();

  constructor(readonly url: string) {
    FakeEventSource.instances.push(this);
  }

  addEventListener(type: string, listener: EventListener) {
    if (type === 'message') this.onMessage = listener;
    if (type === 'error') this.onError = listener;
  }

  removeEventListener() {}
}

// The query cache notifies its readers on a later tick.
async function emit(payload: unknown) {
  await act(async () => {
    FakeEventSource.instances[0]!.onMessage(new MessageEvent('message', { data: JSON.stringify(payload) }));
    await new Promise(resolve => setTimeout(resolve, 0));
  });
}

const builder: Runner = {
  name: 'builder',
  kind: 'proxy',
  health: 'ok',
  summary: 'Online, gavel version differs',
  version: 'v0.0.30',
  hint: 'Run gavel remote update builder',
  dashboardUrl: 'https://builder.example/dashboard',
  slots: { used: 2, limit: 2, queued: 1 },
  jobs: [
    { id: '7f3a2c', state: 'queued', description: 'gavel lint', repo: 'flanksource/gavel', created: '2026-12-31T10:00:00Z', queue: { ahead: 0, limit: 2 } },
    { id: '1b2c3d', state: 'running', description: 'gavel test git', repo: 'flanksource/clicky', created: '2026-12-31T09:55:00Z', started: '2026-12-31T09:56:00Z' },
  ],
  resources: { load1: 6, hostCpus: 16 },
};

const down: Runner = {
  name: 'attic', kind: 'ssh', health: 'error', summary: 'Unreachable',
  hint: 'gavel remote update attic', error: 'ssh: connect to host attic port 2222: connection refused',
};

const report = (...runners: Runner[]): RunnersReport => ({ checkedAt: new Date().toISOString(), runners });

function renderView() {
  const client = new QueryClient();
  return render(
    <QueryClientProvider client={client}>
      <RunnersView />
    </QueryClientProvider>,
  );
}

const block = (name: string) => screen.getByRole('region', { name });

beforeEach(() => {
  FakeEventSource.instances = [];
});

afterEach(() => {
  Object.defineProperty(document, 'visibilityState', { configurable: true, value: 'visible' });
  vi.restoreAllMocks();
});

describe('RunnersView', () => {
  it('streams the runners and answers what waits, what runs and who uses the slots', async () => {
    renderView();
    expect(FakeEventSource.instances.map(es => es.url)).toEqual(['/api/runners/stream']);

    await emit(report(builder));

    expect(screen.getByRole('heading', { level: 2 }).textContent).toBe('1 running, 1 waiting');
    expect(screen.getByText("Waiting for builder: 2 of 2 slots busy, you're next")).toBeTruthy();
    const runner = within(block('builder'));
    expect(runner.getByText('2 of 2 in use')).toBeTruthy();
    expect(runner.getByText('1 waiting')).toBeTruthy();
    expect(runner.getByText('1 used by others')).toBeTruthy();
    expect(runner.getByRole('progressbar', { name: 'Job slots of builder' })).toBeTruthy();
    expect(runner.getByText('CPU load 6.0 on 16 cores')).toBeTruthy();
    expect(runner.getByText("waiting, you're next")).toBeTruthy();
    expect(runner.getByText('gavel test git')).toBeTruthy();
    expect(runner.getByText('flanksource/clicky')).toBeTruthy();
    expect(runner.getByText('gavel remote attach 7f3a2c --runner builder')).toBeTruthy();
    expect(runner.getByRole('link', { name: /dashboard/i }).getAttribute('href')).toBe('https://builder.example/dashboard');
  });

  it('says what a job uses and links to its trace', async () => {
    const traceUrl = 'http://builder.example:58817/PRIVATE/?storage.view=jobs&jobs.id=1b2c3d';
    const [queued, running] = builder.jobs!;
    renderView();
    await emit(report({ ...builder, jobs: [queued!, {
      ...running!, traceUrl,
      usage: { cpuPercent: 340, cpuSeconds: 754, memoryBytes: 2.1 * 1024 ** 3, memoryPeakBytes: 3.4 * 1024 ** 3 },
      ai: [{ model: 'claude-sonnet-5', inputTokens: 100_000, outputTokens: 20_000, costUsd: 0.42 }],
    }] }));

    const [first, second] = within(block('builder')).getAllByRole('listitem');
    for (const text of ['340% CPU', '2.1 GiB', '120k tokens', '$0.42', 'claude-sonnet-5']) {
      expect(within(first!).getByText(text)).toBeTruthy();
    }
    expect(within(first!).getByTitle('Memory, 3.4 GiB at most')).toBeTruthy();
    const link = within(first!).getByRole('link', { name: "Trace of gavel test git, on the builder's dashboard" });
    expect([link.getAttribute('href'), link.getAttribute('target')]).toEqual([traceUrl, '_blank']);
    expect(second!.textContent).not.toMatch(/CPU|token|\$|Trace/);
  });

  it('links to no dashboard whose address is not known, and says how to get it', async () => {
    const { dashboardUrl: _, ...unknown } = builder;
    renderView();
    await emit(report({ ...unknown, dashboardHint: 'For links to it, run gavel remote add builder' }));

    expect(screen.queryByRole('link')).toBeNull();
    fireEvent.click(within(block('builder')).getByRole('button', { name: 'Details' }));
    expect(screen.getByText('For links to it, run gavel remote add builder')).toBeTruthy();
  });

  it('copies the attach command of a job', async () => {
    const writeText = vi.fn(async () => {});
    Object.defineProperty(navigator, 'clipboard', { configurable: true, value: { writeText } });
    renderView();
    await emit(report(builder));

    await act(async () => {
      fireEvent.click(screen.getByRole('button', { name: 'Copy attach command for gavel lint' }));
    });

    expect(writeText).toHaveBeenCalledWith('gavel remote attach 7f3a2c --runner builder');
  });

  it('shows a runner as checking until its check arrives', async () => {
    renderView();
    await emit(report({ name: 'builder', kind: 'proxy', health: 'checking', summary: '' }));

    expect(within(block('builder')).getByText('Checking')).toBeTruthy();
    expect(screen.getByRole('heading', { level: 2 }).textContent).toBe('Checking your runners');

    await emit(report(builder));
    expect(within(block('builder')).getByText('Online')).toBeTruthy();
    expect(within(block('builder')).queryByText('Checking')).toBeNull();
  });

  it('keeps a version difference in the details of an online runner', async () => {
    renderView();
    await emit(report(builder));
    const runner = within(block('builder'));

    expect(runner.getByText('Online')).toBeTruthy();
    expect(runner.queryByText('Online, gavel version differs')).toBeNull();
    expect(runner.queryByText('Run gavel remote update builder')).toBeNull();
    fireEvent.click(runner.getByRole('button', { name: 'Details' }));
    expect(runner.getByText('Online, gavel version differs')).toBeTruthy();
    expect(runner.getByText('v0.0.30')).toBeTruthy();
    expect(runner.getByText('Run gavel remote update builder')).toBeTruthy();
  });

  it('sorts an unreachable runner last, with the way out and the full error on demand', async () => {
    renderView();
    await emit(report(down, builder));

    expect(screen.getAllByRole('region').map(region => region.getAttribute('aria-label'))).toEqual(['builder', 'attic']);
    expect(screen.getByText("1 runner can't take work")).toBeTruthy();
    const runner = within(block('attic'));
    expect(runner.getByText('gavel remote update attic')).toBeTruthy();
    expect(runner.queryByText(down.error!)).toBeNull();
    fireEvent.click(runner.getByRole('button', { name: 'Full error' }));
    expect(runner.getByText(down.error!)).toBeTruthy();
  });

  it('says how to add a runner when none is configured', async () => {
    renderView();
    await emit(report());

    expect(screen.getByText('No runners configured')).toBeTruthy();
    expect(screen.getByText('gavel remote add <name> <user@host>')).toBeTruthy();
  });

  it('shows the error of a report that could not list the runners', async () => {
    renderView();
    await emit({ ...report(), error: 'read ~/.gavel.yaml: bad indentation' });

    expect(screen.getByRole('alert').textContent).toContain('read ~/.gavel.yaml: bad indentation');
    expect(screen.queryByText('No runners configured')).toBeNull();
  });

  it('keeps the last runners with their age while the stream is lost', async () => {
    renderView();
    await emit({ ...report(builder), checkedAt: new Date(Date.now() - 5 * 60_000).toISOString() });

    act(() => FakeEventSource.instances[0]!.onError(new Event('error')));

    const alert = screen.getByRole('alert');
    expect(alert.textContent).toContain('Connection lost');
    expect(alert.textContent).toContain('5m ago');
    expect(alert.textContent).toContain('Reconnecting');
    expect(block('builder')).toBeTruthy();

    await emit(report(builder));
    expect(screen.queryByRole('alert')).toBeNull();
  });

  it('asks for a reload when the stream has failed for good, with what the server said', () => {
    renderView();
    const source = FakeEventSource.instances[0]!;
    source.readyState = 2;

    act(() => source.onError(new ErrorEvent('error', { message: 'no such stream' })));

    expect(screen.getByRole('alert').textContent).toContain('no such stream');
    expect(screen.getByRole('alert').textContent).toContain('Reload the page');
  });

  it('shows why the server stopped streaming, past the closing of the stream', async () => {
    renderView();
    const source = FakeEventSource.instances[0]!;

    act(() => source.onError(new MessageEvent('error', { data: JSON.stringify({ error: 'load runners: boom' }) })));
    act(() => source.onError(new Event('error')));

    expect(screen.getByRole('alert').textContent).toContain('load runners: boom');
    expect(screen.getByRole('alert').textContent).toContain('Reconnecting');
  });

  it.each(['', '{', 'null', '{}', '{"error":42}', '{"error":"  "}'])('reports an invalid error frame %j and recovers', async data => {
    renderView();
    act(() => FakeEventSource.instances[0]!.onError(new MessageEvent('error', { data })));
    expect(screen.getByRole('alert').textContent).toContain('Invalid runner stream error');
    await emit(report(builder));
    expect(screen.queryByRole('alert')).toBeNull();
  });

  it('reports an update it cannot read and keeps the one before', async () => {
    renderView();
    await emit(report(builder));

    await emit({ checkedAt: new Date().toISOString(), runners: 'nope' });

    expect(screen.getByRole('alert').textContent).toContain('runners is not a list');
    expect(block('builder')).toBeTruthy();
  });

  it('does not stream while the document is hidden', () => {
    Object.defineProperty(document, 'visibilityState', { configurable: true, value: 'hidden' });
    renderView();
    expect(FakeEventSource.instances).toHaveLength(0);
  });
});
