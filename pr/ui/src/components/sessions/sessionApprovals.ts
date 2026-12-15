import { useMemo } from 'react';
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import type { ApprovalResolveHandler, SessionToolDecision } from '@flanksource/clicky-ui/ai';
import type { TodoSessionApproval } from '../../types';
import { fetchJSON, mutationJSON, queryKeys } from '../../query';
import { approvalAnswer, approvalPendingTools, type ApprovalAnswer } from './approvalAnswers';

// A live session's requests can appear at any moment; an ended one's cannot.
const LIVE_POLL_MS = 3_000;

const sessionApprovalsUrl = (sessionId: string) => `/api/v1/sessions/${encodeURIComponent(sessionId)}/approvals`;

/**
 * The pending approvals of a Sessions-page session, answered from its
 * transcript rows and its Approvals tab. Both go to gavel's session approval
 * endpoints, which read the same Captain store the transcript is served from.
 * A refused answer rejects, so the control that sent it shows the reason.
 */
export function useSessionApprovals(sessionId: string, live: boolean) {
  const queryClient = useQueryClient();
  const queryKey = queryKeys.agentSessionApprovals(sessionId);
  const query = useQuery({
    queryKey,
    queryFn: ({ signal }) => fetchJSON<{ approvals: TodoSessionApproval[] }>({ url: sessionApprovalsUrl(sessionId), signal, context: 'Load session approvals' }),
    refetchInterval: live ? LIVE_POLL_MS : false,
  });
  const approvals = useMemo(() => query.data?.approvals ?? [], [query.data]);
  const answer = useMutation({
    mutationFn: ({ approvalId, ...body }: ApprovalAnswer & { approvalId: string }) => mutationJSON<{ resolved: boolean }>({
      url: `${sessionApprovalsUrl(sessionId)}/${encodeURIComponent(approvalId)}`,
      method: 'POST',
      body,
      context: 'Answer session approval',
    }),
    onSettled: () => queryClient.invalidateQueries({ queryKey }),
  });
  const resolve = (approvalId: string, decision: Parameters<typeof approvalAnswer>[0]) =>
    answer.mutateAsync({ approvalId, ...approvalAnswer(decision, approvals.find(item => item.approvalId === approvalId)) }).then(() => undefined);

  const onPendingToolDecision = async (decision: SessionToolDecision) => {
    const { approvalId } = decision.event;
    if (!approvalId) throw new Error(`The ${decision.event.tool ?? 'tool'} request has no approval id to answer`);
    await resolve(approvalId, decision);
  };
  const onResolveApproval: ApprovalResolveHandler = (approvalId, action, message, fields) =>
    resolve(approvalId, { ...fields, allow: action === 'approve', ...(message ? { message } : {}) });

  return {
    pendingTools: useMemo(() => approvalPendingTools(approvals), [approvals]),
    onPendingToolDecision,
    onResolveApproval,
    error: query.error?.message,
  };
}
