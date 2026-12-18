// The runtime preset library: a local dashboard's presets from a project's or serve's own
// directories and database, and a hosted organization's from its namespace of captain's database.
package ui

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"

	aitools "github.com/flanksource/captain/pkg/ai/tools"
	"github.com/flanksource/captain/pkg/api"
	captaindb "github.com/flanksource/captain/pkg/database"
	"github.com/flanksource/captain/pkg/runtimeprofiles"
	"github.com/flanksource/gavel/modelkeys"
	"github.com/flanksource/gavel/tenant"
	todolifecycle "github.com/flanksource/gavel/todos/lifecycle"
)

type runtimePresetLibraryResponse struct {
	Presets  []runtimeprofiles.Preset     `json:"presets"`
	Profiles []runtimeprofiles.Profile    `json:"profiles"`
	Sources  []runtimeprofiles.SourceInfo `json:"sources"`
	// CanEdit says whether the caller may create, change and delete its presets.
	CanEdit bool `json:"canEdit"`
}

type runtimePresetCreateRequest struct {
	Target string `json:"target"`
	runtimeprofiles.PresetInput
}

type runtimePresetResolveResponse struct {
	Resolved          api.ResolvedSpec          `json:"resolved"`
	Tools             []todoRunToolOption       `json:"tools"`
	Permissions       map[string]api.ToolPolicy `json:"permissions"`
	PermissionSupport map[string]api.Support    `json:"permissionSupport"`
	EffectivePolicy   api.PermissionPolicy      `json:"effectivePolicy"`
}

func (s *Server) handleSettingsRuntimePresets(w http.ResponseWriter, r *http.Request) {
	if s.hosted {
		s.handleOrganizationRuntimePresets(w, r)
		return
	}
	dir, err := s.runtimePresetDir(r)
	if err != nil {
		respondError(w, http.StatusBadRequest, err.Error())
		return
	}
	catalog, err := runtimePresetCatalog(r.Context(), dir)
	if err != nil {
		respondError(w, http.StatusInternalServerError, err.Error())
		return
	}
	serveRuntimePresetLibrary(w, r, catalog, true, nil)
}

