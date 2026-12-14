import { useState } from 'react';
import { useMutation, useQuery } from '@tanstack/react-query';
import { AccordionList, Button, InputField, Modal, Select, TriStateMultiSelect } from '@flanksource/clicky-ui/components';
import { fetchJSON, mutationJSON } from '../../query';
import { ChipsEditor } from './widgets/ChipsEditor';

export interface RemoteRule {
  name?: string;
  runner: string;
  frameworks?: string[];
  linters?: string[];
  paths?: string[];
  when?: string;
}

type Catalog = { frameworks: string[]; aliases: Record<string, string>; linters: string[]; os: string };
interface Props {
  runners: string[];
  rules: RemoteRule[];
  onChange: (rules: RemoteRule[]) => void;
}

export function RemoteRules({ runners, rules, onChange }: Props) {
  const catalog = useQuery({
    queryKey: ['settings', 'remote'],
    queryFn: ({ signal }) => fetchJSON<Catalog>({ url: '/api/settings/remote', signal, context: 'Load routing choices' }),
  });

  return (
    <section aria-label="Routing rules" className="space-y-2 border-t border-border pt-3">
      <h3 className="text-sm font-medium">Routing rules</h3>
      <p className="text-xs text-muted-foreground">
        The first matching rule wins. Select once to include and again to exclude. Exclusions alone select everything else in that list.
      </p>
      {catalog.error && <p role="alert" className="text-destructive">{catalog.error.message}</p>}
      {!runners.length && <p className="text-xs">Add a runner to route tests or linters.</p>}
      <AccordionList<RemoteRule> items={rules} onChange={onChange} allowRemove allowReorder allowDuplicate
        size="sm" density="compact" addLabel="Add rule"
        onCreate={runners.length ? () => ({ runner: '' }) : undefined}
        itemLabel={({ index }) => 'rule ' + (index + 1)}
        renderHeader={({ item, index }) => <>
          <span>{item.name || 'Rule ' + (index + 1)}</span>
          <span className="text-muted-foreground">{[...item.frameworks ?? [], ...item.linters ?? []].join(', ')}</span>
          <span className={runners.includes(item.runner) ? 'ml-auto' : 'ml-auto text-destructive'}>
            {item.runner || 'Choose runner'}{item.runner && !runners.includes(item.runner) && ' (missing)'}
          </span>
        </>}
        renderBody={({ item, onChange: update }) => (
          <div className="grid gap-3 text-xs sm:grid-cols-2">
            <label className="grid gap-1">Name
              <InputField value={item.name ?? ''} onChange={name => update({ ...item, name })} />
            </label>
            <label className="grid gap-1">Runner
              <Select required aria-label="Runner" value={item.runner} onChange={e => update({ ...item, runner: e.currentTarget.value })}>
                <option value="" disabled>Choose runner</option>
                {item.runner && !runners.includes(item.runner) && <option disabled value={item.runner}>{item.runner} (missing)</option>}
                {runners.map(runner => <option key={runner} value={runner}>{runner}</option>)}
              </Select>
            </label>
            {catalog.data && (['frameworks', 'linters'] as const).map(key => {
              const value: Record<string, 'include' | 'exclude'> = {};
              for (const name of item[key] ?? []) value[name.replace(/^-/, '')] = name.startsWith('-') ? 'exclude' : 'include';
              const label = key === 'frameworks' ? 'Frameworks' : 'Linters';
              const selected = Object.keys(value);
              const aliases = new Map(selected.map(name => [catalog.data.aliases[name.trim().toLowerCase()], name]));
              const choices = key === 'frameworks' ? catalog.data.frameworks.map(name => aliases.get(name) ?? name) : catalog.data.linters;
              const options = [...new Set([...choices, ...selected])];
              return <div key={key} className="min-w-0 space-y-1">
                <div>{label}</div>
                <TriStateMultiSelect label={label} options={options.map(name => ({ value: name, label: name }))}
                  value={value} allowCustomValue={key === 'linters'}
                  onChange={next => update({ ...item, [key]: Object.entries(next).map(([name, state]) => state === 'exclude' ? '-' + name : name) })} />
              </div>;
            })}
            <div className="space-y-1 sm:col-span-2">
              <div>Changed paths</div>
              <ChipsEditor items={item.paths ?? []} onChange={paths => update({ ...item, paths })} />
            </div>
            <div className="space-y-1 sm:col-span-2">
              <div>When</div>
              <div className="flex items-center gap-2">
                <InputField aria-label="When" value={item.when ?? ''} onChange={when => update({ ...item, when })} />
                {catalog.data && <Playground rule={item} os={catalog.data.os} apply={when => update({ ...item, when })} />}
              </div>
            </div>
          </div>
        )} />
    </section>
  );
}

