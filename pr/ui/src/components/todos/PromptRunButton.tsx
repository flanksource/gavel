import { useEffect, useState, type ComponentType } from 'react';
import { OrderedPresetSelect, RuntimeBar, runtimeSpecFields, SpecRuntimeEditor, promptRuntimeValueToPayload, workspacesFromSandboxCatalog, type AISpecRuntimeValue } from '@flanksource/clicky-ui/ai';
import { Button, DropdownMenu, Modal } from '@flanksource/clicky-ui/components';
import { UiChevronDown, UiCog, UiHistory, UiPlay, type IconProps } from '@flanksource/clicky-ui/icons';
import type { TodoRunOptions } from '../../types';
import { Spinner } from '../../icons/Spinner';
import { HostedModelPicker, useHostedModelCheck } from '../HostedModelPicker';
import { TodoRunRuntimeBar } from './TodoRunActionButton';
import { TodoRunPresetsMenu } from './TodoRunPresetsMenu';
import {
  TodoRunContextError,
  defaultRunOptionsForAction,
  loadLastTodoRunOptions,
  loadRecentAdvancedTodoRunOptions,
  normalizeRunOptions,
  reconcileTodoRunOptions,
  runButtonQualifierForOptions,
  runSpec,
  useTodoRunContext,
  withoutPromptContent,
} from './run';
import { buildRunFamilies, type RunContext } from './providers';
import { effectiveTodoRuntime } from './runtimePresets';
import { currentAuthMode } from '../../query';
import { runtimeChoiceVisible } from '../../hostedUI';

export type PromptRunScope = 'approval' | 'verification';

type PromptRunHistory = {
  last?: TodoRunOptions;
  recent?: TodoRunOptions[];
};

type PromptRunHistoryState = Partial<Record<PromptRunScope, PromptRunHistory>>;

// v2 for the same reason as RUN_CHOICE_STORAGE_KEY in run.tsx: the persisted
// TodoRunOptions now nests the spec.
const PROMPT_RUN_STORAGE_KEY = 'gavel.pr-ui.promptRunChoices.v2';
const LEGACY_RUN_STORAGE_KEY = 'gavel.pr-ui.todoRunChoices.v2';

function cloneSpec(spec: AISpecRuntimeValue): AISpecRuntimeValue {
  return JSON.parse(JSON.stringify(spec)) as AISpecRuntimeValue;
}

function readPromptRunHistory(): PromptRunHistoryState {
  if (typeof localStorage === 'undefined') return {};
  const raw = localStorage.getItem(PROMPT_RUN_STORAGE_KEY);
  if (!raw) return {};
  try {
    const parsed = JSON.parse(raw) as PromptRunHistoryState;
    return parsed && typeof parsed === 'object' ? parsed : {};
  } catch {
    return {};
  }
}

function writePromptRunHistory(state: PromptRunHistoryState) {
  if (typeof localStorage === 'undefined') return;
  localStorage.setItem(PROMPT_RUN_STORAGE_KEY, JSON.stringify(state));
}

// verificationSpec keeps only what a verification run may carry: the model and
// budget knobs, the permission posture and workflow.verify. Setup, prompt,
// sessionId and workflow.commits are dropped — the persisted fixture supplies the
// prompt and the server rejects a verification spec that would commit.
export function verificationSpec(spec: AISpecRuntimeValue): AISpecRuntimeValue {
  return {
    model: spec.model,
    id: spec.id,
    mode: spec.mode,
    temperature: spec.temperature,
    effort: spec.effort,
    noCache: spec.noCache,
    fallbacks: spec.fallbacks,
    budget: spec.budget,
    memory: spec.memory,
    permissions: spec.permissions,
    workflow: spec.workflow?.verify ? { verify: cloneSpec({ workflow: { verify: spec.workflow.verify } }).workflow?.verify } : undefined,
    cliArgs: spec.cliArgs,
  };
}

// normalizePromptRunOptions scopes options to their step. With a run context it
// also reconciles them against the model catalog, which the quick-run button
// wants; without one it keeps the stored runtime exactly, which is what an
// explicit restore in the advanced dialog must send.
function normalizePromptRunOptions(scope: PromptRunScope, options: TodoRunOptions, context?: RunContext): TodoRunOptions {
  const step = scope === 'verification' ? 'verify' : 'run';
  const scoped = withoutPromptContent(context ? reconcileTodoRunOptions(step, options, context) : normalizeRunOptions(step, options));
  return scope === 'verification' ? { step, presets: scoped.presets, spec: verificationSpec(runSpec(scoped)) } : scoped;
}

function optionsKey(options: TodoRunOptions): string {
  return JSON.stringify(options);
}

