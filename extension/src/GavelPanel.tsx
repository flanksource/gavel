import { useCallback, useEffect, useLayoutEffect, useMemo, useRef, useState, type ReactNode } from "react";
import {
  Button,
  CommentProvider,
  CommentSidePanel,
  DensityProvider,
  DOCUMENT_ANCHOR,
  Tabs,
  ThemeProvider,
  isUnresolved,
  useCommentContext,
  useCommentRailWidth,
  type Comment,
  type CommentConfig,
  type CommentCreateInput,
  type CommentScrollOptions,
  type DropdownMenuItem,
} from "@flanksource/clicky-ui";
import { CommentCapture, type CommentAgentRun } from "@flanksource/clicky-ui/comments";
import { AgentIdentityProvider } from "@flanksource/clicky-ui/chat";
import { UiLayoutWindow, UiMinus, UiSidebar } from "@flanksource/clicky-ui/icons";
import type { AgentPin } from "@flanksource/page-runtime/schema";
import { AgentPicker, type AgentPickerProps } from "../agents/AgentPicker";
import { EnableCard, type PinnedTarget, type StartSessionRequest } from "../agents/EnableCard";
import { commentPins } from "../comments/comment-pins";
import { AgentRunActions } from "./AgentRunActions";
import { CommentDeliveryMenu, type DraftTarget } from "./CommentDeliveryMenu";
import { CommentQueue, useCommentQueue } from "./CommentQueue";
import { deliverAsking, freshTarget, retryTarget, withEdits } from "./agent-retry";
import { FloatingDraft } from "../host/FloatingDraft";
import { externalUrl, type AnchorState, type HostState, type Presentation, type Selection } from "../host/model";
import { requestPanelMode, saveHostSession, saveHostTarget, sendToHost, useHostBridge } from "../host/useHostBridge";
import type { SessionTarget } from "../host/site-settings";
import { useHostDialog } from "../host/useHostDialog";
import type { DraftBox } from "../host/bridge-parse";
import { RunAgentDialog } from "../agents/RunAgentDialog";
import { agentAssignItems, assignableRoots } from "./assign-items";
import { deliveryLabel, useDeliveryMentionables, useDeliveryPreview } from "./DeliveryPreview";
import { GavelClient, pageKey, type AgentSession, type DeliverTarget } from "./gavel-client";
import { EventSourceProvider } from "@flanksource/clicky-ui/hooks";
import { gavelEventHub } from "./gavel-streams";
import { requestBackground } from "./messages";
import { pageSnapshot } from "./page-snapshot";
import { PanelComposer } from "./PanelComposer";
import { PanelSettingsMenu, type AssignAllAction, type RenderPanelSettings } from "./PanelSettingsMenu";
import { pickerSessions } from "./picker-sessions";
import { fetchRuntimeCatalog } from "./runtime-catalog";
import { SessionTab, SessionTabLabel } from "./SessionTab";
import type { PanelTarget } from "./settings";
import { useAdoptRunSession, useAgentSessions, useCommentAgent, useRuntimeCatalog } from "./useGavelAgents";
import { GAVEL_COMMENT_CONFIG, useGavelComments, type GavelComments } from "./useGavelComments";
import styles from "./GavelPanel.module.css";

let detailOpen = false;

const TAB_KEY = "gavel.panel.tab";
const PAGE_SNAPSHOT_TIMEOUT_MS = 10_000;
type PanelTab = "comments" | "session";

function maximizeHost(open: boolean) {
  detailOpen = open;
  const stored = localStorage.getItem("playground.bookmarklet.width");
  sendToHost({ type: "sidebar-layout", width: stored === null ? 400 : Number(stored), maximized: open });
}

const panelHost = { send: sendToHost, requestMode: requestPanelMode, maximize: maximizeHost };

function describe(cause: unknown): string {
  return cause instanceof Error ? cause.message : String(cause);
}

