import { describe, expect, it } from "vitest";
import { overlayStyle } from "./preview-host";

describe("overlayStyle", () => {
  it("lays the shared preview exactly over a visible placeholder", () => {
    expect(overlayStyle({ top: 200, left: 722.5, width: 1188, height: 871 })).toEqual({ top: "200px", left: "722.5px", width: "1188px", height: "871px", display: "flex" });
  });

  it.each([
    ["no width", { top: 0, left: 0, width: 0, height: 400 }],
    ["no height", { top: 0, left: 0, width: 400, height: 0 }],
  ])("hides the shared preview over a placeholder with %s", (_, rect) => {
    expect(overlayStyle(rect).display).toBe("none");
  });
});
