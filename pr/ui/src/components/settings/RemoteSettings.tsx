import { useState } from 'react';
import { useMutation, useQuery } from '@tanstack/react-query';
import { Button, InputField, JsonSchemaForm, Modal, type JsonSchemaObject, type JsonSchemaProperty } from '@flanksource/clicky-ui/components';
import { UiAdd, UiEdit, UiTrash } from '@flanksource/clicky-ui/icons';
import { fetchJSON, mutationJSON } from '../../query';
import type { TraceSource } from './provenance';
import { RemoteRules, type RemoteRule } from './RemoteRules';

type Fields = Record<string, unknown>;

export interface RemoteConfig {
  runners?: Record<string, Fields>;
  rules?: RemoteRule[];
  env?: { forward?: string[]; set?: Record<string, string> };
}

export interface RemoteCatalog {
  schema: JsonSchemaObject;
  defaults: Fields;
  frameworks: string[];
  aliases: Record<string, string>;
  linters: string[];
  os: string;
}

interface Props {
  envSchema: JsonSchemaProperty;
  value: RemoteConfig;
  onChange: (value: RemoteConfig) => void;
  /** The layers of the project whose file is edited; unset for the user's own file. */
  sources?: TraceSource[];
  path: string;
}

const kinds: Record<string, string> = {
  proxy: 'Proxy', ssh: 'SSH', https: 'HTTPS', docker: 'Docker or Podman', kubernetes: 'Kubernetes',
};

function describe(runner: Fields) {
  const kind = Object.keys(kinds).find(key => runner[key]) ?? '';
  const target = (runner[kind] ?? {}) as { url?: string; image?: string };
  return { label: kinds[kind] ?? 'Unknown kind', target: target.url ?? target.image ?? '' };
}

function inheritedRunners(sources: TraceSource[] = [], path: string) {
  const own = sources.findIndex(source => source.path === path);
  const earlier = own < 0 ? sources : sources.slice(0, own);
  return [...new Set(earlier.flatMap(source => Object.keys((source.config.remote as RemoteConfig | undefined)?.runners ?? {})))].sort();
}

interface Editing { name: string; base: Fields; values: Fields; isNew: boolean }

export function RemoteSettings({ envSchema, value, onChange, sources, path }: Props) {
  const runners = value.runners ?? {};
  const [editing, setEditing] = useState<Editing>();
  const catalog = useQuery({
    queryKey: ['settings', 'remote'],
    queryFn: ({ signal }) => fetchJSON<RemoteCatalog>({ url: '/api/settings/remote', signal, context: 'Load remote settings' }),
  });
  const edit = useMutation({
    mutationFn: async (name: string) => ({
      name, base: runners[name], isNew: false,
      values: await mutationJSON<Fields>({ url: '/api/settings/remote/runner/form', method: 'POST', body: runners[name], context: 'Open runner' }),
    }),
    onSuccess: setEditing,
  });
  const inherited = inheritedRunners(sources, path);
  const setRunners = (next: Record<string, Fields>) =>
    onChange({ ...value, runners: Object.keys(next).length ? next : undefined });

  if (catalog.error) return <p role="alert" className="text-sm text-destructive">{catalog.error.message}</p>;
  if (!catalog.data) return <p role="status" className="text-sm text-muted-foreground">Loading remote settings…</p>;

  return (
    <div className="space-y-density-4">
      <p className="text-xs text-muted-foreground">
        This registers a runner that already exists. To install gavel on a new host, use <code>gavel remote add</code>.
        {inherited.length > 0 && ` Inherited: ${inherited.join(', ')}.`}
      </p>
      <ul className="divide-y divide-border rounded-md border border-border empty:hidden">
        {Object.entries(runners).map(([name, runner]) => {
          const { label, target } = describe(runner);
          return (
            <li key={name} className="flex items-center gap-3 px-3 py-2 text-sm">
              <span className="font-medium">{name}</span>
              <span className="text-xs text-muted-foreground">{label}</span>
              <span className="min-w-0 flex-1 truncate font-mono text-xs text-muted-foreground">{target}</span>
              <Button size="icon" variant="ghost" aria-label={'Edit ' + name} disabled={edit.isPending} onClick={() => edit.mutate(name)}><UiEdit /></Button>
              <Button size="icon" variant="ghost" aria-label={'Remove ' + name} onClick={() => {
                const { [name]: _, ...rest } = runners;
                setRunners(rest);
              }}><UiTrash /></Button>
            </li>
          );
        })}
      </ul>
      {edit.error && <p role="alert" className="text-sm text-destructive">{edit.error.message}</p>}
      <Button size="sm" variant="outline" onClick={() => setEditing({ name: '', base: {}, values: catalog.data.defaults, isNew: true })}>
        <UiAdd /> Add runner
      </Button>
      {editing && <RunnerDialog initial={editing} schema={catalog.data.schema} taken={Object.keys(runners)} inherited={inherited}
        close={() => setEditing(undefined)}
        save={(name, runner) => { setRunners({ ...runners, [name]: runner }); setEditing(undefined); }} />}
      <RemoteRules catalog={catalog.data} rules={value.rules ?? []}
        runners={[...new Set([...Object.keys(runners), ...inherited])].sort()}
        onChange={rules => onChange({ ...value, rules: rules.length ? rules : undefined })} />
      <JsonSchemaForm size="sm" applyDefaults={false} showPreferencesMenu={false} persistPreferences={false}
        schema={{ type: 'object', properties: { env: { ...envSchema, title: 'Environment for every runner' } } }}
        value={{ env: value.env }} onChange={next => onChange({ ...value, env: next.env as RemoteConfig['env'] })} />
    </div>
  );
}

interface DialogProps {
  initial: Editing;
  schema: JsonSchemaObject;
  taken: string[];
  inherited: string[];
  close: () => void;
  save: (name: string, runner: Fields) => void;
}

function RunnerDialog({ initial, schema, taken, inherited, close, save }: DialogProps) {
  const [name, setName] = useState(initial.name);
  const [values, setValues] = useState(initial.values);
  const check = useMutation({
    mutationFn: () => mutationJSON<Fields>({
      url: '/api/settings/remote/runner', method: 'POST', body: { name, base: initial.base, values }, context: 'Check runner',
    }),
    onSuccess: runner => save(name, runner),
  });
  const exists = initial.isNew && taken.includes(name);
  const error = exists ? 'This file already has a runner with that name.' : check.error?.message;
  return (
    <Modal open size="lg" title={initial.isNew ? 'Add runner' : 'Edit ' + initial.name} onClose={close} footer={<>
      <Button variant="ghost" onClick={close}>Cancel</Button>
      <Button disabled={!name || exists || check.isPending} onClick={() => check.mutate()}>{initial.isNew ? 'Add' : 'Update'}</Button>
    </>}>
      <div className="space-y-density-3 text-sm">
        {initial.isNew && (
          <label className="grid gap-1 font-medium">Name
            <InputField required maxLength={50} value={name} onChange={setName} />
          </label>
        )}
        {inherited.includes(name) && <p role="status">In this project, it replaces the inherited runner completely.</p>}
        <JsonSchemaForm schema={schema} value={values} onChange={setValues} size="sm" applyDefaults={false}
          showPreferencesMenu={false} persistPreferences={false} />
        {error && <p role="alert" className="whitespace-pre-wrap break-words text-destructive">{error}</p>}
        <p className="text-xs text-muted-foreground">Nothing is written until you save the settings.</p>
      </div>
    </Modal>
  );
}
