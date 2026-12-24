import { lazy, Suspense, useEffect, useMemo, useRef, useState } from "react";
import { useQueryClient } from "@tanstack/react-query";
import { Button, Field, Modal, rehydrateRefs, SegmentedControl, Tabs } from "@flanksource/clicky-ui/components";
import { CodeBlock, Markdown } from "@flanksource/clicky-ui/data";
import { PromptRunEditor, promptRuntimeValueToPayload, type AIPromptRunValue, type AISpecRuntimeValue, type ResolvedRuntimeSpec, type RuntimePreset } from "@flanksource/clicky-ui/ai";
import { createRuntimePreset, runtimePresetLibraryQuery } from "../prompts/runtimePresetCatalog";
import type { TodoItem, TodoRunOptions } from "../../types";
import { Spinner } from "../../icons/Spinner";
import { inputClass } from "./format";
import {
  lastTodoRunOptions,
  loadRecentAdvancedTodoRunOptions,
  runChoiceDetail,
  runOptionsKey,
  runSpec,
  TodoRunContextError,
  type TodoRunRequestPayload,
  useTodoRunContext,
  useTodoRunPreview,
} from "./run";
import {
  buildRunFamilies,
  isCmuxMode,
  type RunContext,
} from "./providers";
import { lastPromptRunOptions, verificationSpec } from "./PromptRunButton";
import { TodoRunWarnings } from './TodoRunWarnings';
import { continueBranchLabel, NEW_BRANCH_LABEL, type RunBranchChoice } from './runBranchChoice';
import { usePlanActions } from './planActions';
import { PlanTldrCallout, usePlanQuery } from './PlanTldr';

const RUN_SPEC_SECTIONS = ["model", "prompt", "permissions", "workspace", "verify", "commit"] as const;
const VERIFY_SPEC_SECTIONS = ["model", "permissions", "verify"] as const;
const INITIAL_RUNTIME_VALUE: AISpecRuntimeValue = {};
const MdxEditorField = lazy(() => import("@flanksource/clicky-ui/mdx-editor").then((module) => ({ default: module.MdxEditorField })));

// seedRequestForStep never carries a remembered choice into a freshly opened
// (or freshly switched) step: model/effort/prompt from a prior run must not
// silently outrank `.gavel.yaml` / prompt-frontmatter defaults just because
// the operator opened Advanced. Presets stay undefined too, so the server's
// own step defaults resolve. "Last used" below offers the remembered choice
// back as an explicit, clickable restore instead.
function seedRequestForStep(): AIPromptRunValue {
  return { spec: {} };
}

// initialStepFor picks the step the picker opens on: a step the caller forced
// (one of the Run/Plan buttons) outranks everything, then the todo's own
// server-computed suggestion (TodoLifecycle.next), then the first step the
// project's lifecycle declares.
function initialStepFor(initialMode: string | undefined, nextStep: string | null | undefined, context: RunContext | null): string {
  if (initialMode) return initialMode;
  if (nextStep) return nextStep;
  return context?.lifecycle.steps[0]?.name ?? "run";
}