export function GavelPanel({ target }: { target: PanelTarget }) {
  const client = useMemo(() => new GavelClient({ server: target.server, project: target.project }), [target.server, target.project]);
  // Every SSE stream the panel opens (the comment event feed, the session transcript's live follow) shares one hub connection to gavel.
  const streams = useMemo(() => gavelEventHub(target.server), [target.server]);
  const bridge = useHostBridge();
  const [sidebarWidth] = useCommentRailWidth(400, "playground.bookmarklet.width");
  useEffect(() => {
    sendToHost({ type: "sidebar-layout", width: sidebarWidth, maximized: detailOpen });
  }, [sidebarWidth]);
  const page = bridge.state ? { url: bridge.state.url, title: bridge.state.title } : undefined;
  const comments = useGavelComments({ client, page, streams });
  // Comments go to the global session or to this page's own, whichever the site's target names, or are routed by Gavel when it is automatic; the panel can change all three.
  const [choices, setChoices] = useState<{
    sessionTarget?: SessionTarget;
    pageSession?: string | undefined;
    globalSession?: string | undefined;
  }>({});
  const { sessionTarget, pageSession, globalSession } = { ...target, ...choices };
  // The session target comments are pinned to; AI delivery and automatic routing choose one themselves.
  const pinned: PinnedTarget | undefined = sessionTarget === "global" || sessionTarget === "page" ? sessionTarget : undefined;
  const agentSession = pinned && (pinned === "global" ? globalSession : pageSession);
  const [deliveryError, setDeliveryError] = useState("");
  const { sessions, error: sessionsError, unsupported: agentsOff, refresh: refreshSessions } = useAgentSessions(client);
  const identities = useMemo(() => Object.fromEntries((sessions ?? []).map(session => [session.id, { sessionName: session.title, ...(session.model ? { model: session.model } : {}) }])), [sessions]);
  // The runtime for new sessions starts as the one the grabber was opened with; changing it here applies to this panel until it is closed.
  const [selectedRuntime, setRuntime] = useState<PanelTarget["runtime"]>();
  const runtime = selectedRuntime ?? target.runtime;
  const { catalog, error: catalogError } = useRuntimeCatalog(target.server);
  const runDelivery = page ? client.runTarget({ page, grouping: target.grouping, ...(runtime ? { runtime } : {}) }) : undefined;
  const aiDelivery = useMemo(() => client.aiTarget(runtime), [client, runtime]);
  const defaultTarget = sessionTarget === "ai" ? aiDelivery : undefined;
  const [handingOff, setHandingOff] = useState(false);
  const pageAgent = useCommentAgent({ client, page });
  const defaultState = useDeliveryPreview({ client, page, sessionId: agentSession, defaultTarget, revision: pageAgent.agent, signal: sessions });
  const delivery = defaultState.preview?.route?.target;
  const resolvedSession = defaultState.preview?.session;
  const pageUrl = page?.url;
  const queue = useCommentQueue(pageUrl);
  const pageRef = useRef(pageUrl);
  useLayoutEffect(() => { pageRef.current = pageUrl; }, [pageUrl]);
  const selectionRevision = useRef(0);
  const pendingAdoption = useRef<{ page: string; revision: number } | undefined>(undefined);
  const queuedAdoption = useRef<{ id: string; page: string; revision: number } | undefined>(undefined);
  const sessionWrites = useRef(Promise.resolve());
  const [savingSession, setSavingSession] = useState(false);
  const targets = useDeliveryMentionables(client, page, sessions);
  const [draftTargets, setDraftTargets] = useState<Record<string, DraftTarget | undefined>>({});
  const draftKey = (anchor: string | null | undefined) =>
    `gavel.comment.target.${JSON.stringify([target.server, target.project, pageUrl && pageKey(pageUrl), anchor])}`;
  const draftTarget = (key: string): DraftTarget | undefined => {
    if (Object.hasOwn(draftTargets, key)) return draftTargets[key];
    const saved = sessionStorage.getItem(key);
    return saved ? JSON.parse(saved) as DraftTarget : undefined;
  };
  const chooseDraftTarget = (key: string, next: DraftTarget | undefined) => {
    try {
      if (next) sessionStorage.setItem(key, JSON.stringify(next));
      else sessionStorage.removeItem(key);
    } catch (cause) {
      setDeliveryError(`Could not persist this draft's target: ${describe(cause)}`);
    }
    setDraftTargets(current => ({ ...current, [key]: next }));
  };

  // Session and target changes are saved one at a time, in the order they were asked for; a failure reaches the caller and does not stop later changes.
  const serialize = (work: () => Promise<void>) => {
    const run = sessionWrites.current.then(work);
    sessionWrites.current = run.catch(() => undefined);
    return run;
  };
  const writeSession = (forTarget: PinnedTarget, session: string | undefined) => serialize(async () => {
    if (forTarget === "global") {
      await requestBackground({ type: "global-session", session: session ?? null });
      setChoices(current => ({ ...current, globalSession: session }));
    } else {
      await saveHostSession(session);
      setChoices(current => ({ ...current, pageSession: session }));
    }
  });
  const chooseTarget = (next: SessionTarget) => serialize(async () => {
    await saveHostTarget(next);
    setChoices(current => ({ ...current, sessionTarget: next }));
  });
  // AI delivery and automatic routing have no session of their own to set, and must keep the one the site remembers.
  const chooseSession = (session: string | undefined) => {
    if (!pinned) return;
    const revision = ++selectionRevision.current;
    setSavingSession(true);
    setDeliveryError("");
    writeSession(pinned, session)
      .catch((cause: unknown) => { if (revision === selectionRevision.current) setDeliveryError(describe(cause)); })
      .finally(() => { if (revision === selectionRevision.current) setSavingSession(false); });
  };
  const startSession = async ({ target: forTarget, prefix, runtime: chosen }: StartSessionRequest) => {
    if (!page) throw pageNotReported();
    const session = await client.startSession({ page, prefix, ...(chosen ? { runtime: chosen } : {}), ...(pageAgent.ready ? { edits: pageAgent.edits } : {}) });
    await writeSession(forTarget, session.id);
    void refreshSessions();
  };

  const adoption = useAdoptRunSession({
    comments: comments.comments,
    adopt: sessionId => {
      const requested = pendingAdoption.current;
      pendingAdoption.current = undefined;
      if (!pinned || !requested || pageRef.current !== requested.page || selectionRevision.current !== requested.revision) return;
      chooseSession(sessionId);
      void refreshSessions();
    },
  });

  const { watchNew } = adoption;
  const synced = queue.rows.filter(row => row.state === "synced").map(row => row.id).join(",");
  useEffect(() => {
    if (!synced) return;
    void comments.refresh();
    void refreshSessions();
  }, [synced, comments.refresh, refreshSessions]);
  useEffect(() => {
    const requested = queuedAdoption.current;
    if (!requested || requested.page !== pageUrl || selectionRevision.current !== requested.revision) return;
    const receipt = queue.rows.find(row => row.id === requested.id);
    if (receipt?.state !== "synced") return;
    queuedAdoption.current = undefined;
    if (receipt.adoptSession) {
      pendingAdoption.current = requested;
      watchNew(receipt.remoteId);
    }
  }, [queue.rows, pageUrl, watchNew]);

  async function handOff(choose: () => DeliverTarget, send: (target: DeliverTarget) => Promise<unknown>) {
    setDeliveryError("");
    setHandingOff(true);
    try {
      await deliverAsking({ target: choose(), send, confirm: question => window.confirm(question) });
    } catch (cause) {
      setDeliveryError(describe(cause));
    } finally {
      setHandingOff(false);
      void refreshSessions();
    }
  }
  const deliverTo = (comment: Comment, choose: () => DeliverTarget) => handOff(
    () => withEdits(choose(), pageAgent.agent?.agent.edits), target => comments.deliver(comment.id, target),
  );
  const pageNotReported = () => new Error("The grabber has not reported the page yet");
  const sendFresh = (comment: Comment) => deliverTo(comment, () => {
    if (!runDelivery) throw pageNotReported();
    return freshTarget(runDelivery);
  });
  const retry = (comment: Comment, run: CommentAgentRun) => deliverTo(comment, () => {
    if (!delivery) throw new Error("Choose an available delivery target in Settings");
    return retryTarget({ run, delivery });
  });
  const draftConfig = (anchor: string): CommentConfig => {
    const key = draftKey(anchor);
    const items = targets?.items ?? [];
    return {
      ...GAVEL_COMMENT_CONFIG,
      mentionables: items,
      ...(agentsOff ? {} : { renderDeliveryPreview: (draft: { body: string }) => <CommentDeliveryMenu target={draftTarget(key)} onChange={next => chooseDraftTarget(key, next)}
        targets={items} sessions={sessions} sessionIds={{ ...(globalSession ? { global: globalSession } : {}), ...(pageSession ? { page: pageSession } : {}) }}
        runtime={runtime} catalog={catalog} catalogError={catalogError}
        preview={{ client, page, sessionId: agentSession, defaultTarget, revision: pageAgent.agent, defaultState, body: draft.body }} /> }),
    };
  };
  const create = async (input: CommentCreateInput, selection: Selection) => {
    if (!page) throw pageNotReported();
    if (savingSession) throw new Error("Wait for the delivery target to finish saving.");
    const revision = selectionRevision.current;
    if (pageRef.current !== page.url) throw new Error("The page changed. Review the target and post again.");
    const key = draftKey(input.anchor);
    const destination = draftTarget(key);
    const draft = { page, input, selection };
    if (destination?.kind === "run") {
      const deliver = freshTarget(client.runTarget({ page, runtime: destination.runtime }));
      await queue.capture({ ...draft, deliver: { ...deliver, groupKey: `extension:comment:${crypto.randomUUID()}` } });
    } else if (destination?.kind === "session") {
      await queue.capture({ ...draft, deliver: { kind: "session", sessionId: destination.sessionId } });
    } else if (destination?.kind === "ai") {
      await queue.capture({ ...draft, deliver: aiDelivery });
    } else {
      const id = await queue.capture({ ...draft, delivery: {
        ...(agentSession ? { defaultSessionId: agentSession } : defaultTarget ? { defaultTarget } : {}),
        ...(destination ? { mentionId: destination.mention.id } : {}),
      } });
      if (!destination && pinned && pageRef.current === page.url && revision === selectionRevision.current)
        queuedAdoption.current = { id, page: page.url, revision };
    }
    if (destination) chooseDraftTarget(key, undefined);
  };
  const assignable = assignableRoots(comments.comments, resolvedSession?.id);
  const assignAll = {
    label: delivery?.kind === "ai" ? `Let AI Assign All (${assignable.length})` : `Assign All to ${deliveryLabel(defaultState)} (${assignable.length})`,
    disabled: savingSession || handingOff || !delivery || assignable.length === 0 || (delivery.kind === "session" && !resolvedSession),
    onSelect: () => {
      if (assignAll.disabled || !delivery || !page) return;
      const ids = assignable.map(thread => thread.id);
      const revision = selectionRevision.current;
      const launches = delivery.kind === "run" && !resolvedSession;
      const adopts = launches && pinned !== undefined;
      if (adopts) {
        pendingAdoption.current = { page: page.url, revision };
        adoption.watch(ids);
      }
      void handOff(() => delivery, async target => {
        try {
          await comments.deliverAll(ids, resolvedSession ? { kind: "session", sessionId: resolvedSession.id, ...(target.edits ? { edits: target.edits } : {}) } : target);
        } catch (cause) {
          if (adopts) adoption.cancel();
          throw cause;
        }
      });
    },
  };
  const renderRunDetails = (comment: Comment) => {
    const run = comment.agentRun;
    const stored = comments.comments.find(entry => entry.id === comment.id);
    const capture = stored?.element;
    return (
      <>
        {capture && <CommentCapture capture={capture} />}
        {stored?.agentRun?.reason && <p className="px-1 text-xs text-muted-foreground">AI chose {stored.agentRun.target?.label ?? "this session"}: {stored.agentRun.reason}</p>}
        {run?.state === "error" && (
          <>
            <p role="alert" className="px-1 text-xs text-destructive">{run.error ?? "Agent hand-off failed without an error message."}</p>
            <AgentRunActions
              state={run.state}
              {...(comment.status !== undefined ? { status: comment.status } : {})}
              busy={handingOff}
              onRetry={() => void retry(comment, run)}
              onRetryFresh={() => void sendFresh(comment)}
            />
          </>
        )}
      </>
    );
  };

  const advancedSettings: AgentPickerProps = {
    edits: {
      value: pageAgent.edits,
      disabled: !pageAgent.ready,
      title: "Whether deliveries edit this project’s files or propose patches for review.",
      onChange: next => void pageAgent.setEdits(next),
    },
  };
  const renderSettings: RenderPanelSettings = assignment => page ? (
    <EnableCard
      host={new URL(page.url).host || page.url}
      // The panel only exists while the site is enabled, so the only change the switch can make is to close it.
      enabled={{ value: true, onChange: () => void requestBackground({ type: "disable-site" }).catch((cause: unknown) => setDeliveryError(describe(cause))) }}
      target={{ value: sessionTarget, onChange: next => void chooseTarget(next).catch((cause: unknown) => setDeliveryError(describe(cause))) }}
      runtime={{ value: runtime, catalog, onChange: setRuntime }}
      sessions={{ ...(pageSession ? { page: pageSession } : {}), ...(globalSession ? { global: globalSession } : {}), items: pickerSessions({ sessions, selectedId: undefined }), state: sessions ? "ready" : sessionsError ? "error" : "loading" }}
      onStart={startSession}
      onUse={({ target: forTarget, session }) => writeSession(forTarget, session.id)}
      {...(agentsOff ? { agentsOff } : { footer: <AgentPicker {...advancedSettings} /> })}
    >
      {assignment}
    </EnableCard>
  ) : assignment;
  // The thread whose Advanced… assignment is being chosen.
  const [advanced, setAdvanced] = useState<Comment>();
  const loadCatalog = useCallback(() => fetchRuntimeCatalog({ server: target.server }), [target.server]);
  const error = comments.error ?? bridge.error;
  // Without agents the runtime catalog only fed the agent controls, so its failure is not shown.
  const alerts = [error, deliveryError, queue.error, sessionsError, agentsOff ? null : catalogError, pageAgent.error, targets?.error].filter((message): message is string => !!message);

  return (
    <ThemeProvider>
      <EventSourceProvider value={streams}>
      <AgentIdentityProvider identities={identities}>
      <DensityProvider>
        {/* A floating comment frame may cover the viewport for an open menu, so only the card paints. */}
        <main className={`flex h-dvh min-h-0 flex-col text-foreground ${bridge.floating ? "bg-transparent" : "bg-background"}`}>
          {!bridge.state && (
            <>
              <Alerts messages={alerts} />
              {!bridge.error && <p role="status" className="p-3 text-sm">Connecting to this page…</p>}
            </>
          )}
          {bridge.state && (
            <GavelRail
              host={panelHost}
              state={bridge.state}
              comments={comments}
              config={GAVEL_COMMENT_CONFIG}
              draftConfig={draftConfig}
              clearDraftTarget={anchor => chooseDraftTarget(draftKey(anchor), undefined)}
              create={create}
              floating={bridge.floating}
              {...(bridge.draftBox ? { draftBox: bridge.draftBox } : {})}
              presentation={bridge.presentation}
              anchors={bridge.anchors}
              {...(bridge.focus ? { focus: bridge.focus } : {})}
              alerts={<><Alerts messages={alerts} /><CommentQueue rows={queue.rows} retry={queue.retry} /></>}
              renderRunDetails={renderRunDetails}
              session={{ sessionId: resolvedSession?.id, session: resolvedSession, label: deliveryLabel(defaultState) }}
              sessionContent={<SessionTab server={target.server} sessionId={resolvedSession?.id} targetState={defaultState} />}
              renderSettings={renderSettings}
              assignAll={assignAll}
              extraAssignItems={comment => comment.parentId || agentsOff ? [] : [{
                label: "Let AI choose",
                title: "AI delivers this thread to the session it belongs to, or starts a new one",
                disabled: !isUnresolved(GAVEL_COMMENT_CONFIG, comment.status),
                onSelect: () => void deliverTo(comment, () => aiDelivery),
              }, ...agentAssignItems({
                sessions: sessions ?? [],
                currentSessionId: comment.agentRun?.sessionId,
                runtime,
                disabled: !isUnresolved(GAVEL_COMMENT_CONFIG, comment.status),
                onSession: session => void deliverTo(comment, () => ({ kind: "session", sessionId: session.id })),
                onNew: () => void sendFresh(comment),
                onAdvanced: () => setAdvanced(comment),
              })]}
            />
          )}
        </main>
        <RunAgentDialog
          open={advanced !== undefined}
          mode="assign"
          grouping={target.grouping}
          current={runtime}
          error={deliveryError || null}
          busy={handingOff}
          loadCatalog={loadCatalog}
          onClose={() => setAdvanced(undefined)}
          onRun={chosen => {
            if (!advanced) return;
            void deliverTo(advanced, () => {
              if (!page) throw pageNotReported();
              return freshTarget(client.runTarget({ page, grouping: target.grouping, runtime: chosen }));
            }).then(() => setAdvanced(undefined));
          }}
        />
      </DensityProvider>
      </AgentIdentityProvider>
      </EventSourceProvider>
    </ThemeProvider>
  );
}

