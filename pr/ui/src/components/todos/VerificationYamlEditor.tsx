import { createContext, useContext, useMemo } from 'react';
import { useQueryClient } from '@tanstack/react-query';
import type { JsonSchemaObject } from '@flanksource/clicky-ui/components';
import { DocumentForm, MonacoEditor, MonacoProvider, type DocumentSchemaFormProps } from '@flanksource/clicky-ui/monaco';
import EditorWorker from 'monaco-editor/esm/vs/editor/editor.worker?worker&inline';
import JSONWorker from 'monaco-editor/esm/vs/language/json/json.worker?worker&inline';
import { FixtureEditorContext, FixtureForm, type FixtureEditorHost, type RecentRuns } from '@flanksource/gavel/testrunner';
import type { TodoSessionDetailResponse } from '../../types';
import { runtimeChoiceVisible } from '../../hostedUI';
import { currentAuthMode } from '../../query';
import { settingsRunContextQuery } from '../settings/queries';
import { attemptRuns } from './attemptRuns';
import { unavailableRunContextError } from './run';

const getWorker = (label: string) => (label === 'json' ? new JSONWorker() : new EditorWorker());
const FORM_OPTIONS = { layout: { mode: 'inline', valueMaxWidth: '1200px' } } as const;

const AttemptRunsContext = createContext<RecentRuns>({ runs: [] });
const useAttemptRuns = () => useContext(AttemptRunsContext);
const TodoFixtureForm = (props: DocumentSchemaFormProps) => <FixtureForm {...props} useRecentRuns={useAttemptRuns} />;

// VerificationYamlEditor edits a todo's `kind: Fixture` verification document:
// as a form whose steps are an accordion of kind-aware rows that show how each
// did in the recent attempts, or as the whole file's YAML. TodoVerification
// loads it lazily so Monaco stays out of the dashboard's entry bundle.
export default function VerificationYamlEditor({ dir, view, todoRef, value, onChange, schema, schemaError, attempts, selectedAttempt, onSelectAttempt, onInvalidStep }: {
  dir: string;
  view: 'form' | 'yaml';
  todoRef: string;
  value: string;
  onChange: (value: string) => void;
  schema: JsonSchemaObject | null;
  schemaError?: string;
  attempts: TodoSessionDetailResponse | null;
  /** The attempt whose results the steps show; without one, each shows its newest. */
  selectedAttempt: string | null;
  onSelectAttempt: (promptRunId: string) => void;
  /** Told whether a step's YAML on screen is not a step, and so is not in the value. */
  onInvalidStep?: (invalid: boolean) => void;
}) {
  const path = `todo-verification/${encodeURIComponent(todoRef)}.fixture.yaml`;
  const runs = useMemo(() => attemptRuns(attempts), [attempts]);
  const recent = useMemo(() => ({ runs, selectedRun: selectedAttempt ?? undefined, onSelectRun: onSelectAttempt }), [runs, selectedAttempt, onSelectAttempt]);
  const queryClient = useQueryClient();
  const runtimeChoice = runtimeChoiceVisible(currentAuthMode());
  const host = useMemo<FixtureEditorHost>(() => ({
    results: [],
    ...(onInvalidStep ? { onInvalidStep } : {}),
    ...(runtimeChoice ? {
      loadRuntimes: async () => {
        const context = await queryClient.ensureQueryData(settingsRunContextQuery(dir));
        const unavailable = unavailableRunContextError(context);
        if (unavailable) throw new Error(unavailable);
        return { models: context.models, families: context.runtimes };
      },
    } : {}),
  }), [queryClient, dir, runtimeChoice, onInvalidStep]);
  return (
    <MonacoProvider getWorker={getWorker}>
      {schemaError && <p role="alert" className="text-sm text-destructive">The form is unavailable: {schemaError}</p>}
      {view === 'yaml' || schemaError ? (
        <MonacoEditor path={path} language="yaml" value={value} onChange={onChange} height="32rem" />
      ) : schema && (
        <AttemptRunsContext.Provider value={recent}>
          <FixtureEditorContext.Provider value={host}>
            <DocumentForm path={path} value={value} onChange={onChange} schema={schema} formOptions={FORM_OPTIONS} Form={TodoFixtureForm} />
          </FixtureEditorContext.Provider>
        </AttemptRunsContext.Provider>
      )}
    </MonacoProvider>
  );
}
