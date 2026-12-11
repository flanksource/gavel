export function problemsStreamError(event: Event, origin: string): string | undefined {
  if (!(event instanceof MessageEvent) || event.origin !== origin) return;
  if (typeof event.data !== "string") throw new Error("invalid error payload");
  const payload: unknown = JSON.parse(event.data);
  if (!payload || typeof payload !== "object" || !("error" in payload) || typeof payload.error !== "string") {
    throw new Error("invalid error payload");
  }
  return payload.error;
}
