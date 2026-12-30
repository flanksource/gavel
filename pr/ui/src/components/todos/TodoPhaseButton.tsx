import { APPROVAL_ICONS, SESSION_TONES, WORKFLOW_PHASES, type SessionTone } from '@flanksource/clicky-ui/ai';
import { Button, DropdownMenu, SplitButton, type DropdownMenuItem } from '@flanksource/clicky-ui/components';
import { Icon } from '@flanksource/clicky-ui/data';
import type { StaticIconComponent } from '@flanksource/clicky-ui/data';
import { cn } from '@flanksource/clicky-ui/utils';
import { UiCheckFilled, UiCog, UiGitBranch, UiListChecks, UiStop } from '@flanksource/clicky-ui/icons';
import type { TodoItem, TodoLifecycleStep, TodoRunEffort, TodoRunOptions } from '../../types';
import { Spinner } from '../../icons/Spinner';
import { HostedModelPicker, useHostedModelCheck } from '../HostedModelPicker';
import { TodoRuntimeSummary } from './TodoRuntimeSummary';
import type { RunContext } from './providers';
import { runSpec } from './run';
import { continueBranchLabel, type RunBranchChoice } from './runBranchChoice';
import { currentAuthMode } from '../../query';
import { runtimeChoiceVisible } from '../../hostedUI';

/**
 * The todo header's single lifecycle control.
 *
 * It replaces four controls per action (trigger + runtime combo + Advanced cog,
 * rendered twice for Plan and Run) with one split button: the primary does
 * whatever `todo.lifecycle.next` says, and the caret holds every other
 * *applicable* step, each with its own model and effort submenu, plus
 * Advanced.
 *
 * Where the todo stands in plan -> run -> verify used to be a client-side
 * machine derived from status + hasPlan + verification signals. That machine
 * is gone: the server now computes it and hands the header `todo.lifecycle`
 * (every step's status, which one is `next`, and `reason` it picked that one).
 * The only branches left on this side of the wire are the ones no server
 * verdict can replace — a session is running right now, or the todo is
 * parked on a human decision (review/ask).
 *
 * The runtime rides inside the button rather than beside it, so one control
 * says both what will run and exactly what will run it.
 */

export type PhaseRunOptions = Partial<Record<string, TodoRunOptions>>;

// primaryLifecycleAction picks the header's one action. A live session and the
// two human-decision statuses outrank the server's `next` — those are the
// only client-side decisions left; which step, whether it applies, and why is
// the server's call.
//
// A tab about one step (tabStep) offers that step instead of `next`: Definition
// of done always verifies, and Plan plans while the server lets it, unless its
// plan is waiting for a decision.
export type LifecyclePrimaryAction =
  | { kind: 'step'; name: string; label: string; reason: string }
  | { kind: 'stop' }
  | { kind: 'review' }
  | { kind: 'answer' }
  | { kind: 'none'; reason: string };

export function primaryLifecycleAction(todo: TodoItem, sessionInProgress: boolean, tabStep?: string): LifecyclePrimaryAction {
  if (sessionInProgress) return { kind: 'stop' };
  const onTab = tabStep ? todo.lifecycle?.steps.find(entry => entry.name === tabStep) : undefined;
  if (tabStep === 'verify') return { kind: 'step', name: 'verify', label: onTab?.label ?? 'Verify', reason: 'Run the definition of done' };
  if (todo.status === 'review') return { kind: 'review' };
  if (todo.status === 'ask') return { kind: 'answer' };
  if (onTab?.applicable) return { kind: 'step', name: onTab.name, label: onTab.label, reason: `Run the ${onTab.label} step` };
  const lifecycle = todo.lifecycle;
  const next = lifecycle?.next ?? null;
  if (!next) return { kind: 'none', reason: lifecycle?.reason ?? 'Nothing to run.' };
  const step = lifecycle?.steps.find(entry => entry.name === next);
  return { kind: 'step', name: next, label: step?.label ?? next, reason: lifecycle?.reason ?? '' };
}

