import { useEffect, useRef, useState } from 'react';
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import type { SessionChatCapabilities, SpecPermissionMode } from '@flanksource/clicky-ui/ai';
import type { AgentSession } from '../../types';
import { HttpError, mutationJSON, queryKeys } from '../../query';
import { captainSessionUrl } from '../todos/TodoSessionDetail';
import { fetchSessionChat, fetchSessionResume, postSessionInterrupt, postSessionPermissionMode } from './sessionChatApi';

// While a run this view started is in flight the sessions list and the live
// chat are polled at this cadence, so the live indicator (and with it `follow`)
// and the chat's queue/status catch up within a few seconds instead of the 15s
// idle poll.
const RUN_POLL_MS = 3_000;
// A sent message must show its process live within this window, or the run is
// treated as never started and `follow` stops instead of staying on forever.
export const RUN_START_TIMEOUT_MS = 60_000;
const SEND_CONTEXT = 'Send session message';

/** Captain's ChatMessageResponse (pkg/cli/prompt_chat_types.go). */
export interface SessionMessageResponse {
  runId?: string;
  deliveryChannel?: 'claude-socket' | 'codex-queue' | 'cmux-message';
  messageId: string;
  status: string;
  capabilities: SessionChatCapabilities;
}

export function sessionMessageUrl(sessionId: string): string {
  return `${captainSessionUrl(sessionId)}/message`;
}

function parseSessionMessageResponse(payload: unknown): SessionMessageResponse {
  const response = payload as Partial<SessionMessageResponse> | null;
  const caps = response?.capabilities as Record<string, unknown> | undefined;
  const flagsValid = !!caps && (['interrupt', 'steer', 'followUp', 'resume'] as const).every(flag => typeof caps[flag] === 'boolean');
  const delivery = response?.deliveryChannel;
  const targetValid = delivery === undefined
    ? typeof response?.runId === 'string' && !!response.runId
    : response?.runId === undefined
      && ((delivery === 'claude-socket' && response?.status === 'sent')
        || ((delivery === 'codex-queue' || delivery === 'cmux-message') && response?.status === 'queued'));
  if (!targetValid || typeof response?.messageId !== 'string' || typeof response.status !== 'string' || !flagsValid) {
    throw new Error(`${SEND_CONTEXT}: invalid response ${JSON.stringify(payload)}, expected a run or live delivery with messageId, status, and capabilities`);
  }
  return response as SessionMessageResponse;
}

/** How Captain recreates a session worktree whose branch is gone
 *  (pkg/cli/prompt_chat_types.go WorktreeRecovery). */
export const WORKTREE_RECOVERIES = ['new', 'head'] as const;
export type WorktreeRecovery = (typeof WORKTREE_RECOVERIES)[number];

/** Captain's WorktreeUnavailable: the `worktree` field of the 409 a resume
 *  answers when its worktree and branch are both gone. */
export interface WorktreeUnavailable {
  path: string;
  branch: string;
  head?: string;
  recoveries: WorktreeRecovery[];
}

/** The recovery offer a refused send carries; undefined for any other failure. */
function worktreeUnavailableOf(error: Error): WorktreeUnavailable | undefined {
  if (!(error instanceof HttpError) || error.status !== 409) return undefined;
  const body = error.body as { worktree?: unknown } | null;
  if (body?.worktree === undefined) return undefined;
  const offer = body.worktree as Partial<WorktreeUnavailable> | null;
  const recoveries = offer?.recoveries;
  if (typeof offer?.path !== 'string' || typeof offer.branch !== 'string' || !offer.branch
    || (offer.head !== undefined && typeof offer.head !== 'string')
    || !Array.isArray(recoveries) || recoveries.length === 0
    || !recoveries.every(recovery => (WORKTREE_RECOVERIES as readonly unknown[]).includes(recovery))) {
    throw new Error(`${SEND_CONTEXT}: invalid response ${JSON.stringify(error.body)}, expected worktree {path, branch, head?, recoveries: (${WORKTREE_RECOVERIES.join('|')})[]}`);
  }
  return offer as WorktreeUnavailable;
}

