import { Suspense, lazy, useContext, useEffect, useId, useMemo, useRef, useState, type ReactNode } from 'react';
import { createPortal } from 'react-dom';
import {
  JsonSchemaForm, Tabs, defineFormExtension,
  type FieldTypeProps, type FormExtension, type JsonSchemaFormProps, type JsonSchemaObject, type JsonSchemaProperty, type PreExtension,
} from '@flanksource/clicky-ui/components';
import {
  DOCUMENT_TABS, FRONTMATTER_TABS, PREPARE_TAB, changeStepKind, fieldTabViews, hiddenFields, liftRuntimeEnv, readRuntimeEnv, stepKind, stepKinds, stepTabs, writeRuntimeEnv, type FieldTab,
} from '../fixtureFields';
import { withKey } from '../fixtureSetup';
import { fixtureStepRows } from '../fixtureSteps';
import { withFixtureEditors, withPickers } from '../fixtureEditors';
import { withoutDefaults } from '../schemaDefaults';
import { ruledOut } from '../fixturePullRequest';
import { FixtureReport } from './FixtureReport';
import { FixtureCheckout } from './FixtureSetup';
import { FixtureTraces } from './FixtureTraces';
import { FixtureEditorContext, type HostedTab, StepContext, TabHostContext, shownTab, useLoaded } from './fixtureContext';
import { fixtureExtensions } from './fixtureExtension';
import { StepCrumbs } from './FixtureStepIdentity';
import { RecentRunsProvider, StepHistory, StepResult, tabItem, useStepResult } from './StepResults';
import type { StepOutcome, UseRecentRuns } from '../stepHistory';
import { FixtureDocument, useStepDraft } from './stepDrafts';

const FixtureStepYaml = lazy(() => import('./FixtureStepYaml'));
const FixtureRuntime = lazy(() => import('./FixtureRuntime'));

type Values = Record<string, unknown>;
export type FixtureFormProps = Pick<JsonSchemaFormProps, 'schema' | 'value' | 'onChange' | 'layout' | 'lookupFetcher' | 'connectionApiBase'>;

const STEP_FORMAT = 'fixture-step';
const NO_FIELDS: JsonSchemaObject = { type: 'object', properties: {} };
// What every step has. The form draws an array's items as rows only when their schema names properties.
const STEP_PROPERTIES = { name: { type: 'string' }, id: { type: 'string' } } as const;
const stepHistoryRows: PreExtension = field => (field.key === 'steps' && field.kind === 'array' ? { ...field, itemHeader: step => <StepHistory step={step} /> } : field);
const STEP_ROWS = [fixtureStepRows, stepHistoryRows];

/**
 * A fixture document or a Markdown fixture's frontmatter, a tab per concern; each step row opens onto the step's own tabs.
 * With useRecentRuns, a hook that must stay the same one, each step shows how it did in the runs it returns.
 */
export function FixtureForm({ schema, useRecentRuns, children, ...props }: FixtureFormProps & { useRecentRuns?: UseRecentRuns | undefined; children?: ReactNode }) {
  const items = schema.properties?.steps?.items;
  const stepped = useMemo(() => withStepFormat(withFixtureEditors(withoutDefaults(schema))), [schema]);
  const { layout, lookupFetcher, connectionApiBase } = props;
  const extensions = useMemo(() => [defineFormExtension({
    name: 'gavel-fixture',
    formats: {
      [STEP_FORMAT]: ({ value, onChange }: FieldTypeProps) => (
        <FixtureStepFields items={items} defs={schema.$defs} step={asValues(value)} onChange={onChange}
          layout={layout} lookupFetcher={lookupFetcher} connectionApiBase={connectionApiBase} />
      ),
    },
  })], [items, schema.$defs, layout, lookupFetcher, connectionApiBase]);
  return (
    <FixtureDocument value={props.value} onChange={props.onChange}>{change => (
      <RecentRunsProvider useRecentRuns={useRecentRuns}>
        {children ?? <TabbedFields {...props} onChange={change} label="Fixture" schema={stepped} tabs={items ? DOCUMENT_TABS : FRONTMATTER_TABS} extensions={extensions} />}
      </RecentRunsProvider>
    )}</FixtureDocument>
  );
}

