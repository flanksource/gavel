import { useCallback, type ComponentType } from "react";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { effortOptionsForModel, promptRuntimeValueToPayload, reconcileModelCapabilities, type AISpecRuntimeValue, type RuntimeBarValue } from "@flanksource/clicky-ui/ai";
import { useToast } from "@flanksource/clicky-ui/components";
import { UiListChecks, UiListDashes, UiPlay, type IconProps } from "@flanksource/clicky-ui/icons";
import type { TodoRunDriver, TodoRunEffort, TodoRunOptions, TodoRunPreviewResponse, TodoRunResponse } from "../../types";
import { todoQuery } from "./format";
import { settingsRunContextQuery } from "../settings/queries";
import { invalidateTodoCaches, todoMutationJSON, TodoMutationError } from "./todoMutations";
import { setTodoLaunchProgress, todoMutationStream, updateTodoLaunchProgress } from './todoLaunch';
import { currentAuthMode, type AuthMode } from "../../query";
import { runtimeChoiceVisible } from "../../hostedUI";
export { TodoRunEffortBadge, todoRunEffortPresentation } from "./TodoRunEffortBadge";
import {
  actionFromRunOptions,
  normalizeRunOptions,
  readRunChoiceState,
  requestStepFor,
  runOptionsKey,
  withoutPromptContent,
  writeRunChoiceState,
  type TodoRunAction,
} from "./runChoiceStorage";
export { lastTodoRunOptions, normalizeRunOptions, runOptionsKey, requestStepFor, withoutPromptContent, type TodoRunAction } from "./runChoiceStorage";
import {
  agentForRuntime,
  PROVIDERS,
  type RunModeCatalog,
  type RunContext,
} from "./providers";
import { effectiveTodoRuntime, unresolvedTodoRuntimePreset } from './runtimePresets';

// RunMode is the behaviour class a run executes as: run (implement and commit)
// or plan (neither). Verification is a fixture-backed issue lifecycle action in
// the Verification tab, not an agent run mode.
export type RunMode = "run" | "plan";
export type TodoRunRuntimeMode = "cmux" | "agent" | "cli" | "api";

export const defaultRunOptions: TodoRunOptions = { step: "run", spec: {} };

// Glyphs for the two core steps; every other step the server declares gets the
// generic checklist glyph. This is presentation only — which actions exist and
// what they are called comes from the run context's lifecycle steps.
const RUN_ACTION_ICONS: Record<string, ComponentType<IconProps>> = { run: UiPlay, plan: UiListDashes };

// runActionPresentation labels a step from the server's lifecycle catalog. With
// no catalog loaded yet the step name stands in, as TodoPhaseButton does.
export function runActionPresentation(action: TodoRunAction, context?: RunContext | null): { label: string; icon: ComponentType<IconProps>; title: string } {
  const label = context?.lifecycle.steps.find(step => step.name === action)?.label || action;
  return { label, icon: RUN_ACTION_ICONS[action] ?? UiListChecks, title: `${label} todo` };
}

const RUNTIME_MODE_CONFIG: Record<TodoRunRuntimeMode, { label: string }> = {
  cmux: { label: "cmux" },
  agent: { label: "Agent" },
  cli: { label: "cli" },
  api: { label: "API" },
};

// runSpec is the api.Spec half of a run's options. The spec is nested under its
// own key rather than inlined (see TodoRunOptions), so the many helpers that only
// care about model/mode/effort read it through here.
export function runSpec(options: TodoRunOptions): AISpecRuntimeValue {
  return options.spec ?? {};
}

export interface TodoRunContextState {
  context: RunContext | null;
  loading: boolean;
  error: string;
}

export function unavailableRunContextError(context: RunContext): string {
  if (context.runtimes.length === 0) return "Captain returned no runtime catalog";
  if (context.modes.some(runtime => runtime.models.length > 0)) return "";
  const details = context.modes.map(runtime => runtime.modelError?.trim()).filter(Boolean);
  return details[0] || "Captain returned no run models";
}

export function useTodoRunContext({ dir, enabled = true }: { dir: string; enabled?: boolean }): TodoRunContextState {
  const query = useQuery({ ...settingsRunContextQuery(dir), enabled });
  if (!enabled) return { context: null, loading: false, error: "" };
  if (query.error) {
    return { context: null, loading: query.isFetching, error: query.error instanceof Error ? query.error.message : "Failed to load run context" };
  }
  const context = query.data ?? null;
  if (context && (
    !Array.isArray(context.modes) ||
    !Array.isArray(context.runtimes) ||
    !Array.isArray(context.models) ||
    !Array.isArray(context.efforts) ||
    !Array.isArray(context.tools) ||
    !Array.isArray(context.lifecycle?.steps)
  )) {
    return { context: null, loading: false, error: "Captain returned an invalid run context" };
  }
  return { context, loading: query.isFetching, error: context ? unavailableRunContextError(context) : "" };
}

