// Serves /api/personal-model-keys: the signed-in user's own model keys, such as their Claude
// subscription's token, which only the agent runs they start use. Keys belong to a user, not an
// organization, and never come back out.
package ui

import (
	"errors"
	"net/http"

	"github.com/flanksource/gavel/modelkeys"
	"github.com/flanksource/gavel/tenant"
	"github.com/google/uuid"
)

// personalKeyUser returns the key store and the signed-in user, or answers why there isn't one.
func (s *Server) personalKeyUser(w http.ResponseWriter, r *http.Request) (modelkeys.Store, uuid.UUID, bool) {
	scope := tenant.FromContext(r.Context())
	if scope.IsLocal() || scope.UserID == nil || s.orgDB == nil {
		writeJSONError(w, http.StatusNotFound, errors.New("personal model keys are only used by hosted sandbox runs (gavel serve --auth clerk); local runs use serve's environment"))
		return modelkeys.Store{}, uuid.Nil, false
	}
	return modelkeys.Store{DB: s.orgDB}, *scope.UserID, true
}

func (s *Server) handlePersonalModelKeyList(w http.ResponseWriter, r *http.Request) {
	store, user, ok := s.personalKeyUser(w, r)
	if !ok {
		return
	}
	keys, err := store.ListPersonal(r.Context(), user)
	if err != nil {
		writeJSONError(w, http.StatusInternalServerError, err)
		return
	}
	writeJSON(w, map[string]any{"kinds": modelkeys.PersonalKinds, "keys": keys})
}

// handlePersonalModelKeySet stores the user's key of a kind, replacing the one of its provider.
func (s *Server) handlePersonalModelKeySet(w http.ResponseWriter, r *http.Request) {
	store, user, ok := s.personalKeyUser(w, r)
	if !ok {
		return
	}
	var body struct {
		Kind string `json:"kind"`
		Key  string `json:"key"`
	}
	if !decodeModelKey(w, r, &body) {
		return
	}
	key, err := store.SetPersonal(r.Context(), user, body.Kind, body.Key)
	if err != nil {
		writeModelKeyError(w, err)
		return
	}
	writeJSON(w, key)
}

func (s *Server) handlePersonalModelKeyDelete(w http.ResponseWriter, r *http.Request) {
	store, user, ok := s.personalKeyUser(w, r)
	if !ok {
		return
	}
	id, ok := modelKeyID(w, r)
	if !ok {
		return
	}
	if err := store.DeletePersonal(r.Context(), user, id); err != nil {
		writeModelKeyError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