// otherLifecycleSteps is every applicable step besides the one already
// suggested — the caret's "run any step" menu. A step the server marked
// inapplicable is left out: offering it would just produce a rejected run.
export function otherLifecycleSteps(todo: TodoItem, primary: LifecyclePrimaryAction): TodoLifecycleStep[] {
  const steps = todo.lifecycle?.steps ?? [];
  const skip = primary.kind === 'step' ? primary.name : undefined;
  return steps.filter(entry => entry.applicable && entry.name !== skip);
}

export type RunStepExtras = { reuseBranch?: boolean };

// primaryRunExtras is what the header's one-click run adds when the previous
// run's branch still exists: continuing on it is the default, so review
// comments left on that branch reach the run that addresses them.
export function primaryRunExtras(primary: LifecyclePrimaryAction, branchChoice: RunBranchChoice | null | undefined): RunStepExtras | undefined {
  if (primary.kind !== 'step' || primary.name !== 'run' || !branchChoice) return undefined;
  return { reuseBranch: true };
}

// runBranchItems are the caret's two explicit run rows — continue on the
// previous branch or start a new one — offered whenever run applies.
export function runBranchItems(
  todo: TodoItem,
  branchChoice: RunBranchChoice | null | undefined,
  onRunStep: (name: string, extras?: RunStepExtras) => void,
  // toPick, set, is why the run step's model must be picked first; both rows say it, disabled.
  toPick?: string,
): DropdownMenuItem[] {
  const runnable = todo.lifecycle?.steps.some(entry => entry.name === 'run' && entry.applicable);
  if (!branchChoice || !runnable) return [];
  const waiting = toPick ? { disabled: true, title: toPick } : {};
  return [
    { label: continueBranchLabel(branchChoice), icon: UiGitBranch, group: 'Branch', ...waiting, onSelect: () => onRunStep('run', { reuseBranch: true }) },
    { label: 'Run on a new branch', icon: UiGitBranch, group: 'Branch', ...waiting, onSelect: () => onRunStep('run', { reuseBranch: false }) },
  ];
}

type StepGlyph = { icon: StaticIconComponent; tone: SessionTone };

// Glyph and tone for the three pipeline steps come from the library's Agent
// Action Icons set, so a step looks the same in the header as it does in the
// session viewer. Triage and any other server-declared step name (a
// `.gavel.yaml` todos.prompts entry) fall back to a generic glyph — the
// server owns step identity now, so the client cannot enumerate every
// possible name up front.
const KNOWN_STEP_GLYPHS: Partial<Record<string, StepGlyph>> = {
  plan: { icon: WORKFLOW_PHASES.plan.icon, tone: WORKFLOW_PHASES.plan.tone },
  run: { icon: WORKFLOW_PHASES.run.icon, tone: WORKFLOW_PHASES.run.tone },
  verify: { icon: WORKFLOW_PHASES.verify.icon, tone: WORKFLOW_PHASES.verify.tone },
};

const DEFAULT_STEP_GLYPH: StepGlyph = { icon: UiListChecks, tone: 'slate' };

function stepGlyph(name: string): StepGlyph {
  return KNOWN_STEP_GLYPHS[name] ?? DEFAULT_STEP_GLYPH;
}

export type TodoPhaseButtonProps = {
  todo: TodoItem;
  sessionInProgress: boolean;
  /** The step the open tab is about, offered instead of the suggested one. */
  tabStep?: string | undefined;
  context: RunContext | null;
  /** Effective run options per step, already reconciled against the catalog. */
  options: PhaseRunOptions;
  disabled?: boolean;
  busy?: boolean;
  /** Enter a step now; extras carry the run's branch choice. */
  onRunStep: (name: string, extras?: RunStepExtras) => void;
  /** The previous run's branch a new run may continue on. */
  branchChoice?: RunBranchChoice | null;
  /** Stop the run in flight. Absent when nothing is stoppable. */
  onStop?: (() => void) | undefined;
  /** Scroll to / focus the review banner for a plan awaiting a decision. */
  onReview?: (() => void) | undefined;
  /** Change one step's runtime without running it. */
  onOptionsChange: (name: string, options: TodoRunOptions) => void;
  /** Open the full spec editor for a step. */
  onAdvanced: (name: string) => void;
};

