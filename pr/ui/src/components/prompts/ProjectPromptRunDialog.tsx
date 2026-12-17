import { useMemo, useState } from 'react';
import { useQuery } from '@tanstack/react-query';
import { compactAISpecRuntime, SpecRuntimeBar, type AISpecRuntimeValue, type PromptCatalogEntry } from '@flanksource/clicky-ui/ai';
import { Button, Combobox, Field, JsonSchemaForm, Modal, type JsonSchemaObject, type LookupFetcher } from '@flanksource/clicky-ui/components';
import { ActionError } from '@flanksource/clicky-ui/data';
import { createOperationsApiClient, useOperationLookupFetcher } from '@flanksource/clicky-ui/rpc';
import { chatModelsQuery, chatRuntimesQuery } from '../oneShotQueries';
import { inputClass } from '../todos/format';
import { usePromptRun } from '../promptRun';
import { promptCatalogQuery, runnablePromptName, runnablePromptOptions, scopeQueryFor } from './promptCatalog';

const pathVariables = new Set(['path', 'file', 'files', 'paths', 'target', 'folder']);
// `worktree` is deliberately absent: the project checkout is the main checkout,
// and a prompt asking for a worktree wants a different one picked by the user.
const dirVariables = new Set(['dir', 'cwd', 'workdir', 'workDir', 'repo', 'root']);
const projectVariables = new Set(['project', 'projectName']);

// promptVariableDefaults prefills a prompt's declared variables from where it was
// launched: the selected file or folder, the project and its checkout.
export function promptVariableDefaults({ variables, project, workDir, path }: {
  variables: readonly string[];
  project: string;
  workDir: string;
  path: string;
}): Record<string, string> {
  return Object.fromEntries(variables.map(name => [name,
    pathVariables.has(name) ? path
      : dirVariables.has(name) ? workDir
        : projectVariables.has(name) ? project
          : '',
  ]));
}

// A catalog entry carries the prompt's frontmatter `input.schema` and its
// effective spec when it declares them; the shared PromptCatalogEntry type
// predates both.
type RunnablePromptEntry = PromptCatalogEntry & { inputSchema?: JsonSchemaObject; spec?: { setup?: { cwd?: string } } };

// promptSchemaDefaults is the starting form value for a declared input schema:
// each property's schema `default`, overlaid by what the launch point knows
// (selected path, checkout, project). A blank launch default never overwrites a
// schema default. Only names the schema declares are filled.
export function promptSchemaDefaults({ schema, project, workDir, path }: {
  schema: JsonSchemaObject;
  project: string;
  workDir: string;
  path: string;
}): Record<string, string> {
  const properties = schema.properties ?? {};
  const launched = promptVariableDefaults({ variables: Object.keys(properties), project, workDir, path });
  return Object.fromEntries(Object.entries(properties).map(([name, property]) => {
    const schemaDefault = property.default === undefined ? '' : String(property.default);
    return [name, launched[name] || schemaDefault];
  }));
}

// promptRunVariables is what a run is started with: every declared property as
// a string (a cleared field is the empty string), nothing the schema omits.
function promptRunVariables(schema: JsonSchemaObject, value: Record<string, unknown>): Record<string, string> {
  return Object.fromEntries(Object.keys(schema.properties ?? {}).map(name => [name, String(value[name] ?? '')]));
}

function missingRequired(schema: JsonSchemaObject, variables: Record<string, string>): string[] {
  return (schema.required ?? []).filter(name => !variables[name]?.trim());
}

// usePromptLookupFetcher resolves a schema's `x-clicky-lookup` fields against
// gavel's own API. A descriptor scoped by a `repo` the form has no field for is
// scoped to the run's checkout; a form field named `repo` wins.
function usePromptLookupFetcher(workDir: string): LookupFetcher {
  const client = useMemo(() => createOperationsApiClient(), []);
  const lookup = useOperationLookupFetcher(client);
  if (!lookup) throw new Error('the operations client exposes no lookup endpoint');
  return useMemo(() => request => lookup({ ...request, rootValue: { repo: workDir, ...request.rootValue } }), [lookup, workDir]);
}

