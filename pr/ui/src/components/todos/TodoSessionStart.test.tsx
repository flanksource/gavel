import React from 'react';
import { fireEvent, render, screen, waitFor } from '@testing-library/react';
import { afterEach, describe, expect, it, vi } from 'vitest';
import { TodoSessionStart } from './TodoSessionStart';
import type { TodoItem, TodoRunOptions } from '../../types';

const RESOLVED_OPTIONS: TodoRunOptions = { driver: 'agent', runMode: 'run', spec: { mode: 'agent', model: 'claude-sonnet-5', effort: 'medium' } };
const UPDATED_OPTIONS: TodoRunOptions = { driver: 'cmux', runMode: 'run', spec: { mode: 'cmux', model: 'gpt-5.6-sol', effort: 'high' } };

vi.mock('./run', () => ({
  useTodoRunContext: () => ({ context: { modes: [], runtimes: [], models: [], efforts: [], defaultMode: '', tools: [] }, loading: false, error: '' }),
  TodoRunContextError: ({ error }: { error: string }) => error ? <div role="alert">{error}</div> : null,
  loadLastTodoRunOptions: () => ({ ...RESOLVED_OPTIONS }),
  reconcileTodoRunOptions: (_action: string, options: unknown) => options,
  requestStepFor: (options: TodoRunOptions) => options.step ?? (options.plan || options.runMode === 'plan' ? 'plan' : 'run'),
  todoRunButtonPresentation: (options: TodoRunOptions) => ({ provider: undefined, model: options.spec?.model?.replace(/^claude-/, ''), effort: options.spec?.effort }),
  todoRunModeLabel: (options: TodoRunOptions) => options.spec?.mode === 'cmux' ? 'cmux' : 'Agent',
  useTodoRunPreview: () => ({
    isPending: false,
    mutate: (
      { body, signal }: { body: Record<string, unknown>; signal?: AbortSignal },
      callbacks: { onSuccess: (data: { prompt?: string }) => void; onError: (error: Error) => void },
    ) => {
      fetch('/api/todos/run/preview?dir=%2Frepo', {
        method: 'POST', headers: { 'Content-Type': 'application/json' }, body: JSON.stringify(body), signal,
      }).then(async response => {
        const data = await response.json();
        if (!response.ok) throw new Error(data.error || 'Preview failed');
        callbacks.onSuccess(data);
      }).catch(callbacks.onError);
    },
  }),
  TodoRunEffortBadge: ({ effort }: { effort?: string }) => <span data-testid="effort-badge">{effort}</span>,
}));

vi.mock('./TodoRunActionButton', () => ({
  TodoRunActionButton: ({ action, onRun, onOptionsChange }: { action: string; onRun?: (options?: unknown) => void; onOptionsChange?: (options: TodoRunOptions) => void }) => (
    <>
      {/* oxlint-disable-next-line clicky-ui/prefer-clicky-components -- test stub for the run button. */}
      <button type="button" onClick={() => onRun?.({ action })}>{action}</button>
      {/* oxlint-disable-next-line clicky-ui/prefer-clicky-components -- test stub for the RuntimeBar change path. */}
      <button type="button" aria-label={`change ${action} runtime`} onClick={() => onOptionsChange?.(UPDATED_OPTIONS)}>change</button>
    </>
  ),
}));

vi.mock('@flanksource/clicky-ui/data', async importOriginal => ({
  ...(await importOriginal<object>()),
  Markdown: ({ text }: { text: string }) => <div data-testid="markdown">{text}</div>,
}));

vi.mock('@flanksource/clicky-ui/icons', async (importOriginal) => {
  const Icon = (props: React.SVGProps<SVGSVGElement>) => <svg {...props} />;
  return {
    ...(await importOriginal<object>()),
    UiHubot: Icon,
    UiRobotAi: Icon,
  };
});

vi.mock('../../icons/Spinner', () => ({
  Spinner: () => <span data-testid="spinner" />,
}));

const todo: TodoItem = { ref: 'todo:abc', title: 'Wire the thing', status: 'pending', priority: 'medium' };

afterEach(() => {
  vi.restoreAllMocks();
});

function stubPreviewFetch(prompt: string) {
  const fetchMock = vi.fn(async (_url: RequestInfo | URL, _init?: RequestInit) => ({
    ok: true,
    json: async () => ({ prompt, provider: 'anthropic', mode: 'agent', count: 1 }),
  }));
  vi.stubGlobal('fetch', fetchMock);
  return fetchMock;
}