function Alerts({ messages }: { messages: string[] }) {
  if (messages.length === 0) return null;
  return (
    <div role="alert" className="shrink-0 space-y-1 border-b border-border p-3 text-sm text-destructive">
      {messages.map(message => <p key={message}>{message}</p>)}
    </div>
  );
}

export type GavelRailProps = {
  host: typeof panelHost;
  state: HostState;
  comments: GavelComments;
  /** The comment config with this panel's targets. */
  config: CommentConfig;
  draftConfig?: (anchor: string) => CommentConfig;
  clearDraftTarget?: (anchor: string) => void;
  /** Saves a thread for background delivery to the target its composer chose. */
  create: (input: CommentCreateInput, selection: Selection) => Promise<void>;
  floating: boolean;
  presentation: Presentation;
  /** Where the floating comment card sits while its frame covers the viewport. */
  draftBox?: DraftBox;
  anchors: AnchorState[];
  focus?: string;
  alerts: ReactNode;
  renderRunDetails: (comment: Comment) => ReactNode;
  session: { sessionId: string | undefined; session: AgentSession | undefined; label?: string };
  sessionContent: ReactNode;
  renderSettings: RenderPanelSettings;
  extraAssignItems: (comment: Comment) => DropdownMenuItem[];
  /** The page-level "assign every open thread" entries. */
  assignAll: AssignAllAction;
};

