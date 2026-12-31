import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { fireEvent, render, screen } from "@testing-library/react";
import { expect, it } from "vitest";
import { SettingsPage } from "./SettingsPage";
import { decorateSchema } from "./schema";
import { settingsConfigQuery, settingsPromptsQuery, settingsRunContextQuery, settingsSchemaQuery, settingsTraceQuery } from "./queries";

function renderSettings() {
  const client = new QueryClient();
  client.setQueryData(settingsSchemaQuery().queryKey, {
    type: "object",
    properties: {
      commit: { type: "object", properties: {
        maxCommits: { type: "integer", description: "Limit generated commits" },
        precommit: { type: "object", properties: {
          mode: { oneOf: [{ type: "string", enum: ["prompt", "skip", "fail"] }, { type: "boolean", enum: [false] }] },
        } },
      } },
      procfile: { type: "object", properties: {
        autoRestart: { oneOf: [{ type: "boolean" }, { type: "string", enum: ["no", "on-failure", "always"] }] },
      } },
      test: { type: "object", properties: {
        options: { type: "object", properties: Object.fromEntries(
          ["paths", "tags", "framework", "extra-args"].map(key => [key, { type: "array", items: { type: "string" } } as const]),
        ) },
      } },
    },
  });
  client.setQueryData(settingsPromptsQuery().queryKey, {});
  client.setQueryDefaults(settingsRunContextQuery().queryKey, { enabled: false });
  client.setQueryData(settingsTraceQuery("scope=global").queryKey, {
    sources: [{ origin: "user-home", path: ".gavel.yaml", config: { procfile: { autoRestart: true } } }],
    merged: { procfile: { autoRestart: true } },
  });
  client.setQueryData(settingsConfigQuery("scope=global").queryKey, {
    config: { commit: { precommit: { mode: false } }, procfile: { autoRestart: true } },
  });
  render(<QueryClientProvider client={client}>
    <SettingsPage scope={{ kind: "global" }} repoOptions={[]} onClose={() => {}} onSaved={() => {}} />
  </QueryClientProvider>);
}

it("omits redundant user labels in global settings", () => {
  renderSettings();
  fireEvent.click(screen.getByRole("tab", { name: "Processes" }));
  expect(screen.queryAllByText(/^user( layer)?$/i)).toHaveLength(0);
});

it("resolves nested settings choices before splitting the schema into panels", () => {
  const mode = { title: "Mode", $ref: "#/properties/ai/properties/mode" };
  const schema = decorateSchema({
    type: "object",
    properties: {
      ai: { type: "object", properties: { mode: { type: "string", enum: ["api", "agent"] } } },
      todos: { type: "object", properties: { mode } },
    },
  });
  expect(schema.properties?.todos.properties?.mode.enum).toEqual(["api", "agent"]);
});

it("groups inline integer and gate controls into separate panels and keeps sibling edits", () => {
  renderSettings();
  fireEvent.click(screen.getByRole("tab", { name: "Commit" }));
  const limit = screen.getByRole("spinbutton", { name: "Max commits" });
  expect(screen.getByText("Limit generated commits").closest(".grid-cols-subgrid")).toBeTruthy();
  expect(screen.getByRole("radio", { name: "Skip", checked: true })).toBeTruthy();
  fireEvent.change(limit, { target: { value: "3" } });
  fireEvent.click(screen.getByRole("radio", { name: "Fail" }));
  fireEvent.click(screen.getByRole("button", { name: /Commit checks/ }));
  expect(screen.queryByRole("radio", { name: "Fail" })).toBeNull();
  expect(screen.getByRole("spinbutton", { name: "Max commits" })).toHaveProperty("value", "3");
});

it("keeps empty list controls visible in test options", () => {
  renderSettings();
  fireEvent.click(screen.getByRole("tab", { name: "Tests" }));
  expect(screen.getByRole("combobox", { name: "Paths" })).toBeTruthy();
  expect(screen.getByRole("combobox", { name: "Tags" })).toBeTruthy();
});

it("shows the named policy for a boolean restart alias and allows inheritance", () => {
  renderSettings();
  fireEvent.click(screen.getByRole("tab", { name: "Processes" }));
  expect(screen.getByRole("radio", { name: "On failure", checked: true })).toBeTruthy();
  fireEvent.click(screen.getByRole("radio", { name: "Inherit" }));
  expect(screen.getByRole("radio", { name: "Inherit", checked: true })).toBeTruthy();
});
