// Hosted runtime catalog: the agents an organization's sandbox runs can start, served at the
// same /api/chat/models and /api/chat/runtimes paths the local dashboard serves from the host's
// own Captain, so pickers such as the browser extension's work against either.
package ui

import (
	"fmt"
	"net/http"

	"github.com/flanksource/captain/pkg/ai"
	"github.com/flanksource/captain/pkg/api"
	"github.com/flanksource/gavel/modelkeys"
	"github.com/flanksource/gavel/tenant"
)

// hostedAgentProvider is the one agent family a sandbox run can authenticate: the image ships
// Claude Code and Codex, but runs only receive Anthropic credentials (see sandbox.Dispatcher).
const hostedAgentProvider = "anthropic"

// serveHostedRuntimeCatalog answers GET /api/chat/models and /api/chat/runtimes with the sandbox
// image's agents that the caller can run: those whose provider has an organization key in use,
// or a personal key of the caller. It reads nothing from the host.
func (s *Server) serveHostedRuntimeCatalog(w http.ResponseWriter, r *http.Request) {
	keyed, err := s.hostedAgentKeyed(r)
	if err != nil {
		writeJSONError(w, http.StatusInternalServerError, err)
		return
	}
	if r.URL.Path == "/api/chat/runtimes" {
		runtimes := []api.RuntimeFamily{}
		for _, family := range api.RuntimeCatalog() {
			if !keyed || family.Provider != hostedAgentProvider {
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
	models := []ai.ModelInfo{}
	for _, model := range ai.CatalogInfo([]string{hostedAgentProvider}) {
		if !keyed || model.Provider != hostedAgentProvider || model.Runtime.Mode != api.ModeAgent {
			continue
		}
		// The static catalog marks an agent model configured when its binary is on this host;
		// a hosted run's binary is in the sandbox image instead.
		model.Configured, model.Availability = true, api.Available()
		models = append(models, model)
	}
	writeJSON(w, models)
}

// hostedAgentKeyed reports whether the caller's runs have a key for hostedAgentProvider: the
// organization's key in use, else the caller's personal key.
func (s *Server) hostedAgentKeyed(r *http.Request) (bool, error) {
	if s.orgDB == nil {
		return false, nil
	}
	scope, store := tenant.FromContext(r.Context()), modelkeys.Store{DB: s.orgDB}
	if scope.UserID != nil {
		personal, err := store.PersonalInUse(r.Context(), *scope.UserID, hostedAgentProvider)
		if err != nil {
			return false, err
		}
		if personal != nil {
			return true, nil
		}
	}
	keys, err := store.InUse(r.Context(), scope.OrgID)
	if err != nil {
		return false, fmt.Errorf("read the organization's model keys: %w", err)
	}
	for _, key := range keys {
		if key.Provider == hostedAgentProvider {
			return true, nil
		}
	}
	return false, nil
}
