// Serves /api/sandbox-template: the substrate template a hosted organization's runs are created
// from, what it runs and what runs may reach, which every member sees and nothing here changes.
package ui

import (
	"errors"
	"net/http"

	"github.com/flanksource/gavel/sandbox"
)

// SandboxTemplate is the template the organization's runs are created from now: a copy of Base at
// Size running Image (empty: Base's own). UID is empty until a run or sticky sandbox makes it. Egress
// are the hosts its runs and sticky sandboxes reach besides their model APIs.
type SandboxTemplate struct {
	Name   string       `json:"name"`
	UID    string       `json:"uid,omitempty"`
	Size   PlatformSize `json:"size"`
	Base   string       `json:"base"`
	Image  string       `json:"image,omitempty"`
	Egress []string     `json:"egress"`
}

func (s *Server) handleSandboxTemplate(w http.ResponseWriter, r *http.Request) {
	if !s.sandboxRunsAvailable(w, r) {
		return
	}
	templates := s.agentRuns.Dispatcher.Templates
	if templates == nil {
		writeJSONError(w, http.StatusNotFound, errors.New("an organization's sandbox template is a substrate actor template: serve runs without --sandbox substrate"))
		return
	}
	template, uid, err := templates.Current(r.Context(), s.orgID())
	if err != nil {
		writeJSONError(w, http.StatusInternalServerError, err)
		return
	}
	var hosts []string
	if sticky := s.agentRuns.Dispatcher.Sticky; sticky != nil {
		hosts = sticky.Egress
	}
	writeJSON(w, SandboxTemplate{
		Name: template.Name, UID: uid, Base: templates.Base, Image: templates.Image, Egress: sandbox.EgressHosts(hosts),
		Size: PlatformSize{CPUMillicores: template.Size.CPUMillicores, MemoryBytes: template.Size.MemoryBytes},
	})
}
