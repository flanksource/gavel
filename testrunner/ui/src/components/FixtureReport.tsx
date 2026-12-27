import { useId, useRef, useState } from 'react';
import { Button, Switch } from '@flanksource/clicky-ui/components';
import { UiChevronDown, UiChevronRight } from '@flanksource/clicky-ui/icons';
import { FORMAT_OPTIONS, REPORT_FORMATS, optionValue, readReport, writeReport } from '../fixtureReport';
import { INPUT, NamedRows, useRows } from './FixtureEnv';

type Values = Record<string, unknown>;

/** A switch for each format a report is rendered in, with that format's options under it. */
export function FixtureReport({ step, onChange }: { step: Values; onChange: (step: Values) => void }) {
  const report = readReport(step);
  const dropped = useRef<Record<string, Values>>({});
  // The page runtime exports HTML alone, and takes no options.
  const pageOnly = step.mode === 'runtime';
  const toggle = (id: string, on: boolean) => {
    if (!on) dropped.current[id] = report.own[id] ?? {};
    onChange(writeReport(step, {
      ...report,
      formats: on ? [...report.formats, id] : report.formats.filter(format => format !== id),
      own: on ? { ...report.own, [id]: dropped.current[id] ?? {} } : report.own,
    }));
  };
  return (
    <fieldset className="flex min-w-0 flex-col gap-2">
      <legend className="mb-1 text-sm font-medium">Formats</legend>
      {report.formats.length === 0 && <p role="alert" className="text-xs text-destructive">Turn on at least one.</p>}
      <ul className="divide-y divide-border rounded-md border border-border">
        {REPORT_FORMATS.map(format => {
          const on = report.formats.includes(format.id);
          const blocked = pageOnly && format.id !== 'html';
          return (
            <li key={format.id} className="flex min-w-0 flex-col gap-2 px-3 py-2">
              <label className="flex items-center gap-2 text-sm">
                <Switch aria-label={format.label} checked={on} disabled={blocked && !on} onChange={next => toggle(format.id, next)} />
                <span className="font-medium">{format.label}</span>
                <span className="text-xs text-muted-foreground">{blocked ? 'Not in runtime mode, which renders HTML only.' : format.description}</span>
              </label>
              {on && !pageOnly && <Options label={`${format.label} options`} suggestions={FORMAT_OPTIONS[format.id]!} value={report.own[format.id] ?? {}} onChange={next => onChange(writeReport(step, { ...report, own: { ...report.own, [format.id]: next } }))} />}
            </li>
          );
        })}
      </ul>
      {(!pageOnly || Object.keys(report.shared).length > 0) && <Options label="Options for every format" suggestions={['theme', 'lint']} value={report.shared} onChange={shared => onChange(writeReport(step, { ...report, shared }))} />}
    </fieldset>
  );
}

function Options({ label, suggestions, value, onChange }: { label: string; suggestions: string[]; value: Values; onChange: (value: Values) => void }) {
  const id = useId();
  const count = Object.keys(value).length;
  const [open, setOpen] = useState(count > 0);
  const [rows, setRows] = useRows<{ name: string; value: unknown }, Values>({
    value, onChange,
    read: held => Object.entries(held).map(([name, item]) => ({ name, value: item })),
    write: next => Object.fromEntries(next.filter((row, i) => row.name !== '' && next.findIndex(other => other.name === row.name) === i).map(row => [row.name, row.value])),
  });
  const left = suggestions.filter(name => !rows.some(row => row.name === name));
  return (
    <div className="flex min-w-0 flex-col gap-2">
      <div><Button type="button" size="sm" variant="ghost" aria-expanded={open} onClick={() => setOpen(!open)}>{open ? <UiChevronDown className="mr-1" /> : <UiChevronRight className="mr-1" />}{label}{!open && count > 0 && ` (${count})`}</Button></div>
      {open && (
        <div className="flex min-w-0 flex-col gap-2 pl-6">
          <NamedRows rows={rows} onChange={setRows} label={label} noun="option" empty={'' as unknown} readOnly={false}>
            {(item, set, name) => (typeof item === 'object' && item !== null
              ? <code className="text-xs">{JSON.stringify(item)}</code>
              : <input aria-label={`Value of ${name}`} className={`${INPUT} w-full`} value={String(item ?? '')} onChange={event => set(optionValue(event.target.value))} />)}
          </NamedRows>
          {left.length > 0 && (
            <p id={id} className="flex flex-wrap items-center gap-1 text-xs text-muted-foreground">
              Add: {left.map(name => <button key={name} type="button" className="rounded border border-border px-1.5 py-0.5 font-mono hover:bg-accent" onClick={() => setRows([...rows, { name, value: '' }])}>{name}</button>)}
            </p>
          )}
        </div>
      )}
    </div>
  );
}
