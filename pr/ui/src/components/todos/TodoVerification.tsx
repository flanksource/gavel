import { lazy, Suspense, useCallback, useEffect, useMemo, useRef, useState, type ReactNode } from 'react';
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { Button, SegmentedControl } from '@flanksource/clicky-ui/components';
import type { JsonSchemaObject } from '@flanksource/clicky-ui/components';
import { FixtureEditor, VerificationResults } from '@flanksource/clicky-ui/data';
import type { FixtureFenceOption, FixtureFenceSchemas } from '@flanksource/clicky-ui/data';
import { UiCopy } from '@flanksource/clicky-ui/icons';
import type { TodoItem, TodoSessionDetailResponse, TodoVerificationFormat } from '../../types';
import { fetchJSON } from '../../query';
import { todoQuery } from './format';
import { VerificationAttemptPicker } from './VerificationAttemptPicker';
import { fixtureDocumentSchemaFromDocument, fixtureFenceSchemasFromDocument } from './fixtureSchema';
import { TabActions } from './TabActions';
import { setTodoCaches, todoMutationJSON } from './todoMutations';
import { todoQueryKeys } from './todoQueries';
import { verificationAttempts } from './verificationReport';
import './TodoVerification.css';

const VerificationYamlEditor = lazy(() => import('./VerificationYamlEditor'));

const GAVEL_FIXTURE_FENCES = [
  { info: 'yaml test', label: 'test', description: 'Gavel test options' },
  { info: 'yaml lint', label: 'lint', description: 'Gavel lint options' },
  { info: 'ai', label: 'ai', description: 'Reviewer instructions' },
  { info: 'exec', label: 'exec', description: 'Shell command or script' },
  { info: 'bash', label: 'bash', description: 'Bash command block' },
  { info: 'yaml pull_request', label: 'pull_request', description: 'Pull request status checks' },
] satisfies readonly FixtureFenceOption[];

// A YAML definition is edited as a form or as the whole file's text.
type View = 'form' | TodoVerificationFormat;
const VIEW_OPTIONS: { id: View; label: string }[] = [
  { id: 'form', label: 'Form' },
  { id: 'yaml', label: 'YAML' },
  { id: 'markdown', label: 'Markdown' },
];

// The document a todo with no YAML verification starts from: valid enough for
// the Form view to show an empty steps accordion, and never saved untouched.
export const VERIFICATION_YAML_SEED = 'kind: Fixture\nsteps: []\n';

type VerificationSchemas = { fences: FixtureFenceSchemas; document: JsonSchemaObject | null };

// savedVerification is what the todo stores in a format: its own fixture when
// it is authored in that format, else the format's empty starting point.
function savedVerification(
  todo: Pick<TodoItem, 'verificationFormat' | 'verificationYaml' | 'verificationMarkdown'>,
  format: TodoVerificationFormat,
): string {
  if (format === 'yaml') return todo.verificationFormat === 'yaml' ? todo.verificationYaml ?? '' : VERIFICATION_YAML_SEED;
  return todo.verificationFormat === 'markdown' ? todo.verificationMarkdown ?? '' : '';
}

