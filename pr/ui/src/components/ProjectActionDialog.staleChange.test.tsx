import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { act, cleanup, fireEvent, render, screen, waitFor } from '@testing-library/react';
import { afterEach, describe, expect, it, vi } from 'vitest';
import commitSchema from '../../../../schemas/commit.schema.json';
import lintSchema from '../../../../schemas/lint.schema.json';
import { ProjectActionDialog, type ProjectAction } from './ProjectActionDialog';

type FormProps = { value: Record<string, unknown>; onChange: (next: Record<string, unknown>) => void };
const formProps = vi.hoisted(() => ({ current: undefined as undefined | FormProps }));

vi.mock('@flanksource/clicky-ui/components', async importOriginal => {
  const actual = await importOriginal<typeof import('@flanksource/clicky-ui/components')>();
  return {
    ...actual,
    JsonSchemaForm: (props: FormProps) => {
      formProps.current = props;
      return null;
    },
  };
});

const projectName = 'acme/widget';
const documents = { commit: commitSchema, lint: lintSchema };

afterEach(() => { cleanup(); vi.unstubAllGlobals(); formProps.current = undefined; });

function renderAction(action: 'commit' | 'lint') {
  vi.stubGlobal('fetch', vi.fn(async () => ({
    ok: true,
    json: async () => ({ schemaVersion: 2, action, schema: documents[action], defaults: {} }),
  })));
  const client = new QueryClient({ defaultOptions: { queries: { retry: false } } });
  const onRun = vi.fn().mockResolvedValue(undefined);
  const dialog = (stagedFiles: string[]) => (
    <QueryClientProvider client={client}>
      <ProjectActionDialog projectName={projectName} repos={[projectName]} stagedFiles={stagedFiles} action={action as ProjectAction} onClose={vi.fn()} onRun={onRun} />
    </QueryClientProvider>
  );
  const view = render(dialog(['one.go']));
  return { onRun, refreshStaged: (files: string[]) => view.rerender(dialog(files)) };
}

describe('ProjectActionDialog staged files', () => {
  it.each([
    { action: 'commit' as const, button: 'Commit staged' },
    { action: 'lint' as const, button: 'Run lint' },
  ])('keeps the staged files when the form writes a value built before they were applied ($action)', async ({ action, button }) => {
    const view = renderAction(action);
    await waitFor(() => expect(formProps.current?.value.files).toEqual(['one.go']));
    const stale = { message: 'fix: authored before the files applied' };
    act(() => formProps.current!.onChange(stale));
    fireEvent.click(screen.getByRole('button', { name: button }));
    await waitFor(() => expect(view.onRun).toHaveBeenCalledWith(action, { files: ['one.go'], ...stale }));
  });

  it('follows a staged-files refresh after a stale form write', async () => {
    const view = renderAction('commit');
    await waitFor(() => expect(formProps.current?.value.files).toEqual(['one.go']));
    act(() => formProps.current!.onChange({ message: 'fix: authored' }));
    view.refreshStaged(['two.go', 'one.go']);
    fireEvent.click(screen.getByRole('button', { name: 'Commit staged' }));
    await waitFor(() => expect(view.onRun).toHaveBeenCalledWith('commit', { files: ['one.go', 'two.go'], message: 'fix: authored' }));
  });
});
