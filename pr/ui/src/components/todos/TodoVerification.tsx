import { lazy, Suspense, useEffect, useState } from 'react';
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { Button, SegmentedControl } from '@flanksource/clicky-ui/components';
import type { JsonSchemaObject } from '@flanksource/clicky-ui/components';
import { FixtureEditor } from '@flanksource/clicky-ui/data';
import type { FixtureFenceOption, FixtureFenceSchemas } from '@flanksource/clicky-ui/data';
import { UiBeaker, UiCopy } from '@flanksource/clicky-ui/icons';
import type { TodoItem, TodoRunOptions, TodoSessionDetailResponse, TodoVerificationFormat } from '../../types';
import { currentAuthMode, fetchJSON } from '../../query';
import { todoQuery } from './format';
import { AcceptanceCriteria } from './AcceptanceCriteria';
import { TodoVerificationAttempts } from './TodoVerificationAttempts';
import { fixtureDocumentSchemaFromDocument, fixtureFenceSchemasFromDocument } from './fixtureSchema';
import {
  PromptRunAdvancedDialog,
  PromptRunButton,
  verificationSpec,
} from './PromptRunButton';
import { runRequestRuntime, runSpec } from './run';
import { setTodoCaches, todoMutationJSON, useTodoVerificationRun } from './todoMutations';
import { todoQueryKeys } from './todoQueries';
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

