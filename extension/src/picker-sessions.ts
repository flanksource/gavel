import type { AgentPickerSession } from "../agents/AgentPicker";
import type { AgentSession } from "./gavel-client";

/** Gavel's sessions plus the remembered `selectedId` when Gavel no longer offers it. */
export function pickerSessions(options: { sessions: AgentSession[] | undefined; selectedId: string | undefined }): AgentPickerSession[] {
  const { sessions, selectedId } = options;
  if (!sessions) return [];
  const items: AgentPickerSession[] = sessions.map(session => ({
    id: session.id,
    ...(session.captainSessionId ? { captainSessionId: session.captainSessionId } : {}),
    source: session.source,
    title: session.title,
    ...(session.project ? { project: session.project } : {}),
    ...(session.provider ? { provider: session.provider } : {}),
    ...(session.model ? { model: session.model } : {}),
    ...(session.cwd ? { cwd: session.cwd } : {}),
    ...(session.startedAt ? { startedAt: session.startedAt } : {}),
    ...(session.lastUsedAt ? { lastUsedAt: session.lastUsedAt } : {}),
    ...(session.resumable ? { resumable: true } : {}),
    ...(session.status === "ended" || session.inCmux ? (session.status ? { status: session.status } : {}) : { status: "not in cmux" }),
  }));
  if (selectedId && !sessions.some(session => session.id === selectedId)) items.push({ id: selectedId, source: "agent", title: `${selectedId} (not live)`, status: "not live" });
  return items;
}
