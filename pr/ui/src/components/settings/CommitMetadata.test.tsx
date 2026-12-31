import { JsonSchemaForm } from "@flanksource/clicky-ui/components";
import { fireEvent, render, screen } from "@testing-library/react";
import { expect, it, vi } from "vitest";
import { buildPost } from "./extensions";
import { decorateSchema } from "./schema";

it.each([
  ["stage", ["session", "staged", "unstaged", "all"], "Staged", "staged"],
  ["mergeType", ["rebase", "squash", "merge"], "Merge commit", "merge"],
] as const)("inherits and overrides commit.%s", (key, choices, label, expected) => {
  const schema = decorateSchema({
    type: "object",
    properties: { commit: { type: "object", properties: { [key]: { type: "string", enum: [...choices] } } } },
  });
  const onChange = vi.fn();
  render(<JsonSchemaForm schema={schema} value={{ commit: {} }} onChange={onChange} post={buildPost({}, "project=example", [], [], null)} />);
  expect(screen.getByRole("radio", { name: "Inherit", checked: true })).toBeDefined();
  fireEvent.click(screen.getByRole("radio", { name: label }));
  expect(onChange.mock.lastCall?.[0]).toEqual({ commit: { [key]: expected } });
});

it.each([
  [undefined, "Inherit", "Disabled", false],
  [false, "Disabled", "Enabled", true],
  [true, "Enabled", "Inherit", undefined],
] as const)("edits commit metadata from %s without changing sibling settings", (value, selected, next, expected) => {
  const schema = decorateSchema({
    type: "object",
    properties: {
      commit: { type: "object", properties: { addMetadata: { type: "boolean" }, maxCommits: { type: "integer" } } },
    },
  });
  const onChange = vi.fn();
  render(
    <JsonSchemaForm
      schema={schema}
      value={{ commit: { addMetadata: value, maxCommits: 3 } }}
      onChange={onChange}
      post={buildPost({}, "project=example", [], [], null)}
    />,
  );
  expect(screen.getByRole("radio", { name: selected, checked: true })).toBeDefined();
  fireEvent.click(screen.getByRole("radio", { name: next }));
  expect(onChange.mock.lastCall?.[0]).toEqual({ commit: { maxCommits: 3, addMetadata: expected } });
});
