import { useEffect, useMemo, useState } from "react";
import { createRoot } from "react-dom/client";
import { Button } from "@flanksource/clicky-ui/components";
import "@flanksource/clicky-ui/styles.css";
import "./extension.css";
import { connectHostBridge, sendToHost, useHostBridge } from "../host/useHostBridge";
import { validateParentOrigin } from "../host/bridge-parse";
import type { HostState } from "../host/model";
import { commentPins } from "../comments/comment-pins";
import { localUser } from "../comments/gavel-projection";
import type { StoredComment } from "../contracts/comments-store";
import { GavelClient, listProjects } from "./gavel-client";
import { ProjectSelect } from "./ProjectSelect";

const server = location.origin;

function Threads({ page, project, focus }: { page: HostState; project: string; focus: string | undefined }) {
  const client = useMemo(() => new GavelClient({ server, project }), [project]);
  const [comments, update] = useState<StoredComment[]>([]);
  const [error, fail] = useState("");
  const [body, edit] = useState("");
  const [saving, save] = useState(false);
  const [loaded, ready] = useState(false);
  const [id, setId] = useState(() => crypto.randomUUID());
  const { url, title, selection } = page;
  useEffect(() => {
    const controller = new AbortController();
    client.list({ url, title }, { signal: controller.signal }).then(result => {
      if (!controller.signal.aborted) { update(result.comments); ready(true); }
    }, cause => { if (!controller.signal.aborted) fail(String(cause)); });
    return () => controller.abort();
  }, [url, title, client]);
  useEffect(() => {
    sendToHost({ type: "pins", anchors: commentPins(comments) });
  }, [comments, page]);
  useEffect(() => {
    const first = comments.find(item => item.anchor === focus);
    if (focus && first) document.getElementById(first.id)?.scrollIntoView({ block: "center" });
  }, [comments, focus]);

  async function post() {
    save(true);
    fail("");
    try {
      const created = await client.create({
        page: { url, title },
        ...(selection ? { selection } : {}),
        comment: { id, body: body.trim(), createdAt: new Date().toISOString(), author: localUser, anchor: selection?.anchor ?? null },
      });
      update(items => [...items, created]);
      setId(crypto.randomUUID());
      edit("");
    } catch (cause) { fail(String(cause)); }
    finally { save(false); }
  }

  return <>
    <Button variant="outline" disabled={saving} onClick={() => sendToHost({ type: "pick" })}>Pick element</Button>
    <label className="block break-words font-medium">Comment on {selection?.label ?? "this page"}
      <textarea className="mt-2 block w-full rounded-md border border-border bg-background p-2 font-normal" rows={4} required value={body} disabled={saving} onChange={event => edit(event.target.value)} />
    </label>
    <Button disabled={!loaded || !body.trim() || saving} onClick={() => void post()}>{saving ? "Posting…" : "Post comment"}</Button>
    {error && <p role="alert" className="text-destructive">{error}</p>}
    <h2 className="font-semibold">Page comments</h2>
    {!comments.length && !error && <p>{loaded ? "No comments yet" : "Loading…"}</p>}
    {comments.filter(item => !item.parentId).map(item =>
      <article id={item.id} key={item.id} className={`rounded-lg border p-3 ${focus && item.anchor === focus ? "border-primary bg-muted" : "border-border"}`}>
        {item.anchor && <Button variant="ghost" size="sm" onClick={() => sendToHost({ type: "scroll", anchor: item.anchor! })}>Show element</Button>}
        <p className="whitespace-pre-wrap">{item.body}</p>
        {comments.filter(reply => reply.parentId === item.id).map(reply => <p key={reply.id} className="mt-2 border-l pl-2 whitespace-pre-wrap">{reply.body}</p>)}
      </article>)}
  </>;
}

function WebPanel() {
  const { state, error, focus } = useHostBridge();
  const [projects, setProjects] = useState<string[]>();
  const [project, choose] = useState("");
  const [failure, fail] = useState("");
  const connected = !!state;
  useEffect(() => {
    if (connected) listProjects({ server }).then(setProjects, cause => fail(String(cause)));
  }, [connected]);
  return <main className="space-y-4 break-words bg-background p-4 text-sm text-foreground">
    <header className="flex items-center justify-between">
      <h1 className="font-semibold">Gavel comments</h1>
      <Button size="sm" variant="ghost" onClick={() => sendToHost({ type: "minimize" })}>Hide</Button>
    </header>
    {(error || failure) && <p role="alert" className="text-destructive">{error || failure}</p>}
    {state && <p className="text-muted-foreground">{state.title} · {new URL(state.url).host}</p>}
    {projects && (projects.length ? <label className="block">Project
      <ProjectSelect className="mt-1 w-full" projects={projects} value={project} onChange={choose} />
    </label> : <p>Add a project in the Gavel dashboard first.</p>)}
    {state && project && <Threads key={JSON.stringify([state.url, project])} page={state} project={project} focus={focus}/>}
  </main>;
}

const root = createRoot(document.getElementById("app")!);
try {
  const params = new URLSearchParams(location.search);
  const parentOrigin = params.get("parentOrigin");
  const session = params.get("bridgeSession");
  if (!parentOrigin || parentOrigin === "null" || !session || window.parent === window || window.parent !== window.top)
    throw new Error("Open the bookmarklet on the page to review.");
  validateParentOrigin(parentOrigin);
  const ancestor = location.ancestorOrigins?.[0] ?? (document.referrer && new URL(document.referrer).origin);
  if (ancestor && ancestor !== parentOrigin) throw new Error("The review page origin does not match.");
  connectHostBridge({ parentOrigin, session });
  root.render(<WebPanel/>);
} catch (cause) {
  root.render(<p role="alert">{String(cause)}</p>);
}
