// @vitest-environment jsdom
import { act } from "react";
import { createRoot, type Root } from "react-dom/client";
import { afterEach, expect, it, vi } from "vitest";
import { RemoteSchemaApproval } from "./RemoteSchemaApproval";

(globalThis as { IS_REACT_ACT_ENVIRONMENT?: boolean }).IS_REACT_ACT_ENVIRONMENT = true;

const location = "https://json-schema.org/draft/2020-12/schema";
let root: Root | undefined;
let container: HTMLDivElement;

afterEach(() => {
  act(() => root?.unmount());
  container?.remove();
});

function mount(declined: boolean) {
  const handlers = { onAllow: vi.fn(), onDecline: vi.fn(), onReconsider: vi.fn() };
  container = document.createElement("div");
  document.body.append(container);
  root = createRoot(container);
  act(() => root!.render(<RemoteSchemaApproval location={location} declined={declined} {...handlers} />));
  return handlers;
}

function click(label: string) {
  const button = Array.from(container.querySelectorAll("button")).find((item) => item.textContent === label);
  expect(button, label).toBeDefined();
  act(() => button!.click());
}

it("asks to fetch the schema as an approval, not an error alert", () => {
  const handlers = mount(false);
  expect(container.querySelector('[role="alert"]')).toBeNull();
  expect(container.querySelector("section h2")?.textContent).toBe("Fetch remote schema?");
  expect(container.querySelector("code")?.textContent).toBe(location);
  click("Allow and fetch");
  click("Not now");
  expect([handlers.onAllow.mock.calls.length, handlers.onDecline.mock.calls.length]).toEqual([1, 1]);
});

it("collapses to a one-line prompt to review once declined", () => {
  const handlers = mount(true);
  expect(container.querySelector("section")).toBeNull();
  expect(container.querySelector('[role="alert"]')).toBeNull();
  click("Review…");
  expect(handlers.onReconsider).toHaveBeenCalledOnce();
});
