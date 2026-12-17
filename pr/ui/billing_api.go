// Serves /api/billing: the compute minutes, storage and sticky sandboxes a billed organization's
// plan includes, with how much of each it uses, to every member.
package ui

import (
	"errors"
	"net/http"

	"github.com/flanksource/gavel/budget"
)

// BillingResponse is the organization's plan's budgets with their use, each naming the plan.
type BillingResponse struct {
	Budgets []budget.Status `json:"budgets"`
}

func (s *Server) handleBilling(w http.ResponseWriter, r *http.Request) {
	if !s.sandboxRunsAvailable(w, r) {
		return
	}
	dispatcher := s.agentRuns.Dispatcher
	if dispatcher.Admission == nil || dispatcher.Admission.Budgets.Plans == nil {
		writeJSONError(w, http.StatusNotFound, errors.New("gavel serve bills no organization: it runs without --billing"))
		return
	}
	statuses, err := dispatcher.Admission.Budgets.Plans.Budgets(r.Context(), s.orgID(), dispatcher.RunLifetime())
	if err != nil {
		writeJSONError(w, http.StatusInternalServerError, err)
		return
	}
	writeJSON(w, BillingResponse{Budgets: statuses})
}
