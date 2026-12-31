import { expect, it } from "vitest";
import { webFrame } from "./origin";

it("binds the web panel to the serving dashboard and the page origin", () => {
  const frame = webFrame({ server: "https://dashboard.test", documentUrl: "https://example.org/path?q=secret", session: "abc" });
  expect(frame.origin).toBe("https://dashboard.test");
  expect(frame.src).toBe("https://dashboard.test/_assets/review/web.html?parentOrigin=https%3A%2F%2Fexample.org&bridgeSession=abc");
});
