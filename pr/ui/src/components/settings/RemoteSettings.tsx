import { useState } from 'react';
import { AccordionList, Button, InputField, JsonSchemaForm, Modal, type JsonSchemaObject, type JsonSchemaProperty, type PreExtension } from '@flanksource/clicky-ui/components';
import { UiAdd, UiBoxes, UiCloud, UiGlobe, UiServer, UiTerminal, UiTrash } from '@flanksource/clicky-ui/icons';
import type { TraceSource } from './provenance';
import { SubstrateSetup } from './SubstrateSetup';

import { RemoteRules, type RemoteRule } from './RemoteRules';

type Runner = Record<string, unknown>;
export interface RemoteConfig {
  runners?: Record<string, Runner>;
  rules?: RemoteRule[];
  env?: Record<string, unknown>;
}

interface Props {
  schema: JsonSchemaProperty;
  value: RemoteConfig;
  onChange: (value: RemoteConfig) => void;
  sources?: TraceSource[];
  path: string;
}

// Show effective defaults on switches and pickers without writing them on unrelated edits.
const displayDefault: PreExtension = field =>
  field.value === undefined && (field.schema.type === 'boolean' || field.schema.enum)
    ? { ...field, value: field.schema.default }
    : field;
const formProps = { size: 'sm' as const, applyDefaults: false, pre: [displayDefault], showPreferencesMenu: false, persistPreferences: false };
const labels: Record<string, string> = {
  ssh: 'SSH runner or proxy', https: 'HTTPS', docker: 'Docker or Podman', kubernetes: 'Kubernetes',
  substrate: 'Substrate',
};

function runnerSchema(schema: JsonSchemaProperty, kind: string): JsonSchemaObject {
  const fields = schema.properties!;
  const properties: Record<string, JsonSchemaProperty> = {
    [kind]: { ...fields[kind], title: labels[kind], 'x-object-display': 'flat' },
  };
  if (kind !== 'https') {
    if (kind !== 'ssh') properties.workdir = fields.workdir;
    const sync = fields.sync.properties!;
    properties.sync = kind === 'ssh'
      ? { ...fields.sync, properties: { down: sync.down, links: sync.links } }
      : fields.sync;
  }
  properties.env = fields.env;
  return { type: 'object', properties, required: [kind], 'x-order': Object.keys(properties) };
}

const icons: Record<string, typeof UiServer> = {
  ssh: UiTerminal, https: UiGlobe, docker: UiBoxes, kubernetes: UiServer, substrate: UiCloud,
};

function endpoint(entry: Runner, kind: string) {
  const target = entry[kind] as { url?: string; image?: string; backend?: string };
  return target.url ?? target.image ?? target.backend ?? '';
}

function RunnerForm({ schema, kind, entry, onChange }: {
  schema: JsonSchemaProperty; kind: string; entry: Runner; onChange: (value: Runner) => void;
}) {
  return (
    <div className="space-y-density-3">
      {kind === 'substrate' && <SubstrateSetup backend={endpoint(entry, kind)} />}
      <JsonSchemaForm {...formProps} schema={runnerSchema(schema, kind)} value={entry} onChange={onChange} />
    </div>
  );
}

function runnerError(name: string, kind: string, entry: Runner, runners: Record<string, Runner>) {
  if (Object.hasOwn(runners, name)) return 'This layer already has a runner with that name.';
  if (!/^[a-z0-9]([-a-z0-9]*[a-z0-9])?$/.test(name)) return 'Use lowercase letters, digits and internal hyphens.';
  const value = endpoint(entry, kind);
  if (!value.trim()) return 'Complete the required connection fields.';
  if (kind === 'https' || kind === 'ssh') {
    const url = URL.parse(value);
    if (!url?.hostname || url.protocol !== kind + ':' || url.password) return 'Enter a valid ' + kind + ':// URL without a password.';
  }
  return '';
}

interface WizardProps {
  kinds: string[];
  schema: JsonSchemaProperty;
  runners: Record<string, Runner>;
  inherited: Set<string>;
  close: () => void;
  add: (name: string, entry: Runner) => void;
}