// phasePresetsItem is a menu entry, labelled label, toggling each of the organization's runtime
// presets on a step's options, ticking those they apply; none when it has no presets.
export function phasePresetsItem(context: RunContext, options: TodoRunOptions, onChange: (options: TodoRunOptions) => void, label: string): DropdownMenuItem | undefined {
  const presets = context.runtimePresets ?? [];
  if (presets.length === 0) return undefined;
  const chosen = options.presets ?? [];
  return {
    label,
    onSelect: () => {},
    children: presets.map(preset => ({
      label: chosen.includes(preset.id) ? `✓ ${preset.name}` : preset.name,
      ...(preset.description ? { title: preset.description } : {}),
      onSelect: () => onChange({ ...options, presets: chosen.includes(preset.id) ? chosen.filter(id => id !== preset.id) : [...chosen, preset.id] }),
    })),
  };
}

/**
 * The menu rows for every other applicable step.
 *
 * Each step is a *submenu*, not a leaf: running it, changing its model and
 * changing its effort are three different intents on the same step, and
 * flattening them would put a dozen rows in one menu.
 */
function stepItems({
  todo,
  primary,
  context,
  options,
  onRunStep,
  onOptionsChange,
  modelToPick,
}: Pick<TodoPhaseButtonProps, 'todo' | 'context' | 'options' | 'onRunStep' | 'onOptionsChange'> & {
  primary: LifecyclePrimaryAction;
  modelToPick: ReturnType<typeof useHostedModelCheck>;
}): DropdownMenuItem[] {
  return otherLifecycleSteps(todo, primary).map(entry => {
    const glyph = stepGlyph(entry.name);
    const hosted = !runtimeChoiceVisible(currentAuthMode());
    const stepOptions = options[entry.name];
    const spec = stepOptions ? runSpec(stepOptions) : {};
    const models = context?.modes.find(runtime => runtime.id === spec.mode)?.models
      ?? context?.modes.flatMap(runtime => runtime.models)
      ?? [];
    const toPick = modelToPick(context?.promptDefaults?.[entry.name]?.model, stepOptions?.hostedModel);
    const children: DropdownMenuItem[] = [
      { label: `${entry.label} now`, icon: glyph.icon, ...(toPick ? { disabled: true, title: toPick } : {}), onSelect: () => onRunStep(entry.name) },
    ];
    if (context && stepOptions) {
      if (!hosted) children.push({
        label: 'Model',
        group: 'Runtime',
        // Required by the type even though a parent with `children` never
        // fires it — the submenu opens instead.
        onSelect: () => {},
        children: models.map(model => ({
          label: model.id === spec.model ? `✓ ${model.label}` : model.label,
          title: model.id,
          onSelect: () => onOptionsChange(entry.name, { ...stepOptions, spec: { ...spec, model: model.id } }),
        })),
      });
      // A hosted org's runs use the repository's runtime under the presets they pick.
      const presets = runtimeChoiceVisible(currentAuthMode()) ? undefined : phasePresetsItem(context, stepOptions, chosen => onOptionsChange(entry.name, chosen), 'Presets');
      if (presets) children.push({ ...presets, group: 'Runtime' });
      children.push(
        {
          label: 'Effort',
          group: 'Runtime',
          onSelect: () => {},
          children: (context.efforts ?? []).map(value => ({
            label: value === spec.effort ? `✓ ${value}` : value,
            onSelect: () => onOptionsChange(entry.name, { ...stepOptions, spec: { ...spec, effort: value as TodoRunEffort } }),
          })),
        },
      );
    }
    return {
      // The glyph rides in the label rather than the menu's icon slot, which
      // only takes a raw CSS colour and so cannot carry a dark-mode variant.
      label: (
        <span className="flex min-w-0 flex-1 items-center gap-2">
          <Icon icon={glyph.icon} className={cn('size-4 shrink-0', SESSION_TONES[glyph.tone].text)} />
          <span className="shrink-0">{entry.label}</span>
          {hosted && stepOptions?.hostedModel && <span className="max-w-36 truncate text-xs text-muted-foreground" title={stepOptions.hostedModel}>{stepOptions.hostedModel.split('/').at(-1)}</span>}
          {!hosted && stepOptions && context && (
            <TodoRuntimeSummary options={stepOptions} context={context} className="ml-auto" />
          )}
        </span>
      ),
      group: 'Run any step',
      title: entry.label,
      header: hosted ? <HostedModelPicker inline label={`${entry.label} model`} value={stepOptions?.hostedModel}
        placeholder={context?.promptDefaults?.[entry.name]?.model}
        onChange={hostedModel => onOptionsChange(entry.name, { ...stepOptions, step: entry.name, hostedModel })} /> : undefined,
      onSelect: () => onRunStep(entry.name),
      children,
    };
  });
}

