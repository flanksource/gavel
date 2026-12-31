import { fireEvent, render, screen } from '@testing-library/react';
import { describe, expect, it, vi } from 'vitest';
import type { DocumentSchemaFormProps } from '@flanksource/clicky-ui/monaco';
import type { FixtureEditorHost, UseRecentRuns } from '@flanksource/gavel/testrunner';
import type { TodoSessionAttempt } from '../../types';
import { runUsage } from './runUsageFixture';
import { queryTestWrapper } from './queryTestWrapper';
import VerificationYamlEditor from './VerificationYamlEditor';

vi.mock('monaco-editor/esm/vs/editor/editor.worker?worker&inline', () => ({ default: class {} }));
vi.mock('monaco-editor/esm/vs/language/json/json.worker?worker&inline', () => ({ default: class {} }));
vi.mock('@flanksource/clicky-ui/monaco', () => ({
  MonacoProvider: ({ children }: { children: React.ReactNode }) => children,
  DocumentForm: ({ Form }: { Form: React.ComponentType<Partial<DocumentSchemaFormProps>> }) => <Form />,
  MonacoEditor: ({ value }: { value: string }) => <pre>{value}</pre>,
}));
const editorHost = vi.hoisted(() => ({ current: undefined as FixtureEditorHost | undefined }));
// The form itself is gavel's own; what is checked here is the runs and runtimes the todo hands it.
vi.mock('@flanksource/gavel/testrunner', async () => {
  const { createContext, useContext } = await import('react');
  const FixtureEditorContext = createContext<FixtureEditorHost>({ results: [] });
  return { FixtureEditorContext, FixtureForm: function Probe({ useRecentRuns }: { useRecentRuns: UseRecentRuns }) {
    editorHost.current = useContext(FixtureEditorContext);
    const { runs, onSelectRun, selectedRun } = useRecentRuns();
    return runs.map(run => (
      // oxlint-disable-next-line clicky-ui/prefer-clicky-components -- a probe, not UI.
      <button key={run.id} type="button" aria-pressed={run.id === selectedRun} onClick={() => onSelectRun?.(run.id)}>{`${run.label} ${run.tests.map(test => `${test.name}:${test.failed ? 'failed' : 'passed'}`).join()}`}</button>
    ));
  } };
});

const attempt = (ordinal: number, over: Partial<TodoSessionAttempt>): TodoSessionAttempt => ({
  promptRunId: `run-${ordinal}`, ordinal, usage: runUsage(), step: 'verify', requested: {}, resolved: {}, status: 'succeeded', processActive: false, state: 'succeeded', phase: 'done',
  queuedAt: `2026-07-30T09:0${ordinal}:00Z`, admissionSessionId: '', createdAt: `2026-07-30T09:0${ordinal}:00Z`, updatedAt: '', verification: null, ...over,
});
const reported = (name: string, failed: boolean): TodoSessionAttempt['verification'] => ({
  kind: 'fixture', ran: true, passed: !failed, state: failed ? 'failed' : 'passed', tests: [{ name, ...(failed ? { failed } : { passed: true }) }],
  summary: { total: 1, passed: failed ? 0 : 1, failed: failed ? 1 : 0, warned: 0, skipped: 0, pending: 0, running: 0, timedout: 0 },
});

const props = { dir: '/workspace', view: 'form', todoRef: 'todo-1', value: 'kind: Fixture', onChange: () => {}, schema: { type: 'object' }, attempts: null, selectedAttempt: null, onSelectAttempt: () => {} } as const;

describe('VerificationYamlEditor', () => {
  it('shows the whole file as YAML when asked, and when the form has no schema to draw', () => {
    const { rerender } = render(<VerificationYamlEditor {...props} view="yaml" />, { wrapper: queryTestWrapper() });
    expect(screen.getByText('kind: Fixture')).toBeTruthy();
    rerender(<VerificationYamlEditor {...props} schema={null} schemaError="schema request failed" />);
    expect([!!screen.getByText('kind: Fixture'), screen.getByRole('alert').textContent]).toEqual([true, 'The form is unavailable: schema request failed']);
  });

  it('gives the steps every attempt that has results, newest first, and selects the one clicked', () => {
    const onSelectAttempt = vi.fn();
    const attempts = { attempts: [attempt(1, { step: 'run', verification: reported('build', false) }), attempt(2, {}), attempt(3, { verification: reported('build', true) })] };
    render(<VerificationYamlEditor {...props} attempts={attempts} selectedAttempt="run-3" onSelectAttempt={onSelectAttempt} />, { wrapper: queryTestWrapper() });

    expect(screen.getAllByRole('button').map(button => button.textContent)).toEqual(['#3 build:failed', 'run #1 build:passed']);
    expect(screen.getByRole('button', { pressed: true }).textContent).toBe('#3 build:failed');
    fireEvent.click(screen.getByRole('button', { name: /^run #1/ }));
    expect(onSelectAttempt.mock.calls).toEqual([['run-1']]);
  });

  it("offers the runtimes the project's runs can use, and says why when there are none", async () => {
    const models = [{ id: 'example-model' }];
    const runtimes = [{ family: 'example', modes: [{ mode: 'agent' }] }];
    const serve = (body: unknown) => vi.stubGlobal('fetch', vi.fn(async (url: string) => (url === '/api/todos/run/context?dir=%2Fworkspace' ? Response.json(body) : new Response('', { status: 404 }))));
    serve({ runtimes, models, modes: [{ models }] });
    render(<VerificationYamlEditor {...props} />, { wrapper: queryTestWrapper() }).unmount();
    expect(await editorHost.current?.loadRuntimes?.()).toEqual({ models, families: runtimes });

    serve({ runtimes: [], models: [], modes: [] });
    render(<VerificationYamlEditor {...props} />, { wrapper: queryTestWrapper() });
    await expect(editorHost.current?.loadRuntimes?.()).rejects.toThrow('Captain returned no runtime catalog');
    vi.unstubAllGlobals();
  });
});