export function TodoRunContextError({ error }: { error: string }) {
  if (!error) return null;
  return <div role="alert" className="max-w-sm text-xs text-red-600">{error}</div>;
}

// promptDefaultFor is the runtime the server resolved for one action's prompt.
// It outranks defaultMode because it already accounts for the prompt's own
// frontmatter — a prompt that pins `model: claude` and declares a per-tool
// policy only the Claude transports carry, seeded from a codex account default,
// produced a run Captain refuses.
function promptDefaultFor(context: RunContext, action: string): { mode?: string; model?: string } {
  return context.promptDefaults?.[action] ?? {};
}

function modeById(context: RunContext, id: string | undefined, model?: string): RunModeCatalog | undefined {
  if (!id) return undefined;
  const agent = agentForRuntime(context, id, model);
  return context.modes.find(runtime => runtime.id === id && runtime.agent === agent && runtime.models.length > 0);
}

function modeForOptions(context: RunContext, options: TodoRunOptions): RunModeCatalog {
  const spec = effectiveTodoRuntime(options, context);
  const requested = spec.mode || "";
  const actionDefault = promptDefaultFor(context, actionFromRunOptions(options));
  return (
    modeById(context, requested, spec.model) ??
    modeById(context, actionDefault.mode, actionDefault.model) ??
    modeById(context, context.defaultMode) ??
    context.modes.find(runtime => runtime.models.length > 0) ??
    (() => { throw new Error("Captain returned no run models"); })()
  );
}

function runtimeModeForCatalog(runtime: RunModeCatalog): TodoRunRuntimeMode {
  if (runtime.id in RUNTIME_MODE_CONFIG) return runtime.id as TodoRunRuntimeMode;
  throw new Error(`Invalid run mode ${JSON.stringify(runtime.id)}`);
}

function runtimeModeLabel(mode: TodoRunRuntimeMode): string {
  return RUNTIME_MODE_CONFIG[mode].label;
}

function modelsForRunMode(runtime: RunModeCatalog): RunModeCatalog["models"] {
  return runtime.models;
}

const ALL_EFFORTS: TodoRunEffort[] = ["low", "medium", "high", "xhigh", "max", "ultra"];

function contextEfforts(context: RunContext): TodoRunEffort[] {
  return context.efforts.length > 0 ? context.efforts : ALL_EFFORTS;
}

export function shortTodoRunModelName(id: string | undefined): string {
  let label = (id || "").trim();
  if (!label) return "default";
  const slash = label.lastIndexOf("/");
  if (slash >= 0) label = label.slice(slash + 1);
  for (const prefix of ["claude-agent-", "claude-code-", "claude-", "codex-"]) {
    if (label.startsWith(prefix)) {
      label = label.slice(prefix.length);
      break;
    }
  }
  const humanClaude = label.toLowerCase().trim().match(/^(?:claude\s+)?(fable|opus|sonnet|haiku)(?:\s+(\d+(?:\.\d+)*))?(?:\s+(.+))?$/);
  if (humanClaude) {
    const [, tier, version, rest] = humanClaude;
    const head = version ? `${tier}-${version}` : tier;
    const tail = (rest ?? "").trim().replace(/\s+/g, "-");
    return tail ? `${head}-${tail}` : head;
  }
  if (label.toLowerCase().startsWith("gpt-")) return label.toLowerCase();

  const parts = label.toLowerCase().split("-").filter(Boolean);
  if (["fable", "opus", "sonnet", "haiku"].includes(parts[0] ?? "")) {
    const version: string[] = [];
    let index = 1;
    while (index < parts.length && /^\d{1,2}$/.test(parts[index]!)) {
      version.push(parts[index]!);
      index += 1;
    }
    // A dated snapshot (claude-sonnet-4-5-20250929) is the same model.
    if (/^\d{8}$/.test(parts[index] ?? "")) index += 1;
    const head = version.length > 0 ? `${parts[0]}-${version.join(".")}` : parts[0];
    const rest = parts.slice(index).join("-");
    return rest ? `${head}-${rest}` : head;
  }
  return label;
}

function labelForRunModel(runtime: RunModeCatalog, modelID: string): string {
  const model = modelsForRunMode(runtime).find(item => item.id === modelID);
  return model?.label || modelID;
}