/**
 * One small glyph per lifecycle step, saying where the todo stands.
 *
 * Anonymous dots could only say "two of three done" — these say *which*
 * steps, because each keeps its own icon and colour. State rides on the
 * container: a tinted ring for `todo.lifecycle.next`, a faded glyph for a
 * step not done and not next.
 */
export function TodoPhaseTicks({ todo, className }: { todo: TodoItem; className?: string }) {
  const steps = todo.lifecycle?.steps ?? [];
  if (steps.length === 0) return null;
  const next = todo.lifecycle?.next ?? null;

  return (
    <span
      className={cn('inline-flex shrink-0 items-center gap-0.5 rounded-md border border-border bg-muted/20 px-1 py-0.5', className)}
      role="img"
      aria-label={steps.map(entry => `${entry.label} ${entry.name === next ? 'current' : entry.done ? 'done' : 'todo'}`).join(', ')}
    >
      {steps.map(entry => {
        const current = entry.name === next;
        const glyph = stepGlyph(entry.name);
        return (
          <span
            key={entry.name}
            title={`${entry.label}: ${current ? 'current' : entry.done ? 'done' : 'todo'}`}
            className={cn(
              'inline-flex size-6 items-center justify-center rounded',
              current && 'bg-background ring-1 ring-border',
            )}
          >
            <Icon
              icon={glyph.icon}
              className={cn('size-[1.125rem]', !current && !entry.done ? 'text-muted-foreground/40' : SESSION_TONES[glyph.tone].text)}
            />
          </span>
        );
      })}
    </span>
  );
}

