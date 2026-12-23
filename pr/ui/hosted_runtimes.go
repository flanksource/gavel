// Hosted runtime catalog: the agents an organization's sandbox runs can start, served at the
// same /api/chat/models and /api/chat/runtimes paths the local dashboard serves from the host's
// own Captain, so pickers such as the browser extension's work against either.
package ui

import (
	"context"
	"errors"
	"net/http"
	"slices"
	"strings"

	"github.com/flanksource/captain/pkg/ai"
	"github.com/flanksource/captain/pkg/api"
	"github.com/flanksource/gavel/modelkeys"
	"github.com/flanksource/gavel/tenant"
)

// OpenRouter also runs on the Claude agent, with a separate credential.
const hostedAgentProvider = "anthropic"

// serveHostedRuntimeCatalog answers GET /api/chat/models and /api/chat/runtimes with the sandbox
// image's agents that the caller can run: those whose provider has an organization key in use,
// or a personal key of the caller. It reads nothing from the host.
func (s *Server) serveHostedRuntimeCatalog(w http.ResponseWriter, r *http.Request) {
	models, err := s.hostedModels(r.Context(), hostedAgentProvider)
	if err != nil {
		writeJSONError(w, http.StatusInternalServerError, err)
		return
	}
	router, err := s.hostedModels(r.Context(), "openrouter")
	if err != nil && len(models) == 0 {
		writeJSONError(w, http.StatusServiceUnavailable, err)
		return
	}
	models = append(models, router...)
	if r.URL.Path == "/api/chat/runtimes" {
		runtimes := []api.RuntimeFamily{}
		for _, family := range api.RuntimeCatalog() {
			if len(models) == 0 || family.Provider != hostedAgentProvider {
				continue
			}
			for _, mode := range family.Modes {
				if mode.Mode == string(api.ModeAgent) {
					mode.Disabled, mode.DisabledReason, mode.Availability = false, "", api.Available()
					family.Modes = []api.RuntimeModeEntry{mode}
					runtimes = append(runtimes, family)
					break
				}
			}
		}
		writeJSON(w, runtimes)
		return
	}
	writeJSON(w, models)
}

func (s *Server) hostedModels(ctx context.Context, provider string) ([]ai.ModelInfo, error) {
	models := []ai.ModelInfo{}
	scope := tenant.FromContext(ctx)
	if s.orgDB == nil || scope.UserID == nil || scope.OrgID != s.orgID() {
		return models, nil
	}
	key, err := (modelkeys.Store{DB: s.orgDB}).RunKey(ctx, scope.OrgID, scope.UserID, provider)
	if err != nil {
		return nil, errors.New("could not check model keys; try again")
	}
	if key == nil {
		return models, nil
	}
	if kind, ok := modelkeys.KindOf(*key); !ok || kind.Provider != provider {
		return models, nil
	}
	if provider == "openrouter" {
		models, err = openRouterModels(ctx)
		if err != nil {
			return nil, err
		}
	} else {
		models = ai.CatalogInfo([]string{hostedAgentProvider})
		sortModelInfos(models)
	}
	available := []ai.ModelInfo{}
	for _, model := range models {
		if model.Provider != provider || model.Runtime.Mode != api.ModeAgent {
			continue
		}
		// Don't offer a model that the token would replace with its default.
		name := strings.TrimPrefix(model.Runtime.Name, modelkeys.OpenRouterSelector)
		if enabled, _ := key.RunsOn(name, ""); enabled != name {
			continue
		}
		// The static catalog marks an agent model configured when its binary is on this host;
		// a hosted run's binary is in the sandbox image instead.
		model.Configured, model.Availability = true, api.Available()
		available = append(available, model)
	}
	return available, nil
}

// Validate the selector against the same caller-specific menu on preview and start.
func (s *Server) checkHostedModel(ctx context.Context, name string) error {
	provider := hostedAgentProvider
	if strings.HasPrefix(name, modelkeys.OpenRouterSelector) {
		provider = "openrouter"
	}
	models, err := s.hostedModels(ctx, provider)
	if err != nil {
		return err
	}
	if !slices.ContainsFunc(models, func(m ai.ModelInfo) bool { return m.Runtime.Name == name }) {
		return errors.New("that model is unavailable; choose another model or check your model keys")
	}
	return nil
}