export function runButtonQualifierForOptions(options: TodoRunOptions, context: RunContext): string {
  const preset = unresolvedTodoRuntimePreset(options, context);
  if (preset) return `(Preset: ${preset})`;
  const model = effectiveTodoRuntime(options, context).model;
  if (!model) return options.step === 'verify' ? '(Fixture)' : '(Choose model)';
  const runtime = modeForOptions(context, options);
  return `(${runtimeModeLabel(runtimeModeForCatalog(runtime))}:${shortTodoRunModelName(labelForRunModel(runtime, model))})`;
}

// todoRunModeLabel is the runtime mechanism a run would use (Agent/cmux/cli/API),
// resolved from the run options against the runtime catalog — the same derivation
// the run buttons use, exposed for the start-of-session hero's "Runtime" chip.
export function todoRunModeLabel(options: TodoRunOptions, context: RunContext): string {
  const preset = unresolvedTodoRuntimePreset(options, context);
  if (preset) return `Preset: ${preset}`;
  if (!effectiveTodoRuntime(options, context).model) return 'Not configured';
  return runtimeModeLabel(runtimeModeForCatalog(modeForOptions(context, options)));
}

export function runButtonLabelForOptions(action: TodoRunAction, options: TodoRunOptions, context: RunContext): string {
  return `${runActionPresentation(action, context).label} ${runButtonQualifierForOptions(options, context)}`;
}

export function todoRunButtonPresentation(options: TodoRunOptions, context: RunContext) {
  if (unresolvedTodoRuntimePreset(options, context)) return { provider: undefined, model: 'Preset default', effort: undefined };
  const modelID = effectiveTodoRuntime(options, context).model;
  if (!modelID) return { provider: undefined, model: options.step === 'verify' ? 'Fixture' : 'Choose model', effort: undefined };
  const runtime = modeForOptions(context, options);
  const spec = runSpec(options);
  const model = runtime.models.find(item => item.id === modelID);
  const provider = PROVIDERS.find(item => item.id === runtime.agent);
  const supportedEfforts = model ? effortOptionsForModel(model, contextEfforts(context)) : [];
  const effort = spec.effort && supportedEfforts.includes(spec.effort)
    ? spec.effort as TodoRunEffort
    : undefined;

  return {
    provider,
    model: shortTodoRunModelName(labelForRunModel(runtime, modelID)),
    effort,
  };
}

export function defaultRunOptionsForAction(action: string, context?: RunContext | null): TodoRunOptions {
  const presets = context?.promptDefaults?.[action]?.presets;
  if (presets) return { step: action, presets, spec: {} };
  return normalizeRunOptions(action, defaultRunOptions);
}

export function reconcileTodoRunOptions(action: string, options: TodoRunOptions, context: RunContext): TodoRunOptions {
  const normalized = normalizeRunOptions(action, options);
  if (normalized.presets !== undefined || context.promptDefaults?.[action]?.presets || !normalized.spec?.model) return normalized;
  const runtime = modeForOptions(context, normalized);
  const spec = runSpec(normalized);
  const model = runtime.models.find(model => model.id === spec.model);
  if (!model) return normalized;
  return normalizeRunOptions(action, {
    ...normalized,
    spec: reconcileModelCapabilities(spec, model, contextEfforts(context)),
  });
}

export function loadLastTodoRunOptions(action: string, context?: RunContext | null): TodoRunOptions {
	const state = readRunChoiceState();
	const options = normalizeRunOptions(action, state.last[action] ?? defaultRunOptionsForAction(action, context));
	if (!runtimeChoiceVisible(currentAuthMode())) return { step: action, presets: options.presets, spec: { effort: options.spec?.effort } };
	return context ? reconcileTodoRunOptions(action, options, context) : options;
}

export function loadRecentAdvancedTodoRunOptions(action: string, context?: RunContext | null): TodoRunOptions[] {
	const state = readRunChoiceState();
	const seen = new Set<string>();
	return (state.recentAdvanced[action] ?? [])
		.map(item => context ? reconcileTodoRunOptions(action, item, context) : normalizeRunOptions(action, item))
		.filter(item => {
			const key = runOptionsKey(item);
			if (seen.has(key)) return false;
			seen.add(key);
			return true;
		});
}

