import {
  CodeBlock,
  createTestRunnerRegistry,
  Icon,
  StepOutputs,
  TEST_TOOLS,
  toolKeyFor,
  verificationAdapters,
  type Test as ClickyTest,
  type TestNodeAdapter,
  type TestNodeAdapterRegistry,
} from '@flanksource/clicky-ui/data';
import { UiActivity, UiChartBar, UiFormStep } from '@flanksource/clicky-ui/icons';
import type { FixtureContext, ProcessTraceNode, Test, TraceResult, TracesStatus } from '../types';
import { recordStoreReferences } from './copyReferences';
import { FixtureFileSource, fixtureFileRef } from './FixtureFileSource';
import { GavelDetailBody } from './GavelDetailBody';
import { aiPromptCopyItems, NodeActions, type NodeActionsConfig } from './NodeActions';
import { RecordsPanel, recordsRefOf } from './RecordsPanel';
import { ResourcesPanel } from './ResourcesPanel';
import { rerunAttemptsAdapter } from './rerunAttempts';
import { StepPendingForm } from '../components/StepPendingForm';
import { formatMs } from '../components/ResourceParts';
import { stepFileUrl } from '../stepFiles';
import { StepProcesses } from './StepProcesses';
import { TracesPanel } from './TracesPanel';

export type { NodeActionsConfig } from './NodeActions';

const asGavel = (node: ClickyTest): Test => node as Test;

// fixtureTraces are the trace windows a fixture node armed, none for any other node.
function fixtureTraces(node: ClickyTest): TraceResult[] {
  const gavel = asGavel(node);
  if (gavel.framework !== 'fixture') return [];
  return (gavel.context as FixtureContext | undefined)?.traces ?? [];
}

// stepProcesses are the nodes of the run's process tree whose pid the fixture step started.
function stepProcesses(node: ClickyTest, processes: ProcessTraceNode[]): ProcessTraceNode[] {
  const pids = new Set(asGavel(node).fixture?.pids ?? []);
  if (pids.size === 0) return [];
  return processes.filter(process => pids.has(process.pid));
}

/**
 * The detail body of every node that is not a fixture step: suite, package,
 * command, error, Go and Ginkgo context, attempt metrics and output. Fixture
 * steps keep clicky's verification body (command, CEL, typed step sections).
 */
export function detailAdapter(): TestNodeAdapter {
  return {
    id: 'gavel-detail',
    match: node => asGavel(node).framework !== 'fixture',
    renderDetail: ({ node }) => <GavelDetailBody node={node} />,
  };
}

/** The Traces tab of a fixture node: its windows, opened in the stores of the runs they name (traces rebased onto the page). */
export function tracesAdapter(traces: TracesStatus | undefined): TestNodeAdapter {
  return {
    id: 'gavel-traces',
    match: node => fixtureTraces(node).length > 0,
    detailTabs: ({ node }) => [{
      id: 'traces',
      label: 'Traces',
      render: () => <TracesPanel windows={fixtureTraces(node)} traces={traces} />,
    }],
  };
}

/** The Processes tab of a fixture step: the process-tree nodes whose pids the step started. */
export function processesAdapter({ processes, onOpenProcess }: { processes: ProcessTraceNode[]; onOpenProcess: (key: string) => void }): TestNodeAdapter {
  return {
    id: 'gavel-processes',
    match: node => stepProcesses(node, processes).length > 0,
    detailTabs: ({ node }) => [{
      id: 'processes',
      label: 'Processes',
      render: () => <StepProcesses processes={stepProcesses(node, processes)} onOpenProcess={onOpenProcess} />,
    }],
  };
}

/**
 * The Records tab of a recorded query step: its rows paged from the record
 * store its outputs.records ref names, at `${base}/records/<store>`. A
 * rows-mode step has no ref, and keeps clicky's outputs/view.
 */
export function recordsAdapter(base: string): TestNodeAdapter {
  return {
    id: 'gavel-records',
    match: node => recordsRefOf(asGavel(node).detail) !== undefined,
    detailTabs: ({ node }) => {
      const records = recordsRefOf(asGavel(node).detail);
      if (!records) return [];
      const label = transformOf(node.detail) ? 'Source records' : 'Records';
      return [{
        id: 'records', label: records.rowCount === undefined ? label : `${label} (${records.rowCount})`,
        render: () => <RecordsPanel base={base} records={records} />,
      }];
    },
  };
}

function transformOf(detail: unknown): string | undefined {
  const transform = (detail as { query?: { transform?: unknown } } | undefined)?.query?.transform;
  return typeof transform === 'string' && transform !== '' ? transform : undefined;
}

