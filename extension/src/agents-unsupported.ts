/** Gavel answers agent routes 501 (a GavelError's status) when it has no agent delivery, such as a hosted dashboard: agents are off, not broken. */
export function agentsUnsupported(cause: unknown): boolean {
  return cause instanceof Error && (cause as { status?: unknown }).status === 501;
}
