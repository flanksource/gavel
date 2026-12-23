package testui

import (
	"encoding/json"
	"fmt"
	"net/http"
	"time"
)

// FormHistoryPath serves the answers earlier runs gave one fixture form:
// GET ?file=<fixture file>&step=<step id>, newest first.
const FormHistoryPath = PromptsMount + "/form-history"

// FormHistoryRequest names the form whose earlier answers are wanted, by the
// `file` and `step` labels of its prompt.
type FormHistoryRequest struct {
	File string
	Step string
}

// FormAnswers is one distinct set of values a form was answered with, and the
// newest run that used it.
type FormAnswers struct {
	RunID   string         `json:"runId"`
	Started time.Time      `json:"started"`
	Values  map[string]any `json:"values"`
}

// SetFormHistory supplies the answers recorded by earlier runs. The host reads
// them: the run snapshots are not this package's to load.
func (s *Server) SetFormHistory(history func(FormHistoryRequest) ([]FormAnswers, error)) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.formHistory = history
}

func (s *Server) handleFormHistory(w http.ResponseWriter, r *http.Request) {
	req := FormHistoryRequest{File: r.URL.Query().Get("file"), Step: r.URL.Query().Get("step")}
	if req.File == "" || req.Step == "" {
		http.Error(w, "form history needs the file and step of the form", http.StatusBadRequest)
		return
	}
	s.mu.RLock()
	history := s.formHistory
	s.mu.RUnlock()
	answers := []FormAnswers{}
	if history != nil {
		found, err := history(req)
		if err != nil {
			http.Error(w, fmt.Sprintf("read earlier answers of %s in %s: %v", req.Step, req.File, err), http.StatusInternalServerError)
			return
		}
		answers = append(answers, found...)
	}
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	_ = json.NewEncoder(w).Encode(answers)
}