const names = (input: string) => input.split(',').map(item => item.trim()).filter(Boolean);

function Playground({ rule, os, apply }: { rule: RemoteRule; os: string; apply: (when: string) => void }) {
  const [open, setOpen] = useState(false);
  return <>
    <Button size="sm" variant="outline" onClick={() => setOpen(true)}>CEL playground</Button>
    {open && <SampleForm rule={rule} os={os} apply={apply} close={() => setOpen(false)} />}
  </>;
}

function SampleForm({ rule, os, apply, close }: {
  rule: RemoteRule; os: string; apply: (when: string) => void; close: () => void;
}) {
  const [draft, setDraft] = useState({
    when: rule.when ?? '', os, ci: false, changed: '', env: '',
    frameworks: rule.frameworks?.filter(v => !v.startsWith('-')).join(', ') ?? '',
    linters: rule.linters?.filter(v => !v.startsWith('-')).join(', ') ?? '',
  });
  const preview = useMutation({
    mutationFn: async () => {
      const env: Record<string, string> = {};
      for (const line of draft.env.split('\n').filter(v => v.trim())) {
        const split = line.indexOf('=');
        if (split < 1) throw new Error('Use NAME=value on each environment line.');
        env[line.slice(0, split).trim()] = line.slice(split + 1);
      }
      return mutationJSON<{ matches: boolean }>({
        url: '/api/settings/remote/when', method: 'POST', context: 'Evaluate condition',
        body: { ...draft, env, changed: names(draft.changed), frameworks: names(draft.frameworks), linters: names(draft.linters) },
      });
    },
  });
  function change(patch: Partial<typeof draft>) {
    preview.reset();
    setDraft({ ...draft, ...patch });
  }
  return (
    <Modal open onClose={close} title="CEL playground" size="md" footer={<>
      <Button variant="ghost" onClick={close}>Cancel</Button>
      <Button variant="outline" disabled={preview.isPending || !draft.when.trim() || !draft.os.trim()} onClick={() => preview.mutate()}>Evaluate</Button>
      <Button disabled={!preview.isSuccess} onClick={() => { apply(draft.when); close(); }}>Use expression</Button>
    </>}>
      <div className="grid gap-3 text-sm sm:grid-cols-2">
        <label className="grid gap-1 sm:col-span-2">Expression
          <InputField required as="textarea" rows={3} placeholder="ci && 'eslint' in linters" value={draft.when} onChange={when => change({ when })} />
        </label>
        <p className="text-xs text-muted-foreground sm:col-span-2">Only the expression is saved. Use comma-separated sample lists and fictional environment values.</p>
        <label className="grid gap-1">OS<InputField required value={draft.os} onChange={os => change({ os })} /></label>
        <label className="flex items-center gap-2"><input type="checkbox" checked={draft.ci} onChange={e => change({ ci: e.currentTarget.checked })} />CI</label>
        <label className="grid gap-1">Frameworks<InputField value={draft.frameworks} onChange={frameworks => change({ frameworks })} /></label>
        <label className="grid gap-1">Linters<InputField value={draft.linters} onChange={linters => change({ linters })} /></label>
        <label className="grid gap-1 sm:col-span-2">Changed files<InputField value={draft.changed} onChange={changed => change({ changed })} /></label>
        <label className="grid gap-1 sm:col-span-2">Environment<InputField as="textarea" placeholder="STAGE=test" value={draft.env} onChange={env => change({ env })} /></label>
        {preview.error && <p role="alert" className="whitespace-pre-wrap break-words text-destructive sm:col-span-2">{preview.error.message}</p>}
        {preview.data && <p role="status" className="font-medium sm:col-span-2">{preview.data.matches ? 'Condition matched' : 'Condition did not match'}</p>}
      </div>
    </Modal>
  );
}
