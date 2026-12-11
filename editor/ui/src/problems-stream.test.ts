import { describe, expect, it } from "vitest";
import { problemsStreamError } from "./problems-stream";

describe("problemsStreamError", () => {
  const origin = "https://editor.example";
  const event = (data: string, from = origin) => new MessageEvent("error", { data, origin: from });

  it("reports errors from the editor server", () => {
    expect(problemsStreamError(event('{"error":"snapshot unavailable"}'), origin)).toBe("snapshot unavailable");
  });

  it("ignores transport error events and messages from other origins", () => {
    expect([
      problemsStreamError(new Event("error"), origin),
      problemsStreamError(event('{"error":"unexpected"}', "https://other.example"), origin),
    ]).toEqual([undefined, undefined]);
  });

  it.each(["{", "null", "{}", '{"error":7}'])("rejects invalid error payload %s", (data) => {
    expect(() => problemsStreamError(event(data), origin)).toThrow();
  });
});