const FORMAT_OPTIONS: { id: TodoVerificationFormat; label: string }[] = [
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

// TodoVerification renders the Verification tab: the todo's verification
// fixture — by default a `kind: Fixture` YAML document in a schema form whose
// steps are kind-aware accordion rows, or, chosen explicitly, fixture markdown
// in the FixtureEditor — with an explicit Save (both editors fire onChange on
// every keystroke), every recorded verification attempt, and the
// acceptance-criteria checklist underneath. Attempt results are read from the
// persisted prompt runs (`attempts`), never held in local state — a reload or a
// tab switch must not erase the evidence of a failed check.
export function TodoVerification({
  dir,
  todo,
  onChanged,
  attempts,
  attemptsError,
}: {
  dir: string;
  todo: TodoItem;
  onChanged: (todo: TodoItem) => void;
  attempts: TodoSessionDetailResponse | null;
  attemptsError?: string;
}) {
  const queryClient = useQueryClient();
  const initialFormat = todo.verificationFormat ?? 'yaml';
  const [format, setFormat] = useState<TodoVerificationFormat>(initialFormat);
  const [fixture, setFixture] = useState(() => savedVerification(todo, initialFormat));
  const [advancedOpen, setAdvancedOpen] = useState(false);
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
      'Verification fixture save failed',
    ),
    onSuccess: async (updated) => {
      await setTodoCaches(queryClient, dir, updated);
      onChanged(updated);
    },
  });
  const runMutation = useTodoVerificationRun(dir, todo.ref);
  const busy = fixtureMutation.isPending;
  const runBusy = runMutation.isPending;
  const { reset: resetFixture } = fixtureMutation;
  const { reset: resetRun } = runMutation;
  const { verificationFormat, verificationYaml, verificationMarkdown } = todo;

  // Adopt the server's saved fixture whenever a different todo is shown, or
  // after this todo's own save round-trips back through props.
  useEffect(() => {
    const next = verificationFormat ?? 'yaml';
    setFormat(next);
    setFixture(savedVerification({ verificationFormat, verificationYaml, verificationMarkdown }, next));
    resetFixture();
    resetRun();
  }, [todo.ref, verificationFormat, verificationYaml, verificationMarkdown, resetFixture, resetRun]);

  const dirty = fixture !== savedVerification(todo, format);

  function switchFormat(next: TodoVerificationFormat) {
    if (next === format) return;
    if (dirty && !window.confirm(`Discard the unsaved ${format === 'yaml' ? 'YAML' : 'markdown'} verification fixture?`)) return;
    setFormat(next);
    setFixture(savedVerification(todo, next));
  }

  async function save(): Promise<TodoItem | null> {
    if (busy || !dirty) return todo;
    fixtureMutation.reset();
    try {
      return await fixtureMutation.mutateAsync({ fixture, format });
    } catch {
      return null;
    }
  }

  async function runVerification(options: TodoRunOptions) {
    if (busy || runBusy) return;
    runMutation.reset();
    try {
      const current = dirty ? await save() : todo;
      if (!current) return;
      await runMutation.mutateAsync(runRequestRuntime({
        ref: current.ref,
        presets: options.presets,
        runtimeProfile: options.runtimeProfile,
        spec: verificationSpec(runSpec(options)),
        resume: options.resume,
        force: options.force,
      }, currentAuthMode(), options.hostedModel));
    } catch {
      // The owning mutation exposes its contextual error below.
    }
  }

  function addFromBody() {
    const body = todo.body ?? '';
    if (!body.trim()) return;
    if (fixture.trim() && !window.confirm('Replace the current verification fixture with the todo body?')) return;
    setFixture(body);
  }

  return (
    <div className="space-y-3">
      <section className="overflow-hidden rounded-lg border border-border bg-card shadow-sm">
        <div className="flex flex-wrap items-center gap-2 border-b border-border bg-muted/30 px-3 py-2.5">
          <span className="inline-flex h-6 w-6 shrink-0 items-center justify-center rounded-md border border-border bg-background text-muted-foreground">
            <UiBeaker className="text-xs" />
          </span>
          <span className="grow text-xs font-semibold uppercase text-muted-foreground">
            Verification Fixture
          </span>
          <SegmentedControl
            aria-label="Verification fixture format"
            size="sm"
            value={format}
            options={FORMAT_OPTIONS}
            onChange={switchFormat}
          />
          {format === 'markdown' && (
            <Button
              variant="outline"
              size="sm"
              onClick={addFromBody}
              disabled={busy || !todo.body?.trim()}
              title="Seed the fixture from the todo body"
              className="h-7 gap-1 px-2 text-xs"
            >
              <UiCopy className="text-xs" />
              Add from body
            </Button>
          )}
          <Button
            size="sm"
            onClick={() => void save()}
            loading={busy}
            disabled={busy || !dirty}
            title="Save the verification fixture"
            className="h-7 gap-1 px-2 text-xs"
          >
            Save
          </Button>
          <PromptRunButton
            key={`${dir}:${todo.ref}`}
            dir={dir}
            scope="verification"
            label="Run verification"
            title="Run the persisted verification fixture"
            disabled={busy || runBusy}
            loading={runBusy}
            onRun={options => void runVerification(options)}
            onAdvanced={() => setAdvancedOpen(true)}
          />
        </div>
        <PromptRunAdvancedDialog
          dir={dir}
          scope="verification"
          open={advancedOpen}
          loading={runBusy}
          onClose={() => setAdvancedOpen(false)}
          onRun={options => {
            setAdvancedOpen(false);
            void runVerification(options);
          }}
        />
        <div className="px-3 py-3">
          {format === 'yaml' ? (
            <Suspense fallback={<p className="text-xs text-muted-foreground">Loading the fixture editor…</p>}>
              <VerificationYamlEditor
                todoRef={todo.ref}
                value={fixture}
                onChange={setFixture}
                schema={schemas.document}
                {...(schemaError ? { schemaError: schemaError.message } : {})}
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
              placeholder="Write the verification fixture markdown…"
            />
          )}
        </div>
        {(fixtureMutation.error || runMutation.error) && (
          <div className="px-3 pb-3 text-xs text-red-600">
            {fixtureMutation.error?.message || runMutation.error?.message}
          </div>
        )}
      </section>

      <TodoVerificationAttempts detail={attempts} error={attemptsError} />

      <AcceptanceCriteria dir={dir} todo={todo} onChanged={onChanged} />
    </div>
  );
}