export function TodoPhaseButton({
  todo,
  sessionInProgress,
  tabStep,
  context,
  options,
  disabled,
  busy,
  onRunStep,
  onStop,
  onReview,
  onOptionsChange,
  onAdvanced,
  branchChoice,
}: TodoPhaseButtonProps) {
  const primary = primaryLifecycleAction(todo, sessionInProgress, tabStep);
  const targetOptions = primary.kind === 'step' ? options[primary.name] : undefined;
  const targetGlyph = primary.kind === 'step' ? stepGlyph(primary.name) : undefined;
  const primaryExtras = primaryRunExtras(primary, branchChoice);
  const hosted = !runtimeChoiceVisible(currentAuthMode());
  const modelToPick = useHostedModelCheck(hosted);
  const primaryToPick = primary.kind === 'step' ? modelToPick(context?.promptDefaults?.[primary.name]?.model, targetOptions?.hostedModel) : undefined;
  const runToPick = modelToPick(context?.promptDefaults?.run?.model, options.run?.hostedModel);
  const primaryPresets = hosted && primary.kind === 'step' && targetOptions && context
    ? phasePresetsItem(context, targetOptions, chosen => onOptionsChange(primary.name, chosen), `${primary.label} presets`)
    : undefined;
  const items: DropdownMenuItem[] = [
    ...(sessionInProgress ? [] : runBranchItems(todo, branchChoice, onRunStep, runToPick)),
    ...stepItems({ todo, primary, context, options, onRunStep, onOptionsChange, modelToPick }),
    ...(!hosted ? [{
      label: 'Advanced…',
      icon: UiCog,
      group: 'Configure',
      onSelect: () => onAdvanced(primary.kind === 'step' ? primary.name : 'run'),
    }] : []),
    ...(primaryPresets ? [{ ...primaryPresets, group: 'Configure' }] : []),
  ];

  const label = primary.kind === 'step'
    ? primary.label
    : primary.kind === 'stop'
      ? 'Stop'
      : primary.kind === 'answer'
        ? 'Answer'
        : primary.kind === 'review'
          ? 'Review plan'
          : 'Done';

  function activate() {
    if (primary.kind === 'step') return onRunStep(primary.name, primaryExtras);
    if (primary.kind === 'stop') return onStop?.();
    if (primary.kind === 'none') return;
    return onReview?.();
  }

  // Stop with nothing stoppable, review/answer with nowhere to go, and "no
  // step applies" are the cases where the primary genuinely has no action —
  // better disabled and honest than a control that looks live and does
  // nothing.
  const inert = primary.kind === 'none'
    || (primary.kind === 'stop' && !onStop)
    || ((primary.kind === 'review' || primary.kind === 'answer') && !onReview);

  const tooltip = primaryToPick ? primaryToPick
    : primaryExtras && branchChoice ? `${continueBranchLabel(branchChoice)} — the caret offers a new branch instead`
    : primary.kind === 'step' ? (primary.reason || primary.label)
    : primary.kind === 'none' ? primary.reason
      : label;

  return <>
    {hosted && primary.kind === 'step' && <HostedModelPicker label={`${primary.label} model`} value={targetOptions?.hostedModel}
      placeholder={context?.promptDefaults?.[primary.name]?.model} disabled={disabled || busy}
      onChange={hostedModel => onOptionsChange(primary.name, { ...targetOptions, step: primary.name, hostedModel })} />}
    <SplitButton
      label={
        <span
          className={cn(
            'inline-flex min-w-0 items-center gap-1.5',
            // The neutral bordered shell is kept for Stop and only the label is
            // tinted, rather than switching to a solid destructive button.
            primary.kind === 'stop' && 'text-red-600 [[data-theme=dark]_&]:text-red-400',
          )}
        >
          {busy ? (
            <Spinner className="shrink-0 text-xs" />
          ) : targetGlyph ? (
            <Icon icon={targetGlyph.icon} className={cn('size-4 shrink-0', SESSION_TONES[targetGlyph.tone].text)} />
          ) : primary.kind === 'stop' ? (
            <UiStop className="shrink-0 text-xs" />
          ) : primary.kind === 'none' ? (
            <UiCheckFilled className="shrink-0 text-xs text-emerald-600 dark:text-emerald-400" />
          ) : (
            <Icon
              icon={APPROVAL_ICONS.question.icon}
              className={cn('size-4 shrink-0', SESSION_TONES[APPROVAL_ICONS.question.tone].text)}
            />
          )}
          <span className="shrink-0 font-medium">{label}</span>
          {primaryExtras && <UiGitBranch className="shrink-0 text-xs text-muted-foreground" aria-label="continues on the previous branch" />}
          {!hosted && targetOptions && context && (
            <>
              <span className="mx-0.5 h-3.5 w-px shrink-0 bg-border" aria-hidden="true" />
              <TodoRuntimeSummary options={targetOptions} context={context} />
            </>
          )}
        </span>
      }
      items={items}
      onClick={activate}
      disabled={disabled || (!hosted && inert)}
      primaryDisabled={(hosted && inert) || !!primaryToPick}
      variant="outline"
      size="sm"
      align="right"
      className="h-8"
      title={tooltip}
    />
  </>;
}

/** The overflow `⋮` beside the phase button. */
export function TodoOverflowButton({ items, disabled }: { items: DropdownMenuItem[]; disabled?: boolean }) {
  return (
    <DropdownMenu
      align="right"
      menuLabel="Issue actions"
      menuClassName="w-80"
      items={items}
      trigger={
        <Button
          variant="ghost"
          size="icon"
          type="button"
          disabled={disabled}
          title="Issue actions"
          aria-label="Issue actions"
          className="inline-flex h-8 w-8 items-center justify-center rounded-md border border-border text-muted-foreground hover:bg-muted hover:text-foreground disabled:opacity-50"
        >
          <span aria-hidden="true">⋮</span>
        </Button>
      }
    />
  );
}