describe('TodoSessionStart', () => {
  it('shows warnings for the current preview and clears them when the runtime changes', async () => {
    vi.stubGlobal('fetch', vi.fn(async (_url: RequestInfo | URL, init?: RequestInit) => {
      const body = JSON.parse(String(init?.body)) as { spec?: { mode?: string } };
      return { ok: true, json: async () => ({ prompt: 'Review the change', warnings: body.spec?.mode === 'agent' ? ['permissions.plugins is unsupported'] : [] }) };
    }));
    const { rerender } = render(<TodoSessionStart dir="/repo" todo={todo} runOptions={RESOLVED_OPTIONS} onRun={vi.fn()} />);
    expect(await screen.findByText('permissions.plugins is unsupported')).toBeTruthy();
    rerender(<TodoSessionStart dir="/repo" todo={todo} runOptions={UPDATED_OPTIONS} onRun={vi.fn()} />);
    await waitFor(() => expect(screen.queryByText('permissions.plugins is unsupported')).toBeNull());
    expect(await screen.findByText('Review the change')).toBeTruthy();
  });

  it('shows the resolved preset runtime while keeping the request override empty', async () => {
    const fetchMock = vi.fn(async () => ({ ok: true, json: async () => ({ prompt: 'Preset prompt', model: 'example-preset-model', runtimeMode: 'cmux' }) }));
    vi.stubGlobal('fetch', fetchMock);
    render(<TodoSessionStart dir="/repo" todo={todo} runOptions={{ step: 'run', presets: ['review-preset'], spec: {} }} onRun={vi.fn()} />);
    expect(await screen.findByText('example-preset-model')).toBeTruthy();
    expect(screen.getByText('cmux')).toBeTruthy();
    expect(JSON.parse(String((fetchMock.mock.calls[0] as unknown as [string, RequestInit])[1].body))).toEqual({ ref: todo.ref, step: 'run', presets: ['review-preset'], spec: {} });
  });

  it('renders the model, runtime, and effort a run would use', async () => {
    stubPreviewFetch('## Implement thing');
    render(<TodoSessionStart dir="/repo" todo={todo} onRun={vi.fn()} />);

    expect(await screen.findByText('sonnet-5')).toBeTruthy();
    expect(screen.getByText('Agent')).toBeTruthy();
    expect(screen.getByTestId('effort-badge').textContent).toBe('medium');
    await screen.findByText('## Implement thing');
  });

  it('fetches and renders the exact prompt the run would send', async () => {
    const fetchMock = stubPreviewFetch('## Implement thing');
    render(<TodoSessionStart dir="/repo" todo={todo} onRun={vi.fn()} />);

    expect(await screen.findByText('## Implement thing')).toBeTruthy();
    const [url, init] = fetchMock.mock.calls[0]!;
    expect(String(url)).toContain('/api/todos/run/preview');
    expect(JSON.parse(init!.body as string)).toMatchObject({ ref: 'todo:abc', step: 'run' });
    expect(JSON.parse(init!.body as string)).not.toHaveProperty('driver');
  });

  it('invokes onRun when the Run action is clicked', async () => {
    stubPreviewFetch('## Implement thing');
    const onRun = vi.fn();
    render(<TodoSessionStart dir="/repo" todo={todo} onRun={onRun} />);

    fireEvent.click(screen.getByRole('button', { name: 'run' }));
    await waitFor(() => expect(onRun).toHaveBeenCalledWith({ action: 'run' }));
  });

  it('updates controlled Run chips and refetches the preview without starting a run', async () => {
    const fetchMock = stubPreviewFetch('## Implement thing');
    const onRun = vi.fn();
    function Harness() {
      const [runOptions, setRunOptions] = React.useState<TodoRunOptions>(RESOLVED_OPTIONS);
      return <TodoSessionStart dir="/repo" todo={todo} runOptions={runOptions} onRunOptionsChange={setRunOptions} onRun={onRun} />;
    }
    render(<Harness />);
    await screen.findByText('## Implement thing');

    fireEvent.click(screen.getByRole('button', { name: 'change run runtime' }));

    expect(onRun).not.toHaveBeenCalled();
    expect(await screen.findByText('gpt-5.6-sol')).toBeTruthy();
    expect(screen.getByText('cmux')).toBeTruthy();
    expect(screen.getByTestId('effort-badge').textContent).toBe('high');
    await waitFor(() => expect(fetchMock.mock.calls.length).toBeGreaterThanOrEqual(2));
    const lastRequest = fetchMock.mock.calls.at(-1)?.[1];
    expect(JSON.parse(String(lastRequest?.body))).toMatchObject({
      step: 'run',
      spec: { mode: 'cmux', model: 'gpt-5.6-sol', effort: 'high' },
    });
    expect(JSON.parse(String(lastRequest?.body))).not.toHaveProperty('driver');
  });

  it('surfaces a preview error but still offers the run actions', async () => {
    vi.stubGlobal(
      'fetch',
      vi.fn(async () => ({ ok: false, json: async () => ({ error: 'boom' }) })),
    );
    render(<TodoSessionStart dir="/repo" todo={todo} onRun={vi.fn()} />);

    expect(await screen.findByText('boom')).toBeTruthy();
    expect(screen.getByRole('button', { name: 'run' })).toBeTruthy();
    expect(screen.getByRole('button', { name: 'plan' })).toBeTruthy();
  });
});