function migrateApprovalHistory(state: PromptRunHistoryState, context: RunContext): PromptRunHistoryState {
  if (state.approval?.last) return state;
  if (typeof localStorage === 'undefined' || !localStorage.getItem(LEGACY_RUN_STORAGE_KEY)) return state;
  const next = { ...state };
  next.approval = {
    last: loadLastTodoRunOptions('run', context),
    recent: loadRecentAdvancedTodoRunOptions('run', context),
  };
  writePromptRunHistory(next);
  return next;
}

export function loadPromptRunOptions(scope: PromptRunScope, context: RunContext): TodoRunOptions {
  const state = scope === 'approval'
    ? migrateApprovalHistory(readPromptRunHistory(), context)
    : readPromptRunHistory();
  const fallback = defaultRunOptionsForAction(scope === 'verification' ? 'verify' : 'run', context);
  return normalizePromptRunOptions(scope, state[scope]?.last ?? fallback, context);
}

// lastPromptRunOptions is the stored "last used" entry exactly as it was run:
// no synthesized fallback (undefined means nothing has run in this scope yet),
// no catalog reconciliation and no legacy-history migration write. It backs
// the advanced dialog's "Last used" restore, which must send what was chosen.
export function lastPromptRunOptions(scope: PromptRunScope): TodoRunOptions | undefined {
  const last = readPromptRunHistory()[scope]?.last;
  return last ? normalizePromptRunOptions(scope, last) : undefined;
}

// loadRecentPromptRunOptions reconciles and migrates when given a run context
// (the quick-run history menu); without one it returns the stored entries
// exactly, for the advanced dialog's explicit restores.
export function loadRecentPromptRunOptions(scope: PromptRunScope, context?: RunContext): TodoRunOptions[] {
  const state = scope === 'approval' && context
    ? migrateApprovalHistory(readPromptRunHistory(), context)
    : readPromptRunHistory();
  const seen = new Set<string>();
  return (state[scope]?.recent ?? [])
    .map(options => normalizePromptRunOptions(scope, options, context))
    .filter(options => {
      const key = optionsKey(options);
      if (seen.has(key)) return false;
      seen.add(key);
      return true;
    })
    .slice(0, 3);
}

export function rememberPromptRunOptions(scope: PromptRunScope, options: TodoRunOptions, context: RunContext): TodoRunOptions {
  const remembered = normalizePromptRunOptions(scope, options, context);
  const state = scope === 'approval'
    ? migrateApprovalHistory(readPromptRunHistory(), context)
    : readPromptRunHistory();
  const recent = (state[scope]?.recent ?? [])
    .map(item => normalizePromptRunOptions(scope, item, context))
    .filter(item => optionsKey(item) !== optionsKey(remembered));
  state[scope] = { last: remembered, recent: [remembered, ...recent].slice(0, 3) };
  writePromptRunHistory(state);
  return remembered;
}

