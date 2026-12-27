package testui

import (
	"net/http"
	"path/filepath"
)

// FixtureEditOptionsRequest is the POST /api/fixtures/options body: a field of
// a step in the fixture at Path, and the step as it is on screen, whose other
// fields narrow what the field can be.
type FixtureEditOptionsRequest struct {
	Path  string            `json:"path"`
	Field string            `json:"field"`
	Step  map[string]any    `json:"step"`
	Env   map[string]string `json:"env,omitempty"`
}

// FixtureEditOption is one value a field can take. Tree places it in folders,
// and Schema describes the params a Telltale operation takes.
type FixtureEditOption struct {
	Value       string   `json:"value"`
	Label       string   `json:"label"`
	Description string   `json:"description,omitempty"`
	Tree        []string `json:"tree,omitempty"`
	Schema      any      `json:"schema,omitempty"`
}

// handleFixtureOptions answers POST /api/fixtures/options with what a step's
// field can be: tests, files, or what a Telltale server offers.
func (s *Server) handleFixtureOptions(w http.ResponseWriter, r *http.Request, edit *fixtureEdit) {
	var req FixtureEditOptionsRequest
	if !decodeFixtureEdit(w, r, &req) {
		return
	}
	file, status, err := edit.resolve(req.Path)
	if err != nil {
		http.Error(w, err.Error(), status)
		return
	}
	if edit.options == nil {
		http.Error(w, "this server cannot list a field's options", http.StatusNotFound)
		return
	}
	req.Path = filepath.Dir(file.Path)
	options, err := edit.options(r.Context(), req)
	if err != nil {
		http.Error(w, err.Error(), http.StatusUnprocessableEntity)
		return
	}
	writeJSON(w, http.StatusOK, options)
}
