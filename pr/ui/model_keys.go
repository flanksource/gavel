// Serves /api/model-keys: the organization's model API keys, named, several per provider, one of
// each the key its sandbox runs on substrate use. Every member sees the keys and which runs use;
// only admins add, edit, switch and delete them, and keys never come back out. Platform admins read
// any organization's keys at /api/platform/orgs/{id}/model-keys.
package ui

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"

	"github.com/flanksource/captain/pkg/api"
	"github.com/flanksource/gavel/budget"
	"github.com/flanksource/gavel/modelkeys"
	"github.com/flanksource/gavel/tenant"
	"github.com/google/uuid"
)

// modelKeyOrg returns the request's organization and its key store, or answers why there isn't
// one. admin requires the user to be an organization admin.
func (s *Server) modelKeyOrg(w http.ResponseWriter, r *http.Request, admin bool) (tenant.Scope, modelkeys.Store, bool) {
	scope := tenant.FromContext(r.Context())
	if scope.IsLocal() || s.orgDB == nil {
		writeJSONError(w, http.StatusNotFound, errors.New("model keys are only used by hosted sandbox runs (gavel serve --auth clerk); local runs use serve's environment"))
		return scope, modelkeys.Store{}, false
	}
	if admin && !scope.IsAdmin() {
		writeJSONError(w, http.StatusForbidden, errors.New("only an organization admin can change its model keys"))
		return scope, modelkeys.Store{}, false
	}
	return scope, modelkeys.Store{DB: s.orgDB}, true
}

func (s *Server) handleModelKeyList(w http.ResponseWriter, r *http.Request) {
	scope, store, ok := s.modelKeyOrg(w, r, false)
	if !ok {
		return
	}
	keys, err := store.List(r.Context(), scope.OrgID)
	if err != nil {
		writeJSONError(w, http.StatusInternalServerError, err)
		return
	}
	writeJSON(w, map[string]any{"kinds": modelkeys.Kinds, "comingSoon": modelkeys.ComingSoon, "keys": keys, "canEdit": scope.IsAdmin()})
}

// writeModelKeyError answers err from the key store with its status.
func writeModelKeyError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, modelkeys.ErrInvalidKey), errors.Is(err, modelkeys.ErrInvalidModels), errors.Is(err, budget.ErrInvalid),
		errors.Is(err, modelkeys.ErrInvalidSessionLimits):
		writeJSONError(w, http.StatusBadRequest, err)
	case errors.Is(err, modelkeys.ErrNotFound):
		writeJSONError(w, http.StatusNotFound, err)
	case errors.Is(err, modelkeys.ErrInUse):
		writeJSONError(w, http.StatusConflict, err)
	default:
		writeJSONError(w, http.StatusInternalServerError, err)
	}
}

// modelKeyID is the request's {id}, or answers why it isn't a key's id.
func modelKeyID(w http.ResponseWriter, r *http.Request) (uuid.UUID, bool) {
	id, err := uuid.Parse(r.PathValue("id"))
	if err != nil {
		writeJSONError(w, http.StatusBadRequest, fmt.Errorf("invalid model key id %q: %w", r.PathValue("id"), err))
		return uuid.Nil, false
	}
	return id, true
}

// decodeModelKey reads the request's JSON body into body, or answers why it can't.
func decodeModelKey(w http.ResponseWriter, r *http.Request, body any) bool {
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 64<<10)).Decode(body); err != nil {
		writeJSONError(w, http.StatusBadRequest, fmt.Errorf("invalid JSON: %w", err))
		return false
	}
	return true
}