export function PromptRunButton({
  dir,
  scope,
  label,
  title,
  disabled,
  loading,
  icon = UiPlay,
  onRun,
  onAdvanced,
}: {
  dir: string;
  scope: PromptRunScope;
  label: string;
  title: string;
  disabled?: boolean;
  loading?: boolean;
  icon?: ComponentType<IconProps>;
  onRun: (options: TodoRunOptions) => void;
  onAdvanced: () => void;
}) {
  const { context, loading: contextLoading, error: contextError } = useTodoRunContext({ dir, enabled: !disabled });
  const [revision, setRevision] = useState(0);
  const hosted = !runtimeChoiceVisible(currentAuthMode());
  const [model, setModel] = useState<string>();
  const step = scope === 'verification' ? 'verify' : 'run';
  const toPick = useHostedModelCheck(hosted)(context?.promptDefaults?.[step]?.model, model);
  const options = context ? loadPromptRunOptions(scope, context) : defaultRunOptionsForAction(step);
  const recent = !hosted && context ? loadRecentPromptRunOptions(scope, context) : [];
  const unavailable = contextLoading || !context || !!contextError;
  const PrimaryIcon = loading ? Spinner : icon;

  function select(optionsToRemember: TodoRunOptions, close?: () => void) {
    if (!context) return;
    close?.();
    rememberPromptRunOptions(scope, optionsToRemember, context);
    setRevision(value => value + 1);
  }

  function run() {
    if (!context) return;
    onRun(hosted
      ? { step, presets: options.presets, spec: { effort: options.spec?.effort }, hostedModel: model }
      : rememberPromptRunOptions(scope, options, context));
  }

  return (
    <div className="flex flex-col items-start gap-1" data-history-revision={revision}>
      <div className="inline-flex min-h-8 shrink-0 items-stretch gap-1">
        <Button
          variant="ghost"
          type="button"
          disabled={disabled || unavailable || !!toPick}
          onClick={run}
          className="inline-flex h-8 items-center gap-1 rounded-md border border-border px-2 text-xs font-medium text-foreground hover:bg-muted disabled:opacity-50"
          title={toPick ?? title}
        >
          <PrimaryIcon className="text-xs" />
          <span>{label}</span>
        </Button>
        {hosted && <HostedModelPicker label={`${label} model`} value={model} onChange={setModel}
          placeholder={context?.promptDefaults?.[step]?.model} disabled={disabled || unavailable} />}
        {context && !contextError ? (!hosted ? (
          <TodoRunRuntimeBar
            action="run"
            context={context}
            options={options}
            disabled={disabled || unavailable}
            onChange={selected => select(selected)}
          />
        ) : (
          <TodoRunPresetsMenu label={label} context={context} options={options} disabled={disabled || unavailable} onChange={selected => select(selected)} />
        )) : (
          <Button variant="outline" size="sm" type="button" disabled title={`${label} runtime unavailable`} aria-label={`${label} runtime unavailable`} className="h-8 px-2 text-xs">
            Runtime
          </Button>
        )}
        {!hosted && (context && !contextError ? (
          <DropdownMenu
            align="right"
            menuLabel={`${label} history and advanced options`}
            menuClassName="max-h-[70vh] w-72 max-w-[calc(100vw-24px)] overflow-y-auto"
            trigger={
              <Button
                variant="ghost"
                size="icon"
                type="button"
                disabled={disabled || unavailable}
                title={`${label} history and advanced options`}
                aria-label={`${label} history and advanced options`}
                className="h-8 w-8 rounded-md text-muted-foreground hover:bg-muted hover:text-foreground disabled:opacity-50"
              >
                <UiChevronDown className="text-xs" />
              </Button>
            }
          >
            {close => (
              <div>
                {recent.length > 0 && (
                  <div className="p-1 text-xs">
                    <div className="flex items-center gap-1 px-2 py-1 text-[10px] font-semibold uppercase tracking-wide text-muted-foreground">
                      <UiHistory className="text-xs" />
                      Recent configs
                    </div>
                    {recent.map((item, index) => (
                      <Button
                        key={optionsKey(item)}
                        variant="ghost"
                        type="button"
                        onClick={() => select(item, close)}
                        className="flex h-8 w-full items-center justify-start rounded px-2 text-left text-xs hover:bg-muted"
                      >
                        {index + 1}. {runButtonQualifierForOptions(item, context)}
                        {runSpec(item).effort ? ` · ${runSpec(item).effort}` : ''}
                      </Button>
                    ))}
                  </div>
                )}
                {runtimeChoiceVisible(currentAuthMode()) && (
                  <div className="border-t border-border p-1">
                    <Button
                      variant="ghost"
                      type="button"
                      aria-label="Advanced"
                      onClick={() => {
                        close();
                        onAdvanced();
                      }}
                      className="flex h-auto w-full items-center justify-start gap-2 rounded px-2 py-1.5 text-left hover:bg-muted"
                    >
                      <UiCog className="text-sm text-muted-foreground" />
                      <span>
                        <span className="block text-xs font-medium text-foreground">Advanced</span>
                        <span className="block text-[11px] text-muted-foreground">model, effort, timeout, permissions</span>
                      </span>
                    </Button>
                  </div>
                )}
              </div>
            )}
          </DropdownMenu>
        ) : (
          <Button variant="ghost" size="icon" type="button" disabled title={`${label} history and advanced options`} aria-label={`${label} history and advanced options`} className="h-8 w-8 rounded-md">
            <UiChevronDown className="text-xs" />
          </Button>
        ))}
      </div>
      <TodoRunContextError error={contextError} />
    </div>
  );
}

const APPROVAL_SPEC_SECTIONS = ['model', 'prompt', 'permissions', 'workspace', 'verify', 'commit'] as const;
const VERIFICATION_SPEC_SECTIONS = ['model', 'permissions', 'verify'] as const;

