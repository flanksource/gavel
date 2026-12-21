import { useState } from "react";
import { JsonSchemaForm, type JsonSchemaObject } from "@flanksource/clicky-ui/components";
import { fireEvent, render, screen } from "@testing-library/react";
import { expect, it, vi } from "vitest";
import config from "../../../../../gavel.schema.json";
import { buildPost, buildPre } from "./extensions";
import { decorateSchema } from "./schema";

vi.mock("../PromptOverrideField", () => ({ PromptOverrideField: () => <span>Prompt editor</span> }));

const schema = decorateSchema(config as JsonSchemaObject);
const models = [{ id: "example-model", label: "Example model", provider: "example", configured: true, reasoning: false }];

function Editor({ section, initial }: { section: string; initial: Record<string, unknown> }) {
  const [value, setValue] = useState(initial);
  return <>
    <JsonSchemaForm inline schema={schema.properties![section] as JsonSchemaObject}
      value={value} onChange={setValue} applyDefaults={false}
      pre={buildPre()} post={buildPost({}, "scope=global", models, [], null)} />
    <output>{JSON.stringify(value)}</output>
  </>;
}

it("edits the model beside the prompt label without replacing the prompt body", () => {
  const message = { prompt: { user: "Describe the diff" }, effort: "low" };
  render(<Editor section="commit" initial={{ message }} />);
  const model = screen.getByRole("combobox", { name: "Message model" });
  expect(model.closest(".grid-cols-subgrid")?.textContent).toContain("Message");
  fireEvent.click(model);
  fireEvent.mouseDown(screen.getByRole("option", { name: "Example model" }));
  expect(JSON.parse(screen.getByRole("status").textContent!)).toEqual({ message: { ...message, model: "example-model" } });
});

it("switches between built-in and custom linters without materializing untouched entries", () => {
  const initial = { linters: { custom: { command: ["check"] } } };
  render(<Editor section="lint" initial={initial} />);
  fireEvent.click(screen.getByRole("tab", { name: "TypeScript" }));
  expect(screen.getByRole("combobox", { name: "Engine" })).toBeTruthy();
  fireEvent.click(screen.getByRole("tab", { name: "custom" }));
  expect(screen.queryByRole("combobox", { name: "Engine" })).toBeNull();
  expect(JSON.parse(screen.getByRole("status").textContent!)).toEqual(initial);
});

it("keeps framework edits separate across tabs", () => {
  render(<Editor section="test" initial={{}} />);
  fireEvent.click(screen.getByRole("tab", { name: "Vitest" }));
  fireEvent.click(screen.getByRole("switch", { name: "Enabled" }));
  fireEvent.click(screen.getByRole("tab", { name: "Playwright" }));
  expect(screen.getByRole("switch", { name: "Enabled", checked: false })).toBeTruthy();
  expect(JSON.parse(screen.getByRole("status").textContent!)).toEqual({ frameworks: { vitest: { enabled: true } } });
});