export function GavelRail(props: GavelRailProps) {
  const { state, comments, anchors } = props;
  const navigate = (anchor: string, options: CommentScrollOptions) => {
    if (!anchors.some(value => value.anchor === anchor && value.available)) return false;
    props.host.send({ type: "scroll", anchor, ...options });
    return true;
  };
  return (
    <CommentProvider
      persistenceKey={`gavel:${externalUrl(state.url).base}`}
      comments={comments.comments}
      config={props.config}
      initialRailMode="all"
      onCreate={async input => {
        const selection = state.selection;
        if (!selection || input.anchor !== selection.anchor || externalUrl(selection.element.pageUrl ?? "").url !== externalUrl(state.url).url)
          throw new Error("Select an element or Comment on page on the current URL before posting this draft");
        await props.create(input, selection);
      }}
      onReply={comments.reply}
      onEdit={comments.edit}
      onEditReply={comments.editReply}
      onUpdateStatus={comments.updateStatus}
      onClose={comments.close}
      onAcknowledge={comments.acknowledge}
      onAssign={comments.assign}
      onDelete={comments.remove}
      onApplyProposal={comments.applyProposal}
      onRejectProposal={comments.rejectProposal}
      onRequestRevision={comments.requestRevision}
      loadProposalDiff={comments.loadProposalDiff}
      onScrollToAnchor={navigate}
      getAnchorTop={anchor => anchors.find(value => value.anchor === anchor && value.available)?.top ?? null}
    >
      <RailContents {...props} />
    </CommentProvider>
  );
}