// TodoVerification renders the Definition of done tab: the todo's verification
// fixture — by default a `kind: Fixture` YAML document in a schema form whose
// steps are kind-aware accordion rows, or, chosen explicitly, fixture markdown
// in the FixtureEditor — with an explicit Save (both editors fire onChange on
// every keystroke). The
// attempt picked in the toolbar, by default the newest, is the one whose results
// the steps show; Markdown has no step rows, so its results follow the editor.
// Attempt results are read from the
// persisted prompt runs (`attempts`), never held in local state — a reload or a
// tab switch must not erase the evidence of a failed check.
export function TodoVerification({
  dir,
  todo,
  onChanged,
  attempts,
  attemptsError,
  actionsSlot = null,
  runAction,
  onInvalidStep,
}: {
  dir: string;
  todo: TodoItem;
  onChanged: (todo: TodoItem) => void;
  attempts: TodoSessionDetailResponse | null;
  attemptsError?: string;
  /** Where the header takes the tab's actions; without it, they stay in the toolbar. */
  actionsSlot?: HTMLElement | null;
  /** The control that runs the verification, given what saves unsaved edits first and says whether it could. */
  runAction?: (save: () => Promise<boolean>) => ReactNode;
  onInvalidStep?: (invalid: boolean) => void;
}) {
  const queryClient = useQueryClient();
  const initialFormat = todo.verificationFormat ?? 'yaml';
  const [view, setView] = useState<View>(initialFormat === 'yaml' ? 'form' : 'markdown');
  const format: TodoVerificationFormat = view === 'markdown' ? 'markdown' : 'yaml';
  const [fixture, setFixture] = useState(() => savedVerification(todo, initialFormat));
  const [attemptId, setAttemptId] = useState<string | null>(null);
  // A step's YAML that is not a step is on screen but not in the fixture.
  const [invalidStep, setInvalidStep] = useState(false);
  const invalidStepRef = useRef(false);
  const reportInvalidStep = useCallback((invalid: boolean) => {
    invalidStepRef.current = invalid;
    setInvalidStep(invalid);
    onInvalidStep?.(invalid);
  }, [onInvalidStep]);
  const [refused, setRefused] = useState(false);
  const { attempts: recorded } = useMemo(() => verificationAttempts(attempts), [attempts]);
  const newestId = recorded[0]?.attempt.promptRunId;
  // The one picked, unless it is gone (a different todo, a pruned run).
  const picked = recorded.find(entry => entry.attempt.promptRunId === attemptId);
  const shown = picked ?? recorded[0] ?? null;
  // Picking the newest goes back to following it.
  const selectAttempt = useCallback((promptRunId: string) => setAttemptId(promptRunId === newestId ? null : promptRunId), [newestId]);
  const { data: schemas = { fences: {}, document: null }, error: schemaError } = useQuery<unknown, Error, VerificationSchemas>({
    queryKey: todoQueryKeys.verificationSchema(),
    queryFn: ({ signal }) => fetchJSON<unknown>({
      url: '/api/todos/verification/schema',
      signal,
      context: 'Verification schema request failed',
    }),
    select: doc => ({ fences: fixtureFenceSchemasFromDocument(doc), document: fixtureDocumentSchemaFromDocument(doc) }),
    staleTime: Infinity,
  });
  const fixtureMutation = useMutation({
    mutationKey: ['todos', 'verification', 'fixture', { dir: dir.trim(), ref: todo.ref }],
    mutationFn: (payload: { fixture: string; format: TodoVerificationFormat }) => todoMutationJSON<TodoItem>(
      `/api/todos/verification/fixture?${todoQuery(dir)}`,
      {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ ref: todo.ref, ...payload }),
      },
      'Definition of done save failed',
    ),
    onSuccess: async (updated) => {
      await setTodoCaches(queryClient, dir, updated);
      onChanged(updated);
    },
  });
  const busy = fixtureMutation.isPending;
  const { reset: resetFixture } = fixtureMutation;
  const { verificationFormat, verificationYaml, verificationMarkdown } = todo;

  // Adopt the server's saved fixture whenever a different todo is shown, or
  // after this todo's own save round-trips back through props.
  useEffect(() => {
    const next = verificationFormat ?? 'yaml';
    setView(current => (next === 'markdown' ? 'markdown' : current === 'markdown' ? 'form' : current));
    setFixture(savedVerification({ verificationFormat, verificationYaml, verificationMarkdown }, next));
    resetFixture();
  }, [todo.ref, verificationFormat, verificationYaml, verificationMarkdown, resetFixture]);

  const dirty = fixture !== savedVerification(todo, format);

  function switchView(next: View) {
    if (invalidStep && !window.confirm('Discard the step YAML that is not valid yet?')) return;
    const nextFormat = next === 'markdown' ? 'markdown' : 'yaml';
    if (nextFormat === format) {
      setView(next);
      return;
    }
    if (dirty && !window.confirm(`Discard the unsaved ${format === 'yaml' ? 'YAML' : 'markdown'} definition of done?`)) return;
    setView(next);
    setFixture(savedVerification(todo, nextFormat));
  }

  // save says whether the todo now holds what is on screen.
  async function save(): Promise<boolean> {
    if (busy) return false;
    setRefused(invalidStepRef.current);
    if (invalidStepRef.current) return false;
    if (!dirty) return true;
    fixtureMutation.reset();
    try {
      await fixtureMutation.mutateAsync({ fixture, format });
      setRefused(invalidStepRef.current);
      return !invalidStepRef.current;
    } catch {
      return false;
    }
  }

  function addFromBody() {
    const body = todo.body ?? '';
    if (!body.trim()) return;
    if (fixture.trim() && !window.confirm('Replace the current definition of done with the todo body?')) return;
    setFixture(body);
  }

  return (
    <div className="space-y-3">
      <div className="flex flex-wrap items-center gap-2">
        <VerificationAttemptPicker attempts={recorded} shown={shown} loading={!attempts && !attemptsError} onSelect={selectAttempt} />
        <SegmentedControl
          aria-label="Definition of done format"
          size="sm"
          value={view}
          options={VIEW_OPTIONS}
          onChange={switchView}
        />
        <TabActions slot={actionsSlot}>
          {format === 'markdown' && (
            <Button
              variant="outline"
              size="sm"
              onClick={addFromBody}
              disabled={busy || !todo.body?.trim()}
              title="Start the definition of done from the todo body"
              className="h-8 gap-1 px-2 text-xs"
            >
              <UiCopy className="text-xs" />
              Add from body
            </Button>
          )}
          <Button
            size="sm"
            onClick={() => void save()}
            loading={busy}
            disabled={busy || !dirty || invalidStep}
            title={invalidStep ? 'Correct the step YAML first' : 'Save the definition of done'}
            className="h-8 gap-1 px-2 text-xs"
          >
            Save
          </Button>
          {runAction?.(save)}
        </TabActions>
      </div>
      {[...new Set([attemptsError, shown?.attempt.error, shown?.report?.reason])].filter(Boolean).map(message => (
        <p key={message} role="alert" className="text-xs text-red-600">{message}</p>
      ))}
      {refused && invalidStep && <p role="alert" className="text-xs text-red-600">Not saved or run: a step’s YAML is not valid yet.</p>}
      {view !== 'markdown' ? (
        <Suspense fallback={<p className="text-xs text-muted-foreground">Loading the fixture editor…</p>}>
          <VerificationYamlEditor
            dir={dir}
            view={view}
            todoRef={todo.ref}
            value={fixture}
            onChange={setFixture}
            schema={schemas.document}
            {...(schemaError ? { schemaError: schemaError.message } : {})}
            attempts={attempts}
            selectedAttempt={picked?.attempt.promptRunId ?? null}
            onSelectAttempt={selectAttempt}
            onInvalidStep={reportInvalidStep}
          />
        </Suspense>
      ) : (
        <FixtureEditor
          className="todo-verification-editor"
          value={fixture}
          onChange={setFixture}
          size="sm"
          schemas={schemas.fences}
          allowedFences={GAVEL_FIXTURE_FENCES}
          placeholder="Write the definition of done in Markdown…"
        />
      )}
      {fixtureMutation.error && (
        <div className="text-xs text-red-600">
          {fixtureMutation.error.message}
        </div>
      )}

      {format === 'markdown' && shown && (
        <section aria-label="Results" className="overflow-hidden rounded-lg border border-border bg-card shadow-sm">
          <VerificationResults report={shown.report} emptyText="This attempt recorded no verification results." />
        </section>
      )}
    </div>
  );
}
