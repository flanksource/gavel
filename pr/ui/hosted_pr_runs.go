package ui

import (
	"context"
	"net/http"

	captaindb "github.com/flanksource/captain/pkg/database"
	"github.com/flanksource/gavel/tenant"
)

func canControlPRRun(scope tenant.Scope, run captaindb.PromptRun) bool {
	return scope.UserID != nil && run.Origin == "gavel.pr.lifecycle" && (scope.IsAdmin() || run.Metadata["initiator"] == scope.UserID.String())
}

func writePRRunHistory(w http.ResponseWriter, ctx context.Context, db *captaindb.DB, scope tenant.Scope, runs []captaindb.PromptRun, view map[string]any) {
	history := make([]map[string]any, 0, len(runs))
	for _, run := range runs {
		if run.Origin != "gavel.pr.lifecycle" {
			continue
		}
		control := canControlPRRun(scope, run)
		item := map[string]any{"id": run.ID, "sessionId": run.SessionID, "specProfile": run.SpecProfile, "state": run.State, "canControl": control, "resultText": run.ResultText, "error": run.Error}
		if control {
			if run.Metadata["substrate"] != nil {
				item["sandboxRunId"] = run.ID
			}
			if run.FinishedAt == nil {
				pending, err := pendingApprovals(ctx, db, run.SessionID, &run.ID)
				if err != nil {
					writeJSONError(w, http.StatusInternalServerError, err)
					return
				}
				item["approvals"] = pending
			}
		}
		history = append(history, item)
	}
	view["runs"] = history
	respondJSON(w, http.StatusOK, view)
}

func controlHostedPRRun(w http.ResponseWriter, r *http.Request, db *captaindb.DB, scope tenant.Scope, runs []captaindb.PromptRun, req prLifecycleRequest) {
	for _, run := range runs {
		if run.ID != req.RunID || !canControlPRRun(scope, run) {
			continue
		}
		if req.Operation == "cancel" {
			stopPRLifecycle(w, r, db, &run, true)
			return
		}
		approval, err := db.GetTurnRequest(r.Context(), req.ApprovalID)
		if err != nil || approval == nil || approval.SessionID != run.SessionID || approval.PromptRunID == nil || *approval.PromptRunID != run.ID {
			respondError(w, http.StatusNotFound, "No such approval on this run.")
			return
		}
		action, err := parseApprovalAction(req.Action)
		if err != nil {
			writeJSONError(w, http.StatusBadRequest, err)
			return
		}
		writeApprovalResolution(r.Context(), w, db, approvalAnswer{SessionID: run.SessionID, RequestID: req.ApprovalID, Action: action, Message: req.Message, Input: req.Input, Scope: req.Scope, Grants: req.Grants})
		return
	}
	respondError(w, http.StatusNotFound, "No controllable run on this pull request.")
}