function RunnerWizard({ kinds, schema, runners, inherited, close, add }: WizardProps) {
  const [kind, setKind] = useState('');
  const [name, setName] = useState('');
  const [draft, setDraft] = useState<Runner>({});
  const [review, setReview] = useState(false);
  const entry = kind === 'substrate' && !Object.hasOwn(draft.substrate ?? {}, 'backend')
    ? { ...draft, substrate: { backend: name } } : draft;
  const error = kind && runnerError(name, kind, entry, runners);
  return (
    <Modal open title="Add runner" size="lg" onClose={close} footer={<>
      <Button variant="ghost" onClick={close}>Cancel</Button>
      {kind && <Button variant="outline" onClick={() => review ? setReview(false) : setKind('')}>Back</Button>}
      {kind && <Button disabled={!!error} onClick={() => review ? add(name, entry) : setReview(true)}>
        {review ? 'Add runner' : 'Review'}
      </Button>}
    </>}>
      {!kind ? <div className="space-y-3">
        <h3 className="text-sm font-medium">Choose a runner type</h3>
        <div className="grid gap-3 sm:grid-cols-2">
          {kinds.map(key => {
            const Icon = icons[key];
            return <button key={key} type="button" onClick={() => { setKind(key); setDraft({ [key]: {} }); }}
              className="flex gap-3 rounded-lg border border-border p-4 text-left text-sm hover:border-primary hover:bg-muted/50">
              <Icon className="size-5 shrink-0 text-primary" />
              <span className="font-medium">{labels[key]}
                <span className="mt-1 block text-xs font-normal text-muted-foreground">{schema.properties![key].description}</span>
              </span>
            </button>;
          })}
        </div>
      </div> : <div className="space-y-density-3 text-sm">
        <h3 className="font-semibold">{labels[kind]}</h3>
        {inherited.has(name) && <p role="status">This replaces the inherited runner’s entire configuration in this project.</p>}
        {review ? <>
          <dl className="grid grid-cols-[auto_1fr] gap-3 rounded-md bg-muted p-3">
            <dt>Runner name</dt><dd>{name}</dd>
            <dt>{kind === 'substrate' ? 'Backend' : ['docker', 'kubernetes'].includes(kind) ? 'Image' : 'URL'}</dt>
            <dd className="break-all font-mono">{endpoint(entry, kind)}</dd>
          </dl>
          <p>Adding this runner updates the draft. Save changes in settings to register it.</p>
        </> : <>
          <label className="flex flex-col gap-1 font-medium">Runner name
            <InputField required maxLength={50} value={name} onChange={setName} />
          </label>
          <RunnerForm schema={schema} kind={kind} entry={entry} onChange={setDraft} />
          {name && error && <p role="alert" className="text-destructive">{error}</p>}
        </>}
      </div>}
    </Modal>
  );
}

export function RemoteSettings({ schema, value, onChange, sources, path }: Props) {
  const [adding, setAdding] = useState(false);
  const [expanded, setExpanded] = useState<number | null>(null);
  const { runners = {}, rules = [], ...shared } = value;
  const fields = schema.properties!;
  const runner = fields.runners.additionalProperties as JsonSchemaProperty;
  const kinds = runner.oneOf!.flatMap(branch => branch.required!);
  const inherited = new Set<string>();
  for (const source of sources ?? []) {
    if (source.path === path) break;
    const remote = source.config.remote as RemoteConfig | undefined;
    for (const key of Object.keys(remote?.runners ?? {})) inherited.add(key);
  }
  const items = Object.entries(runners).map(([name, entry]) => {
    const kind = kinds.find(k => entry[k] != null);
    if (!kind) throw new Error('Unknown runtime for runner ' + name);
    return { name, entry, kind };
  });

  return (
    <div className="space-y-density-4">
      <p className="text-xs text-muted-foreground">
        Use the SSH URL for an existing runner or Gavel Proxy. Saving registers the endpoint without installing software.
        {inherited.size > 0 && <> Inherited runners: {[...inherited].sort().join(', ')}. Adding the same name replaces its entire configuration for this project.</>}
      </p>
      <AccordionList items={items} size="sm" density="compact" expanded={expanded} onExpandedChange={setExpanded}
        renderHeader={({ item }) => <>
          <span className="font-medium">{item.name} · {labels[item.kind]}</span>
          <span className="min-w-0 truncate font-mono text-xs text-muted-foreground">{endpoint(item.entry, item.kind)}</span>
        </>}
        renderActions={({ item }) => (
          <Button size="icon" variant="ghost" aria-label={'Remove ' + item.name} onClick={() => {
            const next = { ...runners };
            delete next[item.name];
            setExpanded(null);
            onChange({ ...value, runners: Object.keys(next).length ? next : undefined });
          }}><UiTrash /></Button>
        )}
        renderBody={({ item }) => <RunnerForm schema={runner} kind={item.kind} entry={item.entry}
          onChange={entry => onChange({ ...value, runners: { ...runners, [item.name]: entry } })} />} />
      <Button size="sm" variant="outline" onClick={() => setAdding(true)}><UiAdd /> Add runner</Button>
      {adding && <RunnerWizard kinds={kinds} schema={runner} runners={runners} inherited={inherited}
        close={() => setAdding(false)} add={(name, entry) => {
          onChange({ ...value, runners: { ...runners, [name]: entry } });
          setExpanded(items.length);
          setAdding(false);
        }} />}
      <RemoteRules rules={rules} runners={[...new Set([...Object.keys(runners), ...inherited])].sort()}
        onChange={next => onChange({ ...value, rules: next.length ? next : undefined })} />
      <JsonSchemaForm {...formProps}
        schema={{ type: 'object', properties: { env: { ...fields.env, title: 'Shared environment' } } }}
        value={shared} onChange={next => onChange({ ...value, env: next.env as RemoteConfig['env'] })} />
    </div>
  );
}