/** One step: its kind, id and name as breadcrumbs, then its kind's fields in tabs. lead and trail go either side of the breadcrumbs. */
export function FixtureStepFields({ items, defs, step, onChange: writeStep, lead, trail, ...form }: Omit<FixtureFormProps, 'schema' | 'value' | 'onChange'> & {
  items: JsonSchemaProperty | undefined;
  defs: unknown;
  step: Values;
  onChange: (step: Values) => void;
  lead?: ReactNode;
  trail?: ReactNode;
}) {
  const kinds = useMemo(() => stepKinds(items), [items]);
  const { draft, onDraft } = useStepDraft(step);
  const onChange = (next: Values) => {
    if (draft) {
      if (!window.confirm('Discard the step YAML that is not valid yet?')) return;
      onDraft(undefined);
    }
    writeStep(next);
  };
  const drafts = useRef(new Map<string, Values>());
  const kind = stepKind(step);
  const own = kinds.get(kind);
  const branch = useMemo(() => own && liftRuntimeEnv(own), [own]);
  const lifted = branch !== own;
  const picks = useContext(FixtureEditorContext).loadOptions !== undefined;
  const made = useMemo(
    () => branch && withFixtureEditors(withoutDefaults({ ...branch, title: '', description: '', properties: inBreadcrumb(branch.properties), $defs: { ...asValues(defs), ...asValues(branch.$defs) } } as JsonSchemaObject)),
    [branch, defs],
  );
  const schema = useMemo(() => (made && picks ? withPickers(made, kind) : made), [made, picks, kind]);
  const tabs = useMemo(() => (branch ? stepTabs(kind, branch) : []), [kind, branch]);

  const setKind = (next: string) => {
    const target = kinds.get(next);
    if (!target || next === kind) return;
    drafts.current.set(kind, step);
    onChange(drafts.current.get(next) ?? changeStepKind({ step, kind: next, schema: target }));
  };

  // What the step does decides which of its fields it can have, so those of another action wait until it is picked again.
  const out = useMemo(() => (branch ? ruledOut(branch, step) : []), [branch, step]);
  const parked = useRef<Values>({});
  const change = (written: Values) => {
    const next = lifted ? writeRuntimeEnv(written) : written;
    if (!branch || next.action === step.action) { onChange(next); return; }
    const gone = ruledOut(branch, next);
    const all = { ...parked.current, ...next };
    parked.current = Object.fromEntries(Object.entries(all).filter(([key]) => gone.includes(key)));
    onChange(Object.fromEntries(Object.entries(all).filter(([key]) => !gone.includes(key))));
  };

  const result = useStepResult(step);
  const crumbs = useContext(TabHostContext)?.crumbs;
  const bar = (
    <div className={`flex min-w-0 flex-wrap items-center gap-1 ${!crumbs && (lead || trail) ? 'border-b border-border pb-2' : ''}`}>
      {lead}
      <StepCrumbs kinds={kinds} kind={kind} step={step} onKind={setKind} onField={(key, next) => onChange(withKey(step, key, next || undefined))} />
      {trail}
    </div>
  );
  const context = useMemo(() => ({ step, kind }), [step, kind]);
  return (
    <StepContext.Provider value={context}>
      <div className="flex min-w-0 flex-col gap-3" data-fixture-step="">
        {crumbs ? createPortal(bar, crumbs) : bar}
        {!schema && <p role="alert" className="text-sm text-destructive">Unknown step kind {kind}. Choose another, or correct it in YAML.</p>}
        <TabbedFields {...form} label="Step" schema={schema ?? NO_FIELDS} value={lifted ? readRuntimeEnv(step) : step} onChange={change} tabs={tabs} hidden={[...hiddenFields(kind), ...out]} step={{ kind, value: step, onChange: writeStep, result }} />
      </div>
    </StepContext.Provider>
  );
}

// The step's name and id are edited in its breadcrumbs.
const inBreadcrumb = (properties: JsonSchemaProperty['properties']) => Object.fromEntries(
  Object.entries(properties ?? {}).map(([key, field]) => [key, key === 'name' || key === 'id' ? { ...field, 'x-hidden': true } : field]),
);

// The fields with an editor of their own, drawn above the tab's form.
const EDITORS = ['traces', 'setup'];
const RUNTIME = ['model', 'spec'];
const REPORT = ['format', 'formats', 'options'];

