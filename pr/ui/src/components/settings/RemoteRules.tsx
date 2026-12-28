import { useState } from 'react';
import { useMutation } from '@tanstack/react-query';
import { AccordionList, Button, InputField, Modal, MultiSelect, Select } from '@flanksource/clicky-ui/components';
import { mutationJSON } from '../../query';
import type { RemoteCatalog } from './RemoteSettings';
import { ChipsEditor } from './widgets/ChipsEditor';

export interface RemoteRule {
  name?: string;
  runner: string;
  frameworks?: string[];
  linters?: string[];
  paths?: string[];
  when?: string;
}

interface Props {
  catalog: RemoteCatalog;
  runners: string[];
  rules: RemoteRule[];
  onChange: (rules: RemoteRule[]) => void;
}

const orUnset = (items: string[]) => (items.length ? items : undefined);

// A rule may spell a framework by an alias, but a run gives conditions its canonical name.
const canonical = (catalog: RemoteCatalog, name: string) => catalog.aliases[name.trim().toLowerCase()] ?? name;

// A rule's own spelling stands in for the canonical name, so that choosing
// another framework doesn't rewrite it.
function frameworkChoices(catalog: RemoteCatalog, selected: string[]) {
  const spelled = new Map(selected.map(name => [canonical(catalog, name), name]));
  return catalog.frameworks.map(name => spelled.get(name) ?? name);
}

function NamesPicker({ label, choices, value, onChange }: {
  label: string; choices: string[]; value: string[]; onChange: (names: string[]) => void;
}) {
  return (
    <div className="grid min-w-0 gap-1">{label}
      <MultiSelect ariaLabel={label} value={value} onChange={onChange}
        options={[...new Set([...choices, ...value])].map(name => ({ value: name, label: name }))} />
    </div>
  );
}

export function RemoteRules({ catalog, runners, rules, onChange }: Props) {
  return (
    <section aria-label="Offload rules" className="space-y-2 border-t border-border pt-3">
      <h3 className="text-sm font-medium">Offload rules</h3>
      <p className="text-xs text-muted-foreground">
        A rule runs the frameworks and linters it lists on its runner. The first matching rule wins. A rule with changed paths never matches a run without changed files.
      </p>
      {!runners.length && <p className="text-xs">Add a runner first.</p>}
      <AccordionList<RemoteRule> items={rules} onChange={onChange} allowRemove allowReorder allowDuplicate
        size="sm" density="compact" addLabel="Add rule"
        onCreate={runners.length ? () => ({ runner: '' }) : undefined}
        itemLabel={({ index }) => 'rule ' + (index + 1)}
        renderHeader={({ item, index }) => <>
          <span>{item.name || 'Rule ' + (index + 1)}</span>
          <span className="min-w-0 truncate text-muted-foreground">{[...item.frameworks ?? [], ...item.linters ?? []].join(', ')}</span>
          <span className={runners.includes(item.runner) ? 'ml-auto' : 'ml-auto text-destructive'}>
            {item.runner || 'Choose a runner'}{item.runner && !runners.includes(item.runner) && ' (missing)'}
          </span>
        </>}
        renderBody={({ item, onChange: update }) => (
          <div className="grid gap-3 text-xs sm:grid-cols-2">
            <label className="grid gap-1">Name
              <InputField value={item.name ?? ''} onChange={name => update({ ...item, name: name || undefined })} />
            </label>
            <label className="grid gap-1">Runner
              <Select required aria-label="Runner" value={item.runner} onChange={e => update({ ...item, runner: e.currentTarget.value })}>
                <option value="" disabled>Choose a runner</option>
                {item.runner && !runners.includes(item.runner) && <option disabled value={item.runner}>{item.runner} (missing)</option>}
                {runners.map(runner => <option key={runner} value={runner}>{runner}</option>)}
              </Select>
            </label>
            <NamesPicker label="Frameworks" choices={frameworkChoices(catalog, item.frameworks ?? [])} value={item.frameworks ?? []}
              onChange={names => update({ ...item, frameworks: orUnset(names) })} />
            <NamesPicker label="Linters" choices={catalog.linters} value={item.linters ?? []}
              onChange={names => update({ ...item, linters: orUnset(names) })} />
            <div className="space-y-1 sm:col-span-2">
              <div>Changed paths</div>
              <ChipsEditor items={item.paths ?? []} onChange={paths => update({ ...item, paths: orUnset(paths) })} />
            </div>
            <div className="space-y-1 sm:col-span-2">
              <div>Condition</div>
              <div className="flex items-center gap-2">
                <InputField aria-label="Condition" placeholder="ci && os == 'darwin'" value={item.when ?? ''} onChange={when => update({ ...item, when: when || undefined })} />
                <TryCondition rule={{ ...item, frameworks: (item.frameworks ?? []).map(name => canonical(catalog, name)) }} os={catalog.os} apply={when => update({ ...item, when })} />
              </div>
            </div>
          </div>
        )} />
    </section>
  );
}