function iterationInput(detail: unknown): unknown {
  return (detail as { iterationInput?: unknown } | undefined)?.iterationInput;
}

function stepContextAdapter(verification: TestNodeAdapterRegistry): TestNodeAdapter {
  return {
    id: 'gavel-step-context',
    match: node => iterationInput(node.detail) !== undefined || !!remoteReport(node),
    detailAttempts: ({ node, runner }) => verification.resolveAttempts(node, runner).map(attempt => ({
      ...attempt,
      node: { ...attempt.node, detail: {
        ...(attempt.node.detail as Record<string, unknown> | undefined),
        iterationInput: iterationInput(node.detail),
        runsOn: remoteReport(node),
      } },
    })),
    detailTabs: ({ node }) => iterationInput(node.detail) === undefined ? [] : [{
      id: 'input', label: 'Input', render: () => (
        <div className="p-density-4">
          <CodeBlock source={JSON.stringify(iterationInput(node.detail), null, 2)} copyable />
        </div>
      ),
    }],
  };
}

interface RemoteReport {
  runner: string;
  syncer?: string;
  phase?: string;
  startedAt?: string;
  running?: string[];
  phases?: { name: string; durationMs: number }[];
}

const remoteReport = (node: ClickyTest) => (node.detail as { runsOn?: RemoteReport } | undefined)?.runsOn;

const remoteAdapter: TestNodeAdapter = {
  id: 'gavel-remote',
  match: node => !!remoteReport(node),
  detailTabs: ({ node }) => {
    const report = remoteReport(node);
    if (!report) return [];
    return [{
      id: 'remote', label: 'Remote', render: () => (
        <div className="max-w-xl space-y-density-3 p-density-4 text-sm">
          <div className="flex items-center gap-2">
            <strong>{report.runner}</strong>
            <span className="text-muted-foreground">{report.syncer}</span>
          </div>
          {report.phase && <p title={report.startedAt}>{report.phase}</p>}
          {!!report.running?.length && <p className="break-words">{report.running.join(', ')}</p>}
          <ol className="divide-y divide-border">
            {report.phases?.map(({ name, durationMs }, index) => (
              <li key={index} className="flex justify-between gap-4 py-1">
                <span>{name}</span>
                <span className="tabular-nums text-muted-foreground">{formatMs(durationMs)}</span>
              </li>
            ))}
          </ol>
        </div>
      ),
    }];
  },
};

function transformAdapter(): TestNodeAdapter {
  return {
    id: 'gavel-query-transform',
    match: node => transformOf(node.detail) !== undefined,
    detailTabs: ({ node }) => {
      const expression = transformOf(node.detail);
      if (!expression) return [];
      const outputs = (node.detail as { outputs?: { rows?: unknown[]; rowCount?: number } }).outputs;
      const count = outputs?.rowCount;
      return [{ id: 'outputs', label: 'Transform outputs', render: () => (
        <div className="min-w-0 space-y-density-3 p-density-4">
          <CodeBlock language="text" source={expression} copyable />
          {typeof count === 'number' ? (
            <>
              <p className="text-sm text-muted-foreground">{count} {count === 1 ? 'row' : 'rows'}</p>
              {count > 0 && <StepOutputs outputs={outputs?.rows} />}
            </>
          ) : (
            <p className="text-sm text-muted-foreground">{node.running ? 'Waiting for transform results' : 'No transform outputs'}</p>
          )}
        </div>
      ) }];
    },
  };
}

/** The Resources tab of a fixture node with resource profiling: process-tree peaks and SQL. */
export function resourcesAdapter(): TestNodeAdapter {
  return {
    id: 'gavel-resources',
    match: node => {
      const gavel = asGavel(node);
      return !!gavel.fixture_profile || !!gavel.sql_profile;
    },
    detailTabs: ({ node }) => [{
      id: 'resources',
      label: 'Resources',
      render: () => <ResourcesPanel node={asGavel(node)} />,
    }],
  };
}

/** The YAML/Markdown tab of a root fixture node: the whole file that ran. */
export function fixtureFileAdapter(scope: { runId?: string } = {}): TestNodeAdapter {
  return {
    id: 'gavel-fixture-file',
    match: node => fixtureFileRef(asGavel(node)) !== undefined,
    detailTabs: ({ node }) => {
      const source = fixtureFileRef(asGavel(node));
      if (!source) return [];
      return [{ id: 'fixture-file', label: source.label, render: () => <FixtureFileSource source={source} scope={scope} /> }];
    },
  };
}

const fixtureStepIcons = new Map([
  ['facet', UiChartBar],
  ['form', UiFormStep],
  ['telltale', UiActivity],
]);

