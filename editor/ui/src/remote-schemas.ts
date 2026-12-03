import { ApiError } from "./api";
import { readPreviewPreference, writePreviewPreference } from "./preview-workspace-access";

const ALLOWED_REMOTE_SCHEMAS = "gavel-edit:allowed-remote-schemas";

/** The remote schema URLs the user approved fetching, kept in localStorage. */
export function allowedRemoteSchemas(): string[] {
  const stored = readPreviewPreference(ALLOWED_REMOTE_SCHEMAS);
  if (!stored) return [];
  const parsed: unknown = JSON.parse(stored);
  if (!Array.isArray(parsed) || !parsed.every((url) => typeof url === "string"))
    throw new Error(`${ALLOWED_REMOTE_SCHEMAS} in localStorage must be a JSON array of URLs, got ${stored}`);
  return parsed;
}

export function allowRemoteSchema(location: string): void {
  const allowed = allowedRemoteSchemas();
  if (!allowed.includes(location)) writePreviewPreference(ALLOWED_REMOTE_SCHEMAS, JSON.stringify([...allowed, location]));
}

/** The remote schema a request was refused for, when remote schemas are disabled. */
export function disabledRemoteSchema(cause: unknown): string | undefined {
  if (!(cause instanceof ApiError) || cause.status !== 400) return undefined;
  const denial = cause.json<{ code?: string; location?: unknown }>();
  if (denial?.code === "remote_schema_disabled" && typeof denial.location === "string") return denial.location;
  return undefined;
}