export function TodoRunAdvancedDialog({
  open,
  onClose,
  onRun,
  loading,
  title = "Run todo",
  initialMode,
  nextStep = null,
  dir,
  refID,
  branchChoice = null,
  reviewRequired = false,
  onChanged,
  onLaunch,
}: {
  open: boolean;
  onClose: () => void;
  onRun: (options: TodoRunOptions) => void;
  loading?: boolean;
  title?: string;
  // A specific lifecycle step name the caller wants preselected (e.g. the
  // Run/Plan buttons' own advanced-options cog). Omit to let the todo's own
  // suggestion (nextStep) or the project's first declared step decide.
  initialMode?: string;
  nextStep?: string | null;
  dir: string;
  refID: string;
  // The branch a run may continue on, when the todo's previous run left one.
  branchChoice?: RunBranchChoice | null;
  reviewRequired?: boolean;
  onChanged?: (todo: TodoItem) => void;
  onLaunch?: () => void;
}) {
  const queryClient = useQueryClient();
  const [runRequest, setRunRequest] = useState<AIPromptRunValue>({ spec: INITIAL_RUNTIME_VALUE });
  const runtimeValue = runRequest.spec ?? {};
  const [step, setStep] = useState<string>(initialMode ?? nextStep ?? "run");
  const needsApproval = reviewRequired && step === "run";
  const planQuery = usePlanQuery(dir, refID, open && needsApproval);
  const planActions = usePlanActions(dir);
  const { reset: resetPlanActions } = planActions;
  const [resume, setResume] = useState(false);
  const [reuseBranch, setReuseBranch] = useState(true);
  const [promptDraft, setPromptDraft] = useState("");
  const [promptDirty, setPromptDirty] = useState(false);
  const [previewError, setPreviewError] = useState("");
  const [previewWarnings, setPreviewWarnings] = useState<string[]>([]);
  const [specYAML, setSpecYAML] = useState("");
  const [previewRuntime, setPreviewRuntime] = useState<{ key: string; mode?: string; model?: string; spec?: AISpecRuntimeValue }>();
  const [view, setView] = useState<"form" | "yaml">("form");
  const [regenNonce, setRegenNonce] = useState(0);
  const { context, loading: contextLoading, error: contextError } = useTodoRunContext({ dir, enabled: open });
  const previewMutation = useTodoRunPreview(dir);
  const promptDirtyRef = useRef(false);
  const seededRef = useRef(false);

  const offersBranchChoice = !!branchChoice && step === "run";
  const steps = context?.lifecycle.steps ?? [];
  const selectedStep = steps.find((item) => item.name === step);
  const inputSchema = context?.inputSchemas?.[step];
  const variablesSchema = useMemo(() => {
    const schema = inputSchema && rehydrateRefs(inputSchema);
    return schema?.properties ? schema : { type: "object" as const, properties: {} };
  }, [inputSchema]);
  const submitLabel = selectedStep?.label ?? step;
  const families = context ? buildRunFamilies(context) : [];
  const runtimeKey = JSON.stringify({ dir, refID, step, presets: runRequest.presets, spec: runtimeValue });
  const resolvedRuntime = previewRuntime?.key === runtimeKey ? previewRuntime : undefined;
  const isCmux = isCmuxMode(resolvedRuntime?.mode ?? runtimeValue.mode);
  const activeModels = context?.models ?? [];
  const resolution: ResolvedRuntimeSpec | undefined = resolvedRuntime?.spec
    ? { spec: resolvedRuntime.spec, constraints: {}, trace: [] }
    : undefined;
  // Restores send exactly what was stored: reconciling against the catalog here
  // would quietly swap an effort (xhigh → high) the user never re-chose.
  const lastUsed = step === "verify" ? lastPromptRunOptions("verification") : lastTodoRunOptions(step);
  const lastUsedKey = lastUsed ? runOptionsKey(lastUsed) : undefined;
  const recentAdvanced = step !== "verify"
    ? loadRecentAdvancedTodoRunOptions(step).filter(item => runOptionsKey(item) !== lastUsedKey)
    : [];

  function restore(options: TodoRunOptions) {
    setRunRequest({ presets: options.presets, spec: runSpec(options) });
    setResume(options.resume ?? false);
  }

  function changeStep(next: string) {
    setStep(next);
    setRunRequest(seedRequestForStep());
    setResume(false);
    setPromptDirty(false);
    promptDirtyRef.current = false;
  }

  function editPrompt(value: string) {
    setPromptDraft(value);
    setPromptDirty(true);
    promptDirtyRef.current = true;
  }

  function regeneratePrompt() {
    setPromptDirty(false);
    promptDirtyRef.current = false;
    setRegenNonce((value) => value + 1);
  }

  async function saveRuntimePreset(draft: RuntimePreset) {
    const scopeQuery = "scope=global";
    const library = await queryClient.fetchQuery(runtimePresetLibraryQuery(scopeQuery));
    const target = library.sources.find(source => source.kind === "db" && source.writable && source.records.includes("preset"));
    if (!target) throw new Error("No writable database source for runtime presets");
    const saved = await createRuntimePreset(scopeQuery, target.id, draft);
    await Promise.all([
      queryClient.invalidateQueries({ queryKey: ["settings", "runtime-presets"] }),
      queryClient.invalidateQueries({ queryKey: ["todos", "run-context"] }),
    ]);
    return saved;
  }

  useEffect(() => {
    if (open) resetPlanActions();
  }, [open, refID, resetPlanActions]);

  useEffect(() => {
    if (!open) return;
    setResume(false);
    setReuseBranch(true);
    setPromptDraft("");
    setPromptDirty(false);
    setSpecYAML("");
    setView("form");
    promptDirtyRef.current = false;
  }, [open, initialMode]);

  // Seeds the starting step exactly once per open — not on every context
  // identity change (a background refetch of the run-context query returns a
  // new object with the same data and must not wipe an explicit edit made
  // while the dialog was already open). The ref resets when the dialog
  // closes, so the next open recomputes from initialMode/nextStep again.
  useEffect(() => {
    if (!open) {
      seededRef.current = false;
      return;
    }
    if (!context || seededRef.current) return;
    const resolved = initialStepFor(initialMode, nextStep, context);
    setStep(resolved);
    setRunRequest(seedRequestForStep());
    seededRef.current = true;
  }, [open, initialMode, nextStep, context]);

  function buildRequestPayload(): TodoRunRequestPayload {
    const presets = runRequest.presets;
    const { spec } = promptRuntimeValueToPayload(runtimeValue);
    if (step === "verify") return { ref: refID, step, presets, spec: verificationSpec(spec) };
    const prompt = promptDirty ? { ...spec.prompt, user: promptDraft } : spec.prompt;
    return {
      ref: refID,
      step,
      presets,
      spec: { ...spec, prompt, ...(Object.keys(variablesSchema.properties ?? {}).length && runRequest.variables ? { variables: runRequest.variables } : {}) },
      resume: (isCmux && resume) || undefined,
      reuseBranch: offersBranchChoice ? reuseBranch : undefined,
    };
  }

  useEffect(() => {
    setPreviewWarnings([]);
    if (!open) {
      setPreviewError("");
      return;
    }
    if (!context || contextError || !refID) {
      setPreviewError("");
      return;
    }
    const body = buildRequestPayload();
    let cancelled = false;
    const controller = new AbortController();
    setPreviewError("");
    previewMutation.mutate({ body, signal: controller.signal }, {
      onSuccess: data => {
        if (cancelled) return;
        setPreviewWarnings(data.warnings ?? []);
        setPreviewRuntime({ key: runtimeKey, mode: data.runtimeMode, model: data.model, spec: data.spec });
        setSpecYAML(data.specYaml ?? "");
        if (!promptDirtyRef.current) setPromptDraft(data.prompt ?? "");
      },
      onError: error => {
        if (!cancelled && !(error instanceof DOMException && error.name === "AbortError")) setPreviewError(error.message);
      },
    });
    return () => {
      cancelled = true;
      controller.abort();
    };
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [open, context, contextError, refID, step, runtimeValue, runRequest.presets, runRequest.variables, variablesSchema, resume, reuseBranch, offersBranchChoice, isCmux, promptDraft, promptDirty, regenNonce, previewMutation.mutate]);

  if (!open) return null;

  function submit() {
    if (!context || needsApproval) return;
    const { ref: _ref, ...payload } = buildRequestPayload();
    onRun(payload);
  }

  const planReady = planQuery.data?.found && !!planQuery.data.content?.trim() && !planQuery.isPending && !planQuery.error;
  const submitDisabled = contextLoading || !context || !!contextError || !!loading || planActions.busy;

  async function approvePlan(run: boolean) {
    if (submitDisabled || !needsApproval || !planReady) return;
    const { ref: _ref, ...options } = buildRequestPayload();
    const result = await planActions.approve(refID, { run, options: run ? options : undefined });
    if (!result) return;
    onChanged?.(result.todo);
    if (run) onLaunch?.();
    onClose();
  }

  const promptEditorNode = (
    <div className="space-y-1">
      <div className="flex items-center justify-end gap-2">
        {previewMutation.isPending && <Spinner className="text-xs text-muted-foreground" />}
        <Button variant="ghost" type="button" onClick={regeneratePrompt} disabled={previewMutation.isPending} title="Discard edits and regenerate from the options above" className="h-auto rounded px-1.5 py-0.5 text-[11px] text-muted-foreground hover:bg-muted hover:text-foreground">Regenerate</Button>
      </div>
      <Suspense fallback={<textarea className={`${inputClass} h-auto min-h-[16rem] resize-y font-mono`} value={promptDraft} onChange={(event) => editPrompt(event.currentTarget.value)} placeholder={previewMutation.isPending ? "Loading prompt…" : "Prompt"} />}>
        <MdxEditorField value={promptDraft} onChange={editPrompt} placeholder={previewMutation.isPending ? "Loading prompt…" : "Prompt"} className="min-h-[16rem]" />
      </Suspense>
      {promptDirty && <div className="text-[11px] text-muted-foreground">Edited — sent verbatim as the prompt.</div>}
    </div>
  );

  return (
    <Modal open onClose={onClose} title={needsApproval ? "Review plan & run" : selectedStep ? `${submitLabel} todo` : title} size="2xl" footer={
      <div className="flex flex-wrap justify-end gap-2">
        <Button variant="outline" onClick={onClose}>Cancel</Button>
        {needsApproval ? <>
          <Button variant="outline" onClick={() => void approvePlan(false)} disabled={submitDisabled || !planReady}>Approve</Button>
          <Button onClick={() => void approvePlan(true)} loading={planActions.busy} disabled={submitDisabled || !planReady}>Approve & Run</Button>
        </> : <Button onClick={submit} loading={loading} disabled={submitDisabled}>{submitLabel}</Button>}
      </div>
    }>
      <div className="space-y-3">
        <TodoRunContextError error={contextError} />
        {needsApproval && <section aria-label="Selected plan" className="space-y-2 rounded-md border border-border p-3">
          <div className="text-sm font-medium">Plan approval required</div>
          <p className="text-xs text-muted-foreground">Review the selected plan before approving its immutable revision for implementation.</p>
          {planQuery.isPending ? <Spinner /> : planQuery.error ? <div role="alert" className="text-xs text-red-600">{planQuery.error.message}</div> : !planReady ? <div role="alert" className="text-xs text-red-600">The selected plan has no readable revision to approve.</div> : <>
            <PlanTldrCallout plan={planQuery.data} />
            <div className="max-h-64 overflow-auto"><Markdown text={planQuery.data?.content ?? ''} className="text-sm" /></div>
          </>}
        </section>}
        {planActions.error && <div role="alert" className="text-xs text-red-600">{planActions.error}</div>}
        {contextLoading && <div className="text-xs text-muted-foreground">Loading Captain run providers…</div>}
        {context && !contextError && (
          <>
            <Tabs tabs={[{ id: "form", label: "Form" }, { id: "yaml", label: "YAML" }]} value={view} onChange={value => setView(value as "form" | "yaml")} />
            {resolvedRuntime && <Field label="Resolution"><span className="text-xs text-muted-foreground">{[resolvedRuntime.model, resolvedRuntime.mode].filter(Boolean).join(' · ')}</span></Field>}
            {previewError && <div role="alert" className="text-xs text-red-600">{previewError}</div>}
            <TodoRunWarnings warnings={previewWarnings} />
            {view === "form" ? (
              <div role="tabpanel" aria-label="Form" className="space-y-3">
                <Field label="Prompt">
                  <SegmentedControl
                    aria-label="Prompt"
                    value={step}
                    onChange={(value) => changeStep(value as string)}
                    options={steps.map((item) => ({ id: item.name, label: item.label, disabled: item.readOnly }))}
                  />
                </Field>
                <PromptRunEditor variablesSchema={variablesSchema} value={runRequest} onChange={setRunRequest} presets={context.runtimePresets ?? []} onCreatePreset={saveRuntimePreset} models={activeModels} families={families} tools={context.tools} sandboxCatalog={step === "verify" ? undefined : context.sandboxes} specSections={step === "verify" ? VERIFY_SPEC_SECTIONS : RUN_SPEC_SECTIONS} promptEditor={step === "verify" ? undefined : promptEditorNode} promptLabel="Prompt" resolution={resolution}>
                  <>
                    {branchChoice && offersBranchChoice && (
                      <fieldset className="space-y-1 border-0 p-0">
                        <legend className="mb-1 text-xs font-medium">Branch</legend>
                        <label className="flex items-center gap-2 text-xs"><input type="radio" name="run-branch" checked={reuseBranch} onChange={() => setReuseBranch(true)} /><span>{continueBranchLabel(branchChoice)}</span></label>
                        <label className="flex items-center gap-2 text-xs"><input type="radio" name="run-branch" checked={!reuseBranch} onChange={() => setReuseBranch(false)} /><span>{NEW_BRANCH_LABEL}</span></label>
                      </fieldset>
                    )}
                    {isCmux && step !== "verify" && <label className="inline-flex items-center gap-2 text-xs"><input type="checkbox" checked={resume} onChange={(event) => setResume(event.currentTarget.checked)} /><span>Resume session</span></label>}
                    {(lastUsed || recentAdvanced.length > 0) && (
                      <div className="space-y-1 border-t border-border pt-3">
                        {lastUsed && (
                          <div className="flex flex-wrap gap-1.5">
                            <Button variant="outline" size="sm" type="button" onClick={() => restore(lastUsed)}>
                              Last used · {runChoiceDetail(lastUsed, "last used", context)}
                            </Button>
                          </div>
                        )}
                        {recentAdvanced.length > 0 && (
                          <>
                            <div className="text-[10px] font-semibold uppercase tracking-wide text-muted-foreground">Recent advanced</div>
                            <div className="flex flex-wrap gap-1.5">
                              {recentAdvanced.map((options, index) => (
                                <Button key={runOptionsKey(options)} variant="outline" size="sm" type="button" onClick={() => restore(options)}>
                                  {index + 1}. {runChoiceDetail(options, "advanced", context)}
                                </Button>
                              ))}
                            </div>
                          </>
                        )}
                      </div>
                    )}
                  </>
                </PromptRunEditor>
              </div>
            ) : (
              <div role="tabpanel" aria-label="YAML" className="space-y-2">
                <div className="text-xs text-muted-foreground">Rendered Captain prompt spec sent when this {submitLabel.toLowerCase()} starts.</div>
                {previewMutation.isPending && !specYAML ? <Spinner className="text-sm text-muted-foreground" /> : null}
                <CodeBlock language="yaml" source={specYAML} copyable className="max-h-[60vh] overflow-auto" />
              </div>
            )}
          </>
        )}
      </div>
    </Modal>
  );
}