// ProjectPromptRunDialog runs a catalog prompt in a project's checkout, for the
// whole project or one file or folder of it. A prompt that declares an input
// schema gets a schema-driven form (enums, descriptions, lookup pickers); one
// without falls back to a text input per template variable.
export function ProjectPromptRunDialog({ project, workDir, path = '', onClose }: {
  project: string;
  workDir: string;
  path?: string;
  onClose: () => void;
}) {
  const catalog = useQuery(promptCatalogQuery(scopeQueryFor(project)));
  const options = useMemo(() => runnablePromptOptions(catalog.data ?? []), [catalog.data]);
  const [prompt, setPrompt] = useState('');
  const [values, setValues] = useState<Record<string, unknown>>({});
  const [runtime, setRuntime] = useState<AISpecRuntimeValue>({});
  const [finished, setFinished] = useState('');
  const entry: RunnablePromptEntry | undefined = prompt ? catalog.data?.find(item => runnablePromptName(item) === prompt) : undefined;
  const models = useQuery({ ...chatModelsQuery(), enabled: !!entry });
  const families = useQuery({ ...chatRuntimesQuery(), enabled: !!entry });
  const runtimeError = models.error ?? families.error;
  const schema = entry?.inputSchema;
  const declared = entry?.variables;
  const formValue = useMemo(() => ({
    ...(schema ? promptSchemaDefaults({ schema, project, workDir, path }) : promptVariableDefaults({ variables: declared ?? [], project, workDir, path })),
    ...values,
  }), [schema, declared, project, workDir, path, values]);
  const variables = schema ? promptRunVariables(schema, formValue) : formValue as Record<string, string>;
  const missing = schema ? missingRequired(schema, variables) : [];
  const lookupFetcher = usePromptLookupFetcher(workDir);
  const run = usePromptRun({ prompt, label: `${prompt} run`, onSuccess: () => setFinished(prompt) });
  const subject = path || project;

  return <Modal open title={`Run prompt on ${subject}`} onClose={onClose}
    footer={<div className="flex justify-end gap-2">
      <Button variant="outline" onClick={onClose}>{run.active ? 'Close (keeps running)' : 'Close'}</Button>
      {run.state.status === 'running' && <Button variant="outline" onClick={() => void run.stop()}>Stop</Button>}
      <Button disabled={!entry || run.active || missing.length > 0} loading={run.active} onClick={() => {
        setFinished('');
        const spec = compactAISpecRuntime(runtime);
        // A request-layer setup.cwd outranks the prompt's own, so the project
        // checkout is supplied only when the prompt declares no working directory.
        void run.start(variables, { spec: entry?.spec?.setup?.cwd ? spec : { ...spec, setup: { ...spec.setup, cwd: workDir } } });
      }}>Run prompt</Button>
    </div>}>
    <div className="space-y-4 text-sm">
      <Field label="Prompt">
        <Combobox ariaLabel="Prompt" required options={options} loading={catalog.isPending} value={prompt} disabled={run.active}
          onChange={next => { setPrompt(next); setValues({}); setRuntime({}); }} />
      </Field>
      {catalog.error && <ActionError error={catalog.error} title="Could not load prompts" />}
      {entry?.description && <p className="text-muted-foreground">{entry.description}</p>}
      {entry && (runtimeError ? <ActionError error={runtimeError} title="Could not load prompt runtimes" /> : models.data && families.data
        ? <SpecRuntimeBar ariaLabel="Prompt runtime" models={models.data} families={families.data}
            effectiveModel={entry.effective?.model} effectiveMode={entry.effective?.mode}
            value={runtime} onChange={setRuntime} readOnly={run.active} />
        : <p role="status" className="text-muted-foreground">Loading prompt runtimes…</p>)}
      {schema
        ? <fieldset disabled={run.active} className="min-w-0">
          <JsonSchemaForm schema={schema} value={formValue} onChange={setValues} lookupFetcher={lookupFetcher}
            applyDefaults={false} size="sm" layout={{ mode: 'stacked' }} idPrefix={`prompt-${prompt}`}
            showPreferencesMenu={false} persistPreferences={false} />
        </fieldset>
        : (declared ?? []).map(name => (
          <Field key={name} label={name}>
            <input aria-label={name} className={inputClass} value={String(formValue[name] ?? '')} disabled={run.active}
              onChange={event => { const value = event.currentTarget.value; setValues(current => ({ ...current, [name]: value })); }} />
          </Field>
        ))}
      {entry && <p className="text-xs text-muted-foreground">Project checkout <span className="font-mono">{workDir}</span></p>}
      {run.state.status === 'starting' && <p role="status">Starting {prompt}…</p>}
      {run.state.status === 'running' && <p role="status">Running {prompt}{run.state.sessionId ? ` in session ${run.state.sessionId}` : ''}…</p>}
      {run.state.status === 'failed' && <ActionError error={run.state.error} />}
      {finished && !run.active && run.state.status === 'idle' && <p role="status" className="text-green-600">{finished} finished.</p>}
    </div>
  </Modal>;
}
