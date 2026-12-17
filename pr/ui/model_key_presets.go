// Serves /api/preset-model-keys: the LLM tokens each of a hosted organization's runtime presets
// names, by provider, which runs under the preset use. Members read them; admins set them.
package ui

import (
	"errors"
	"fmt"
	"net/http"

	"github.com/flanksource/captain/pkg/runtimeprofiles"
	"github.com/google/uuid"
)

func (s *Server) handleModelKeyPresetList(w http.ResponseWriter, r *http.Request) {
	scope, store, ok := s.modelKeyOrg(w, r, false)
	if !ok {
		return
	}
	keys, err := store.AllPresetKeys(r.Context(), scope.OrgID)
	if err != nil {
		writeModelKeyError(w, err)
		return
	}
	writeJSON(w, keys)
}

// handleModelKeyPresetSet names the organization's keys, by provider, that its preset {id}, by id
// or name, names in place of those it named.
func (s *Server) handleModelKeyPresetSet(w http.ResponseWriter, r *http.Request) {
	scope, store, ok := s.modelKeyOrg(w, r, true)
	if !ok {
		return
	}
	var keys map[string]uuid.UUID
	if !decodeModelKey(w, r, &keys) {
		return
	}
	catalog, err := s.organizationPresets(scope)
	if err != nil {
		writeJSONError(w, http.StatusInternalServerError, err)
		return
	}
	preset, err := catalog.GetPreset(r.Context(), r.PathValue("id"))
	if errors.Is(err, runtimeprofiles.ErrNotFound) {
		writeJSONError(w, http.StatusNotFound, fmt.Errorf("the organization has no runtime preset %q", r.PathValue("id")))
		return
	}
	if err != nil {
		respondRuntimePresetError(w, err)
		return
	}
	if err := store.SetPresetKeys(r.Context(), scope.OrgID, preset.ID, keys); err != nil {
		writeModelKeyError(w, err)
		return
	}
	writeJSON(w, keys)
}