function readTab(): PanelTab {
  const stored = localStorage.getItem(TAB_KEY);
  return stored === "session" ? "session" : "comments";
}

function RailContents({ state, comments, config, draftConfig, clearDraftTarget, create, floating, draftBox, presentation, anchors, focus, alerts, renderRunDetails, session, sessionContent, renderSettings, extraAssignItems, assignAll, host }: GavelRailProps) {
  const ctx = useCommentContext();
  const [tab, setTab] = useState<PanelTab>(readTab);
  const [snapshot] = useState(() => pageSnapshot({ requestPage: () => host.send({ type: "page" }), timeoutMs: PAGE_SNAPSHOT_TIMEOUT_MS }));
  const chooseTab = (next: string) => {
    if (next !== "comments" && next !== "session") throw new Error(`Unknown sidebar tab: ${next}`);
    setTab(next);
    localStorage.setItem(TAB_KEY, next);
  };
  useHostDialog(true, host.send);
  const labels = Object.fromEntries(anchors.map(value => [value.anchor, value.label]));
  if (state.selection) labels[state.selection.anchor] = state.selection.label;
  const pins = JSON.stringify(commentPins(comments.comments.filter(comment => ctx.comments.some(visible => visible.id === comment.id))));
  useEffect(() => {
    host.send({ type: "pins", anchors: JSON.parse(pins) as AgentPin[] });
  }, [pins, state, host]);
  useEffect(() => {
    if (!state.selection) return;
    // A snapshot the footer composer asked for posts from there instead of opening a floating draft.
    if (snapshot.claim(state.selection)) return;
    ctx.focusAnchor(state.selection.anchor);
    host.send({ type: "draft", active: true, anchor: state.selection.anchor });
  }, [state.selection, ctx.focusAnchor, host, snapshot]);
  useEffect(() => {
    if (focus) { ctx.focusAnchor(focus); chooseTab("comments"); }
  }, [focus, ctx.focusAnchor]);
  // A new element draft can have no comments yet. Only reset a focus that had a thread on this page.
  const populatedFocus = useRef<{ url: string; anchor: string } | null>(null);
  const focused = ctx.railMode === "focused" ? ctx.focusedAnchor : null;
  useEffect(() => {
    if (floating || comments.loading) return;
    const previous = populatedFocus.current;
    if (focused && ctx.commentCounts[focused]) {
      populatedFocus.current = { url: state.url, anchor: focused };
    } else {
      populatedFocus.current = null;
      if (previous?.url === state.url && previous.anchor === focused) ctx.openCommentList();
    }
  }, [floating, comments.loading, focused, ctx.commentCounts, ctx.openCommentList, state.url]);
  useEffect(() => {
    host.send({ type: "highlight", anchor: ctx.highlightAnchor });
  }, [ctx.highlightAnchor, host]);
  if (floating && state.selection) {
    const selection = state.selection;
    return <FloatingDraft selection={selection} {...(draftBox ? { box: draftBox } : {})} config={draftConfig?.(selection.anchor) ?? config} onDiscard={() => clearDraftTarget?.(selection.anchor)} />;
  }

  const openThreads = comments.comments.filter(comment => !comment.parentId && isUnresolved(GAVEL_COMMENT_CONFIG, comment.status)).length;
  const postPageComment = async (input: CommentCreateInput) => {
    const selection = await snapshot.request();
    await create({ ...input, anchor: DOCUMENT_ANCHOR }, selection);
  };
  const rail = presentation === "rail";
  return (
    <>
      <header className="flex shrink-0 items-center gap-1 border-b border-border pr-1" title={state.url}>
        <Tabs
          className={`min-w-0 flex-1 gap-0 border-b-0 ${styles.tabs}`}
          value={tab}
          onChange={chooseTab}
          tabs={[
            { id: "comments", label: "Comments", count: openThreads },
            { id: "session", label: <SessionTabLabel sessionId={session.sessionId} session={session.session} {...(session.label ? { label: session.label } : {})} /> },
          ]}
        />
        <PanelSettingsMenu renderSettings={renderSettings} assignAll={assignAll} />
        <Button
          size="icon"
          variant="ghost"
          className="size-7 shrink-0"
          aria-label={rail ? "Show as hover panel" : "Dock as side rail"}
          title={rail ? "Show as hover panel" : "Dock as side rail"}
          onClick={() => host.requestMode(rail ? "compact" : "rail")}
        >
          {rail ? <UiLayoutWindow className="size-4" aria-hidden /> : <UiSidebar className="size-4" aria-hidden />}
        </Button>
        <Button size="icon" variant="ghost" className="size-7 shrink-0" aria-label="Minimize" title="Minimize" onClick={() => host.send({ type: "minimize" })}>
          <UiMinus className="size-4" aria-hidden />
        </Button>
      </header>
      {alerts}
      {tab === "session" ? (
        // The inspector scrolls its own transcript under a fixed toolbar, so this body does not scroll.
        <div className="flex min-h-0 flex-1 flex-col">
          {sessionContent}
        </div>
      ) : (
        <>
          <div className="min-h-0 flex-1 overflow-y-auto p-2">
            <CommentSidePanel
              previewLines={3}
              onMaximizedChange={host.maximize}
              compact
              hideComposer
              focusedAlignment="flow"
              className="!w-full"
              anchorLabels={labels}
              formatAnchorLabel={anchor => anchor}
              extraAssignItems={extraAssignItems}
              renderRootDetails={renderRunDetails}
              detailTabs={[{
                id: "capture",
                label: "Capture",
                render: thread => <CommentCapture capture={comments.comments.find(comment => comment.id === thread[0]?.id)?.element} expanded />,
              }]}
            />
            {anchors.some(anchor => !anchor.available) && (
              <p role="status" className="mt-3 text-xs text-muted-foreground">Some anchors are unavailable. Their comments are retained.</p>
            )}
          </div>
          <PanelComposer
            config={draftConfig?.(DOCUMENT_ANCHOR) ?? config}
            onCancel={() => clearDraftTarget?.(DOCUMENT_ANCHOR)}
            onPost={postPageComment}
            onPick={({ screenshot }) => host.send({ type: "pick", ...(screenshot ? { screenshot } : {}) })}
          />
        </>
      )}
    </>
  );
}