export function rememberTodoRunOptions(action: string, options: TodoRunOptions, advanced = false): TodoRunOptions {
  // Remember presets, but keep branch and hosted model choices scoped to this run.
  const { reuseBranch: _reuseBranch, hostedModel, ...remembered } = options;
  const nextOptions = withoutPromptContent(normalizeRunOptions(action, remembered));
  const state = readRunChoiceState();
  state.last[action] = nextOptions;
  if (advanced) {
    const nextKey = runOptionsKey(nextOptions);
    const recent = (state.recentAdvanced[action] ?? []).filter(item => runOptionsKey(item) !== nextKey);
    state.recentAdvanced[action] = [nextOptions, ...recent].slice(0, 3);
  }
  writeRunChoiceState(state);
  return hostedModel ? { ...nextOptions, hostedModel } : nextOptions;
}

export function rememberTodoRunOptionsForMode(options: TodoRunOptions, advanced = false): TodoRunOptions {
  return rememberTodoRunOptions(actionFromRunOptions(options), options, advanced);
}

// runtimeChoiceKeys are the spec fields that choose a run's runtime.
const runtimeChoiceKeys = ["model", "id", "provider", "mode", "fallbacks"];

// Hosted runs inherit the repository runtime unless the user explicitly picked
// a model. Keep organization presets, but never replay a local spec.model.
export function runRequestRuntime<T extends { presets?: string[]; runtimeProfile?: string; spec?: object }>(body: T, mode: AuthMode, hostedModel?: string): T {
  if (runtimeChoiceVisible(mode)) return body;
  const { runtimeProfile: _profile, ...rest } = body;
  if (!body.spec && !hostedModel) return rest as T;
  const spec = Object.fromEntries(Object.entries(body.spec ?? {}).filter(([key]) => !runtimeChoiceKeys.includes(key)));
  if (hostedModel) spec.model = hostedModel;
  return { ...rest, spec } as T;
}

// useTodoRun POSTs a run for one native TODO in a workspace.
export function useTodoRun(dir: string) {
  const client = useQueryClient();
  const { toast } = useToast();
  const mutation = useMutation({
    mutationKey: ["todos", "run", { dir: dir.trim() }],
    // The endpoint decodes strictly: only dir/ref/step/spec/resume/force are
    // accepted (dir/ref/step/spec/resume/force/reuseBranch), so the body is built fresh from `options` rather than
    // spreading it — a spread would leak driver/runMode/plan/prompt, which
    // `options` still carries for the dialog's own bookkeeping (storage,
    // labels), onto the wire and get rejected with a 400.
    mutationFn: async ({ ref, options }: { ref: string; options: TodoRunOptions }) => {
      const result = await todoMutationStream<TodoRunResponse>(
        `/api/todos/run?${todoQuery(dir)}`,
        {
          method: "POST",
          headers: { "Content-Type": "application/json" },
          body: JSON.stringify(runRequestRuntime({
            ref,
            step: requestStepFor(options),
            presets: options.presets,
            runtimeProfile: options.runtimeProfile,
            spec: options.spec,
            resume: options.resume,
            force: options.force,
            reuseBranch: options.reuseBranch,
          }, currentAuthMode(), options.hostedModel)),
        },
        `Failed to run todo ${ref}`,
        resolved => updateTodoLaunchProgress(client, dir, ref, previous => ({ ...previous, status: 'resolved', step: resolved.step, spec: resolved.spec, specYaml: resolved.specYaml })),
      );
      if (result.status === 'started' && !result.promptRunId) throw new Error(`Failed to run todo ${ref}: response omitted the prompt run ID`);
      return result;
    },
    onMutate: ({ ref, options }) => setTodoLaunchProgress(client, dir, ref, { status: 'preparing', step: requestStepFor(options), requestedSpec: options.spec }),
    onSuccess: (result, { ref }) => {
      toast({ message: result.message || (result.status === "dry_run" ? "Todo run validated" : "Todo run started"), tone: 'success' });
      if (result.status === 'started') {
        updateTodoLaunchProgress(client, dir, ref, previous => ({ ...previous, status: 'admitted', promptRunId: result.promptRunId, sessionId: result.sessionId }));
      } else {
        setTodoLaunchProgress(client, dir, ref, null);
      }
      return invalidateTodoCaches(client, dir, ref);
    },
    onError: (error, { ref }) => updateTodoLaunchProgress(client, dir, ref, previous => ({ ...previous, status: 'failed', error: error.message })),
  });

  const run = useCallback(
    async (ref: string, options: TodoRunOptions = defaultRunOptions): Promise<TodoRunResponse | null> => {
      const cleaned = ref.trim();
      if (!cleaned || mutation.isPending) return null;
      try {
        return await mutation.mutateAsync({ ref: cleaned, options });
      } catch (err) {
        // The todo already has a live run on a process that is still going. That
        // is a decision, not a failure: running both is allowed once confirmed.
        if (!options.force && err instanceof TodoMutationError && err.status === 409) {
          if (!window.confirm(`${err.message}\n\nStart a second run in parallel?`)) return null;
          try {
            return await mutation.mutateAsync({ ref: cleaned, options: { ...options, force: true } });
          } catch {
            return null;
          }
        }
        return null;
      }
    },
    [mutation],
  );

  return {
    runBusy: mutation.isPending,
    runError: mutation.error instanceof Error ? mutation.error.message : "",
    reset: mutation.reset,
    run,
  };
}

