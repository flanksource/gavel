// Serves /api/sandbox-size: the CPU and memory of a hosted organization's substrate environments,
// which every member sees and its admins set, up to the largest serve allows them, or return to the
// default.
package ui

import (
	"errors"
	"net/http"

	"github.com/flanksource/captain/pkg/substrate"
	"github.com/flanksource/gavel/sandbox"
	"github.com/flanksource/gavel/tenant"
)

// OrgSandboxSize is the organization's sandbox size, the largest its admins may set, nil when
// they aren't capped, and whether the caller may change it.
type OrgSandboxSize struct {
	PlatformSandboxSize
	Max     *PlatformSize `json:"max,omitempty"`
	CanEdit bool          `json:"canEdit"`
}

// sandboxSizeFor answers why this dashboard has no sandbox size, and, when admin is set, why the
// caller may not change it.
func (s *Server) sandboxSizeFor(w http.ResponseWriter, r *http.Request, admin bool) (tenant.Scope, *sandbox.OrgTemplates, bool) {
	if !s.sandboxRunsAvailable(w, r) {
		return tenant.Scope{}, nil, false
	}
	templates := s.agentRuns.Dispatcher.Templates
	if templates == nil {
		writeJSONError(w, http.StatusNotFound, errNoSandboxSizes)
		return tenant.Scope{}, nil, false
	}
	scope := tenant.FromContext(r.Context())
	switch {
	case admin && !scope.IsAdmin():
		writeJSONError(w, http.StatusForbidden, errors.New("only an organization admin can change its sandbox size"))
		return scope, nil, false
	case admin && s.agentRuns.Dispatcher.Plans != nil:
		writeJSONError(w, http.StatusForbidden, errSizeFixedByBilling)
		return scope, nil, false
	}
	return scope, templates, true
}

// errSizeFixedByBilling refuses an organization admin a size while gavel bills compute minutes.
var errSizeFixedByBilling = errors.New("the sandbox size is fixed while gavel bills compute minutes, which are counted at that size: only a platform admin can change it")

func (s *Server) handleSandboxSize(w http.ResponseWriter, r *http.Request) {
	scope, templates, ok := s.sandboxSizeFor(w, r, false)
	if !ok {
		return
	}
	s.writeOrgSandboxSize(w, r, scope, templates)
}

func (s *Server) handleSandboxSizeSet(w http.ResponseWriter, r *http.Request) {
	scope, templates, ok := s.sandboxSizeFor(w, r, true)
	if !ok {
		return
	}
	size, ok := decodeSandboxSize(w, r)
	if !ok {
		return
	}
	if err := templates.WithinMax(s.orgID(), size); err != nil {
		writeSandboxSizeError(w, err)
		return
	}
	if err := sandbox.SetOrgSize(r.Context(), templates.DB, s.orgID(), &size); err != nil {
		writeSandboxSizeError(w, err)
		return
	}
	s.writeOrgSandboxSize(w, r, scope, templates)
}

func (s *Server) handleSandboxSizeReset(w http.ResponseWriter, r *http.Request) {
	scope, templates, ok := s.sandboxSizeFor(w, r, true)
	if !ok {
		return
	}
	if err := sandbox.SetOrgSize(r.Context(), templates.DB, s.orgID(), nil); err != nil {
		writeSandboxSizeError(w, err)
		return
	}
	s.writeOrgSandboxSize(w, r, scope, templates)
}

// writeOrgSandboxSize answers with the organization's size, the default and the max.
func (s *Server) writeOrgSandboxSize(w http.ResponseWriter, r *http.Request, scope tenant.Scope, templates *sandbox.OrgTemplates) {
	size, err := sandboxSizeOf(r.Context(), templates.DB, templates, s.orgID())
	if err != nil {
		writeSandboxSizeError(w, err)
		return
	}
	result := OrgSandboxSize{PlatformSandboxSize: size, CanEdit: scope.IsAdmin() && s.agentRuns.Dispatcher.Plans == nil}
	if templates.MaxSize != (substrate.Size{}) {
		result.Max = &PlatformSize{CPUMillicores: templates.MaxSize.CPUMillicores, MemoryBytes: templates.MaxSize.MemoryBytes}
	}
	writeJSON(w, result)
}
