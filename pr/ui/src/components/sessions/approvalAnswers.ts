import type { ApprovalDecisionFields, SessionPendingTool } from '@flanksource/clicky-ui/ai';
import type { TodoSessionApproval } from '../../types';

// ApprovalAction is what gavel's approval endpoints accept for one pending
// request: approve/deny answer a tool-permission request (deny optionally with
// a reason), respond answers with structured input (question answers or form
// content), and cancel denies and also interrupts the turn.
export type ApprovalAction = 'approve' | 'deny' | 'respond' | 'cancel';

// ApprovalAnswer is one decision as the endpoints take it.
export interface ApprovalAnswer extends Pick<ApprovalDecisionFields, 'scope' | 'grants'> {
  action: ApprovalAction;
  message?: string;
  input?: Record<string, unknown>;
}

// approvalAnswer maps a decision from clicky-ui's approval controls (the
// transcript's or the Approvals tab's) onto the endpoint's answer. Question
// answers are merged into the request's own input, which the provider reads
// them from.
export function approvalAnswer(
  decision: ApprovalDecisionFields & { allow: boolean; message?: string },
  approval: Pick<TodoSessionApproval, 'input'> | undefined,
): ApprovalAnswer {
  if (!decision.allow) return { action: decision.interrupt ? 'cancel' : 'deny', message: decision.message };
  if (decision.answers) return { action: 'respond', input: { ...approval?.input, answers: decision.answers } };
  if (decision.content) return { action: 'respond', input: decision.content };
  return { action: 'approve', message: decision.message, scope: decision.scope, grants: decision.grants };
}

// approvalPendingTools are the pending requests as the transcript matches them
// to its tool rows, so those rows show the controls that answer them.
export function approvalPendingTools(approvals: TodoSessionApproval[]): SessionPendingTool[] {
  return approvals.map(item => ({
    tool: item.tool,
    input: item.input,
    toolCallId: item.toolUseId,
    approvalId: item.approvalId,
    sessionId: item.sessionId,
    ...(item.kind || item.request ? { kind: item.kind ?? item.request?.kind } : {}),
    ...(item.request ? { request: item.request } : {}),
  }));
}
