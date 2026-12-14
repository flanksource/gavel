import { render, screen, fireEvent, cleanup } from "@testing-library/react";
import { IDBFactory } from "fake-indexeddb";
import { afterEach, expect, it, vi } from "vitest";
import { requestBackground } from "../messages";
import { captureFromParams } from "./model";
import { TodoStore } from "./store";
import { SavedCaptures } from "./SavedCaptures";

vi.mock("../messages");
afterEach(cleanup);

it("surfaces other servers and retries a saved page comment by its original id", async () => {
  const store = new TodoStore(new IDBFactory());
  const server = "https://other.example";
  const page = { url: "https://example.com/docs", title: "Docs" };
  await store.put({ ...captureFromParams(new URLSearchParams()), server, id: "todo", state: "error", createdAt: 1 });
  await store.putComment({
    id: "comment", server, project: "acme", state: "error", error: "Access denied", pageKey: page.url, savedAt: 2,
    draft: { page, input: { body: "Fix heading", anchor: "#title" },
      selection: { anchor: "#title", label: "Title", element: { source: "fixture", html: "<h1/>", pageUrl: page.url } } },
  });
  render(<SavedCaptures server="https://current.example" store={store} />);
  expect((await screen.findByRole("link")).getAttribute("href")).toContain(encodeURIComponent(server));
  expect(screen.getByText("Access denied")).toBeTruthy();
  fireEvent.click(screen.getByRole("button", { name: "Retry comment" }));
  expect(requestBackground).toHaveBeenCalledWith({ type: "retry-saved-comment", id: "comment" });
});
