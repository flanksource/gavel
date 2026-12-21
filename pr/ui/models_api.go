// Serves /api/models: the models a budget or an LLM token can name, captain's catalog and those the organization
// called, and with ?pattern= which of them the pattern matches, as a budget for it would count.
package ui

import (
	"fmt"
	"net/http"
	"slices"

	"github.com/flanksource/captain/pkg/api/registry"
	"github.com/flanksource/gavel/budget"
	"github.com/flanksource/gavel/platform"
)

// ModelChoice is a model a budget or an LLM token can name: one in captain's catalog, with its
// label, provider, aliases and the efforts it takes, or one only the organization's calls name.
// Used says the organization called it.
type ModelChoice struct {
	ID       string   `json:"id"`
	Label    string   `json:"label,omitempty"`
	Provider string   `json:"provider,omitempty"`
	Aliases  []string `json:"aliases,omitempty"`
	Efforts  []string `json:"efforts,omitempty"`
	Used     bool     `json:"used,omitempty"`
}

// ModelsResponse is the models a budget can name, and, for a pattern, the IDs of those it matches:
// null without a pattern, empty when it matches none.
type ModelsResponse struct {
	Models  []ModelChoice `json:"models"`
	Matches []string      `json:"matches"`
}

func (s *Server) handleModels(w http.ResponseWriter, r *http.Request) {
	if !s.sandboxRunsAvailable(w, r) {
		return
	}
	used, err := platform.Store{DB: s.agentRuns.Dispatcher.DB}.UsedModels(r.Context(), s.orgID())
	if err != nil {
		writeJSONError(w, http.StatusInternalServerError, fmt.Errorf("read the organization's models: %w", err))
		return
	}
	var response ModelsResponse
	catalog := slices.SortedStableFunc(slices.Values(registry.KnownModels()), compareModels)
	for _, model := range catalog {
		var efforts []string
		for _, effort := range model.SupportedEfforts {
			efforts = append(efforts, string(effort))
		}
		response.Models = append(response.Models, ModelChoice{
			ID: model.ID, Label: model.Label, Provider: string(model.Provider), Aliases: model.Aliases, Efforts: efforts, Used: slices.Contains(used, model.ID),
		})
	}
	for _, model := range used {
		if !slices.ContainsFunc(response.Models, func(choice ModelChoice) bool { return choice.ID == model }) {
			response.Models = append(response.Models, ModelChoice{ID: model, Used: true})
		}
	}
	if pattern := r.URL.Query().Get("pattern"); pattern != "" {
		matcher := budget.Budget{Model: pattern}
		response.Matches = []string{}
		for _, model := range response.Models {
			if matcher.Matches(model.ID) {
				response.Matches = append(response.Matches, model.ID)
			}
		}
		slices.Sort(response.Matches)
	}
	writeJSON(w, response)
}