/** Sends to the live session, or resumes a finished one; Captain decides which.
 *  `permissionMode` is the posture a resumed run starts in; `worktree` how it
 *  recreates a worktree whose branch is gone. */
export async function postSessionMessage({ sessionId, text, permissionMode, worktree }: {
  sessionId: string;
  text: string;
  permissionMode?: SpecPermissionMode;
  worktree?: WorktreeRecovery;
}): Promise<SessionMessageResponse> {
  const payload = await mutationJSON<unknown>({
    url: sessionMessageUrl(sessionId),
    method: 'POST',
    body: { text, ...(permissionMode ? { permissionMode } : {}), ...(worktree ? { worktree } : {}) },
    context: SEND_CONTEXT,
  });
  return parseSessionMessageResponse(payload);
}

/** The posture a resume starts selected on: the one asked for while the
 *  runtime still offers it, else "default" when offered, else the first offered. */
export function selectResumePermissionMode(wanted: SpecPermissionMode | undefined, modes: SpecPermissionMode[]): SpecPermissionMode | undefined {
  if (wanted && modes.includes(wanted)) return wanted;
  return modes.includes('default') ? 'default' : modes[0];
}

/**
 * Drives a SessionChatComposer for one dashboard session. Capabilities come, in
 * order, from the live chat Captain has attached to the session (which also
 * supplies the queue, interrupt and permission-mode controls), else the last
 * send's response, else the row's liveness (a live process takes follow-ups, a
 * finished one is resumed) — Captain arbitrates, and a rejection lands in
 * `error`. No attached chat (404) is the normal state of a session not started
 * through gavel; any other chat failure lands in `error`. After a send `follow`
 * stays on for the run it started: through the poll below it ends once the
 * process has been seen live and then gone, or fails into `error` when it never
 * shows up live within `startTimeoutMs`.
 */
