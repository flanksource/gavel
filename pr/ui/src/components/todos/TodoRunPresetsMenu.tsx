// The Presets menu of a hosted run: the organization's runtime presets a member picks for a step,
// which the run applies under its repository's runtime.
import { MultiSelect } from "@flanksource/clicky-ui/components";
import type { TodoRunOptions } from "../../types";
import type { RunContext } from "./providers";

export function TodoRunPresetsMenu({ label, context, options, disabled, onChange }: {
  label: string;
  context: RunContext;
  options: TodoRunOptions;
  disabled?: boolean;
  onChange: (options: TodoRunOptions) => void;
}) {
  const presets = context.runtimePresets ?? [];
  if (presets.length === 0) return null;
  return (
    <MultiSelect
      ariaLabel={`${label} presets`}
      placeholder="Presets"
      options={presets.map(preset => ({ value: preset.id, label: preset.name, ...(preset.description ? { description: preset.description } : {}) }))}
      value={options.presets ?? []}
      disabled={disabled}
      onChange={chosen => onChange({ ...options, presets: chosen })}
      triggerClassName="h-8 text-xs"
    />
  );
}