export function PromptRunAdvancedDialog({
  dir,
  scope,
  open,
  loading,
  onClose,
  onRun,
}: {
  dir: string;
  scope: PromptRunScope;
  open: boolean;
  loading?: boolean;
  onClose: () => void;
  onRun: (options: TodoRunOptions) => void;
}) {
  const { context, loading: contextLoading, error: contextError } = useTodoRunContext({ dir, enabled: open });
  const [value, setValue] = useState<AISpecRuntimeValue>({});
  const [presets, setPresets] = useState<string[] | undefined>(undefined);

  // The dialog always opens empty: nothing the operator hasn't explicitly
  // chosen for *this* run should ride along. "Last used" and "Recent
  // configs" below are offered as restore buttons instead of a silent seed.
  useEffect(() => {
    if (open) {
      setValue({});
      setPresets(undefined);
    }
  }, [open]);

  if (!open) return null;
  const models = context?.models ?? [];
  const verification = scope === 'verification';
  const step = verification ? 'verify' : 'run';
  const inherited = context ? effectiveTodoRuntime({ step, presets, spec: value }, context) : undefined;
  const lastUsed = lastPromptRunOptions(scope);
  const lastUsedKey = lastUsed ? optionsKey(lastUsed) : undefined;
  const recent = loadRecentPromptRunOptions(scope).filter(item => optionsKey(item) !== lastUsedKey);
  const runtimeBarOptions = {
    value,
    onChange: setValue,
    models,
    families: context ? buildRunFamilies(context) : [],
    effectiveMode: inherited?.mode,
    effectiveModel: inherited?.model,
    inheritedCommits: verification ? undefined : context?.promptDefaults?.[step]?.spec?.workflow?.commits,
  };

  function restore(options: TodoRunOptions) {
    setValue(verification ? verificationSpec(runSpec(options)) : cloneSpec(runSpec(options)));
    setPresets(options.presets);
  }

  return (
    <Modal open onClose={onClose} title={verification ? 'Verification run options' : 'Approve and run options'} size="2xl">
      <TodoRunContextError error={contextError} />
      {contextLoading && <div className="text-xs text-muted-foreground">Loading Captain run providers…</div>}
      {context && !contextError && <SpecRuntimeEditor
        value={value}
        onChange={setValue}
        effectiveModel={inherited?.model}
        effectiveMode={inherited?.mode}
        inheritedCommits={verification ? undefined : context.promptDefaults?.[step]?.spec?.workflow?.commits}
        models={models}
        families={buildRunFamilies(context)}
        tools={context.tools}
        sandboxCatalog={verification ? undefined : context.sandboxes}
        sections={verification ? VERIFICATION_SPEC_SECTIONS : APPROVAL_SPEC_SECTIONS}
        beforeSections={
          <div className="space-y-2">
            <RuntimeBar
              {...runtimeBarOptions}
              workspaces={verification ? [] : workspacesFromSandboxCatalog(context.sandboxes)}
              showTimeout
              showCost
              actions={{ fields: runtimeSpecFields(runtimeBarOptions).filter(field => !verification || field.id === 'permissions.mode') }}
            />
            {(lastUsed || recent.length > 0) && (
              <div className="space-y-1">
                {lastUsed && (
                  <div className="flex flex-wrap gap-1.5">
                    <Button variant="outline" size="sm" type="button" onClick={() => restore(lastUsed)}>
                      Last used · {runButtonQualifierForOptions(lastUsed, context)}
                    </Button>
                  </div>
                )}
                {recent.length > 0 && (
                  <div className="space-y-1">
                    <div className="flex items-center gap-1 text-[10px] font-semibold uppercase tracking-wide text-muted-foreground">
                      <UiHistory className="text-xs" />
                      Recent configs
                    </div>
                    <div className="flex flex-wrap gap-1.5">
                      {recent.map((item, index) => (
                        <Button key={optionsKey(item)} variant="outline" size="sm" type="button" onClick={() => restore(item)}>
                          {index + 1}. {runButtonQualifierForOptions(item, context)}
                        </Button>
                      ))}
                    </div>
                  </div>
                )}
              </div>
            )}
            <OrderedPresetSelect
              presets={context.runtimePresets ?? []}
              value={presets ?? []}
              onChange={setPresets}
            />
          </div>
        }
        title={verification ? 'Verification runtime' : 'Implementation runtime'}
        eyebrow={verification ? 'Embedded AI prompt configuration' : 'Approved plan execution'}
        onCancel={onClose}
        onSave={() => {
          const { spec } = promptRuntimeValueToPayload(value);
          const runtimeSpec = spec ?? {};
          const options: TodoRunOptions = {
            step: verification ? 'verify' : 'run',
            presets,
            spec: verification ? verificationSpec(runtimeSpec) : runtimeSpec,
          };
          rememberPromptRunOptions(scope, options, context);
          onRun(options);
        }}
        saveLabel={loading ? 'Running…' : verification ? 'Run verification' : 'Approve & run'}
        footerStatus={verification ? 'The persisted fixture supplies the prompt.' : 'Ready to implement the approved plan.'}
      />}
    </Modal>
  );
}