function fixtureStepKind(node: ClickyTest): string | undefined {
  if (node.framework !== 'fixture') return undefined;
  const kind = (node.detail as { step?: { kind?: unknown } } | undefined)?.step?.kind;
  return typeof kind === 'string' && kind ? kind : undefined;
}

function fixtureStepIcon(node: ClickyTest, kind: string) {
  const custom = (node.detail as { step?: { icon?: unknown } } | undefined)?.step?.icon;
  if (typeof custom === 'string' && custom) return <Icon name={custom} title={custom} className="text-muted-foreground" />;
  const tool = toolKeyFor({ framework: kind, detail: node.detail });
  const mark = tool && Object.hasOwn(TEST_TOOLS, tool) ? TEST_TOOLS[tool] : undefined;
  const icon = fixtureStepIcons.get(kind) ?? mark?.icon;
  return icon ? <Icon icon={icon} title={kind} className={mark?.className ?? 'text-muted-foreground'} /> : null;
}

const fixtureStepAdapter: TestNodeAdapter = {
  id: 'gavel-fixture-step',
  match: node => fixtureStepKind(node) !== undefined,
  renderFrameworkIcon: ({ node }) => {
    const kind = fixtureStepKind(node);
    return kind ? fixtureStepIcon(node, kind) : null;
  },
  frameworkBadge: ({ node }) => {
    const kind = fixtureStepKind(node);
    return kind ? <>{fixtureStepIcon(node, kind)}{kind}</> : null;
  },
};

/**
 * Where a node's evidence lives on disk, for clicky's Copy details brief and
 * copied failure: the run's results file (the brief's source, which a cut
 * section points to) and the record stores the node's steps recorded into.
 */
export function copyReferencesAdapter(runFile: string | undefined): TestNodeAdapter {
  return {
    id: 'gavel-copy-references',
    match: () => true,
    copy: ({ node }) => ({ ...(runFile ? { source: runFile } : {}), references: recordStoreReferences(asGavel(node)) }),
  };
}

/** Download, AI-prompt copy, Skip/Delete source and fixture Retry from here actions in the node's detail header. */
export function nodeActionsAdapter(config: NodeActionsConfig, fileUrl: (path: string) => string): TestNodeAdapter {
  return {
    id: 'gavel-actions',
    match: node => asGavel(node).framework !== 'task',
    nodeActions: ({ node }) => <NodeActions node={asGavel(node)} config={config} fileUrl={fileUrl} />,
    copy: ({ node }) => ({ items: aiPromptCopyItems(asGavel(node), config) }),
  };
}

export interface GavelAdapterOptions {
  /** status.traces with its mounts rebased onto the page (rebaseTraces). */
  traces: TracesStatus | undefined;
  /** The run's process tree, for the Processes tab of a fixture step. */
  processes: ProcessTraceNode[];
  onOpenProcess: (key: string) => void;
  actions: NodeActionsConfig;
  /** The run the page shows, for the fixture file tab's /api/file read and the prompt API. */
  scope?: { runId?: string };
  /** The run's prompt owner (metadata.prompt_owner), whose pending forms a waiting step answers inline. */
  promptOwner?: string | undefined;
  /** The page's API base (apiBase(scope), '' at the root), which the record store mounts hang off. */
  base: string;
}

/** Gavel's node adapters, in the order they take precedence. */
export function gavelAdapters({ traces, processes, onOpenProcess, actions, scope, base }: GavelAdapterOptions): TestNodeAdapter[] {
  return [
    detailAdapter(),
    fixtureFileAdapter(scope),
    fixtureStepAdapter,
    nodeActionsAdapter(actions, stepFileUrl(base)),
    recordsAdapter(base),
    remoteAdapter,
    transformAdapter(),
    tracesAdapter(traces),
    processesAdapter({ processes, onOpenProcess }),
    resourcesAdapter(),
    copyReferencesAdapter(actions.runFile),
  ];
}

/**
 * The registry the test runner renders gavel runs with: gavel's adapters, then
 * clicky's verification adapters, which own fixture steps (attempt chooser,
 * typed step sections, copy brief) and show a waiting step's pending form.
 */
export function gavelRegistry(options: GavelAdapterOptions): TestNodeAdapterRegistry {
  const { promptOwner, scope, base } = options;
  const verification = verificationAdapters({
    fileUrl: stepFileUrl(base),
    renderPendingPrompt: node => <StepPendingForm node={node} owner={promptOwner} {...(scope ? { scope } : {})} />,
  });
  return createTestRunnerRegistry([
    rerunAttemptsAdapter(createTestRunnerRegistry(verification.adapters)),
    stepContextAdapter(verification),
    ...gavelAdapters(options),
    ...verification.adapters,
  ]);
}