export function useSessionMessageComposer(session: AgentSession, { startTimeoutMs = RUN_START_TIMEOUT_MS }: {
  /** How long a sent message may wait for its process to appear live. */
  startTimeoutMs?: number;
} = {}) {
  const queryClient = useQueryClient();
  const [capabilities, setCapabilities] = useState<SessionChatCapabilities>();
  const [following, setFollowing] = useState(false);
  const [actionError, setActionError] = useState<string>();
  const sawLive = useRef(false);
  const { processActive } = session;
  const live = processActive || following;
  const chatKey = queryKeys.agentSessionChat(session.id);
  const refreshChat = () => void queryClient.invalidateQueries({ queryKey: chatKey });
  const action = { onMutate: () => setActionError(undefined), onError: (error: Error) => setActionError(error.message) };

  const chatQuery = useQuery({
    queryKey: chatKey,
    queryFn: ({ signal }) => fetchSessionChat({ sessionId: session.id, signal }),
    retry: false,
    refetchInterval: live ? RUN_POLL_MS : false,
  });
  const chat = chatQuery.data ?? undefined;
  // An ended session can choose the posture it resumes in.
  const resumeQuery = useQuery({
    queryKey: queryKeys.agentSessionResume(session.id),
    queryFn: ({ signal }) => fetchSessionResume({ sessionId: session.id, signal }),
    enabled: !processActive && chatQuery.isSuccess && chatQuery.data === null,
    retry: false,
  });
  const [chosenMode, setChosenMode] = useState<{ sessionId: string; mode: SpecPermissionMode }>();
  const livePermissionMode = chat?.permissionMode;
  // A resume after the live chat ends continues in the posture it ended on.
  useEffect(() => {
    if (livePermissionMode) setChosenMode({ sessionId: session.id, mode: livePermissionMode });
  }, [livePermissionMode, session.id]);
  const resumeModes = (!processActive && !chat && resumeQuery.data?.permissionModes) || [];
  const resumeMode = selectResumePermissionMode(
    chosenMode?.sessionId === session.id ? chosenMode.mode : resumeQuery.data?.permissionMode,
    resumeModes,
  );

  // A resume refused because its worktree is gone, with the message that
  // resends on the recovery the user picks.
  const [worktreeRefusal, setWorktreeRefusal] = useState<{ text: string; message: string; offer: WorktreeUnavailable }>();
  const send = useMutation({
    mutationFn: ({ text, worktree }: { text: string; worktree?: WorktreeRecovery }) => postSessionMessage({
      sessionId: session.id, text, ...(chat ? {} : { permissionMode: resumeMode }), ...(worktree ? { worktree } : {}),
    }),
    onMutate: () => {
      setActionError(undefined);
      setWorktreeRefusal(undefined);
    },
    onError: (error: Error, { text }) => {
      let offer: WorktreeUnavailable | undefined;
      try {
        offer = worktreeUnavailableOf(error);
      } catch (invalid) {
        setActionError((invalid as Error).message);
        return;
      }
      if (offer) setWorktreeRefusal({ text, message: error.message, offer });
      else setActionError(error.message);
    },
    onSuccess: response => {
      sawLive.current = processActive;
      setCapabilities(response.deliveryChannel === undefined ? response.capabilities : undefined);
      setFollowing(response.deliveryChannel === undefined);
      void queryClient.invalidateQueries({ queryKey: queryKeys.agentSessions() });
      refreshChat();
    },
  });
  const interrupt = useMutation({ mutationFn: () => postSessionInterrupt(session.id), ...action, onSuccess: refreshChat });
  const permissionMode = useMutation({
    mutationFn: (mode: SpecPermissionMode) => postSessionPermissionMode({ sessionId: session.id, mode }),
    ...action,
    onSuccess: refreshChat,
  });

  useEffect(() => {
    if (!following) return;
    if (processActive) {
      sawLive.current = true;
      return;
    }
    if (sawLive.current) {
      sawLive.current = false;
      setFollowing(false);
      setCapabilities(undefined);
    }
  }, [following, processActive]);

  useEffect(() => {
    if (!following || processActive || sawLive.current) return;
    const timer = setTimeout(() => {
      setFollowing(false);
      setCapabilities(undefined);
      setActionError(`Resumed run did not start within ${startTimeoutMs / 1000}s`);
    }, startTimeoutMs);
    return () => clearTimeout(timer);
  }, [following, processActive, startTimeoutMs]);

  useEffect(() => {
    if (!following) return;
    const timer = setInterval(() => { void queryClient.invalidateQueries({ queryKey: queryKeys.agentSessions() }); }, RUN_POLL_MS);
    return () => clearInterval(timer);
  }, [following, queryClient]);

  const canSetPermissionMode = !!chat?.capabilities.setPermissionMode && !!chat.permissionMode && chat.permissionModes.length > 0;
  return {
    status: send.isPending ? ('starting' as const) : chat ? chat.status : processActive ? ('running' as const) : ('idle' as const),
    capabilities: chat?.capabilities ?? capabilities ?? {
      interrupt: false,
      steer: processActive,
      followUp: processActive,
      resume: !processActive,
    },
    queued: chat?.queued ?? [],
    error: actionError ?? chatQuery.error?.message ?? resumeQuery.error?.message,
    follow: live,
    send: (text: string) => send.mutate({ text }),
    worktreeRecovery: worktreeRefusal && {
      message: worktreeRefusal.message,
      offer: worktreeRefusal.offer,
      recover: (worktree: WorktreeRecovery) => send.mutate({ text: worktreeRefusal.text, worktree }),
      dismiss: () => setWorktreeRefusal(undefined),
    },
    onInterrupt: chat?.capabilities.interrupt ? () => interrupt.mutate() : undefined,
    permissionMode: canSetPermissionMode ? chat.permissionMode : resumeMode,
    permissionModes: canSetPermissionMode ? chat.permissionModes : resumeMode ? resumeModes : undefined,
    permissionFamily: session.source,
    onPermissionModeChange: canSetPermissionMode
      ? (mode: SpecPermissionMode) => permissionMode.mutate(mode)
      : resumeMode ? (mode: SpecPermissionMode) => setChosenMode({ sessionId: session.id, mode }) : undefined,
  };
}