function TryCondition({ rule, os, apply }: { rule: RemoteRule; os: string; apply: (when: string) => void }) {
  const [open, setOpen] = useState(false);
  return <>
    <Button size="sm" variant="outline" onClick={() => setOpen(true)}>Try it</Button>
    {open && <ConditionDialog rule={rule} os={os} apply={apply} close={() => setOpen(false)} />}
  </>;
}

const names = (input: string) => input.split(',').map(item => item.trim()).filter(Boolean);

function variables(input: string) {
  const env: Record<string, string> = {};
  for (const line of input.split('\n').filter(text => text.trim())) {
    const split = line.indexOf('=');
    if (split < 1) throw new Error('Write each variable as NAME=value.');
    env[line.slice(0, split).trim()] = line.slice(split + 1);
  }
  return env;
}

function ConditionDialog({ rule, os, apply, close }: {
  rule: RemoteRule; os: string; apply: (when: string) => void; close: () => void;
}) {
  const [draft, setDraft] = useState({
    when: rule.when ?? '', os, ci: false, changed: '', env: '',
    frameworks: (rule.frameworks ?? []).join(', '), linters: (rule.linters ?? []).join(', '),
  });
  const preview = useMutation({
    mutationFn: async () => mutationJSON<{ matches: boolean }>({
      url: '/api/settings/remote/when', method: 'POST', context: 'Evaluate condition',
      body: {
        ...draft, env: variables(draft.env), changed: names(draft.changed),
        frameworks: names(draft.frameworks), linters: names(draft.linters),
      },
    }),
  });
  function change(patch: Partial<typeof draft>) {
    preview.reset();
    setDraft({ ...draft, ...patch });
  }
  return (
    <Modal open onClose={close} title="Try a condition" size="md" footer={<>
      <Button variant="ghost" onClick={close}>Cancel</Button>
      <Button variant="outline" disabled={preview.isPending || !draft.when.trim() || !draft.os.trim()} onClick={() => preview.mutate()}>Evaluate</Button>
      <Button disabled={!preview.isSuccess} onClick={() => { apply(draft.when); close(); }}>Use expression</Button>
    </>}>
      <div className="grid gap-3 text-sm sm:grid-cols-2">
        <label className="grid gap-1 sm:col-span-2">Expression
          <InputField required as="textarea" rows={3} placeholder="ci && 'eslint' in linters" value={draft.when} onChange={when => change({ when })} />
        </label>
        <p className="text-xs text-muted-foreground sm:col-span-2">Only the expression is saved. The rest is a sample to try it on. Separate names with commas.</p>
        <label className="grid gap-1">OS<InputField required value={draft.os} onChange={value => change({ os: value })} /></label>
        <label className="flex items-center gap-2"><input type="checkbox" checked={draft.ci} onChange={e => change({ ci: e.currentTarget.checked })} />CI</label>
        <label className="grid gap-1">Frameworks<InputField value={draft.frameworks} onChange={frameworks => change({ frameworks })} /></label>
        <label className="grid gap-1">Linters<InputField value={draft.linters} onChange={linters => change({ linters })} /></label>
        <label className="grid gap-1 sm:col-span-2">Changed files<InputField value={draft.changed} onChange={changed => change({ changed })} /></label>
        <label className="grid gap-1 sm:col-span-2">Environment<InputField as="textarea" placeholder="STAGE=test" value={draft.env} onChange={env => change({ env })} /></label>
        {preview.error && <p role="alert" className="whitespace-pre-wrap break-words text-destructive sm:col-span-2">{preview.error.message}</p>}
        {preview.data && <p role="status" className="font-medium sm:col-span-2">{preview.data.matches ? 'The condition matches' : "The condition doesn't match"}</p>}
      </div>
    </Modal>
  );
}