func (s *Server) handleModelKeyAdd(w http.ResponseWriter, r *http.Request) {
	scope, store, ok := s.modelKeyOrg(w, r, true)
	if !ok {
		return
	}
	var body struct {
		Name  string `json:"name"`
		Kind  string `json:"kind"`
		Key   string `json:"key"`
		InUse bool   `json:"inUse"`
	}
	if !decodeModelKey(w, r, &body) {
		return
	}
	key, err := store.Add(r.Context(), scope.OrgID, scope.UserID, modelkeys.NewKey{Name: body.Name, Kind: body.Kind, Value: body.Key, InUse: body.InUse})
	if err != nil {
		writeModelKeyError(w, err)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	_ = json.NewEncoder(w).Encode(key)
}

// handleModelKeyCheck asks the provider whether a key works before an admin saves it. The key is
// neither stored nor logged.
func (s *Server) handleModelKeyCheck(w http.ResponseWriter, r *http.Request) {
	if _, _, ok := s.modelKeyOrg(w, r, true); !ok {
		return
	}
	var body struct {
		Kind string `json:"kind"`
		Key  string `json:"key"`
	}
	if !decodeModelKey(w, r, &body) {
		return
	}
	result, err := s.modelKeyChecker.Check(r.Context(), body.Kind, body.Key)
	switch {
	case errors.Is(err, modelkeys.ErrCheckFailed):
		writeJSONError(w, http.StatusBadGateway, err)
	case err != nil:
		writeModelKeyError(w, err)
	default:
		writeJSON(w, result)
	}
}

func (s *Server) handleModelKeyEdit(w http.ResponseWriter, r *http.Request) {
	scope, store, ok := s.modelKeyOrg(w, r, true)
	if !ok {
		return
	}
	id, ok := modelKeyID(w, r)
	if !ok {
		return
	}
	var body struct {
		Name string `json:"name"`
		Kind string `json:"kind"`
		Key  string `json:"key"`
	}
	if !decodeModelKey(w, r, &body) {
		return
	}
	key, err := store.Edit(r.Context(), scope.OrgID, scope.UserID, id, modelkeys.KeyEdit{Name: body.Name, Kind: body.Kind, Value: body.Key})
	if err != nil {
		writeModelKeyError(w, err)
		return
	}
	writeJSON(w, key)
}

// tokenStepModel is, for the hosted repositories' steps scope's user starts in scope's
// organization, the model the LLM tokens they run on give in place of one gavel's own prompt
// names (see modelkeys.Store.StepModel). Nil, keeping gavel's models, for serve without an
// organization database and for the local organization, which have no LLM tokens.
func (s *Server) tokenStepModel(scope tenant.Scope) func(context.Context, string, api.RuntimeMode) (string, error) {
	if s.orgDB == nil || scope.OrgID == tenant.LocalOrgID {
		return nil
	}
	return func(ctx context.Context, provider string, mode api.RuntimeMode) (string, error) {
		return modelkeys.Store{DB: s.orgDB}.StepModel(ctx, scope.OrgID, scope.UserID, provider, mode)
	}
}

// handleModelKeyModels sets what the key {id}'s runs may call: the models and efforts it enables,
// and its default model and effort.
func (s *Server) handleModelKeyModels(w http.ResponseWriter, r *http.Request) {
	scope, store, ok := s.modelKeyOrg(w, r, true)
	if !ok {
		return
	}
	id, ok := modelKeyID(w, r)
	if !ok {
		return
	}
	var settings modelkeys.ModelSettings
	if !decodeModelKey(w, r, &settings) {
		return
	}
	key, err := store.SetModels(r.Context(), scope.OrgID, id, settings)
	if err != nil {
		writeModelKeyError(w, err)
		return
	}
	writeJSON(w, key)
}

// handleModelKeyBudget sets the budget of the key {id} (PUT, a modelkeys.Budget) or takes it
// away (DELETE), answering the key with how much of its budget is used.
func (s *Server) handleModelKeyBudget(w http.ResponseWriter, r *http.Request) {
	scope, store, ok := s.modelKeyOrg(w, r, true)
	if !ok {
		return
	}
	id, ok := modelKeyID(w, r)
	if !ok {
		return
	}
	var limit *modelkeys.Budget
	if r.Method == http.MethodPut {
		limit = &modelkeys.Budget{}
		if !decodeModelKey(w, r, limit) {
			return
		}
	}
	key, err := store.SetBudget(r.Context(), scope.OrgID, id, limit)
	if err == nil {
		key.BudgetUse, err = store.BudgetUse(r.Context(), key)
	}
	if err != nil {
		writeModelKeyError(w, err)
		return
	}
	writeJSON(w, key)
}

// handleModelKeySessionLimits sets the session limits of the key {id}, a modelkeys.SessionLimits,
// zero taking them away, answering the key with how much of its budget is used.
func (s *Server) handleModelKeySessionLimits(w http.ResponseWriter, r *http.Request) {
	scope, store, ok := s.modelKeyOrg(w, r, true)
	if !ok {
		return
	}
	id, ok := modelKeyID(w, r)
	if !ok {
		return
	}
	var limits modelkeys.SessionLimits
	if !decodeModelKey(w, r, &limits) {
		return
	}
	key, err := store.SetSessionLimits(r.Context(), scope.OrgID, id, limits)
	if err == nil {
		key.BudgetUse, err = store.BudgetUse(r.Context(), key)
	}
	if err != nil {
		writeModelKeyError(w, err)
		return
	}
	writeJSON(w, key)
}

func (s *Server) handleModelKeyUse(w http.ResponseWriter, r *http.Request) {
	scope, store, ok := s.modelKeyOrg(w, r, true)
	if !ok {
		return
	}
	id, ok := modelKeyID(w, r)
	if !ok {
		return
	}
	if err := store.Use(r.Context(), scope.OrgID, id); err != nil {
		writeModelKeyError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// handleModelKeyDelete deletes the key {id}; deleting the key runs use while its provider has
// others names the one they use instead as ?takeOver=.
func (s *Server) handleModelKeyDelete(w http.ResponseWriter, r *http.Request) {
	scope, store, ok := s.modelKeyOrg(w, r, true)
	if !ok {
		return
	}
	id, ok := modelKeyID(w, r)
	if !ok {
		return
	}
	var takeOver *uuid.UUID
	if raw := r.URL.Query().Get("takeOver"); raw != "" {
		next, err := uuid.Parse(raw)
		if err != nil {
			writeJSONError(w, http.StatusBadRequest, fmt.Errorf("invalid takeOver %q, the id of the key runs use instead: %w", raw, err))
			return
		}
		takeOver = &next
	}
	if err := store.Delete(r.Context(), scope.OrgID, id, takeOver); err != nil {
		writeModelKeyError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// orgModelKeys answers platform admins with an organization's keys as its members see them, which
// only its admins change.
func (p *PlatformAPI) orgModelKeys(w http.ResponseWriter, r *http.Request) {
	org, ok := platformOrg(w, r)
	if !ok {
		return
	}
	keys, err := modelkeys.Store{DB: p.Store.DB}.List(r.Context(), org)
	if err != nil {
		writeJSONError(w, http.StatusInternalServerError, err)
		return
	}
	writeJSON(w, map[string]any{"kinds": modelkeys.Kinds, "comingSoon": modelkeys.ComingSoon, "keys": keys, "canEdit": false})
}
