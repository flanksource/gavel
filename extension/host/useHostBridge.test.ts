// @vitest-environment jsdom
import { afterEach, describe, expect, it, vi } from "vitest";
import { saveHostSession, saveHostTarget, storedPresentation } from "./useHostBridge";

afterEach(() => {
  localStorage.clear();
  vi.unstubAllGlobals();
  vi.restoreAllMocks();
});

describe("saving site settings through the extension worker", () => {
  function worker(error?: string) {
    const sendMessage = vi.fn().mockResolvedValue(error ? { ok: false, error } : { ok: true });
    vi.stubGlobal("chrome", { runtime: { sendMessage } });
    return sendMessage;
  }

  it("asks the worker to store the site's target alone", async () => {
    const send = worker();
    await saveHostTarget("global");
    expect(send).toHaveBeenCalledWith({ type: "site-target", target: "global" });
  });

  it("asks the worker to clear only the site's session", async () => {
    const send = worker();
    await saveHostSession(undefined);
    expect(send).toHaveBeenCalledWith({ type: "site-session", session: null });
  });

  it("rejects with the worker's error when it cannot store the setting", async () => {
    worker("Grabber session must be a non-empty string");
    const saved = saveHostSession("s-1");
    await expect(saved).rejects.toThrow("Grabber session must be a non-empty string");
  });
});

it("returns nothing for a panel that never stored a layout, so the host keeps its hover default", () => {
  expect(storedPresentation()).toEqual({});
});

it("reads back the remembered mode and hover size", () => {
  localStorage.setItem("playground.bookmarklet.mode", "rail");
  localStorage.setItem("playground.bookmarklet.hover", JSON.stringify({ width: 520, height: 600 }));
  expect(storedPresentation()).toEqual({ mode: "rail", hover: { width: 520, height: 600 } });
});

it.each([
  ["playground.bookmarklet.mode", "draft", "Invalid panel mode"],
  ["playground.bookmarklet.hover", JSON.stringify({ width: 10, height: 600 }), "Hover panel size"],
])("rejects a corrupt %s record", (key, value, message) => {
  localStorage.setItem(key, value);
  expect(() => storedPresentation()).toThrow(message);
});