// handleOrganizationRuntimePresets serves a hosted organization's preset library: its presets in
// its namespace of captain's database, beside captain's built-ins. Every member reads it; only an
// admin changes it, since its presets decide what the organization's runs do. A preset it saves
// calls an OpenRouter model alone, as its runs must. Deleting a preset forgets the LLM tokens it
// names.
func (s *Server) handleOrganizationRuntimePresets(w http.ResponseWriter, r *http.Request) {
	scope := tenant.FromContext(r.Context())
	if r.Method != http.MethodGet && !scope.IsAdmin() {
		writeJSONError(w, http.StatusForbidden, errors.New("only an organization admin can change its runtime presets"))
		return
	}
	catalog, err := s.organizationPresets(scope)
	if err != nil {
		respondError(w, http.StatusInternalServerError, err.Error())
		return
	}
	if r.Method != http.MethodDelete {
		serveRuntimePresetLibrary(w, r, catalog, scope.IsAdmin(), presetRunsOpenRouterAlone)
		return
	}
	preset, err := catalog.GetPreset(r.Context(), r.PathValue("id"))
	if err == nil {
		err = catalog.DeletePreset(r.Context(), preset.ID)
	}
	if err != nil {
		respondRuntimePresetError(w, err)
		return
	}
	if err := (modelkeys.Store{DB: s.orgDB}).DeletePresetKeys(r.Context(), scope.OrgID, preset.ID); err != nil {
		writeJSONError(w, http.StatusInternalServerError, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// organizationPresets is the preset library of scope's organization: its presets in its namespace
// of captain's database, beside captain's built-ins.
func (s *Server) organizationPresets(scope tenant.Scope) (*runtimeprofiles.Catalog, error) {
	open := func(context.Context) (*captaindb.DB, error) { return captaindb.Use(s.orgDB) }
	source, err := runtimeprofiles.NewDBSource(runtimeprofiles.DBSourceOptions{Read: open, Write: open, Namespace: scope.OrgID.String()})
	if err != nil {
		return nil, err
	}
	return runtimeprofiles.NewCatalog(source, runtimeprofiles.NewBuiltinSource())
}

func (s *Server) runtimePresetDir(r *http.Request) (string, error) {
	if project := strings.TrimSpace(r.URL.Query().Get("project")); project != "" {
		configured, err := getProject(r.Context(), project)
		if err != nil {
			return "", err
		}
		return configured.ResolvedDir(), nil
	}
	if r.URL.Query().Get("scope") != "global" {
		return "", errors.New("scope=global or project=<name> is required")
	}
	return s.todoWorkDir(), nil
}

func runtimePresetCatalog(ctx context.Context, dir string) (*runtimeprofiles.Catalog, error) {
	provider, err := openTodoProvider(ctx, dir)
	if err != nil {
		return nil, fmt.Errorf("open runtime preset provider: %w", err)
	}
	backed, ok := provider.(interface{ Captain() *captaindb.DB })
	if !ok || backed.Captain() == nil {
		return nil, errors.New("runtime preset provider has no Captain database")
	}
	open := func(context.Context) (*captaindb.DB, error) { return backed.Captain(), nil }
	return runtimeprofiles.NewDefaultCatalog(ctx, runtimeprofiles.DefaultCatalogOptions{
		Cwd: dir, Read: open, Write: open,
	})
}

// presetRunsOpenRouterAlone refuses a preset whose model chain pairs an OpenRouter model with
// another, which a hosted run of it would refuse: OpenRouter's token takes the place of
// Anthropic's key in Claude.
func presetRunsOpenRouterAlone(preset runtimeprofiles.PresetInput) error {
	model, err := preset.Spec.Model.Expand()
	if err != nil {
		return fmt.Errorf("read the preset's model %q: %w", preset.Spec.Model.Name, err)
	}
	if todolifecycle.OpenRouterFallback(model.Fallbacks) {
		return errors.New("an OpenRouter model can't be a fallback: OpenRouter's token takes the place of Anthropic's key in Claude, so select it as the preset's model, with no fallbacks")
	}
	if strings.Contains(model.Name, modelkeys.OpenRouterSelector) && len(model.Fallbacks) > 0 {
		return errors.New("an OpenRouter model can't have fallbacks: OpenRouter's token takes the place of Anthropic's key in Claude, so a run on it calls no other model; remove the preset's fallback models")
	}
	return nil
}

// serveRuntimePresetLibrary serves catalog's presets, telling the caller whether canEdit lets it
// change them, and refuses a preset to save that check, when given, refuses.
func serveRuntimePresetLibrary(w http.ResponseWriter, r *http.Request, catalog *runtimeprofiles.Catalog, canEdit bool, check func(runtimeprofiles.PresetInput) error) {
	switch r.Method {
	case http.MethodGet:
		presets, err := catalog.ListPresets(r.Context())
		if err != nil {
			respondRuntimePresetError(w, err)
			return
		}
		profiles, err := catalog.ListProfiles(r.Context())
		if err != nil {
			respondRuntimePresetError(w, err)
			return
		}
		respondJSON(w, http.StatusOK, runtimePresetLibraryResponse{
			Presets: presets, Profiles: profiles, Sources: catalog.Sources(), CanEdit: canEdit,
		})
	case http.MethodPost:
		var request runtimePresetCreateRequest
		if err := decodeRuntimePresetRequest(r, &request); err != nil {
			respondError(w, http.StatusBadRequest, err.Error())
			return
		}
		if check != nil {
			if err := check(request.PresetInput); err != nil {
				respondError(w, http.StatusBadRequest, err.Error())
				return
			}
		}
		created, err := catalog.CreatePreset(r.Context(), request.Target, request.PresetInput)
		if err != nil {
			respondRuntimePresetError(w, err)
			return
		}
		respondJSON(w, http.StatusCreated, created)
	case http.MethodPut:
		var input runtimeprofiles.PresetInput
		if err := decodeRuntimePresetRequest(r, &input); err != nil {
			respondError(w, http.StatusBadRequest, err.Error())
			return
		}
		if check != nil {
			if err := check(input); err != nil {
				respondError(w, http.StatusBadRequest, err.Error())
				return
			}
		}
		updated, err := catalog.UpdatePreset(r.Context(), r.PathValue("id"), input)
		if err != nil {
			respondRuntimePresetError(w, err)
			return
		}
		respondJSON(w, http.StatusOK, updated)
	case http.MethodDelete:
		if err := catalog.DeletePreset(r.Context(), r.PathValue("id")); err != nil {
			respondRuntimePresetError(w, err)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	default:
		respondError(w, http.StatusMethodNotAllowed, "method not allowed")
	}
}

func (s *Server) handleSettingsRuntimePresetResolve(w http.ResponseWriter, r *http.Request) {
	var request api.RuntimePresetResolveRequest
	if err := decodeRuntimePresetRequest(r, &request); err != nil {
		respondError(w, http.StatusBadRequest, err.Error())
		return
	}
	resolved, err := api.ResolveRuntimePresets(request)
	if err != nil {
		respondError(w, http.StatusBadRequest, err.Error())
		return
	}
	definitions := runtimePresetToolDefinitions()
	options := aitools.ResolveOptions{Preferences: resolved.Spec.ToolPreferences, Policy: resolved.Spec.ToolPolicy}
	permissions, err := aitools.ResolveToolPermissions(definitions, options)
	if err != nil {
		respondError(w, http.StatusBadRequest, err.Error())
		return
	}
	respondJSON(w, http.StatusOK, runtimePresetResolveResponse{
		Resolved: resolved, Tools: todoRunToolCatalog(), Permissions: permissions,
		PermissionSupport: runtimePresetPermissionSupport(resolved.Spec, permissions),
		EffectivePolicy:   options.EffectivePolicy(),
	})
}

func runtimePresetToolDefinitions() []api.ToolDefinition {
	items := todoRunToolCatalog()
	definitions := make([]api.ToolDefinition, 0, len(items))
	for _, item := range items {
		definitions = append(definitions, api.ToolDefinition{
			Name: item.Name, Group: item.Group, DefaultPermission: api.ToolPolicyAllow,
			Handler: func(context.Context, map[string]any) (any, error) {
				return nil, errors.New("runtime preset preview does not execute tools")
			},
		})
	}
	return definitions
}

func runtimePresetPermissionSupport(spec api.Spec, permissions map[string]api.ToolPolicy) map[string]api.Support {
	provider, mode, err := spec.Runtime()
	if err != nil {
		return map[string]api.Support{}
	}
	capabilities := api.PermissionCapabilitiesFor(api.RuntimeOf(provider, mode))
	support := make(map[string]api.Support, len(permissions))
	for name, policy := range permissions {
		support[name] = capabilities.ToolPolicySupport(api.ProvenanceCaller, policy)
	}
	return support
}

func decodeRuntimePresetRequest(r *http.Request, target any) error {
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(target); err != nil {
		return fmt.Errorf("invalid request: %w", err)
	}
	var extra any
	if err := decoder.Decode(&extra); err != io.EOF {
		return errors.New("invalid request: expected one JSON object")
	}
	return nil
}

func respondRuntimePresetError(w http.ResponseWriter, err error) {
	var referenced runtimeprofiles.ReferencedError
	switch {
	case errors.As(err, &referenced), errors.Is(err, runtimeprofiles.ErrAmbiguous),
		errors.Is(err, runtimeprofiles.ErrNameTaken), errors.Is(err, runtimeprofiles.ErrReadOnly):
		respondError(w, http.StatusConflict, err.Error())
	case errors.Is(err, runtimeprofiles.ErrNotFound):
		respondError(w, http.StatusNotFound, err.Error())
	case errors.Is(err, runtimeprofiles.ErrInvalid):
		respondError(w, http.StatusBadRequest, err.Error())
	default:
		respondError(w, http.StatusInternalServerError, err.Error())
	}
}
