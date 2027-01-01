import { useEffect, useState } from "react";
import { Button } from "@flanksource/clicky-ui";
import type { QueuedComment } from "../comment-sync";
import { requestBackground } from "../messages";
import { TodoStore } from "./store";

type CommentDraft = Extract<QueuedComment, { draft: unknown }>;

// Only the standalone extension page can show captures from other origins.
export function SavedCaptures({ server, store }: { server: string; store?: TodoStore }) {
  const [reader] = useState(() => store ?? new TodoStore());
  const [servers, setServers] = useState<string[]>([]);
  const [comments, setComments] = useState<CommentDraft[]>([]);
  const [error, setError] = useState("");
  const [retrying, setRetrying] = useState("");
  useEffect(() => {
    let active = true;
    async function read() {
      try {
        const [queue, rows] = await Promise.all([reader.queue(), reader.commentQueue()]);
        if (!active) return;
        setServers([...new Set(queue.filter(todo => todo.server !== server && todo.state !== "synced").map(todo => todo.server))]);
        setComments(rows.filter((row): row is CommentDraft => row.state !== "synced"));
      } catch (cause) { if (active) setError(String(cause)); }
    }
    void read();
    const timer = window.setInterval(() => void read(), 3000);
    return () => { active = false; window.clearInterval(timer); };
  }, [reader, server]);

  async function retry(id: string) {
    setRetrying(id);
    setError("");
    try {
      await requestBackground({ type: "retry-saved-comment", id });
      setComments(rows => rows.filter(row => row.id !== id));
    } catch (cause) { setError(String(cause)); }
    finally { setRetrying(""); }
  }

  if (!servers.length && !comments.length && !error) return null;
  return <section aria-label="Other saved captures" className="mx-auto max-w-4xl space-y-2 p-4 text-sm text-foreground">
    {servers.map(origin => <a className="block text-primary underline" key={origin} href={`?server=${encodeURIComponent(origin)}`}>Open saved captures for {origin}</a>)}
    {comments.length > 0 && <h2 className="font-semibold">Saved page comments</h2>}
    {comments.map(row => <div key={row.id} className="space-y-1 break-words">
      <p>{row.server} · {row.project} · {row.draft.page.url}</p>
      <p>{row.draft.input.body}</p>
      {row.error && <p className="text-destructive">{row.error}</p>}
      {row.state === "error" ? <Button size="sm" disabled={!!retrying} onClick={() => void retry(row.id)}>Retry comment</Button> : "Pending"}
    </div>)}
    {error && <p role="alert">{error}</p>}
  </section>;
}
