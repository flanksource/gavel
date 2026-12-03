// @vitest-environment jsdom
import { beforeEach, describe, expect, it } from "vitest";
import { ApiError } from "./api";
import { allowedRemoteSchemas, allowRemoteSchema, disabledRemoteSchema } from "./remote-schemas";

const metaschema = "https://json-schema.org/draft/2020-12/schema";
const other = "https://example.com/schema.json";

describe("remote schema approvals", () => {
  beforeEach(() => window.localStorage.clear());

  it("remembers each approved URL once, across reads of localStorage", () => {
    allowRemoteSchema(metaschema);
    allowRemoteSchema(other);
    allowRemoteSchema(metaschema);
    expect(allowedRemoteSchemas()).toEqual([metaschema, other]);
    expect(JSON.parse(window.localStorage.getItem("gavel-edit:allowed-remote-schemas") ?? "")).toEqual([metaschema, other]);
  });

  it("fails loudly on a corrupted stored value", () => {
    window.localStorage.setItem("gavel-edit:allowed-remote-schemas", `{"url":"${other}"}`);
    expect(() => allowedRemoteSchemas()).toThrow(/must be a JSON array of URLs/);
  });

  it.each([
    ["a remote_schema_disabled denial", new ApiError(400, JSON.stringify({ code: "remote_schema_disabled", location: metaschema, error: "not fetched" })), metaschema],
    ["a plain-text 400", new ApiError(400, "remote schema was not fetched"), undefined],
    ["another JSON error code", new ApiError(409, JSON.stringify({ code: "no_project", location: metaschema })), undefined],
    ["a non-API error", new Error("network"), undefined],
  ])("reads the refused schema from %s", (_, cause, location) => {
    expect(disabledRemoteSchema(cause)).toBe(location);
  });
});
