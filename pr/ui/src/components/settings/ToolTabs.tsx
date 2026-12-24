import { useState } from "react";
import {
  Button, InputField, JsonSchemaForm, Tabs,
  type FieldControl, type JsonSchemaObject, type PostExtension,
} from "@flanksource/clicky-ui/components";
import lint from "../../../../../schemas/lint.schema.json";
import test from "../../../../../schemas/test.schema.json";
import { pathOf } from "./schema";

const frameworkLabels: Record<string, string> = test.properties.framework.items["x-enum-labels"];

export const toolTabsPost: PostExtension = (field, nodes) => {
  const path = pathOf(field.schema);
  if (path !== "lint.linters" && path !== "test.frameworks") return nodes;
  return { label: nodes.label, value: <ToolTabs field={field} linters={path === "lint.linters"} /> };
};

function ToolTabs({ field, linters }: { field: FieldControl; linters: boolean }) {
  const entries = (field.value ?? {}) as Record<string, Record<string, unknown>>;
  const [selected, select] = useState("");
  const [name, setName] = useState("");
  const custom = name.trim();
  const { properties, additionalProperties } = field.schema;
  const go = Object.keys(entries).find(key => ["go", "go test", "gotest", "go-test", "go_test"].includes(key));
  const builtins = linters ? lint.properties.linters.items.enum
    : [...test.properties.framework.items.enum.map(key => key === "go" ? go ?? key : key), "fixture"];
  const keys = [...new Set([...builtins, ...Object.keys(properties ?? {}), ...Object.keys(entries)])];
  const active = keys.includes(selected) ? selected : keys[0];
  const schema = properties?.[active] ?? additionalProperties;
  if (!schema || typeof schema !== "object" || !schema.properties) throw new Error(`Missing settings schema for ${active}`);
  const tabs = keys.map(id => ({ id, label: properties?.[id]?.title ?? frameworkLabels[id] ?? id }));

  function update(next: Record<string, unknown> | undefined) {
    const value = { ...entries };
    if (next) value[active] = next;
    else delete value[active];
    field.onChange(value);
  }

  return (
    <div className="col-span-full min-w-0 space-y-3">
      <Tabs tabs={tabs} value={active} onChange={select} className="flex-wrap" />
      <JsonSchemaForm
        key={active}
        schema={schema as JsonSchemaObject}
        value={entries[active] ?? {}}
        onChange={update}
        layout={{ mode: "inline", labelWidth: "min(32%, 13rem)", valueMaxWidth: "1fr", help: "inline" }}
        size="sm"
        applyDefaults={false}
        showPreferencesMenu={false}
        persistPreferences={false}
      />
      {Object.hasOwn(entries, active) && (
        <Button size="sm" variant="outline" onClick={() => update(undefined)}>Remove {active} override</Button>
      )}
      {linters && (
        <div className="flex flex-wrap items-center gap-2">
          <label className="text-xs font-medium" htmlFor="custom-linter">Custom linter</label>
          <InputField id="custom-linter" value={name} onChange={setName} />
          <Button size="sm" disabled={!custom || keys.includes(custom)} onClick={() => {
            field.onChange({ ...entries, [custom]: {} });
            select(custom);
            setName("");
          }}>Add linter</Button>
        </div>
      )}
    </div>
  );
}
