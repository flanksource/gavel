import { SegmentedControl, type PostExtension } from "@flanksource/clicky-ui/components";

export const commitBooleanPost: PostExtension = (field, nodes) => {
  if (!["addMetadata", "add-metadata", "autosquash"].includes(field.key)) return nodes;
  return {
    label: nodes.label,
    value: (
      <SegmentedControl<"inherit" | "enabled" | "disabled">
        aria-label={field.key === "autosquash" ? "Autosquash" : "Commit metadata"}
        size="sm"
        value={field.value == null ? "inherit" : field.value ? "enabled" : "disabled"}
        options={[
          { id: "inherit", label: "Inherit" },
          { id: "enabled", label: "Enabled" },
          { id: "disabled", label: "Disabled" },
        ]}
        onChange={(choice) => field.onChange(choice === "inherit" ? undefined : choice === "enabled")}
      />
    ),
  };
};