export function useTodoRunPreview(dir: string) {
  return useMutation({
    mutationKey: ["todos", "run", "preview", { dir: dir.trim() }],
    mutationFn: ({ body, signal, hostedModel }: { body: TodoRunRequestPayload; signal?: AbortSignal; hostedModel?: string }) => todoMutationJSON<TodoRunPreviewResponse>(
      `/api/todos/run/preview?${todoQuery(dir)}`,
      {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify(runRequestRuntime(body, currentAuthMode(), hostedModel)),
        signal,
      },
      "Failed to preview todo run",
    ),
  });
}

export function todoRunOptionsForRuntimeChange({
  action,
  context,
  options,
  runtime,
}: {
  action: TodoRunAction;
  context: RunContext;
  options: TodoRunOptions;
  runtime: RuntimeBarValue;
}): TodoRunOptions {
  const next = { ...options, spec: runtime };
  return runtime.model ? reconcileTodoRunOptions(action, next, context) : normalizeRunOptions(action, next);
}

export function runChoiceDetail(options: TodoRunOptions, fallback: string, context?: RunContext | null): string {
  if (!context) return fallback;
  const preset = unresolvedTodoRuntimePreset(options, context);
  if (preset) return `Preset: ${preset}`;
  const modelID = effectiveTodoRuntime(options, context).model;
  if (!modelID) return options.step === 'verify' ? 'Fixture' : 'Choose model';
  const runtime = modeForOptions(context, options);
  const spec = runSpec(options);
  const mode = runtimeModeLabel(runtimeModeForCatalog(runtime));
  const model = shortTodoRunModelName(labelForRunModel(runtime, modelID));
  const effort = spec.effort ? ` · ${spec.effort}` : "";
  return `${mode} · ${model}${effort}`;
}

// TodoRunRequestPayload is the exact wire shape POST /api/todos/run (and its
// /preview sibling) accept: dir travels in the query string alongside it (see
// todoQuery), so the body is just ref/step/spec/resume/force. The endpoint
// decodes strictly and rejects runMode/driver/prompt at the top level.
export interface TodoRunRequestPayload {
  ref: string;
  step: string;
  presets?: string[];
  /** @deprecated Runtime profiles are ignored by the server. */
  runtimeProfile?: string;
  spec: AISpecRuntimeValue;
  resume?: boolean;
  force?: boolean;
  reuseBranch?: boolean;
}

export function buildTodoRunPayload({
  ref,
  driver,
  runMode,
  runtime,
  mode,
  presets,
  runtimeProfile,
  resume,
  promptDraft,
  promptDirty,
}: {
  ref: string;
  driver: TodoRunDriver;
  runMode?: string;
  runtime: AISpecRuntimeValue;
  mode: TodoRunAction;
  presets?: string[];
  runtimeProfile?: string;
  resume: boolean;
  promptDraft: string;
  promptDirty: boolean;
}): TodoRunRequestPayload {
  const { spec } = promptRuntimeValueToPayload(runtime);
  const prompt = promptDirty ? { ...spec.prompt, user: promptDraft } : spec.prompt;
  // normalizeRunOptions owns which of runMode/plan/prompt a given action
  // implies, so the dialog cannot drift from what the phase buttons send —
  // only its outcome (the step name) reaches the wire, not those fields
  // themselves; `driver` never did select anything on the wire (the runtime
  // mechanism lives in spec.mode) so it is accepted for symmetry with the
  // phase buttons' call sites and otherwise unused here.
  const normalized = normalizeRunOptions(mode, {
    driver,
    presets,
    runtimeProfile,
    resume: resume || undefined,
    spec: { ...spec, mode: runMode ?? spec.mode, prompt },
  });
  return {
    ref,
    step: requestStepFor(normalized),
    presets: normalized.presets,
    runtimeProfile: normalized.runtimeProfile,
    spec: normalized.spec ?? {},
    resume: normalized.resume,
  };
}
