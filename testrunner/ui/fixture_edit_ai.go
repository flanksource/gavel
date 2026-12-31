package testui

import (
	"net/http"
	"path/filepath"
)

// FixtureEditPrompt is a library prompt an ai step can name. Name is what the
// step writes, Title what the prompt calls itself.
type FixtureEditPrompt struct {
	Name         string         `json:"name"`
	Title        string         `json:"title,omitempty"`
	Description  string         `json:"description,omitempty"`
	Source       string         `json:"source,omitempty"`
	InputSchema  map[string]any `json:"input_schema,omitempty"`
	OutputSchema map[string]any `json:"output_schema,omitempty"`
}

// handleFixturePrompts answers GET /api/fixtures/prompts?path= with the prompts
// the fixture at path can name.
func (s *Server) handleFixturePrompts(w http.ResponseWriter, r *http.Request, edit *fixtureEdit) {
	file, status, err := edit.resolve(r.URL.Query().Get("path"))
	if err != nil {
		http.Error(w, err.Error(), status)
		return
	}
	if edit.prompts == nil {
		http.Error(w, "this server has no prompt library", http.StatusNotFound)
		return
	}
	prompts, err := edit.prompts(r.Context(), filepath.Dir(file.Path))
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	writeJSON(w, http.StatusOK, prompts)
}

// handleFixtureRuntimes answers GET /api/fixtures/runtimes with the models and
// runtimes an ai step can run on.
func (s *Server) handleFixtureRuntimes(w http.ResponseWriter, r *http.Request, edit *fixtureEdit) {
	if edit.runtimes == nil {
		http.Error(w, "this server has no runtime catalog", http.StatusNotFound)
		return
	}
	runtimes, err := edit.runtimes(r.Context())
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	writeJSON(w, http.StatusOK, runtimes)
}
