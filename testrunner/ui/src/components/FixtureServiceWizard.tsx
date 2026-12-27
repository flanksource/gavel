import { useState } from 'react';
import { Button, Modal, type FormExtension, type JsonSchemaProperty } from '@flanksource/clicky-ui/components';
import { FlanksourceIcon } from '@flanksource/clicky-ui/connections';
import { UiArrowLeft, UiDatabase, UiGitBranch, UiPackage, UiTerminal } from '@flanksource/clicky-ui/icons';
import { SERVICE_TYPES, freeName, nameProblem, serviceType, type ServiceRow, type ServiceType } from '../fixtureServices';
import { catalogEntry, catalogGroups } from '../serviceCatalog';
import { INPUT } from './FixtureEnv';
import { ServiceName, ServiceSettings } from './FixtureServiceSettings';

const ICONS = { deps: UiPackage, exec: UiTerminal, dbtest: UiDatabase, git: UiGitBranch } as const;
const CARD = 'flex min-w-0 items-center gap-3 rounded-md border border-border bg-background p-3 text-left hover:border-primary hover:bg-accent focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring';

/** What a service is, by its product's logo or its type's icon. */
export function ServiceIcon({ row }: { row: ServiceRow }) {
  const type = serviceType(row.entry);
  const logo = typeof row.entry.deps === 'string' ? catalogEntry(row.entry.deps).logo : undefined;
  if (logo) return <FlanksourceIcon name={logo} size={16} className="shrink-0" />;
  const Icon = ICONS[type?.id ?? 'deps'];
  return <Icon className="shrink-0" />;
}

interface WizardProps { schema: JsonSchemaProperty; others: string[]; extensions: FormExtension[]; onAdd: (row: ServiceRow) => void; onClose: () => void }

/** Asks what to start, then which one, then what it needs. The step changes only when it is added. */
export function ServiceWizard({ schema, others, extensions, onAdd, onClose }: WizardProps) {
  const [type, setType] = useState<ServiceType>();
  const [row, setRow] = useState<ServiceRow>();
  const start = (picked: ServiceType, name: string, entry: ServiceRow['entry']) => { setType(picked); setRow({ name: freeName(name, others), entry }); };
  const pickType = (picked: ServiceType) => (picked.id === 'deps' ? setType(picked) : start(picked, picked.name, picked.start));
  const pickService = (name: string) => start(type!, name.replace(/[^A-Za-z0-9_]+/g, '_'), { deps: name });
  const back = () => (row && type?.id === 'deps' ? setRow(undefined) : (setRow(undefined), setType(undefined)));
  const title = !type ? 'Add a service' : !row ? 'Which service?' : `Set up ${typeof row.entry.deps === 'string' ? catalogEntry(row.entry.deps).label : type.label.toLowerCase()}`;
  const steps = type?.id === 'deps' || !type ? 3 : 2;
  return (
    <Modal open onClose={onClose} title={title} subtitle={<span className="text-xs text-muted-foreground">{type ? `Step ${row ? steps : 2} of ${steps}` : 'Started before the steps that follow, and stopped at the end.'}</span>} size="lg"
      footer={(
        <div className="flex w-full items-center gap-2">
          {type && <Button type="button" size="sm" variant="ghost" onClick={back}><UiArrowLeft className="mr-1" />Previous</Button>}
          <span className="flex-1" />
          <Button type="button" size="sm" variant="outline" onClick={onClose}>Cancel</Button>
          {row && <Button type="button" size="sm" disabled={nameProblem(row.name, others) !== undefined} onClick={() => { onAdd(row); onClose(); }}>Add service</Button>}
        </div>
      )}>
      {!type ? <Types onPick={pickType} /> : !row ? <Catalog names={(schema.properties?.deps?.examples ?? []) as string[]} onPick={pickService} /> : (
        <div className="flex min-w-0 flex-col gap-3">
          <ServiceName row={row} others={others} readOnly={false} onChange={setRow} />
          <ServiceSettings type={type} entry={row.entry} schema={schema} readOnly={false} extensions={extensions} onChange={entry => setRow({ ...row, entry })} />
        </div>
      )}
    </Modal>
  );
}

function Types({ onPick }: { onPick: (type: ServiceType) => void }) {
  return (
    <div className="grid gap-3 sm:grid-cols-2">
      {SERVICE_TYPES.map(type => {
        const Icon = ICONS[type.id];
        return (
          <button key={type.id} type="button" className={CARD} onClick={() => onPick(type)}>
            <Icon className="shrink-0 text-2xl text-primary" />
            <span className="flex min-w-0 flex-col"><span className="text-sm font-medium">{type.label}</span><span className="text-xs text-muted-foreground">{type.description}</span></span>
          </button>
        );
      })}
    </div>
  );
}

function Catalog({ names, onPick }: { names: string[]; onPick: (name: string) => void }) {
  const [search, setSearch] = useState('');
  const groups = catalogGroups(names, search);
  const typed = search.trim();
  return (
    <div className="flex min-w-0 flex-col gap-3">
      <input aria-label="Search services" type="search" className={INPUT} value={search} placeholder="Search services" onChange={event => setSearch(event.target.value)} />
      {groups.map(({ group, entries }) => (
        <section key={group} aria-label={group} className="flex min-w-0 flex-col gap-1.5">
          <h3 className="text-xs font-medium text-muted-foreground">{group}</h3>
          <div className="grid gap-2 sm:grid-cols-3">
            {entries.map(entry => (
              <button key={entry.name} type="button" title={entry.name} className={`${CARD} !p-2 text-sm`} onClick={() => onPick(entry.name)}>
                <ServiceIcon row={{ name: '', entry: { deps: entry.name } }} /><span className="truncate">{entry.label}</span>
              </button>
            ))}
          </div>
        </section>
      ))}
      {typed !== '' && !names.includes(typed) && <div><Button type="button" size="sm" variant="outline" onClick={() => onPick(typed)}>Use “{typed}”</Button></div>}
    </div>
  );
}