function TabbedFields({ label, schema, value, onChange, tabs, layout, hidden, extensions, step, ...form }: FixtureFormProps & {
  label: string;
  hidden?: readonly string[];
  tabs: readonly FieldTab[];
  extensions?: FormExtension[];
  /** The step whose fields these are, as it is in the file: its YAML and its result get tabs after its settings. */
  step?: { kind: string; value: Values; onChange: (step: Values) => void; result: { latest: StepOutcome; opens: boolean } | undefined };
}) {
  const id = useId();
  const registered = useMemo(() => [...(extensions ?? []), ...fixtureExtensions(form.lookupFetcher)], [extensions, form.lookupFetcher]);
  const host = useContext(TabHostContext);
  const [own, setOwn] = useState('');
  const picked = host ? host.picked : own;
  const setPicked = host ? host.pick : setOwn;
  const views = fieldTabViews({ tabs, schema, value, ...(hidden ? { hidden } : {}) });
  const result = step?.result;
  const tabItems: HostedTab[] = [
    ...views.map((tab, i): HostedTab => ({ id: tab.id, label: tab.label, ...(i === 0 ? {} : { count: tab.set }) })),
    ...(step ? [{ id: 'yaml', label: 'YAML', initial: schema === NO_FIELDS }] : []),
    ...(result ? [{ id: 'result', label: 'Result', outcome: result.latest.outcome, initial: result.opens && schema !== NO_FIELDS }] : []),
  ];
  const report = host?.report;
  const reported = JSON.stringify(tabItems);
  useEffect(() => {
    report?.(JSON.parse(reported) as HostedTab[]);
    return () => report?.(null);
  }, [report, reported]);
  // Typing a kind changes which tabs there are; the one typed in stays.
  const editYaml = (next: Values) => { setPicked('yaml'); step?.onChange(next); };
  const { loadRuntimes } = useContext(FixtureEditorContext);
  const catalog = useLoaded(schema.properties?.spec ? loadRuntimes : undefined);
  const shown = shownTab(tabItems, picked);
  if (!shown) return null;
  // The YAML and Result tabs have no fields.
  const view = views.find(tab => tab.id === shown.id) ?? { ...shown, fields: [] as string[] };
  const properties = schema.properties ?? {};
  // Only an ai or todo_prompt step has a `spec`; its runtime is edited as one where the page knows the models.
  const runtime = loadRuntimes !== undefined && view.fields.includes('spec') && !catalog.error;
  const reportFields = view.fields.includes('formats') && properties.options !== undefined;
  const inForm = view.fields.filter(key => !EDITORS.includes(key) && !(reportFields && REPORT.includes(key)) && !(runtime && RUNTIME.includes(key)));
  return (
    <TabHostContext.Provider value={null}>
    <div className="flex min-w-0 flex-col gap-3">
      {!host && tabItems.length > 1 && <Tabs aria-label={`${label} settings`} value={view.id} onChange={setPicked} tabs={tabItems.map(tabItem)} />}
      <div {...(tabItems.length > 1 ? { role: 'tabpanel', 'aria-label': view.label } : {})} className="flex min-w-0 flex-col gap-3">
        {step && shown.id === 'yaml' && <Suspense fallback={<p className="text-sm text-muted-foreground">Loading the editor…</p>}><FixtureStepYaml step={step.value} onChange={editYaml} /></Suspense>}
        {result && shown.id === 'result' && <StepResult latest={result.latest} />}
        {runtime && (catalog.data ? (
          <Suspense fallback={null}><FixtureRuntime catalog={catalog.data} step={value} hasModel={properties.model !== undefined} onChange={onChange} /></Suspense>
        ) : <p className="text-sm text-muted-foreground">Loading models…</p>)}
        {catalog.error && view.fields.includes('spec') && <p role="alert" className="text-xs text-destructive">Models could not be listed, so the runtime is shown as text: {catalog.error}</p>}
        {view.fields.includes('traces') && (
          <FixtureTraces schema={properties.traces!} value={value.traces} onChange={next => onChange(withKey(value, 'traces', next))} />
        )}
        {view.fields.includes('setup') && (
          <Setup {...form} layout={layout} schema={properties.setup!} value={asValues(value.setup)} onChange={next => onChange(withKey(value, 'setup', next))} />
        )}
        {/* A step's fields fill the width, so the form's options button gets a margin of its own. */}
        {inForm.length > 0 && <div className={`min-w-0 ${step ? '[&>div]:pr-8' : ''}`}><JsonSchemaForm
          key={`${step?.kind ?? ''}-${view.id}`}
          {...form}
          idPrefix={`${id}-${view.id}`}
          schema={{ ...schema, 'x-order': inForm }}
          value={value}
          onChange={onChange}
          hiddenKeys={Object.keys(properties).filter(key => !inForm.includes(key))}
          layout={{ mode: 'inline', ...layout, help: 'hover' }}
          pre={STEP_ROWS}
          extensions={registered}
        /></div>}
        {reportFields && <FixtureReport step={value} onChange={onChange} />}
      </div>
    </div>
    </TabHostContext.Provider>
  );
}

// A fixture's checkout, then what is loaded into its environment.
function Setup({ schema, value, onChange, ...form }: Omit<FixtureFormProps, 'schema'> & { schema: JsonSchemaProperty }) {
  const prepared = useMemo(() => ({
    ...schema, type: 'object', title: '', description: '',
    properties: { ...schema.properties, checkout: { ...schema.properties?.checkout, 'x-hidden': true } },
  } as JsonSchemaObject), [schema]);
  return (
    <>
      <FixtureCheckout {...form} schema={schema} value={value} onChange={onChange} />
      <section aria-label="Prepared environment" className="flex min-w-0 flex-col gap-2">
        <h3 className="text-sm font-medium">Prepared environment</h3>
        <TabbedFields {...form} label="Setup" schema={prepared} value={value} onChange={onChange} tabs={PREPARE_TAB} />
      </section>
    </>
  );
}

function withStepFormat(schema: JsonSchemaObject): JsonSchemaObject {
  const steps = schema.properties?.steps;
  if (!steps?.items) return schema;
  return { ...schema, properties: { ...schema.properties, steps: { ...steps, 'x-array-display': 'accordion', items: { ...steps.items, type: 'object', properties: STEP_PROPERTIES, format: STEP_FORMAT } } } };
}

const asValues = (value: unknown): Values => (value !== null && typeof value === 'object' && !Array.isArray(value) ? value as Values : {});
